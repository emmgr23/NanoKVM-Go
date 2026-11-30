// materiel.hpp
// Ce que l'interface lit et écrit sur le NanoKVM Go+ : rétroéclairage,
// réglages enregistrés, adresse IP et nom du Wi-Fi.
#pragma once
#include "../i18n.hpp"
#include "../pages.hpp"

#include <string>

namespace materiel {

// Rétroéclairage : même dossier que kvm_ui de Sipeed, échelle linéaire
// (voir pourcent_vers_brut).
constexpr const char *RETROECLAIRAGE = "/sys/class/backlight/backlight";
int pourcent_vers_brut(int pour_cent, int brut_max);
bool luminosite_appliquer(int pour_cent);
// Valeur maximale lue dans max_brightness ; -1 si le fichier manque.
int luminosite_max();

// Réglages : un fichier texte « clé=valeur », écrit entier puis renommé
// (une coupure de courant pendant l'écriture laisse l'ancien fichier intact).
constexpr const char *FICHIER_REGLAGES = "/var/lib/rigel/rigel.conf";
void reglages_lire(const char *chemin, Langue &langue, Reglages &r);
bool reglages_ecrire(const char *chemin, Langue langue, const Reglages &r);

// Données lues sur le boîtier. Les chaînes restent valides jusqu'au
// prochain appel de lire().
struct Etat {
	std::string ip;   // IPv4 du Wi-Fi, sinon de l'Ethernet ; jamais celle du câble USB
	std::string ssid; // réseau Wi-Fi associé ; vide si aucun ou illisible
	// Appareil KVM Remote en ligne (signal de moins de 150 s dans
	// /run/rigel/appareil, écrit par le serveur) ; vide sinon.
	std::string appareil;
	bool operator==(const Etat &) const = default;
};
Etat lire();
// Nom de l'appareil si son dernier signal a moins de 150 s, sinon vide.
std::string appareil_frais(const char *chemin, long long maintenant);
// Donnees de page correspondantes (machine inconnue pour l'instant).
Donnees donnees(const Etat &e);

} // namespace materiel
