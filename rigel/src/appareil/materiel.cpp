// materiel.cpp
#include "materiel.hpp"

#include <arpa/inet.h>
#include <ifaddrs.h>
#include <net/if.h>
#include <netinet/in.h>
#include <sys/stat.h>
#include <sys/wait.h>

#include <algorithm>
#include <cmath>
#include <cctype>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <ctime>
#include <string>
#include <vector>

namespace materiel {

// ---- Rétroéclairage ----
// Linéaire, avec 20 % de luminosité au minimum (la valeur plancher de
// kvm_ui). On ne reprend pas la courbe de kvm_ui (gamma d'Android) : mesurée
// sur un Go+ le 28/11, elle donne 51, 61, 91 et 255 sur 255 pour 25, 50, 75
// et 100 %, et 25 % ne se distingue pas de 50 % à l'œil. En linéaire, les
// quatre crans de Rigel donnent 64, 128, 191 et 255 : chaque cran se voit.
int pourcent_vers_brut(int pour_cent, int brut_max)
{
	const int p = std::clamp(pour_cent, 20, 100);
	const int max = brut_max > 0 ? brut_max : 255;
	return std::clamp(static_cast<int>(std::lround(p / 100.0 * max)), 1, max);
}

namespace {
int lire_entier(const std::string &chemin)
{
	std::FILE *f = std::fopen(chemin.c_str(), "re");
	if (!f)
		return -1;
	int v = -1;
	if (std::fscanf(f, "%d", &v) != 1)
		v = -1;
	std::fclose(f);
	return v;
}
} // namespace

int luminosite_max() { return lire_entier(std::string(RETROECLAIRAGE) + "/max_brightness"); }

bool luminosite_appliquer(int pour_cent)
{
	const int brut = pourcent_vers_brut(pour_cent, luminosite_max());
	std::FILE *f = std::fopen((std::string(RETROECLAIRAGE) + "/brightness").c_str(), "we");
	if (!f)
		return false;
	const bool ok = std::fprintf(f, "%d", brut) > 0;
	return std::fclose(f) == 0 && ok;
}

// ---- Réglages ----
namespace {
const char *CODES[NB_LANGUES] = { "en", "fr", "es", "zh", "pt", "de", "ru", "uk", "ja" };
}

void reglages_lire(const char *chemin, Langue &langue, Reglages &r)
{
	std::FILE *f = std::fopen(chemin, "re");
	if (!f)
		return; // premier démarrage : valeurs par défaut de l'appelant
	char ligne[128];
	while (std::fgets(ligne, sizeof ligne, f)) {
		char cle[32], val[64];
		if (std::sscanf(ligne, "%31[^=]=%63s", cle, val) != 2)
			continue;
		if (!std::strcmp(cle, "langue")) {
			for (int i = 0; i < NB_LANGUES; ++i)
				if (!std::strcmp(val, CODES[i]))
					langue = static_cast<Langue>(i);
		} else if (!std::strcmp(cle, "luminosite")) {
			r.luminosite = std::clamp(std::atoi(val), 20, 100);
		} else if (!std::strcmp(cle, "veille")) {
			r.veille = std::clamp(std::atoi(val), 0, 2);
		} else if (!std::strcmp(cle, "orientation")) {
			r.orientation = std::clamp(std::atoi(val), 0, 3);
		} else if (!std::strcmp(cle, "theme")) {
			r.theme = std::clamp(std::atoi(val), 0, 3);
		} else if (!std::strcmp(cle, "economiseur")) {
			r.economiseur = std::clamp(std::atoi(val), 0, 3);
		}
	}
	std::fclose(f);
}

bool reglages_ecrire(const char *chemin, Langue langue, const Reglages &r)
{
	const std::string c(chemin);
	const std::string dossier = c.substr(0, c.rfind('/'));
	mkdir(dossier.c_str(), 0755);
	const std::string tmp = c + ".tmp";
	std::FILE *f = std::fopen(tmp.c_str(), "we");
	if (!f)
		return false;
	std::fprintf(f, "langue=%s\nluminosite=%d\nveille=%d\norientation=%d\ntheme=%d\neconomiseur=%d\n",
		     CODES[static_cast<int>(langue)], r.luminosite, r.veille, r.orientation, r.theme, r.economiseur);
	if (std::fflush(f) != 0) {
		std::fclose(f);
		return false;
	}
	std::fclose(f);
	return std::rename(tmp.c_str(), c.c_str()) == 0;
}

// ---- Réseau ----
namespace {
// Paliers en dBm, ceux des guides d'installation Wi-Fi courants : -55 et
// plus excellent, -67 bon (voix et vidéo), -75 moyen, en dessous faible.
int niveau_wifi(int dbm)
{
	if (dbm >= 0)
		return 0;
	if (dbm >= -55)
		return 4;
	if (dbm >= -67)
		return 3;
	if (dbm >= -75)
		return 2;
	return 1;
}
} // namespace

// Lu dans « iw dev wlan0 link » : « freq: 5240 » et « signal: -45 dBm »
// (sortie mesurée sur le boîtier le 22/12).
void wifi_qualite(Etat &e)
{
	std::FILE *p = popen("iw dev wlan0 link 2>/dev/null", "re");
	if (!p)
		return;
	char ligne[256];
	int mhz = 0, dbm = 0;
	while (std::fgets(ligne, sizeof ligne, p)) {
		const char *l = ligne;
		while (*l == ' ' || *l == '\t')
			++l;
		if (!std::strncmp(l, "freq: ", 6))
			mhz = std::atoi(l + 6);
		else if (!std::strncmp(l, "signal: ", 8))
			dbm = std::atoi(l + 8);
	}
	pclose(p);
	e.wifi_niveau = niveau_wifi(dbm);
	// 2,4 GHz : 2412 à 2484 MHz ; 5 GHz : 5150 à 5895 ; 6 GHz : 5925 et plus.
	e.wifi_ghz = mhz >= 5925 ? 6 : mhz >= 5000 ? 5 : mhz >= 2400 ? 2 : 0;
}

namespace {
// Première ligne de sortie d'une commande, sans le retour à la ligne.
std::string sortie(const char *commande, const char *prefixe)
{
	std::FILE *p = popen(commande, "re");
	if (!p)
		return {};
	char ligne[256];
	std::string r;
	const size_t n = std::strlen(prefixe);
	while (std::fgets(ligne, sizeof ligne, p)) {
		const char *l = ligne;
		while (*l == ' ' || *l == '\t')
			++l;
		if (!std::strncmp(l, prefixe, n)) {
			r = l + n;
			while (!r.empty() && (r.back() == '\n' || r.back() == '\r'))
				r.pop_back();
			break;
		}
	}
	pclose(p);
	return r;
}
} // namespace

bool appareils_fichier(const char *chemin, long long maintenant, std::vector<Appareil> &liste)
{
	// L'app se signale toutes les 60 s ; 150 s laissent passer un signal
	// manqué et demi avant de montrer l'appareil hors ligne. 5 s d'avance
	// tolérées (horloges du serveur et de l'écran lues à des instants
	// différents).
	constexpr long long FRAICHEUR_APPAREIL_S = 150;
	liste.clear();
	FILE *f = std::fopen(chemin, "r");
	if (!f)
		return false;
	// 256 octets : id de 16, type, deux dates de 10 chiffres, nom de 40
	// caractères au plus (jusqu'à 160 octets en UTF-8).
	char ligne[256];
	while (std::fgets(ligne, sizeof ligne, f)) {
		char *champ[5] = {};
		char *p = ligne;
		int n = 0;
		for (; n < 5 && p; n++) {
			champ[n] = p;
			p = n < 4 ? std::strchr(p, '\t') : nullptr;
			if (p)
				*p++ = 0;
		}
		if (n < 5 || !champ[4])
			continue;
		Appareil a;
		a.id = champ[0];
		a.type = champ[1];
		a.associe = std::atoll(champ[2]);
		a.vu = std::atoll(champ[3]);
		a.nom = champ[4];
		while (!a.nom.empty() && (a.nom.back() == '\n' || a.nom.back() == '\r'))
			a.nom.pop_back();
		if (a.id.empty() || a.nom.empty())
			continue;
		a.en_ligne = a.vu > 0 && maintenant - a.vu <= FRAICHEUR_APPAREIL_S && maintenant >= a.vu - 5;
		liste.push_back(a);
	}
	std::fclose(f);
	// Du plus récemment vu au plus ancien, comme la page web.
	std::stable_sort(liste.begin(), liste.end(), [](const Appareil &x, const Appareil &y) { return x.vu > y.vu; });
	return true;
}

std::string modele_depuis(const std::string &efuse, long long memoire_ko)
{
	if (efuse.rfind("NanoKVM-Go-Plus", 0) == 0)
		return "NanoKVM Go+";
	if (efuse.rfind("NanoKVM-Go[", 0) == 0)
		return "NanoKVM Go";
	// MemTotal ne dépasse jamais la mémoire de la puce : au-delà de 256 Mo, ce
	// ne peut pas être un Go. Mesure du 01/12 sur le Go+ d'Emm : 349 436 ko
	// seulement sur 512 Mo (mémoire réservée au NPU et à la vidéo), sous un
	// seuil à mi-chemin (384 Mo) qui l'aurait pris pour un Go.
	constexpr long long SEUIL_GO_PLUS_KO = 256 * 1024;
	if (memoire_ko <= 0)
		return "";
	return memoire_ko > SEUIL_GO_PLUS_KO ? "NanoKVM Go+" : "NanoKVM Go";
}

// Valeur d'une clé dans le petit JSON de la CI, sans bibliothèque : nombre
// ou chaîne entre guillemets, vide si la clé manque.
static std::string valeur_json(const std::string &c, const char *cle)
{
	const std::string motif = std::string("\"") + cle + "\"";
	size_t p = c.find(motif);
	if (p == std::string::npos)
		return {};
	p = c.find(':', p + motif.size());
	if (p == std::string::npos)
		return {};
	++p;
	while (p < c.size() && (c[p] == ' ' || c[p] == '\t'))
		++p;
	if (p < c.size() && c[p] == '"') {
		const size_t fin = c.find('"', p + 1);
		return fin == std::string::npos ? std::string() : c.substr(p + 1, fin - p - 1);
	}
	size_t fin = p;
	while (fin < c.size() && c[fin] >= '0' && c[fin] <= '9')
		++fin;
	return c.substr(p, fin - p);
}

std::string build_depuis(const std::string &contenu)
{
	const std::string n = valeur_json(contenu, "build");
	if (n.empty())
		return {};
	// Commit : 7 signes hexadécimaux au plus, comme `git log --oneline`.
	std::string c = valeur_json(contenu, "commit").substr(0, 7);
	for (char ch : c)
		if (!std::isxdigit(static_cast<unsigned char>(ch)))
			return n;
	return c.empty() ? n : n + " · " + c;
}

std::string build_lire(const char *chemin)
{
	FILE *f = std::fopen(chemin, "r");
	if (!f)
		return {};
	char tampon[256] = {};
	const size_t lu = std::fread(tampon, 1, sizeof tampon - 1, f);
	std::fclose(f);
	return build_depuis(std::string(tampon, lu));
}

std::string orion_lire(const char *chemin)
{
	FILE *f = std::fopen(chemin, "r");
	if (!f)
		return {};
	// 16 octets suffisent : « 1 », « partial ».
	char tampon[16] = {};
	const size_t lu = std::fread(tampon, 1, sizeof tampon - 1, f);
	std::fclose(f);
	std::string v(tampon, lu);
	while (!v.empty() && (v.back() == '\n' || v.back() == '\r' || v.back() == ' '))
		v.pop_back();
	return v == "none" ? std::string() : v;
}

std::string version_image(const std::string &contenu)
{
	std::string v = contenu;
	while (!v.empty() && (v.back() == '\n' || v.back() == '\r' || v.back() == ' '))
		v.pop_back();
	const size_t tiret = v.rfind('-');
	if (tiret != std::string::npos)
		v = v.substr(tiret + 1);
	return v;
}

std::string modele_lire(std::string &efuse_brut, long long &memoire_ko)
{
	efuse_brut.clear();
	if (FILE *p = popen("ax_efuse_tool --str-get 2>/dev/null", "r")) {
		char b[128];
		while (std::fgets(b, sizeof b, p))
			efuse_brut += b;
		pclose(p);
	}
	while (!efuse_brut.empty() && (efuse_brut.back() == '\n' || efuse_brut.back() == ' '))
		efuse_brut.pop_back();
	memoire_ko = 0;
	if (FILE *f = std::fopen("/proc/meminfo", "r")) {
		char ligne[128];
		while (std::fgets(ligne, sizeof ligne, f))
			if (std::sscanf(ligne, "MemTotal: %lld kB", &memoire_ko) == 1)
				break;
		std::fclose(f);
	}
	return modele_depuis(efuse_brut, memoire_ko);
}

std::string systeme_lire()
{
	std::string contenu;
	if (FILE *f = std::fopen("/boot/ver", "r")) {
		char b[128];
		while (std::fgets(b, sizeof b, f))
			contenu += b;
		std::fclose(f);
	}
	return version_image(contenu);
}

bool maj_fichier(const char *chemin, std::string &courante, std::string &dispo, long long &taille, bool &hors_ligne)
{
	courante.clear();
	dispo.clear();
	taille = 0;
	hors_ligne = false;
	FILE *f = std::fopen(chemin, "r");
	if (!f)
		return false;
	char ligne[128] = {};
	const bool lu = std::fgets(ligne, sizeof ligne, f) != nullptr;
	std::fclose(f);
	if (!lu)
		return false;
	char *t1 = std::strchr(ligne, '\t');
	char *t2 = t1 ? std::strchr(t1 + 1, '\t') : nullptr;
	if (!t1 || !t2)
		return false;
	*t1 = 0;
	*t2 = 0;
	courante = ligne;
	dispo = t1 + 1;
	taille = std::atoll(t2 + 1);
	// Size 0: the check failed. Negative: automatic checks are off.
	hors_ligne = dispo.empty() && taille == 0;
	return true;
}

// Codes of application.UpdateErrorCode, and « update_failed »: the update
// server could not be reached. The other codes show no reason.
static MajRaison maj_raison_depuis(const char *code)
{
	static constexpr struct {
		const char *code;
		MajRaison raison;
	} table[] = {
		{ "signature_invalid", MajRaison::SIGNATURE },
		{ "no_space", MajRaison::ESPACE },
		{ "invalid_archive", MajRaison::PAQUET },
		{ "unsupported_package", MajRaison::PAQUET },
		{ "busy", MajRaison::OCCUPE },
		{ "interrupted", MajRaison::INTERROMPUE },
		{ "update_failed", MajRaison::HORS_LIGNE },
	};
	for (const auto &l : table)
		if (!std::strcmp(code, l.code))
			return l.raison;
	return MajRaison::AUTRE;
}

MajEtat maj_etat_fichier(const char *chemin, MajRaison &raison)
{
	raison = MajRaison::AUTRE;
	char b[64] = {};
	FILE *f = std::fopen(chemin, "r");
	if (!f)
		return MajEtat::AUCUN;
	const bool lu = std::fgets(b, sizeof b, f) != nullptr;
	std::fclose(f);
	if (lu && !std::strncmp(b, "installing", 10))
		return MajEtat::EN_COURS;
	if (lu && !std::strncmp(b, "error", 5)) {
		b[std::strcspn(b, "\r\n")] = 0;
		if (b[5] == ' ')
			raison = maj_raison_depuis(b + 6);
		return MajEtat::ECHEC;
	}
	return MajEtat::AUCUN;
}

bool maj_demander(const char *chemin)
{
	FILE *f = std::fopen(chemin, "w");
	if (!f)
		return false;
	std::fclose(f);
	return true;
}

Hdmi hdmi_lire(const char *dossier, std::string &statut)
{
	auto lire = [&](const char *nom) {
		std::string v;
		if (FILE *f = std::fopen((std::string(dossier) + "/" + nom).c_str(), "r")) {
			char b[64] = {};
			if (std::fgets(b, sizeof b, f))
				v = b;
			std::fclose(f);
		}
		while (!v.empty() && (v.back() == '\n' || v.back() == '\r' || v.back() == ' '))
			v.pop_back();
		return v;
	};
	Hdmi h;
	statut = lire("status");
	h.largeur = std::atoi(lire("width").c_str());
	h.hauteur = std::atoi(lire("height").c_str());
	h.ips = std::atoi(lire("fps").c_str());
	h.signal = h.largeur > 0 && h.hauteur > 0 && h.ips > 0 && statut != "disappear";
	if (!h.signal)
		h = Hdmi {};
	return h;
}

int charge_processeur(const std::string &avant, const std::string &apres)
{
	auto lire = [](const std::string &l, unsigned long long &total, unsigned long long &repos) {
		unsigned long long v[8] = {};
		if (std::sscanf(l.c_str(), "cpu %llu %llu %llu %llu %llu %llu %llu %llu", &v[0], &v[1], &v[2], &v[3], &v[4],
				&v[5], &v[6], &v[7]) < 4)
			return false;
		total = 0;
		for (unsigned long long x : v)
			total += x;
		repos = v[3] + v[4]; // idle + iowait
		return true;
	};
	unsigned long long t0, r0, t1, r1;
	if (!lire(avant, t0, r0) || !lire(apres, t1, r1) || t1 <= t0)
		return -1;
	const unsigned long long dt = t1 - t0, dr = r1 >= r0 ? r1 - r0 : 0;
	return static_cast<int>((100 * (dt - std::min(dr, dt)) + dt / 2) / dt);
}

Systeme etat_systeme_lire()
{
	Systeme s;
	auto premiere_ligne = [](const char *chemin) {
		std::string l;
		if (FILE *f = std::fopen(chemin, "r")) {
			char b[256] = {};
			if (std::fgets(b, sizeof b, f))
				l = b;
			std::fclose(f);
		}
		return l;
	};
	// Millidegrés Celsius (convention du noyau pour thermal_zone).
	const std::string t = premiere_ligne("/sys/class/thermal/thermal_zone0/temp");
	if (!t.empty())
		s.temperature = static_cast<int>((std::atoll(t.c_str()) + 500) / 1000);
	static std::string stat_avant;
	const std::string stat = premiere_ligne("/proc/stat");
	if (!stat_avant.empty())
		s.processeur = charge_processeur(stat_avant, stat);
	stat_avant = stat;
	long long total = -1, dispo = -1;
	if (FILE *f = std::fopen("/proc/meminfo", "r")) {
		char l[128];
		while (std::fgets(l, sizeof l, f)) {
			std::sscanf(l, "MemTotal: %lld kB", &total);
			std::sscanf(l, "MemAvailable: %lld kB", &dispo);
		}
		std::fclose(f);
	}
	if (total > 0 && dispo >= 0) {
		s.memoire_totale_ko = total;
		s.memoire_utilisee_ko = total - dispo;
	}
	const std::string u = premiere_ligne("/proc/uptime");
	if (!u.empty())
		s.allume_s = static_cast<long long>(std::atof(u.c_str()));
	return s;
}

Usb usb_lire(const char *gadget, const char *udc)
{
	Usb u;
	auto existe = [](const std::string &c) {
		struct stat st;
		return stat(c.c_str(), &st) == 0;
	};
	auto lire = [](const std::string &c) {
		std::string v;
		if (FILE *f = std::fopen(c.c_str(), "r")) {
			char b[256] = {};
			if (std::fgets(b, sizeof b, f))
				v = b;
			std::fclose(f);
		}
		while (!v.empty() && (v.back() == '\n' || v.back() == '\r' || v.back() == ' '))
			v.pop_back();
		return v;
	};
	const std::string g = gadget;
	if (!existe(g))
		return u;
	u.lu = true;
	// UDC lié au gadget (« 4340000.usb » par exemple), puis son état.
	const std::string nom_udc = lire(g + "/UDC");
	if (!nom_udc.empty())
		u.hote = lire(std::string(udc) + "/" + nom_udc + "/state") == "configured";
	u.reseau = existe(g + "/configs/c.1/ncm.usb0");
	u.disque = existe(g + "/functions/mass_storage.disk1");
	u.son = existe(g + "/functions/uac2.usb0");
	std::string image = lire(g + "/functions/mass_storage.disk0/lun.0/file");
	const size_t barre = image.rfind('/');
	u.image = barre == std::string::npos ? image : image.substr(barre + 1);
	return u;
}

Distance distance_lire(const char *chemin)
{
	Distance d;
	FILE *f = std::fopen(chemin, "r");
	if (!f)
		return d;
	char l[512] = {}; // state, address and a DNS name of up to 253 bytes
	const bool lu = std::fgets(l, sizeof l, f) != nullptr;
	std::fclose(f);
	if (!lu)
		return d;
	std::string s = l;
	while (!s.empty() && (s.back() == '\n' || s.back() == '\r'))
		s.pop_back();
	const size_t t1 = s.find('\t'), t2 = t1 == std::string::npos ? t1 : s.find('\t', t1 + 1);
	if (t2 == std::string::npos)
		return d;
	d.etat = s.substr(0, t1);
	d.ip = s.substr(t1 + 1, t2 - t1 - 1);
	d.nom = s.substr(t2 + 1);
	return d;
}

bool appareil_oublier(const char *dossier, const std::string &id)
{
	// Id du serveur : 16 chiffres hexadécimaux (8 octets). Rien d'autre ne
	// doit servir de nom de fichier (pas de « / » ni de « .. »).
	if (id.size() != 16 || id.find_first_not_of("0123456789abcdef") != std::string::npos)
		return false;
	mkdir(dossier, 0700);
	const std::string chemin = std::string(dossier) + "/" + id;
	FILE *f = std::fopen(chemin.c_str(), "w");
	if (!f)
		return false;
	std::fclose(f);
	return true;
}

Etat lire()
{
	Etat e;
	// IP : wlan0 d'abord, puis eth0, puis toute autre interface sauf la
	// boucle locale et le câble USB (usb0, ncm0 : le réseau privé vers
	// l'ordinateur piloté, 10.47.127.1 mesuré sur un Go+, inutile ici).
	ifaddrs *liste = nullptr;
	if (getifaddrs(&liste) == 0) {
		int meilleur = 99;
		for (ifaddrs *i = liste; i; i = i->ifa_next) {
			if (!i->ifa_addr || i->ifa_addr->sa_family != AF_INET || (i->ifa_flags & IFF_LOOPBACK))
				continue;
			const char *n = i->ifa_name;
			if (!std::strncmp(n, "usb", 3) || !std::strncmp(n, "ncm", 3))
				continue;
			// Ni les tunnels : tailscale0 (100.x) et wt0 de NetBird ont déjà
			// leur ligne. Le 28/12, Wi-Fi non connecté, « Address » montrait
			// 100.118.67.86, l'adresse Tailscale, comme si c'était le réseau
			// local : sans réseau local, la ligne doit dire « non connecté ».
			if (!std::strncmp(n, "tailscale", 9) || !std::strncmp(n, "wt", 2) || !std::strncmp(n, "tun", 3))
				continue;
			const int rang = !std::strcmp(n, "wlan0") ? 0 : !std::strcmp(n, "eth0") ? 1 : 2;
			if (rang < meilleur) {
				char b[INET_ADDRSTRLEN];
				inet_ntop(AF_INET, &reinterpret_cast<sockaddr_in *>(i->ifa_addr)->sin_addr, b, sizeof b);
				e.ip = b;
				meilleur = rang;
			}
		}
		freeifaddrs(liste);
	}
	// SSID : « iw » si présent, sinon wpa_cli. Les deux sont des outils
	// standard ; lequel existe sur le boîtier reste à mesurer (rigel_ui --verifier).
	e.ssid = sortie("iw dev wlan0 link 2>/dev/null", "SSID: ");
	if (e.ssid.empty())
		e.ssid = sortie("wpa_cli -i wlan0 status 2>/dev/null", "ssid=");
	else
		wifi_qualite(e);
	appareils_fichier("/run/rigel/appareils", static_cast<long long>(std::time(nullptr)), e.appareils);
	e.hdmi = hdmi_lire("/proc/lt7911_info", e.hdmi_statut);
	e.usb = usb_lire("/sys/kernel/config/usb_gadget/g0", "/sys/class/udc");
	e.distance = distance_lire("/run/rigel/tailscale");
	e.netbird = distance_lire("/run/rigel/netbird");
	// Une ligne de 4 x 64 octets au plus (noms DNS de 63 octets) plus les
	// deux champs affichés : 512 suffit.
	if (FILE *f = std::fopen("/run/rigel/hote", "r")) {
		char ligne[512] = {};
		if (std::fgets(ligne, sizeof ligne, f))
			hote_depuis(ligne, e.machine, e.machine_systeme);
		std::fclose(f);
	}
	// SSH : ssh.service ou ssh.socket actif (les deux noms du serveur de
	// Sipeed, service/vm/ssh.go). « systemctl is-active » sort 0 si l'un l'est.
	const int rc = std::system("systemctl is-active --quiet ssh.service ssh.socket 2>/dev/null");
	e.ssh_lu = rc != -1 && WIFEXITED(rc) && WEXITSTATUS(rc) != 4;
	e.ssh_actif = rc != -1 && WIFEXITED(rc) && WEXITSTATUS(rc) == 0;
	maj_fichier("/run/rigel/maj", e.maj_courante, e.maj_dispo, e.maj_taille, e.maj_hors_ligne);
	e.maj_etat = maj_etat_fichier("/run/rigel/maj_etat", e.maj_raison);
	for (const Appareil &a : e.appareils)
		if (a.en_ligne) {
			e.appareil = a.nom;
			break;
		}
	return e;
}

bool hote_depuis(const std::string &contenu, std::string &nom, std::string &systeme)
{
	nom.clear();
	systeme.clear();
	std::string ligne = contenu.substr(0, contenu.find('\n'));
	std::vector<std::string> champs;
	size_t debut = 0;
	for (;;) {
		const size_t tab = ligne.find('\t', debut);
		champs.push_back(ligne.substr(debut, tab == std::string::npos ? std::string::npos : tab - debut));
		if (tab == std::string::npos)
			break;
		debut = tab + 1;
	}
	// 6 champs depuis le 02/12 ; 4 dans le build 25 (mesure seulement).
	if (champs.size() < 6 || champs[4].empty())
		return false;
	// 32 octets au plus : la carte de l'accueil a 218 px pour le nom.
	nom = champs[4].substr(0, 32);
	systeme = champs[5].substr(0, 16);
	return true;
}

bool accord_depuis(const std::string &contenu, Accord &a)
{
	a = Accord {};
	const std::string ligne = contenu.substr(0, contenu.find('\n'));
	const size_t t1 = ligne.find('\t');
	const size_t t2 = t1 == std::string::npos ? t1 : ligne.find('\t', t1 + 1);
	const size_t t3 = t2 == std::string::npos ? t2 : ligne.find('\t', t2 + 1);
	if (t3 == std::string::npos)
		return false;
	const std::string id = ligne.substr(0, t1);
	if (id.empty() || id.size() > 32 || id.find_first_not_of("0123456789abcdef") != std::string::npos)
		return false;
	a.id = id;
	// 48 octets de nom, 200 de question : ce que montre la carte.
	a.appli = ligne.substr(t1 + 1, std::min<size_t>(t2 - t1 - 1, 48));
	a.question = ligne.substr(t2 + 1, std::min<size_t>(t3 - t2 - 1, 200));
	a.expire = std::atoll(ligne.c_str() + t3 + 1);
	a.actif = !a.appli.empty() && !a.question.empty() && a.expire > 0;
	return a.actif;
}

Donnees donnees(const Etat &e)
{
	// Champ par champ (23/12) : l'initialisation en liste se terminait par
	// « false » pour demo ; l'ajout de wifi_niveau et wifi_ghz avant demo
	// (22/12) l'a fait tomber sur wifi_niveau, et le boîtier tournait depuis
	// avec demo vrai : réseaux Wi-Fi d'exemple, qualité Wi-Fi d'exemple.
	Donnees d {};
	d.systeme = "";
	d.machine = "";
	d.ip = e.ip.c_str();
	d.commande = "";
	d.ssid = e.ssid.c_str();
	d.appareil = "";
	d.demo = false;
	d.wifi_niveau = e.wifi_niveau;
	d.wifi_ghz = e.wifi_ghz;
	if (e.usb.hote && !e.machine.empty()) {
		d.machine = e.machine.c_str();
		d.systeme = e.machine_systeme.c_str();
	}
	d.appareil = e.appareil.c_str();
	return d;
}

} // namespace materiel
