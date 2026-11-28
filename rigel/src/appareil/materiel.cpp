// materiel.cpp
#include "materiel.hpp"

#include <arpa/inet.h>
#include <ifaddrs.h>
#include <net/if.h>
#include <netinet/in.h>
#include <sys/stat.h>

#include <algorithm>
#include <cmath>
#include <cstdio>
#include <cstring>
#include <string>

namespace materiel {

// ---- Rétroéclairage ----
// Reprise exacte de backlight_percent_to_raw de kvm_ui : le pourcentage de
// l'interface (20 à 100) passe par la courbe gamma d'Android (BrightnessUtils),
// puis 20 % de luminosité linéaire au minimum, pour que 20 % reste lisible.
int pourcent_vers_brut(int pour_cent, int brut_max)
{
	const double R = 0.5, A = 0.17883277, B = 0.28466892, C = 0.55991073;
	const double COURBE_MAX = 12.0, MIN_LINEAIRE = 0.20;
	const int p = std::clamp(pour_cent, 20, 100);
	const int max = brut_max > 0 ? brut_max : 255;
	const double gamma = (p - 20) / 80.0;
	double courbe = gamma <= R ? std::pow(gamma / R, 2.0) : std::exp((gamma - C) / A) + B;
	courbe = std::clamp(courbe / COURBE_MAX, 0.0, 1.0);
	const double norme = MIN_LINEAIRE + (1.0 - MIN_LINEAIRE) * courbe;
	int brut = static_cast<int>(std::lround(norme * max));
	if (brut == 0)
		brut = 1;
	return std::clamp(brut, 0, max);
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
	std::fprintf(f, "langue=%s\nluminosite=%d\nveille=%d\n", CODES[static_cast<int>(langue)], r.luminosite,
		     r.veille);
	if (std::fflush(f) != 0) {
		std::fclose(f);
		return false;
	}
	std::fclose(f);
	return std::rename(tmp.c_str(), c.c_str()) == 0;
}

// ---- Réseau ----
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
	return e;
}

Donnees donnees(const Etat &e)
{
	Donnees d { "", "", e.ip.c_str(), "", e.ssid.c_str(), "", false };
	return d;
}

} // namespace materiel
