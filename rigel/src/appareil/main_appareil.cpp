// main_appareil.cpp
// Programme de l'écran Rigel sur le NanoKVM Go+.
//
// Écran : framebuffer Linux /dev/fb0 (pilote fb_st7789p3.ko chargé par
// kvmcomm.sh), 240 x 284 en portrait, tourné de 270° par LVGL ; 14 colonnes
// mortes à gauche, d'où 270 x 240 visibles. Géométrie reprise de kvm_ui
// (lvgl_display_rotation.cpp, configure_display_geometry).
// Tactile : /dev/input/event0, événements evdev ; LVGL applique la même
// rotation aux coordonnées (lvgl_input_reader.cpp de kvm_ui).
//
// Usage :
//   rigel_ui              lance l'interface
//   rigel_ui --verifier   lit l'écran, le tactile, le rétroéclairage et le
//                         réseau, affiche ce qu'il trouve, et sort sans rien
//                         dessiner (premier test sans risque)
//   rigel_ui --demo       interface avec les données d'exemple des captures
#include "lvgl.h"
#include "src/drivers/display/fb/lv_linux_fbdev.h"

#include "../app.hpp"
#include "../journal.hpp"
#include "../theme.hpp"
#include "materiel.hpp"

#include <fcntl.h>
#include <linux/fb.h>
#include <linux/input.h>
#include <sys/ioctl.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <unistd.h>

#include <algorithm>
#include <cmath>
#include <csignal>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <ctime>
#include <fstream>
#include <string>
#include <vector>

