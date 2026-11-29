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
#include "materiel.hpp"

#include <fcntl.h>
#include <linux/fb.h>
#include <linux/input.h>
#include <sys/ioctl.h>
#include <sys/wait.h>
#include <unistd.h>

#include <csignal>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <ctime>
#include <vector>

namespace {

constexpr const char *FRAMEBUFFER = "/dev/fb0";
constexpr const char *TACTILE = "/dev/input/event0";
// Dalle physique 284 x 240, visible 270 x 240 (README et lvgl_ui_internal.hpp de kvm_ui).
constexpr int32_t PHYS_L = 284, PHYS_H = 240, VIS_L = 270, VIS_H = 240;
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
	d->point.x = g_x;
	d->point.y = g_y;
	d->state = g_appui ? LV_INDEV_STATE_PRESSED : LV_INDEV_STATE_RELEASED;
}

// ---- Hôte de la navigation ----
const char *g_chemin_reglages = materiel::FICHIER_REGLAGES;

void enregistrer(Langue l, const Reglages &r)
{
	if (!materiel::reglages_ecrire(g_chemin_reglages, l, r))
		std::fprintf(stderr, "rigel: cannot write %s\n", g_chemin_reglages);
}

void luminosite(int p) { materiel::luminosite_appliquer(p); }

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
		std::fprintf(stderr, "rigel: cannot write %s: %s\n", DEMANDE_SIPEED, std::strerror(errno));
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
		std::fprintf(stderr, "rigel: cannot run %s: %s\n", g_script_reinit, std::strerror(errno));
		return false;
	}
	// Les réglages de Rigel (langue, luminosité, veille) repartent aussi des
	// valeurs d'usine : le script de Sipeed ne connaît pas ce fichier.
	if (unlink(g_chemin_reglages) != 0 && errno != ENOENT)
		std::fprintf(stderr, "rigel: cannot remove %s: %s\n", g_chemin_reglages, std::strerror(errno));
	// Double fork : le petit-enfant, sans parent, est repris par init ; rien
	// ne reste à l'état zombie et aucun gestionnaire de SIGCHLD n'est touché.
	const pid_t p = fork();
	if (p < 0) {
		std::fprintf(stderr, "rigel: fork: %s\n", std::strerror(errno));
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
	std::fprintf(stderr, "rigel: factory reset started (%s)\n", g_script_reinit);
	return WIFEXITED(etat) && WEXITSTATUS(etat) == 0;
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

int main(int argc, char **argv)
{
	bool demo = false;
	for (int i = 1; i < argc; ++i) {
		if (!std::strcmp(argv[i], "--verifier"))
			return verifier();
		if (!std::strcmp(argv[i], "--demo"))
			demo = true;
		else if (!std::strcmp(argv[i], "--reglages") && i + 1 < argc)
			g_chemin_reglages = argv[++i];
		else if (!std::strcmp(argv[i], "--reinit-script") && i + 1 < argc)
			g_script_reinit = argv[++i];
	}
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
	const uint32_t taille = lv_display_get_horizontal_resolution(disp) * 2u * LIGNES_TAMPON;
	static std::vector<uint8_t> t1(taille), t2(taille);
	lv_display_set_buffers(disp, t1.data(), t2.data(), taille, LV_DISPLAY_RENDER_MODE_PARTIAL);

	g_fd_tactile = open(TACTILE, O_RDONLY | O_NONBLOCK | O_CLOEXEC);
	if (g_fd_tactile < 0)
		std::fprintf(stderr, "rigel: touch %s unavailable: %s\n", TACTILE, std::strerror(errno));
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
	reglages_choisir(r);

	static materiel::Etat etat = materiel::lire();
	if (demo)
		donnees_choisir(Donnees { "macOS 27", "MacBook Pro", "192.168.1.42", "brew upgrade --cask obs", "Maison-5G",
					  nullptr });
	else
		donnees_choisir(materiel::donnees(etat));

	Hote h;
	h.enregistrer = enregistrer;
	h.luminosite = luminosite;
	h.basculer_sipeed = basculer_sipeed;
	h.reinitialiser = reinitialiser;
	h.animations = true;
	app_demarrer(h);
	std::fprintf(stderr, "rigel %s started (language %d)\n", VERSION_RIGEL, static_cast<int>(langue));

	uint32_t dernier_reseau = millisecondes();
	while (!g_arret) {
		const uint32_t attente = lv_timer_handler();
		app_tic();
		if (!demo && millisecondes() - dernier_reseau > PERIODE_RESEAU_MS) {
			dernier_reseau = millisecondes();
			materiel::Etat nouveau = materiel::lire();
			if (!(nouveau == etat)) {
				etat = nouveau;
				app_donnees(materiel::donnees(etat));
			}
		}
		// Au plus 10 ms de sommeil : le tactile reste lu à 25 Hz ou plus.
		usleep(1000u * (attente < 10 ? (attente ? attente : 1) : 10));
	}
	std::fprintf(stderr, "rigel: stop requested\n");
	return 0;
}