namespace {

constexpr const char *FRAMEBUFFER = "/dev/fb0";
constexpr const char *TACTILE = "/dev/input/event0";
// Dalle physique 284 x 240, visible 270 x 240 (README et lvgl_ui_internal.hpp de kvm_ui).
// Dalle 240 x 284 (framebuffer). Toute la surface est utilisée : la mire du
// 29/11 montre les 14 lignes que Sipeed laisse noires bien visibles.
constexpr int32_t PHYS_L = 284, PHYS_H = 240, VIS_L = 284, VIS_H = 240;
// Tampons de dessin : 256 lignes, deux tampons, rendu partiel (kFbdevBufferLines,
// kFbdevBufferCount de kvm_ui). 256 x 270 x 2 octets = 138 Ko chacun.
constexpr uint32_t LIGNES_TAMPON = 256;
// Au delà de 4 px de déplacement, un appui devient un défilement (kTouchScrollLimitPx).
constexpr int32_t SEUIL_DEFILEMENT = 4;
// Rafraîchissement de l'IP et du Wi-Fi : toutes les 5 s, assez pour voir un
// changement de réseau sans relancer « iw » en continu.
constexpr uint32_t PERIODE_RESEAU_MS = 5000;

volatile std::sig_atomic_t g_arret = 0;
void sur_signal(int) { g_arret = 1; }

uint32_t millisecondes()
{
	timespec t {};
	clock_gettime(CLOCK_MONOTONIC, &t);
	return static_cast<uint32_t>(t.tv_sec * 1000u + t.tv_nsec / 1000000u);
}

// ---- Tactile : lecture evdev non bloquante, comme read_tp de kvm_ui ----
int g_fd_tactile = -1;
int32_t g_x = 0, g_y = 0;
bool g_appui = false;

// ---- Correction du toucher ----
// La dalle tactile n'est pas juste partout : mesuré le 29/11 sur le Go+
// d'Emm, le coin haut droit tombait 10 à 25 px trop à gauche, les autres
// coins à moins de 12 px. On corrige dans l'espace brut de la dalle (avant
// la rotation de LVGL, donc valable dans les 4 orientations) avec une grille
// de 3 x 3 écarts mesurés par --calibrer, interpolés en bilinéaire.
struct Correction {
	bool active = false;
	float ax[3] = { 0, 0, 0 }, ay[3] = { 0, 0, 0 }; // positions brutes attendues, croissantes
	float dx[3][3] = {}, dy[3][3] = {};             // écart attendu - mesuré, [i sur x][j sur y]
};
Correction g_corr;
bool g_sans_correction = false;
const char *g_chemin_tactile = "/var/lib/rigel/tactile.conf";

// Position relative dans la grille (0 à 2), prolongée au-delà des bords.
float cellule(const float *a, float v, int &i)
{
	i = v < a[1] ? 0 : 1;
	return (v - a[i]) / (a[i + 1] - a[i]);
}

void corriger_toucher(int32_t &x, int32_t &y)
{
	if (!g_corr.active || g_sans_correction)
		return;
	int i, j;
	const float u = cellule(g_corr.ax, x, i), v = cellule(g_corr.ay, y, j);
	auto bil = [&](float (*t)[3]) {
		return t[i][j] * (1 - u) * (1 - v) + t[i + 1][j] * u * (1 - v) + t[i][j + 1] * (1 - u) * v +
		       t[i + 1][j + 1] * u * v;
	};
	x += static_cast<int32_t>(std::lround(bil(g_corr.dx)));
	y += static_cast<int32_t>(std::lround(bil(g_corr.dy)));
}

bool correction_lire(const char *chemin)
{
	std::FILE *f = std::fopen(chemin, "re");
	if (!f)
		return false;
	Correction c;
	int version = 0, n = 0;
	if (std::fscanf(f, "tactile %d", &version) == 1 && version == 1) {
		for (int i = 0; i < 3; ++i)
			for (int j = 0; j < 3; ++j)
				n += std::fscanf(f, "%f %f %f %f", &c.ax[i], &c.ay[j], &c.dx[i][j], &c.dy[i][j]) == 4;
	}
	std::fclose(f);
	if (n != 9)
		return false;
	c.active = true;
	g_corr = c;
	return true;
}

bool toucher_brut(int32_t &x, int32_t &y)
{
	x = g_x;
	y = g_y;
	return g_fd_tactile >= 0;
}

bool correction_ecrire(const char *chemin, const Correction &c)
{
	std::string dossier(chemin);
	dossier.resize(dossier.rfind('/'));
	mkdir(dossier.c_str(), 0755);
	const std::string tmp = std::string(chemin) + ".tmp";
	std::FILE *f = std::fopen(tmp.c_str(), "we");
	if (!f)
		return false;
	std::fprintf(f, "tactile 1\n");
	for (int i = 0; i < 3; ++i)
		for (int j = 0; j < 3; ++j)
			std::fprintf(f, "%.1f %.1f %.2f %.2f\n", c.ax[i], c.ay[j], c.dx[i][j], c.dy[i][j]);
	const bool ok = std::fflush(f) == 0;
	std::fclose(f);
	return ok && std::rename(tmp.c_str(), chemin) == 0;
}

// Page « Étalonner le toucher » : voir Hote::correction.
void correction(int action, const float *ax, const float *ay, const float *dx, const float *dy)
{
	switch (action) {
	case 0:
		g_sans_correction = true;
		break;
	case 1: {
		Correction c;
		for (int i = 0; i < 3; ++i) {
			c.ax[i] = ax[i];
			c.ay[i] = ay[i];
			for (int j = 0; j < 3; ++j) {
				c.dx[i][j] = dx[i * 3 + j];
				c.dy[i][j] = dy[i * 3 + j];
			}
		}
		c.active = true;
		g_corr = c;
		g_sans_correction = false;
		break;
	}
	case 2:
		g_sans_correction = false;
		if (g_corr.active && !correction_ecrire(g_chemin_tactile, g_corr))
			journal(Niveau::ERREUR, "toucher", "cannot write %s", g_chemin_tactile);
		else
			journal(Niveau::INFO, "toucher", "correction saved to %s", g_chemin_tactile);
		break;
	default:
		g_sans_correction = false;
		g_corr = Correction {};
		correction_lire(g_chemin_tactile);
		break;
	}
}

void lire_tactile(lv_indev_t *, lv_indev_data_t *d)
{
	input_event ev;
	while (g_fd_tactile >= 0 && read(g_fd_tactile, &ev, sizeof ev) == static_cast<ssize_t>(sizeof ev)) {
		if (ev.type == EV_ABS) {
			if (ev.code == ABS_MT_POSITION_X || ev.code == ABS_X)
				g_x = ev.value;
			else if (ev.code == ABS_MT_POSITION_Y || ev.code == ABS_Y)
				g_y = ev.value;
		} else if (ev.type == EV_KEY && ev.code == BTN_TOUCH) {
			g_appui = ev.value != 0;
		}
	}
	int32_t x = g_x, y = g_y;
	corriger_toucher(x, y);
	// Journal : chaque appui (niveau debug), valeurs brutes et corrigées.
	static bool avant = false;
	if (g_appui != avant) {
		avant = g_appui;
		if (g_appui)
			journal(Niveau::DEBUG, "toucher", "press raw %d,%d corrected %d,%d on %s", static_cast<int>(g_x),
				static_cast<int>(g_y), static_cast<int>(x), static_cast<int>(y), nom_ecran(app_ecran()));
	}
	d->point.x = x;
	d->point.y = y;
	d->state = g_appui ? LV_INDEV_STATE_PRESSED : LV_INDEV_STATE_RELEASED;
}

// ---- Hôte de la navigation ----
// Demande au serveur pour l'IA : une ligne dans /run/rigel/ia_demande, lue
// et effacée par service/rigel/ia_ecran.go (une seconde au plus).
void ia_demander(const std::string &ligne)
{
	mkdir("/run/rigel", 0755);
	const char *tmp = "/run/rigel/ia_demande.tmp";
	if (FILE *f = std::fopen(tmp, "w")) {
		std::fprintf(f, "%s\n", ligne.c_str());
		std::fclose(f);
		std::rename(tmp, "/run/rigel/ia_demande");
	}
}

// État de l'IA écrit par le serveur : lignes « clé=valeur ».
EtatIA lire_etat_ia()
{
	EtatIA e;
	FILE *f = std::fopen("/run/rigel/ia_etat", "r");
	if (!f)
		return e;
	char b[256];
	while (std::fgets(b, sizeof b, f)) {
		std::string l = b;
		while (!l.empty() && (l.back() == '\n' || l.back() == '\r'))
			l.pop_back();
		const size_t eg = l.find('=');
		if (eg == std::string::npos)
			continue;
		const std::string k = l.substr(0, eg), v = l.substr(eg + 1);
		if (k == "mcp")
			e.mcp = v == "1";
		else if (k == "memfab")
			e.memfab = v == "1";
		else if (k == "confiance")
			e.confiance = v;
		else if (k == "derniere")
			e.derniere = v;
		else if (k == "derniere_t")
			e.derniere_t = std::atoll(v.c_str());
		else if (k == "memfab_octets")
			e.memfab_octets = std::atoll(v.c_str());
		else if (k == "memfab_derniere")
			e.memfab_derniere = std::atoll(v.c_str());
	}
	std::fclose(f);
	e.lu = true;
	return e;
}

// Code du boîtier (Q8), écrit par la page web : 4 à 8 chiffres, rien sinon.
std::string pin_lire()
{
	std::string p;
	if (FILE *f = std::fopen("/etc/kvm/rigel_pin", "r")) {
		char b[16] = {};
		if (std::fgets(b, sizeof b, f))
			p = b;
		std::fclose(f);
	}
	while (!p.empty() && (p.back() == '\n' || p.back() == '\r'))
		p.pop_back();
	if (p.size() < 4 || p.size() > 8 || p.find_first_not_of("0123456789") != std::string::npos)
		return {};
	return p;
}

const char *g_chemin_reglages = materiel::FICHIER_REGLAGES;
// Journal lu par le serveur (interface web, app iOS) : aujourd'hui et 5 jours.
const char *g_dossier_journal = "/var/lib/rigel/journal";

void enregistrer(Langue l, const Reglages &r)
{
	if (!materiel::reglages_ecrire(g_chemin_reglages, l, r))
		journal(Niveau::ERREUR, "reglages", "cannot write %s", g_chemin_reglages);
}

void luminosite(int p) { materiel::luminosite_appliquer(p); }

// Orientation : quarts de tour depuis la position d'usine. Toute la dalle
// est visible (mire du 29/11) : aucun décalage, quelle que soit la rotation.
lv_display_t *g_disp = nullptr;
void orientation(int q)
{
	static const lv_display_rotation_t ROT[4] = { LV_DISPLAY_ROTATION_270, LV_DISPLAY_ROTATION_0,
						      LV_DISPLAY_ROTATION_90, LV_DISPLAY_ROTATION_180 };
	static const int32_t DX[4] = { 0, 0, 0, 0 };
	static const int32_t DY[4] = { 0, 0, 0, 0 };
	q &= 3;
	theme::format_choisir(q & 1);
	lv_display_set_offset(g_disp, DX[q], DY[q]);
	lv_display_set_rotation(g_disp, ROT[q]);
	static const int DEG[4] = { 270, 0, 90, 180 };
	journal(Niveau::INFO, "ecran", "orientation %d (LVGL rotation %d, offset %d,%d)", q, DEG[q], static_cast<int>(DX[q]), static_cast<int>(DY[q]));
}

// ---- Applications au format de Sipeed (17_APPLICATIONS.md, A0) ----
// Même contrat que l'hôte de Sipeed (README du dépôt NanoKVM-Go-Apps, branche
// base, et kvm_ui/.../lvgl_app_session.cpp) : APPBASE_FB_ROTATE, PYTHONPATH avec
// /kvmcomm/apps (appbase.py partagé), dossier de l'application comme dossier
// courant, « python3 main.py » ; geste réservé : appui dans une bande de 40 px
// d'un bord (exit_gesture_zone_px), glissement vers l'intérieur d'au moins un
// huitième de la largeur, puis confirmation dessinée par l'hôte, application
// mise en pause (SIGSTOP) et tactile pris en exclusivité (EVIOCGRAB).
constexpr int BANDE_SORTIE = 40;          // px, exit_gesture_zone_px de Sipeed
constexpr uint32_t ATTENTE_ARRET_MS = 2000; // SIGTERM, puis SIGKILL après 2 s
constexpr std::streamsize APP_JSON_MAX = 1 << 20; // 1 Mio, limite du serveur de Sipeed

// Point tactile dans le repère de l'écran affiché (après rotation LVGL).
// Orientation 0 (ROTATION_270) : x = y brut, y = 239 - x brut (mesuré le 29/11).
// Orientation 2 (ROTATION_90) : le symétrique, x = 283 - y brut, y = x brut
// (déduit, pas encore mesuré). Les applications ne tournent qu'en 0 ou 2.
void point_session(int q, int32_t &x, int32_t &y)
{
	int32_t bx = g_x, by = g_y;
	corriger_toucher(bx, by);
	if (q == 2) {
		x = 283 - by;
		y = bx;
	} else {
		x = by;
		y = 239 - bx;
	}
}

// Lit les événements en attente ; vrai si l'état « appuyé » a changé.
bool lire_evenements()
{
	const bool avant = g_appui;
	input_event ev;
	while (g_fd_tactile >= 0 && read(g_fd_tactile, &ev, sizeof ev) == static_cast<ssize_t>(sizeof ev)) {
		if (ev.type == EV_ABS) {
			if (ev.code == ABS_MT_POSITION_X || ev.code == ABS_X)
				g_x = ev.value;
			else if (ev.code == ABS_MT_POSITION_Y || ev.code == ABS_Y)
				g_y = ev.value;
		} else if (ev.type == EV_KEY && ev.code == BTN_TOUCH) {
			g_appui = ev.value != 0;
		}
	}
	return g_appui != avant;
}

void arreter_appli(pid_t pid)
{
	kill(pid, SIGCONT); // une application en pause ne traiterait pas SIGTERM
	kill(pid, SIGTERM);
	const uint32_t debut = millisecondes();
	while (millisecondes() - debut < ATTENTE_ARRET_MS) {
		if (waitpid(pid, nullptr, WNOHANG) == pid)
			return;
		usleep(20000);
	}
	kill(pid, SIGKILL);
	waitpid(pid, nullptr, 0);
	journal(Niveau::AVERT, "applis", "app did not stop within %u ms, killed", ATTENTE_ARRET_MS);
}

// Réponse à une demande d'accord : « id<TAB>oui|non », écrite d'un coup
// (fichier temporaire puis renommage) pour que le serveur ne lise jamais une
// ligne à moitié écrite.
void accord_repondre(const std::string &id, bool oui)
{
	const std::string tmp = "/run/rigel/accord/reponse.tmp";
	if (FILE *f = std::fopen(tmp.c_str(), "w")) {
		std::fprintf(f, "%s\t%s\n", id.c_str(), oui ? "oui" : "non");
		std::fclose(f);
		std::rename(tmp.c_str(), "/run/rigel/accord/reponse");
	}
}

// Demandes du serveur lues toutes les 300 ms : accord d'une application, et
// ouverture d'une application en plein écran (/run/rigel/lancer).
void demandes_serveur()
{
	static std::string dernier_accord;
	if (FILE *f = std::fopen("/run/rigel/accord/demande", "r")) {
		char b[512] = {};
		const bool lu = std::fgets(b, sizeof b, f) != nullptr;
		std::fclose(f);
		Accord a;
		if (lu && materiel::accord_depuis(b, a) && a.id != dernier_accord) {
			dernier_accord = a.id;
			app_accord(a);
		}
	}
	// Réglages écrits par la page web : relus quand rigel.conf change. Notre
	// propre écriture (enregistrer) change aussi la date, mais la relecture
	// donne alors les mêmes valeurs et app_reglages_externes ne fait rien.
	// Date à la nanoseconde : deux écritures dans la même seconde restent
	// distinctes.
	static long long date_reglages = 0;
	struct stat sr {};
	const long long date = stat(g_chemin_reglages, &sr) == 0 ? sr.st_mtim.tv_sec * 1000000000LL + sr.st_mtim.tv_nsec : 0;
	if (date != 0 && date != date_reglages) {
		const bool premier = date_reglages == 0;
		date_reglages = date;
		if (!premier) {
			Langue l = langue_actuelle();
			Reglages r = reglages();
			materiel::reglages_lire(g_chemin_reglages, l, r);
			app_reglages_externes(l, r);
		}
	}
	// Alerte : « id<TAB>type<TAB>détail ». Une alerte écrite il y a plus de
	// 60 s (écran relancé) n'est pas remontrée.
	static std::string derniere_alerte;
	struct stat st {};
	if (stat("/run/rigel/alerte", &st) == 0 && std::time(nullptr) - st.st_mtime < 60)
		if (FILE *f = std::fopen("/run/rigel/alerte", "r")) {
			char b[160] = {};
			const bool lu = std::fgets(b, sizeof b, f) != nullptr;
			std::fclose(f);
			std::string l = lu ? b : "";
			while (!l.empty() && (l.back() == '\n' || l.back() == '\r'))
				l.pop_back();
			const size_t t1 = l.find('\t'), t2 = t1 == std::string::npos ? t1 : l.find('\t', t1 + 1);
			if (t2 != std::string::npos && l.substr(0, t1) != derniere_alerte) {
				derniere_alerte = l.substr(0, t1);
				app_alerte(l.substr(t1 + 1, t2 - t1 - 1), l.substr(t2 + 1));
			}
		}
	// État de l'IA et de la mémoire : une lecture par seconde (1 tour sur 3).
	static int tour_ia = 0;
	if (++tour_ia % 3 == 0)
		app_etat_ia(lire_etat_ia());
	// Activité de l'IA : « instant<TAB>texte » (service/rigel/ia.go).
	{
		std::string texte;
		long long instant = 0;
		if (FILE *f = std::fopen("/run/rigel/ia_activite", "r")) {
			char b[200] = {};
			if (std::fgets(b, sizeof b, f)) {
				std::string l = b;
				while (!l.empty() && (l.back() == '\n' || l.back() == '\r'))
					l.pop_back();
				const size_t t = l.find('\t');
				if (t != std::string::npos) {
					instant = std::atoll(l.substr(0, t).c_str());
					texte = l.substr(t + 1);
				}
			}
			std::fclose(f);
		}
		app_ia(texte, instant);
	}
	if (FILE *f = std::fopen("/run/rigel/lancer", "r")) {
		char b[80] = {};
		const bool lu = std::fgets(b, sizeof b, f) != nullptr;
		std::fclose(f);
		unlink("/run/rigel/lancer");
		std::string d = lu ? b : "";
		while (!d.empty() && (d.back() == '\n' || d.back() == '\r'))
			d.pop_back();
		// Nom de dossier de Sipeed : minuscules, chiffres et tirets.
		if (!d.empty() && d.find_first_not_of("abcdefghijklmnopqrstuvwxyz0123456789-_") == std::string::npos)
			app_lancer(d);
	}
}

void lancer_appli(const Appli &a)
{
	std::ifstream f(a.dossier.empty() ? std::string() : std::string(RACINE_APPLIS) + "/" + a.dossier + "/app.json", std::ios::binary);
	std::string json(static_cast<size_t>(APP_JSON_MAX) + 1, '\0');
	f.read(&json[0], APP_JSON_MAX + 1);
	json.resize(static_cast<size_t>(std::max<std::streamsize>(0, f.gcount())));
	std::vector<std::pair<std::string, std::string>> env;
	std::string erreur;
	if (json.empty() || static_cast<std::streamsize>(json.size()) > APP_JSON_MAX || !applis_env(json, env, erreur)) {
		journal(Niveau::ERREUR, "applis", "cannot launch %s: %s", a.dossier.c_str(), erreur.empty() ? "app.json unreadable" : erreur.c_str());
		return;
	}
	if (g_fd_tactile < 0) {
		// Comme Sipeed : sans tactile, pas de geste de sortie, donc pas de lancement.
		journal(Niveau::ERREUR, "applis", "no touch input, app not launched");
		return;
	}
	// Les applications sont dessinées en paysage : en portrait, on repasse en
	// paysage d'usine le temps de la session (rotation remise ensuite).
	const int q = reglages().orientation & 3;
	const int qs = (q & 1) ? 0 : q;
	if (qs != q)
		orientation(qs);
	const char *rotation = qs == 2 ? "270" : "90";
	const std::string dossier = std::string(RACINE_APPLIS) + "/" + a.dossier;
	// Jeton du pont des applications (service/rigel/pont.go), écrit par le
	// serveur pour chaque application Rigel : 64 signes hexadécimaux.
	std::string jeton;
	if (FILE *f = std::fopen(("/run/rigel/jetons/" + a.dossier).c_str(), "r")) {
		char b[80] = {};
		if (std::fgets(b, sizeof b, f))
			jeton = b;
		std::fclose(f);
	}

	const pid_t pid = fork();
	if (pid < 0) {
		journal(Niveau::ERREUR, "applis", "fork: %s", std::strerror(errno));
		if (qs != q)
			orientation(q);
		return;
	}
	if (pid == 0) {
		setenv("APPBASE_FB_ROTATE", rotation, 1);
		for (const auto &[k, v] : env)
			setenv(k.c_str(), v.c_str(), 1);
		std::string pp = RACINE_APPLIS;
		if (const char *avant = getenv("PYTHONPATH"); avant && *avant)
			pp += std::string(":") + avant;
		setenv("PYTHONPATH", pp.c_str(), 1);
		setenv("RIGEL_APP_ID", a.dossier.c_str(), 1);
		setenv("RIGEL_APP_DIR", dossier.c_str(), 1);
		if (!jeton.empty()) {
			setenv("RIGEL_PONT", "/run/rigel/pont.sock", 1);
			setenv("RIGEL_JETON", jeton.c_str(), 1);
		}
		if (chdir(dossier.c_str()) != 0)
			_exit(127);
		execlp("python3", "python3", a.script.c_str(), static_cast<char *>(nullptr));
		_exit(127);
	}
	journal(Niveau::INFO, "applis", "%s started (pid %d, APPBASE_FB_ROTATE=%s)", a.dossier.c_str(), static_cast<int>(pid), rotation);

	lv_obj_t *avant = lv_screen_active();
	lv_obj_t *dialogue = nullptr;
	bool fini = false, geste = false, attendre_lacher = false;
	int32_t x0 = 0;
	int cote = 0; // -1 bord gauche, +1 bord droit, 0 aucun
	int statut = 0;
	while (!fini) {
		if (waitpid(pid, &statut, WNOHANG) == pid) {
			journal(Niveau::INFO, "applis", "%s exited (status %d)", a.dossier.c_str(), WIFEXITED(statut) ? WEXITSTATUS(statut) : -1);
			break;
		}
		if (g_arret) {
			arreter_appli(pid);
			break;
		}
		const bool change = lire_evenements();
		int32_t x = 0, y = 0;
		point_session(qs, x, y);
		if (!dialogue) {
			if (change && g_appui) {
				cote = x < BANDE_SORTIE ? -1 : (x >= theme::W - BANDE_SORTIE ? 1 : 0);
				x0 = x;
				geste = false;
			} else if (g_appui && cote != 0 && !geste && (x - x0) * -cote >= theme::W / 8) {
				// Glissement vers l'intérieur d'un huitième de largeur (35 px sur 284).
				geste = true;
				kill(pid, SIGSTOP);
				ioctl(g_fd_tactile, EVIOCGRAB, 1);
				dialogue = page_appli_quitter();
				lv_screen_load(dialogue);
				lv_refr_now(g_disp);
				attendre_lacher = true;
				journal(Niveau::INFO, "applis", "exit gesture: app paused, confirmation shown");
			} else if (change && !g_appui) {
				cote = 0;
			}
		} else if (change && !g_appui) {
			// Le glissement qui a ouvert la confirmation ne compte pas : il faut un nouvel appui.
			if (attendre_lacher) {
				attendre_lacher = false;
			} else {
				lv_area_t annuler, quitter;
				appli_quitter_boutons(annuler, quitter);
				auto dans = [&](const lv_area_t &r) { return x >= r.x1 && x <= r.x2 && y >= r.y1 && y <= r.y2; };
				if (dans(quitter)) {
					journal(Niveau::INFO, "applis", "%s: quit confirmed", a.dossier.c_str());
					arreter_appli(pid);
					fini = true;
				} else if (dans(annuler)) {
					journal(Niveau::INFO, "applis", "%s: resumed", a.dossier.c_str());
					ioctl(g_fd_tactile, EVIOCGRAB, 0);
					lv_screen_load(avant);
					lv_obj_delete(dialogue);
					dialogue = nullptr;
					cote = 0;
					kill(pid, SIGCONT);
				}
			}
		}
		usleep(10000); // 10 ms : le geste est suivi à 100 Hz
	}
	ioctl(g_fd_tactile, EVIOCGRAB, 0);
	if (dialogue) {
		lv_screen_load(avant);
		lv_obj_delete(dialogue);
	}
	g_appui = false;
	if (qs != q)
		orientation(q);
	// La session a duré : on repart du retour, pas d'une mise en veille immédiate.
	lv_display_trigger_activity(g_disp);
}

// ---- Fuseau horaire ----
// Le mode est lu et appliqué par le serveur du boîtier (service/rigel/fuseau.go,
// FichierModeFuseau) : Rigel ne fait qu'écrire « auto » ou « manual » ; le
// serveur relit le fichier toutes les 30 s.
constexpr const char *FICHIER_MODE_FUSEAU = "/etc/kvm/rigel_timezone_mode";

void fuseau_lire(bool &automatique, std::string &zone)
{
	char mode[16] = {};
	automatique = true;
	if (FILE *f = std::fopen(FICHIER_MODE_FUSEAU, "r")) {
		if (std::fgets(mode, sizeof mode, f))
			automatique = std::strncmp(mode, "manual", 6) != 0;
		std::fclose(f);
	}
	// /etc/localtime -> /usr/share/zoneinfo/Europe/Lisbon, comme getIANATimezone de Sipeed.
	char lien[256] = {};
	const ssize_t n = readlink("/etc/localtime", lien, sizeof lien - 1);
	zone.clear();
	if (n > 0) {
		const std::string l(lien, static_cast<size_t>(n));
		const size_t i = l.rfind("zoneinfo/");
		if (i != std::string::npos)
			zone = l.substr(i + 9);
	}
}

void fuseau_mode(bool automatique)
{
	mkdir("/etc/kvm", 0755);
	if (FILE *f = std::fopen(FICHIER_MODE_FUSEAU, "w")) {
		std::fputs(automatique ? "auto\n" : "manual\n", f);
		std::fclose(f);
	} else {
		journal(Niveau::ERREUR, "reglages", "cannot write %s: %s", FICHIER_MODE_FUSEAU, std::strerror(errno));
	}
}

// ---- Appairage par QR code ----
// Le code est lu par le serveur (service/auth/pairing.go) dans ce fichier,
// « CODE EXPIRATION_UNIX », et effacé au premier usage. /run : en mémoire,
// rien ne survit à un redémarrage.
constexpr const char *DOSSIER_RUN_RIGEL = "/run/rigel";
constexpr const char *FICHIER_APPAIRAGE = "/run/rigel/appairage";
constexpr const char *FICHIER_EMPREINTE = "/run/rigel/empreinte";
// 2 min : le temps de sortir le téléphone et de scanner, pas plus.
constexpr long long DUREE_APPAIRAGE_S = 120;
// 31 signes sans 0, O, 1, I, L (on ne les confond pas en lisant) ; 10 signes,
// environ 2^49 possibilités, la longueur que le serveur exige.
constexpr char ALPHABET_APPAIRAGE[] = "23456789ABCDEFGHJKMNPQRSTUVWXYZ";
constexpr int LONGUEUR_APPAIRAGE = 10;

bool appairage_ouvrir(std::string &code, std::string &empreinte, long long &expire)
{
	const int n = static_cast<int>(sizeof ALPHABET_APPAIRAGE) - 1; // 31
	code.clear();
	FILE *alea = std::fopen("/dev/urandom", "rb");
	if (!alea)
		return false;
	// Tirage sans biais : on rejette les octets >= 248 (8 x 31).
	while (static_cast<int>(code.size()) < LONGUEUR_APPAIRAGE) {
		const int o = std::fgetc(alea);
		if (o == EOF)
			break;
		if (o < 8 * n)
			code.push_back(ALPHABET_APPAIRAGE[o % n]);
	}
	std::fclose(alea);
	if (static_cast<int>(code.size()) != LONGUEUR_APPAIRAGE)
		return false;
	expire = static_cast<long long>(std::time(nullptr)) + DUREE_APPAIRAGE_S;
	mkdir(DOSSIER_RUN_RIGEL, 0700);
	// Écrit à côté puis renommé : le serveur ne lit jamais un fichier à moitié.
	const std::string tmp = std::string(FICHIER_APPAIRAGE) + ".tmp";
	const int fd = open(tmp.c_str(), O_WRONLY | O_CREAT | O_TRUNC, 0600);
	if (fd < 0)
		return false;
	char ligne[64];
	const int l = std::snprintf(ligne, sizeof ligne, "%s %lld\n", code.c_str(), expire);
	const bool ok = write(fd, ligne, static_cast<size_t>(l)) == l;
	close(fd);
	if (!ok || std::rename(tmp.c_str(), FICHIER_APPAIRAGE) != 0) {
		unlink(tmp.c_str());
		return false;
	}
	empreinte.clear();
	if (FILE *f = std::fopen(FICHIER_EMPREINTE, "r")) {
		char fp[80] = {};
		if (std::fgets(fp, sizeof fp, f))
			empreinte.assign(fp, std::strcspn(fp, "\r\n"));
		std::fclose(f);
	}
	journal(Niveau::INFO, "appairage", "pairing code shown, expires in %llds", DUREE_APPAIRAGE_S);
	return true;
}

void appairage_fermer() { unlink(FICHIER_APPAIRAGE); }

// Appareils associés : fiches du serveur (service/rigel/registre.go).
bool appareils_lire(std::vector<Appareil> &liste)
{
	materiel::appareils_fichier("/run/rigel/appareils", static_cast<long long>(std::time(nullptr)), liste);
	return true;
}

bool appareil_oublier(const std::string &id) { return materiel::appareil_oublier("/run/rigel/oublier", id); }

bool maj_installer() { return materiel::maj_demander("/run/rigel/maj_installer"); }

// Mises à jour lues dans l'état du boîtier, pour l'accueil et la page.
void maj_appliquer(const materiel::Etat &e)
{
	hdmi_choisir(e.hdmi);
	usb_choisir(e.usb);
	ssh_choisir(e.ssh_actif, e.ssh_lu);
	distance_choisir(e.distance, e.netbird);
	maj_disponible(e.maj_dispo);
	maj_infos(e.maj_courante, e.maj_taille, e.maj_hors_ligne, e.maj_etat, e.maj_raison);
}

// Bouton « Interface Sipeed » confirmé : la marque dit au garde-fou de passer
// sur Sipeed, puis on sort ; le garde-fou se remplace par Sipeed (même PID),
// sans redémarrer kvmcomm, donc sans couper la vidéo.
constexpr const char *DEMANDE_SIPEED = "/run/rigel-sipeed";
void basculer_sipeed()
{
	if (std::FILE *f = std::fopen(DEMANDE_SIPEED, "we")) {
		std::fputs("button\n", f);
		std::fclose(f);
		g_arret = 1;
	} else {
		journal(Niveau::ERREUR, "reglages", "cannot write %s: %s", DEMANDE_SIPEED, std::strerror(errno));
	}
}

// Bouton « Réinitialiser » confirmé : le script de Sipeed, celui du bouton
// Reset de son écran. Il se relance lui-même dans une unité systemd à part,
// remet à zéro l'état (pas les paquets), puis redémarre kvmcomm : Rigel est
// arrêté et relancé par le garde. --reinit-script remplace le chemin pour un
// essai sans effet (par exemple /bin/true).
const char *g_script_reinit = "/kvmcomm/scripts/reset_to_default.sh";
bool reinitialiser()
{
	if (access(g_script_reinit, X_OK) != 0) {
		journal(Niveau::ERREUR, "reglages", "cannot run %s: %s", g_script_reinit, std::strerror(errno));
		return false;
	}
	// Les réglages de Rigel (langue, luminosité, veille) repartent aussi des
	// valeurs d'usine : le script de Sipeed ne connaît pas ce fichier.
	if (unlink(g_chemin_reglages) != 0 && errno != ENOENT)
		journal(Niveau::AVERT, "reglages", "cannot remove %s: %s", g_chemin_reglages, std::strerror(errno));
	// Double fork : le petit-enfant, sans parent, est repris par init ; rien
	// ne reste à l'état zombie et aucun gestionnaire de SIGCHLD n'est touché.
	const pid_t p = fork();
	if (p < 0) {
		journal(Niveau::ERREUR, "reglages", "fork: %s", std::strerror(errno));
		return false;
	}
	if (p == 0) {
		if (fork() != 0)
			_exit(0);
		setsid();
		const int nul = open("/dev/null", O_RDWR);
		if (nul >= 0) {
			dup2(nul, 0);
			dup2(nul, 1);
			dup2(nul, 2);
		}
		execl(g_script_reinit, g_script_reinit, static_cast<char *>(nullptr));
		_exit(127);
	}
	int etat = 0;
	waitpid(p, &etat, 0);
	journal(Niveau::AVERT, "reglages", "factory reset started (%s)", g_script_reinit);
	return WIFEXITED(etat) && WEXITSTATUS(etat) == 0;
}

// ---- Wi-Fi depuis un téléphone (19/12) ----
// Le boîtier ouvre son point d'accès avec wifi.sh de Sipeed ; le serveur sert
// la page de choix du réseau tant que /tmp/wifi_config existe et que hostapd
// tourne, et n'y laisse entrer que la clé de /tmp/ap.pass (même contrat que
// l'interface de Sipeed, nanokvm_wifi_ap_support.cpp).
const char *g_script_wifi = "/opt/scripts/wifi.sh";
constexpr const char *AP_CLE = "/tmp/ap.pass";
constexpr const char *AP_MODE = "/tmp/wifi_config";

// Lance `sh -c script` sans attendre (wifi.sh ap prend plusieurs secondes,
// l'écran ne doit pas geler) : double fork, le petit-enfant est repris par init.
void lancer_detache(const char *script, const std::string &a1 = {}, const std::string &a2 = {})
{
	const pid_t p = fork();
	if (p < 0) {
		journal(Niveau::ERREUR, "wifi", "fork: %s", std::strerror(errno));
		return;
	}
	if (p == 0) {
		if (fork() != 0)
			_exit(0);
		setsid();
		const int nul = open("/dev/null", O_RDWR);
		if (nul >= 0) {
			dup2(nul, 0);
			dup2(nul, 1);
			dup2(nul, 2);
		}
		execl("/bin/sh", "sh", "-c", script, g_script_wifi, a1.c_str(), a2.c_str(), static_cast<char *>(nullptr));
		_exit(127);
	}
	waitpid(p, nullptr, 0);
}

bool wifi_ap_ouvrir(std::string &ssid, std::string &mdp)
{
	if (access(g_script_wifi, X_OK) != 0) {
		journal(Niveau::ERREUR, "wifi", "cannot run %s: %s", g_script_wifi, std::strerror(errno));
		return false;
	}
	// Nom : « Rigel- » et la fin du nom d'hôte (kvm-8fbf donne Rigel-8fbf).
	char hote[64] = {};
	std::string suffixe = "KVM";
	if (gethostname(hote, sizeof hote - 1) == 0 && *hote) {
		const char *tiret = std::strrchr(hote, '-');
		suffixe = tiret && tiret[1] ? tiret + 1 : hote;
	}
	ssid = "Rigel-" + suffixe;
	// Mot de passe : 8 chiffres tirés de /dev/urandom (23/12, demande d'Emm :
	// la clé ne sert que le temps du réglage, et 10 lettres étaient longues
	// à taper). 8 est le minimum de WPA2 (hostapd refuse moins), 10^8
	// essais possibles, et l'iPhone propose le pavé numérique.
	static const char ALPHABET[] = "0123456789";
	constexpr size_t LONGUEUR_CLE = 8;
	// Mot de passe gardé d'une fois sur l'autre (23/12) : tiré à chaque
	// ouverture, l'iPhone rejoignait « Rigel-8fbf » avec celui de la fois
	// d'avant qu'il avait enregistré, et iOS répondait « Unable to join ».
	constexpr const char *AP_CLE_GARDEE = "/var/lib/rigel/wifi_ap.cle";
	if (FILE *f = std::fopen(AP_CLE_GARDEE, "re")) {
		char lu[32] = {};
		const bool ok = std::fgets(lu, sizeof lu, f) != nullptr;
		std::fclose(f);
		std::string c = ok ? lu : "";
		while (!c.empty() && (c.back() == '\n' || c.back() == '\r'))
			c.pop_back();
		bool valide = c.size() == LONGUEUR_CLE;
		for (char ch : c)
			valide = valide && std::strchr(ALPHABET, ch) != nullptr;
		if (valide)
			mdp = c;
	}
	unsigned char hasard[LONGUEUR_CLE];
	const int fa = open("/dev/urandom", O_RDONLY | O_CLOEXEC);
	if (fa < 0 || read(fa, hasard, sizeof hasard) != static_cast<ssize_t>(sizeof hasard)) {
		if (fa >= 0)
			close(fa);
		journal(Niveau::ERREUR, "wifi", "no random bytes for the hotspot password");
		return false;
	}
	close(fa);
	if (mdp.empty()) {
		for (unsigned char h : hasard)
			mdp += ALPHABET[h % (sizeof ALPHABET - 1)];
		const int fg = open(AP_CLE_GARDEE, O_WRONLY | O_CREAT | O_TRUNC | O_NOFOLLOW | O_CLOEXEC, 0600);
		if (fg >= 0) {
			const std::string l = mdp + "\n";
			if (write(fg, l.data(), l.size()) != static_cast<ssize_t>(l.size()))
				journal(Niveau::AVERT, "wifi", "hotspot password not kept: %s", std::strerror(errno));
			fsync(fg);
			close(fg);
		}
	}
	// Clé lisible par root seul, jamais par un lien posé à sa place.
	unlink(AP_CLE);
	const int fc = open(AP_CLE, O_WRONLY | O_CREAT | O_EXCL | O_NOFOLLOW | O_CLOEXEC, 0600);
	if (fc < 0 || write(fc, mdp.data(), mdp.size()) != static_cast<ssize_t>(mdp.size())) {
		if (fc >= 0)
			close(fc);
		journal(Niveau::ERREUR, "wifi", "cannot write %s: %s", AP_CLE, std::strerror(errno));
		return false;
	}
	close(fc);
	const int fm = open(AP_MODE, O_WRONLY | O_CREAT | O_TRUNC | O_NOFOLLOW | O_CLOEXEC, 0644);
	if (fm >= 0) {
		(void)write(fm, "1\n", 2);
		close(fm);
	}
	// wifi.sh ap garde le point d'accès déjà lancé s'il porte le même nom,
	// avec son ancien mot de passe (start_wifi_ap, « skipping
	// reconfiguration »), et ses appels passent l'un après l'autre derrière
	// un verrou de 90 s : deux ouvertures rapprochées donnaient un hostapd
	// avec la clé de la première et un écran avec celle de la seconde, d'où
	// « mot de passe incorrect » même au QR (23/12). On vérifie donc la clé
	// réellement servie, et on relance une fois si ce n'est pas la nôtre.
	lancer_detache("\"$0\" ap_off; \"$0\" ap \"$1\" \"$2\"; "
		       "C=/dev/shm/tmp/wifi/hostapd.conf; "
		       "grep -qxF \"wpa_passphrase=$2\" \"$C\" || { \"$0\" ap_off; exec \"$0\" ap \"$1\" \"$2\"; }",
		       ssid, mdp);
	return true;
}

// Fermer : clé et marque effacées ; si le boîtier n'a pas rejoint de réseau
// entre temps, point d'accès coupé et retour au réseau enregistré.
void wifi_ap_fermer()
{
	unlink(AP_CLE);
	unlink(AP_MODE);
	lancer_detache("iw dev wlan0 link 2>/dev/null | grep -q 'SSID:' || { \"$0\" ap_off; exec \"$0\" on; }");
}

// ---- Wi-Fi choisi sur l'écran (23/12) ----
// Recherche et connexion par wifi.sh de Sipeed, lancées détachées (la
// recherche prend quelques secondes, la connexion jusqu'à 45 s : 10 s
// d'association puis 35 s de DHCP, constantes de wifi.sh). Le résultat est
// écrit dans /run/rigel, le code de retour en dernier : tant qu'il manque,
// c'est en cours.
constexpr const char *SCAN_JSON = "/run/rigel/wifi_scan.json";
constexpr const char *SCAN_RC = "/run/rigel/wifi_scan.rc";
constexpr const char *CONNEXION_RC = "/run/rigel/wifi_connexion.rc";

void wifi_scan_lancer()
{
	mkdir("/run/rigel", 0755);
	unlink(SCAN_RC);
	// Les réseaux enregistrés sont lus à la suite (0,4 s mesurées le 23/12)
	// pour marquer « Enregistré » dans la liste.
	lancer_detache("\"$0\" scan > /run/rigel/wifi_scan.tmp 2>/dev/null; r=$?; "
		       "\"$0\" saved > /run/rigel/wifi_saved.tmp 2>/dev/null && mv -f /run/rigel/wifi_saved.tmp /run/rigel/wifi_saved.json; "
		       "mv -f /run/rigel/wifi_scan.tmp /run/rigel/wifi_scan.json; echo $r > /run/rigel/wifi_scan.rc");
}

int lire_entier(const char *chemin, int defaut)
{
	FILE *f = std::fopen(chemin, "re");
	if (!f)
		return defaut;
	int v = defaut;
	if (std::fscanf(f, "%d", &v) != 1)
		v = defaut;
	std::fclose(f);
	return v;
}

// Objets JSON d'un tableau, découpés en respectant les chaînes (un nom de
// réseau peut contenir « } »).
std::vector<std::string> objets_json(const std::string &j)
{
	std::vector<std::string> o;
	size_t debut = std::string::npos;
	bool chaine = false, echap = false;
	for (size_t i = 0; i < j.size(); ++i) {
		const char c = j[i];
		if (chaine) {
			if (echap)
				echap = false;
			else if (c == '\\')
				echap = true;
			else if (c == '"')
				chaine = false;
			continue;
		}
		if (c == '"')
			chaine = true;
		else if (c == '{')
			debut = i;
		else if (c == '}' && debut != std::string::npos) {
			o.push_back(j.substr(debut, i - debut + 1));
			debut = std::string::npos;
		}
	}
	return o;
}

std::string lire_fichier(const char *chemin)
{
	std::ifstream f(chemin, std::ios::binary);
	return std::string((std::istreambuf_iterator<char>(f)), std::istreambuf_iterator<char>());
}

// Sortie de « wifi.sh saved » : [{"ssid":"…"}, …].
std::vector<std::string> noms_enregistres(const char *chemin)
{
	std::vector<std::string> l;
	for (const std::string &o : objets_json(lire_fichier(chemin))) {
		std::string n = json_texte_racine(o, "ssid");
		if (!n.empty())
			l.push_back(n);
	}
	return l;
}

// Sortie de « wifi.sh scan » : un tableau d'objets {"ssid", "bssid",
// "signal", "frequency", "security"}, trié par signal. On découpe les objets
// en respectant les chaînes (un nom de réseau peut contenir « } »).
int wifi_scan_lire(std::vector<ReseauWifi> &liste)
{
	const int rc = lire_entier(SCAN_RC, -1);
	if (rc < 0)
		return -1;
	liste.clear();
	const std::vector<std::string> enregistres = noms_enregistres("/run/rigel/wifi_saved.json");
	for (const std::string &o : objets_json(lire_fichier(SCAN_JSON))) {
		ReseauWifi r;
		r.ssid = json_texte_racine(o, "ssid");
		if (r.ssid.empty())
			continue; // réseau caché
		const std::string secu = json_texte_racine(o, "security");
		r.ouvert = secu.empty() || secu == "open" || secu == "none" || secu == "OPEN" || secu == "NONE";
		r.enregistre = std::find(enregistres.begin(), enregistres.end(), r.ssid) != enregistres.end();
		for (const auto &[k, v] : json_entrees(o)) {
			if (k == "signal")
				r.signal = std::atoi(v.c_str());
			else if (k == "frequency") {
				const int mhz = std::atoi(v.c_str());
				r.ghz = mhz >= 5925 ? 6 : mhz >= 5000 ? 5 : mhz >= 2400 ? 2 : 0;
			}
		}
		liste.push_back(r);
		// 30 réseaux au plus : la liste défile, au delà on ne lit plus.
		if (liste.size() >= 30)
			break;
	}
	journal(Niveau::INFO, "wifi", "scan rc %d, %zu networks", rc, liste.size());
	return rc == 0 ? 0 : 1;
}

// Connexion : wifi.sh connect retire l'ancien réseau du même nom avant de
// savoir si le nouveau mot de passe marche, et laisse le boîtier hors
// réseau s'il échoue (lu dans connect_wifi). On garde donc une copie des
// réseaux enregistrés et de l'état, remise en place en cas d'échec, puis
// « wifi.sh on » rejoint le réseau d'avant.
void wifi_connecter(const std::string &ssid, const std::string &mdp)
{
	mkdir("/run/rigel", 0755);
	unlink(CONNEXION_RC);
	lancer_detache("B=/var/lib/rigel/wifi_avant; mkdir -p \"$B\"; "
		       "cp -p /etc/wpa_supplicant.conf \"$B/wpa\" 2>/dev/null; "
		       "cp -p /etc/kvm/wifi_state.conf \"$B/etat\" 2>/dev/null; sync; "
		       "if [ -n \"$2\" ]; then \"$0\" connect \"$1\" \"$2\"; else \"$0\" connect \"$1\"; fi > /run/rigel/wifi_connexion.log 2>&1; r=$?; "
		       "if [ $r -ne 0 ]; then "
		       "[ -f \"$B/wpa\" ] && cp -p \"$B/wpa\" /etc/wpa_supplicant.conf; "
		       "[ -f \"$B/etat\" ] && cp -p \"$B/etat\" /etc/kvm/wifi_state.conf; sync; "
		       "wpa_cli -i wlan0 reconfigure >/dev/null 2>&1; \"$0\" on >/dev/null 2>&1; fi; "
		       "echo $r > /run/rigel/wifi_connexion.rc",
		       ssid, mdp);
}

// Réseaux enregistrés : « wifi.sh saved », détaché ; oublier passe par
// « wifi.sh remove » puis relit la liste.
constexpr const char *ENREG_JSON = "/run/rigel/wifi_enregistres.json";
constexpr const char *ENREG_RC = "/run/rigel/wifi_enregistres.rc";
void wifi_enregistres_lancer()
{
	mkdir("/run/rigel", 0755);
	unlink(ENREG_RC);
	lancer_detache("\"$0\" saved > /run/rigel/wifi_enregistres.json 2>/dev/null; echo $? > /run/rigel/wifi_enregistres.rc");
}
int wifi_enregistres_lire(std::vector<std::string> &liste)
{
	const int rc = lire_entier(ENREG_RC, -1);
	if (rc < 0)
		return -1;
	liste = noms_enregistres(ENREG_JSON);
	return rc == 0 ? 0 : 1;
}
void wifi_oublier(const std::string &ssid)
{
	mkdir("/run/rigel", 0755);
	unlink(ENREG_RC);
	lancer_detache("\"$0\" remove \"$1\" >/dev/null 2>&1; r=$?; "
		       "\"$0\" saved > /run/rigel/wifi_enregistres.json 2>/dev/null; echo $r > /run/rigel/wifi_enregistres.rc",
		       ssid);
}

int wifi_connexion_lire()
{
	const int rc = lire_entier(CONNEXION_RC, -1);
	return rc < 0 ? -1 : rc == 0 ? 0 : 1;
}

// ---- --verifier ----
int verifier()
{
	int erreurs = 0;
	std::printf("Rigel %s hardware check (nothing is drawn)\n", VERSION_RIGEL);

	const int fb = open(FRAMEBUFFER, O_RDONLY | O_CLOEXEC);
	fb_var_screeninfo v {};
	fb_fix_screeninfo f {};
	if (fb < 0 || ioctl(fb, FBIOGET_VSCREENINFO, &v) || ioctl(fb, FBIOGET_FSCREENINFO, &f)) {
		std::printf("FAIL   screen     cannot read %s: %s\n", FRAMEBUFFER, std::strerror(errno));
		++erreurs;
	} else {
		// Attendu : 240 x 284 en 16 bits (RGB565), la dalle en portrait.
		const bool ok = v.xres == PHYS_H && v.yres == PHYS_L && v.bits_per_pixel == 16;
		std::printf("%s  screen     %s: %u x %u, %u bits, %u bytes per line (expected 240 x 284, 16 bits)\n",
			    ok ? "ok   " : "DIFF ", FRAMEBUFFER, v.xres, v.yres, v.bits_per_pixel, f.line_length);
		erreurs += !ok;
	}
	if (fb >= 0)
		close(fb);

	const int t = open(TACTILE, O_RDONLY | O_NONBLOCK | O_CLOEXEC);
	if (t < 0) {
		std::printf("FAIL   touch      cannot read %s: %s\n", TACTILE, std::strerror(errno));
		++erreurs;
	} else {
		char nom[128] = "?";
		ioctl(t, EVIOCGNAME(sizeof nom), nom);
		input_absinfo ax {}, ay {};
		const bool mt = ioctl(t, EVIOCGABS(ABS_MT_POSITION_X), &ax) == 0 && ax.maximum > 0;
		if (!mt)
			ioctl(t, EVIOCGABS(ABS_X), &ax);
		ioctl(t, EVIOCGABS(mt ? ABS_MT_POSITION_Y : ABS_Y), &ay);
		// Plage annoncée par le pilote, à titre d'information : mesurée sur un
		// Go+, « hyn_ts » annonce X 0 à 239 et Y 0 à 295 pour une dalle de 284.
		// kvm_ui de Sipeed passe les coordonnées brutes à LVGL sans mise à
		// l'échelle, et Rigel fait de même : le toucher tombe au même endroit.
		std::printf("info   touch      %s: \"%s\", X %d to %d, Y %d to %d (%s), raw values as in Sipeed's interface\n",
			    TACTILE, nom, ax.minimum, ax.maximum, ay.minimum, ay.maximum, mt ? "multitouch" : "single touch");
		close(t);
	}

	const int max = materiel::luminosite_max();
	std::printf("%s  backlight  %s: max_brightness = %d\n", max > 0 ? "ok   " : "FAIL ",
		    materiel::RETROECLAIRAGE, max);
	erreurs += max <= 0;

	const materiel::Etat e = materiel::lire();
	std::printf("%s  network    IP: %s\n", e.ip.empty() ? "empty" : "ok   ", e.ip.empty() ? "(none)" : e.ip.c_str());
	std::printf("%s  Wi-Fi      SSID: %s\n", e.ssid.empty() ? "empty" : "ok   ",
		    e.ssid.empty() ? "(neither iw nor wpa_cli answered)" : e.ssid.c_str());

	Langue l = Langue::EN;
	Reglages r;
	materiel::reglages_lire(g_chemin_reglages, l, r);
	std::printf("info   settings   %s: language %d, brightness %d %%, standby %d\n", g_chemin_reglages,
		    static_cast<int>(l), r.luminosite, r.veille);
	std::printf("%s\n", erreurs ? "Differences found: do not install, please report this output." : "Everything matches.");
	return erreurs ? 1 : 0;
}

} // namespace

// ---- --calibrer : grille de 3 x 3 cibles ----
// En orientation 0 (paysage d'usine), LVGL place x = brut y et y = 239 -
// brut x (mesuré le 29/11 : brut 204,21 donne 21,35). Une cible à la fois,
// trois appuis chacune ; la moyenne des valeurs brutes donne l'écart.
struct Calibrage {
	int cible = 0, appuis = 0;
	float somme_x = 0, somme_y = 0;
	float mesure_x[9] = {}, mesure_y[9] = {};
	lv_obj_t *croix_h = nullptr, *croix_v = nullptr, *texte = nullptr;
} g_cal;
const int32_t CAL_X[3] = { 24, 142, 259 }, CAL_Y[3] = { 24, 120, 215 };

void cal_montrer()
{
	const int32_t x = CAL_X[g_cal.cible % 3], y = CAL_Y[g_cal.cible / 3];
	lv_obj_set_pos(g_cal.croix_h, x - 12, y);
	lv_obj_set_pos(g_cal.croix_v, x, y - 12);
	lv_label_set_text_fmt(g_cal.texte, "%d / 9   %d", g_cal.cible + 1, 3 - g_cal.appuis);
}

void cal_appui(lv_event_t *)
{
	g_cal.somme_x += g_x;
	g_cal.somme_y += g_y;
	if (++g_cal.appuis < 3) {
		cal_montrer();
		return;
	}
	g_cal.mesure_x[g_cal.cible] = g_cal.somme_x / 3;
	g_cal.mesure_y[g_cal.cible] = g_cal.somme_y / 3;
	std::printf("target %d  logical %3d,%3d  raw mean %.1f,%.1f\n", g_cal.cible + 1,
		    static_cast<int>(CAL_X[g_cal.cible % 3]), static_cast<int>(CAL_Y[g_cal.cible / 3]),
		    g_cal.mesure_x[g_cal.cible], g_cal.mesure_y[g_cal.cible]);
	std::fflush(stdout);
	g_cal.appuis = 0;
	g_cal.somme_x = g_cal.somme_y = 0;
	if (++g_cal.cible < 9) {
		cal_montrer();
		return;
	}
	// Écarts dans l'espace brut : attendu (239 - y, x) moins mesuré. Axes
	// bruts croissants : x brut = 239 - y logique (215, 119, 24 à l'envers).
	{
		// Le dossier n'existe pas forcément (firmware complet sans installer.sh).
		std::string dossier(g_chemin_tactile);
		dossier.resize(dossier.rfind('/'));
		mkdir(dossier.c_str(), 0755);
	}
	std::FILE *f = std::fopen(g_chemin_tactile, "we");
	if (f)
		std::fprintf(f, "tactile 1\n");
	for (int i = 0; i < 3; ++i)	// i : x brut croissant
		for (int j = 0; j < 3; ++j) { // j : y brut croissant
			const int k = (2 - i) * 3 + j; // ligne logique 2 - i, colonne j
			const float ax = 239.f - CAL_Y[2 - i], ay = static_cast<float>(CAL_X[j]);
			const float dx = ax - g_cal.mesure_x[k], dy = ay - g_cal.mesure_y[k];
			std::printf("grid raw %5.1f,%5.1f  correction %+5.1f,%+5.1f\n", ax, ay, dx, dy);
			if (f)
				std::fprintf(f, "%.1f %.1f %.2f %.2f\n", ax, ay, dx, dy);
		}
	if (f) {
		std::fclose(f);
		std::printf("saved %s\n", g_chemin_tactile);
	} else {
		std::printf("cannot write %s\n", g_chemin_tactile);
	}
	std::fflush(stdout);
	lv_label_set_text(g_cal.texte, "OK");
	g_arret = 1;
}

void calibrer()
{
	g_sans_correction = true;
	lv_obj_t *s = lv_obj_create(nullptr);
	lv_obj_remove_style_all(s);
	lv_obj_set_style_bg_color(s, lv_color_hex(0x000000), 0);
	lv_obj_set_style_bg_opa(s, LV_OPA_COVER, 0);
	lv_obj_remove_flag(s, LV_OBJ_FLAG_SCROLLABLE);
	auto trait = [&](int32_t w, int32_t h) {
		lv_obj_t *o = lv_obj_create(s);
		lv_obj_remove_style_all(o);
		lv_obj_set_style_bg_color(o, lv_color_hex(0xFFFFFF), 0);
		lv_obj_set_style_bg_opa(o, LV_OPA_COVER, 0);
		lv_obj_set_size(o, w, h);
		lv_obj_remove_flag(o, LV_OBJ_FLAG_CLICKABLE);
		return o;
	};
	// Croix de 25 px, traits de 1 px.
	g_cal.croix_h = trait(25, 1);
	g_cal.croix_v = trait(1, 25);
	g_cal.texte = lv_label_create(s);
	lv_obj_set_style_text_color(g_cal.texte, lv_color_hex(0xA0A0A0), 0);
	lv_obj_align(g_cal.texte, LV_ALIGN_CENTER, 0, 40);
	lv_obj_add_event_cb(s, cal_appui, LV_EVENT_PRESSED, nullptr);
	lv_screen_load(s);
	cal_montrer();
	std::printf("calibration: tap the center of the cross, 3 times per cross (9 crosses)\n");
	std::fflush(stdout);
}

// ---- --tactile : mire de toucher ----
// Cinq cibles (quatre coins à 24 px des bords, et le centre) dans l'orientation
// choisie. Chaque appui affiche un point là où LVGL le place et écrit sur
// stderr la cible la plus proche, le point LVGL et les valeurs brutes de la
// dalle : de quoi mesurer l'écart et corriger l'échelle du toucher.
lv_obj_t *g_point = nullptr;
void sur_appui_mire(lv_event_t *e)
{
	lv_indev_t *in = lv_indev_active();
	if (!in)
		return;
	lv_point_t p;
	lv_indev_get_point(in, &p);
	const int32_t W = theme::W, H = theme::H;
	const lv_point_t cibles[5] = { { 24, 24 }, { W - 25, 24 }, { 24, H - 25 }, { W - 25, H - 25 }, { W / 2, H / 2 } };
	static const char *NOMS[5] = { "top-left", "top-right", "bottom-left", "bottom-right", "center" };
	int k = 0;
	for (int i = 1; i < 5; ++i)
		if (std::abs(cibles[i].x - p.x) + std::abs(cibles[i].y - p.y) <
		    std::abs(cibles[k].x - p.x) + std::abs(cibles[k].y - p.y))
			k = i;
	std::printf("touch %-12s target %3d,%3d  lvgl %3d,%3d  gap %+4d,%+4d  raw %3d,%3d\n", NOMS[k],
		    static_cast<int>(cibles[k].x), static_cast<int>(cibles[k].y), static_cast<int>(p.x),
		    static_cast<int>(p.y), static_cast<int>(p.x - cibles[k].x), static_cast<int>(p.y - cibles[k].y), g_x,
		    g_y);
	std::fflush(stdout);
	lv_obj_set_pos(g_point, p.x - 4, p.y - 4);
	(void)e;
}

void mire_tactile()
{
	lv_obj_t *s = lv_obj_create(nullptr);
	lv_obj_remove_style_all(s);
	lv_obj_set_style_bg_color(s, lv_color_hex(0x000000), 0);
	lv_obj_set_style_bg_opa(s, LV_OPA_COVER, 0);
	lv_obj_remove_flag(s, LV_OBJ_FLAG_SCROLLABLE);
	const int32_t W = theme::W, H = theme::H;
	const lv_point_t cibles[5] = { { 24, 24 }, { W - 25, 24 }, { 24, H - 25 }, { W - 25, H - 25 }, { W / 2, H / 2 } };
	for (const lv_point_t &c : cibles) {
		// Croix blanche de 21 px, centre en c.
		lv_obj_t *h = lv_obj_create(s);
		lv_obj_remove_style_all(h);
		lv_obj_set_style_bg_color(h, lv_color_hex(0xFFFFFF), 0);
		lv_obj_set_style_bg_opa(h, LV_OPA_COVER, 0);
		lv_obj_set_size(h, 21, 1);
		lv_obj_set_pos(h, c.x - 10, c.y);
		lv_obj_remove_flag(h, LV_OBJ_FLAG_CLICKABLE);
		lv_obj_t *v = lv_obj_create(s);
		lv_obj_remove_style_all(v);
		lv_obj_set_style_bg_color(v, lv_color_hex(0xFFFFFF), 0);
		lv_obj_set_style_bg_opa(v, LV_OPA_COVER, 0);
		lv_obj_set_size(v, 1, 21);
		lv_obj_set_pos(v, c.x, c.y - 10);
		lv_obj_remove_flag(v, LV_OBJ_FLAG_CLICKABLE);
	}
	// Cadre vert sur le bord de la zone dessinée : il doit toucher les 4 bords.
	lv_obj_t *cadre = lv_obj_create(s);
	lv_obj_remove_style_all(cadre);
	lv_obj_set_size(cadre, W, H);
	lv_obj_set_style_border_color(cadre, lv_color_hex(0x00C800), 0);
	lv_obj_set_style_border_width(cadre, 2, 0);
	lv_obj_remove_flag(cadre, LV_OBJ_FLAG_CLICKABLE);
	g_point = lv_obj_create(s);
	lv_obj_remove_style_all(g_point);
	lv_obj_set_size(g_point, 9, 9);
	lv_obj_set_style_radius(g_point, LV_RADIUS_CIRCLE, 0);
	lv_obj_set_style_bg_color(g_point, lv_color_hex(0xFF3030), 0);
	lv_obj_set_style_bg_opa(g_point, LV_OPA_COVER, 0);
	lv_obj_set_pos(g_point, -20, -20);
	lv_obj_remove_flag(g_point, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_add_event_cb(s, sur_appui_mire, LV_EVENT_PRESSED, nullptr);
	lv_screen_load(s);
	std::printf("touch test, orientation %dx%d: tap the center of each white cross\n", static_cast<int>(W),
		    static_cast<int>(H));
	std::fflush(stdout);
}

int main(int argc, char **argv)
{
	bool demo = false, tactile = false, calibration = false;
	int orientation_forcee = -1;
	for (int i = 1; i < argc; ++i) {
		if (!std::strcmp(argv[i], "--verifier"))
			return verifier();
		if (!std::strcmp(argv[i], "--demo"))
			demo = true;
		else if (!std::strcmp(argv[i], "--reglages") && i + 1 < argc)
			g_chemin_reglages = argv[++i];
		else if (!std::strcmp(argv[i], "--reinit-script") && i + 1 < argc)
			g_script_reinit = argv[++i];
		else if (!std::strcmp(argv[i], "--tactile"))
			tactile = true;
		else if (!std::strcmp(argv[i], "--journal") && i + 1 < argc)
			g_dossier_journal = argv[++i];
		else if (!std::strcmp(argv[i], "--calibrer"))
			calibration = true;
		else if (!std::strcmp(argv[i], "--tactile-conf") && i + 1 < argc)
			g_chemin_tactile = argv[++i];
		else if (!std::strcmp(argv[i], "--orientation") && i + 1 < argc)
			orientation_forcee = std::atoi(argv[++i]) & 3;
	}
	journal_ouvrir(g_dossier_journal);
	std::signal(SIGTERM, sur_signal);
	std::signal(SIGINT, sur_signal);

	lv_init();
	lv_tick_set_cb(millisecondes);

	lv_display_t *disp = lv_linux_fbdev_create();
	if (!disp) {
		std::fprintf(stderr, "rigel: cannot open the display\n");
		return 1;
	}
	lv_linux_fbdev_set_file(disp, FRAMEBUFFER);
	// La géométrie se donne avant la rotation : 240 de large, 270 visibles de haut.
	lv_display_set_resolution(disp, VIS_H, VIS_L);
	lv_display_set_physical_resolution(disp, PHYS_H, PHYS_L);
	lv_display_set_offset(disp, PHYS_L - VIS_L, 0);
	lv_display_set_rotation(disp, LV_DISPLAY_ROTATION_270);
	g_disp = disp;
	// Tampon pour la plus large des deux orientations (270 px en paysage).
	const uint32_t taille = VIS_L * 2u * LIGNES_TAMPON;
	static std::vector<uint8_t> t1(taille), t2(taille);
	lv_display_set_buffers(disp, t1.data(), t2.data(), taille, LV_DISPLAY_RENDER_MODE_PARTIAL);

	g_fd_tactile = open(TACTILE, O_RDONLY | O_NONBLOCK | O_CLOEXEC);
	if (g_fd_tactile < 0)
		journal(Niveau::ERREUR, "toucher", "%s unavailable: %s", TACTILE, std::strerror(errno));
	lv_indev_t *in = lv_indev_create();
	lv_indev_set_type(in, LV_INDEV_TYPE_POINTER);
	lv_indev_set_display(in, disp);
	lv_indev_set_read_cb(in, lire_tactile);
	lv_indev_set_scroll_limit(in, SEUIL_DEFILEMENT);
	lv_indev_set_long_press_time(in, 800);

	Langue langue = Langue::EN;
	Reglages r;
	materiel::reglages_lire(g_chemin_reglages, langue, r);
	langue_choisir(langue);
	if (calibration)
		orientation_forcee = 0; // la grille et ses formules sont en orientation 0
	if (orientation_forcee >= 0)
		r.orientation = orientation_forcee;
	if (correction_lire(g_chemin_tactile))
		journal(Niveau::INFO, "toucher", "correction loaded from %s", g_chemin_tactile);
	reglages_choisir(r);
	theme::theme_choisir(r.theme);
	orientation(r.orientation);

	static materiel::Etat etat = materiel::lire();
	if (demo)
		donnees_choisir(Donnees { "macOS 27", "MacBook Pro", "192.168.1.42", "brew upgrade --cask obs", "Maison-5G",
					  nullptr });
	else {
		std::string efuse;
		long long memoire_ko = 0;
		const std::string modele = materiel::modele_lire(efuse, memoire_ko);
		const std::string systeme = materiel::systeme_lire();
		boitier_afficher(modele, systeme);
		const std::string build = materiel::build_lire();
		build_afficher(build);
		journal(Niveau::INFO, "boitier", "build %s", build.empty() ? "absent" : build.c_str());
		orion_afficher(materiel::orion_lire());
		// Mesure du 01/12 : le préfixe de l'efuse d'un Go simple n'est pas
		// encore connu ; on n'en écrit que 15 signes, la longueur de « NanoKVM-Go-Plus ».
		// Mesure : capteur de température présent ou non (thermal_zone0).
		const Systeme sy = materiel::etat_systeme_lire();
		journal(Niveau::INFO, "systeme", "temperature %d C, memory %lld of %lld kB used, up %lld s", sy.temperature,
			sy.memoire_utilisee_ko, sy.memoire_totale_ko, sy.allume_s);
		// Mesure : gadget USB, SSH et Tailscale lus au démarrage.
		journal(Niveau::INFO, "usb", "gadget %s, host %s, network %d, disk %d, sound %d, image \"%s\"",
			etat.usb.lu ? "read" : "missing", etat.usb.hote ? "configured" : "not configured", etat.usb.reseau,
			etat.usb.disque, etat.usb.son, etat.usb.image.c_str());
		journal(Niveau::INFO, "ssh", "%s", etat.ssh_lu ? (etat.ssh_actif ? "active" : "inactive") : "unknown");
		journal(Niveau::INFO, "distance", "tailscale \"%s\" %s %s", etat.distance.etat.c_str(),
			etat.distance.ip.c_str(), etat.distance.nom.c_str());
		journal(Niveau::INFO, "distance", "netbird \"%s\" %s %s", etat.netbird.etat.c_str(),
			etat.netbird.ip.c_str(), etat.netbird.nom.c_str());
		// Mesure : valeurs brutes de la puce HDMI au démarrage.
		journal(Niveau::INFO, "hdmi", "status \"%s\", %d x %d at %d fps: %s", etat.hdmi_statut.c_str(),
			etat.hdmi.largeur, etat.hdmi.hauteur, etat.hdmi.ips, etat.hdmi.signal ? "signal" : "no signal");
		journal(Niveau::INFO, "boitier", "model %s (efuse prefix \"%.15s\", MemTotal %lld kB), image %s",
			modele.empty() ? "unknown" : modele.c_str(), efuse.c_str(), memoire_ko,
			systeme.empty() ? "unknown" : systeme.c_str());
		appareils_choisir(etat.appareils, static_cast<long long>(std::time(nullptr)));
		maj_appliquer(etat);
		donnees_choisir(materiel::donnees(etat));
	}

	Hote h;
	h.enregistrer = enregistrer;
	h.luminosite = luminosite;
	h.orientation = orientation;
	h.basculer_sipeed = basculer_sipeed;
	h.reinitialiser = reinitialiser;
	h.wifi_ap_ouvrir = demo ? nullptr : wifi_ap_ouvrir;
	h.wifi_ap_fermer = demo ? nullptr : wifi_ap_fermer;
	h.wifi_scan_lancer = demo ? nullptr : wifi_scan_lancer;
	h.wifi_scan_lire = demo ? nullptr : wifi_scan_lire;
	h.wifi_connecter = demo ? nullptr : wifi_connecter;
	h.wifi_connexion_lire = demo ? nullptr : wifi_connexion_lire;
	h.wifi_enregistres_lancer = demo ? nullptr : wifi_enregistres_lancer;
	h.wifi_enregistres_lire = demo ? nullptr : wifi_enregistres_lire;
	h.wifi_oublier = demo ? nullptr : wifi_oublier;
	h.toucher_brut = toucher_brut;
	h.correction = correction;
	h.applis_racine = demo ? nullptr : RACINE_APPLIS;
	h.fuseau_lire = demo ? nullptr : fuseau_lire;
	h.fuseau_mode = demo ? nullptr : fuseau_mode;
	h.appairage_ouvrir = demo ? nullptr : appairage_ouvrir;
	h.appairage_fermer = demo ? nullptr : appairage_fermer;
	h.appareils_lire = demo ? nullptr : appareils_lire;
	h.appareil_oublier = demo ? nullptr : appareil_oublier;
	h.maj_installer = demo ? nullptr : maj_installer;
	h.lancer_appli = demo ? nullptr : lancer_appli;
	h.accord_repondre = demo ? nullptr : accord_repondre;
	h.pin_lire = demo ? nullptr : pin_lire;
	h.ia_demander = demo ? nullptr : ia_demander;
	h.animations = true;
	if (calibration)
		calibrer();
	else if (tactile)
		mire_tactile();
	else
		app_demarrer(h);
	journal(Niveau::INFO, "rigel", "%s started: language %d, brightness %d %%, standby %d, orientation %d", VERSION_RIGEL, static_cast<int>(langue), r.luminosite, r.veille, r.orientation);

	uint32_t dernier_reseau = millisecondes();
	while (!g_arret) {
		const uint32_t attente = lv_timer_handler();
		if (!tactile && !calibration)
			app_tic();
		// 300 ms : une demande d'accord s'affiche presque tout de suite.
		static uint32_t derniere_demande = 0;
		if (!demo && !tactile && !calibration && millisecondes() - derniere_demande > 300) {
			derniere_demande = millisecondes();
			demandes_serveur();
		}
		if (!demo && millisecondes() - dernier_reseau > PERIODE_RESEAU_MS) {
			dernier_reseau = millisecondes();
			// Numéro du build relu toutes les 5 s : mesuré le 02/12, l'écran
			// redémarre pendant la mise à jour avant que le paquet web (qui
			// porte rigel-build.json) soit écrit, et gardait l'ancien numéro.
			static std::string build_affiche = materiel::build_lire();
			if (const std::string b = materiel::build_lire(); b != build_affiche) {
				build_affiche = b;
				build_afficher(b);
				journal(Niveau::INFO, "boitier", "build %s", b.empty() ? "unknown" : b.c_str());
			}
			// Orion relu avec le build : le serveur le pose 2 min après son
			// lancement (orion.go).
			static std::string orion_affiche = materiel::orion_lire();
			if (const std::string o = materiel::orion_lire(); o != orion_affiche) {
				orion_affiche = o;
				orion_afficher(o);
			}
			materiel::Etat nouveau = materiel::lire();
			if (!(nouveau == etat)) {
				const bool reseau = nouveau.ip != etat.ip || nouveau.ssid != etat.ssid;
				if (nouveau.machine != etat.machine)
					journal(Niveau::INFO, "hote", "computer shown as \"%s\" (%s)",
						nouveau.machine.empty() ? "Computer" : nouveau.machine.c_str(),
						nouveau.machine_systeme.empty() ? "unknown system" : nouveau.machine_systeme.c_str());
				const bool hdmi = !(nouveau.hdmi == etat.hdmi) || nouveau.hdmi_statut != etat.hdmi_statut;
				etat = nouveau;
				const Donnees dn = materiel::donnees(etat);
				// Une ligne par vrai changement : le signal d'un appareil (toutes les
				// 60 s) changeait l'état et répétait la ligne réseau.
				if (reseau)
					journal(Niveau::INFO, "reseau", "address %s, Wi-Fi %s", dn.ip && *dn.ip ? dn.ip : "none",
						dn.ssid && *dn.ssid ? dn.ssid : "none");
				// Liste d'abord : l'accueil reconstruit lit les deux.
				appareils_choisir(etat.appareils, static_cast<long long>(std::time(nullptr)));
				if (!etat.maj_dispo.empty() && maj_version() != etat.maj_dispo)
					journal(Niveau::INFO, "maj", "update available: %s (installed %s)", etat.maj_dispo.c_str(),
						etat.maj_courante.c_str());
				if (hdmi)
					journal(Niveau::INFO, "hdmi", "status \"%s\", %d x %d at %d fps: %s",
						etat.hdmi_statut.c_str(), etat.hdmi.largeur, etat.hdmi.hauteur, etat.hdmi.ips,
						etat.hdmi.signal ? "signal" : "no signal");
				maj_appliquer(etat);
				app_donnees(materiel::donnees(etat));
			}
			// État du système pour l'économiseur « Système » : lu toutes les
			// 5 s (charge du processeur mesurée sur cet intervalle).
			app_systeme(materiel::etat_systeme_lire());
		}
		// Au plus 10 ms de sommeil : le tactile reste lu à 25 Hz ou plus.
		usleep(1000u * (attente < 10 ? (attente ? attente : 1) : 10));
	}
	journal(Niveau::INFO, "rigel", "stop requested");
	return 0;
}
