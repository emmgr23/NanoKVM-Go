// materiel.hpp
// Ce que l'interface lit et écrit sur le NanoKVM Go+ : rétroéclairage,
// réglages enregistrés, adresse IP et nom du Wi-Fi.
#pragma once
#include "../i18n.hpp"
#include "../pages.hpp"

#include <string>
#include <vector>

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
	// Qualité (1 faible à 4 excellente, 0 inconnue) et bande en GHz (2, 5, 6 ;
	// 0 inconnue), lues dans « iw dev wlan0 link » (22/12). En paliers, pas en
	// dBm : le dBm bouge à chaque lecture et redessinerait l'écran sans cesse.
	int wifi_niveau = 0, wifi_ghz = 0;
	// Appareils associés (fiches du serveur, /run/rigel/appareils) et nom du
	// premier en ligne (signal de moins de 150 s) ; vide si aucun.
	std::vector<Appareil> appareils;
	std::string appareil;
	// Mises à jour (service/rigel/maj.go) : version installée, version publiée
	// plus récente (vide sinon), taille du paquet, vérification impossible,
	// installation demandée.
	std::string maj_courante, maj_dispo;
	long long maj_taille = 0;
	bool maj_hors_ligne = false;
	MajEtat maj_etat = MajEtat::AUCUN;
	MajRaison maj_raison = MajRaison::AUTRE;
	// Gadget USB, SSH, Tailscale (pages USB, SSH et Distance).
	Usb usb;
	bool ssh_actif = false, ssh_lu = false;
	Distance distance, netbird; // Tailscale and NetBird
	// Entrée HDMI et l'état brut de la puce (pour le journal).
	Hdmi hdmi;
	std::string hdmi_statut;
	// Ordinateur branché en USB, d'après la sonde du serveur (/run/rigel/hote,
	// service/rigel/hote.go et famille.go) : « MacBook Pro » et « macOS ».
	std::string machine, machine_systeme;
	bool operator==(const Etat &) const = default;
};
Etat lire();
// Liste écrite par le serveur (service/rigel/registre.go), une ligne par
// appareil : « id<TAB>type<TAB>associé<TAB>vu<TAB>nom », dates en secondes
// Unix. Faux si le fichier manque (aucun appareil associé).
bool appareils_fichier(const char *chemin, long long maintenant, std::vector<Appareil> &liste);
// Modèle du boîtier. Le numéro gravé dans la puce (« ax_efuse_tool --str-get »)
// commence par « NanoKVM-Go-Plus[A] » sur un Go+ (format relevé dans
// server/config/hardware.go de Sipeed, et mesuré le 01/12 sur le Go+ d'Emm) ;
// sinon, la mémoire décide : plus de 256 Mo vus, c'est un Go+ (512 Mo, 256 sur
// un Go selon la fiche technique de Sipeed). `efuse` : sortie brute
// de l'outil, `memoire_ko` : MemTotal de /proc/meminfo (0 si illisible).
std::string modele_depuis(const std::string &efuse, long long memoire_ko);
// Version de l'image de Sipeed : dernier morceau après « - » de /boot/ver,
// comme la page web (server/service/vm/info.go) ; vide si le fichier manque.
std::string version_image(const std::string &contenu);
// Lectures sur le boîtier ; `efuse_brut` et `memoire_ko` sont rendus pour le journal.
std::string modele_lire(std::string &efuse_brut, long long &memoire_ko);
std::string systeme_lire();
// Numéro du build écrit par la CI dans le paquet (rigel-build.json,
// {"build":24,"commit":"a1b2c3d",…}) : « 24 · a1b2c3d » ; vide si absent.
std::string build_depuis(const std::string &contenu);
std::string build_lire(const char *chemin = "/kvmapp/server/web/rigel-build.json");
// Version de la base Orion écrite par le serveur (orion.go) : « 1 », « partial »
// ou vide quand Orion n'est pas posé (17/12).
std::string orion_lire(const char *chemin = "/var/lib/rigel/orion/version");
// « courante<TAB>disponible<TAB>taille » écrit par le serveur ; taille 0 avec
// rien de disponible : la vérification a échoué. Faux si le fichier manque
// (serveur pas encore passé, 2 min après le démarrage). Size -1 with nothing
// available: automatic update checks are off.
bool maj_fichier(const char *chemin, std::string &courante, std::string &dispo, long long &taille, bool &hors_ligne);
// « installing » ou « error <code> » (serveur) ; AUCUN si absent. `raison` is
// read from the code; an unknown or missing one gives AUTRE.
MajEtat maj_etat_fichier(const char *chemin, MajRaison &raison);
// Demande d'installation : fichier vide, traité en moins d'une seconde.
bool maj_demander(const char *chemin);
// Entrée HDMI lue dans `dossier` (/proc/lt7911_info, puce LT7911 que lit
// kvm_vin) : fichiers status, width, height, fps. Signal : définition et
// cadence non nulles, et statut différent de « disappear » (états de
// kvm_vin/source/lt7911_monitor.cpp). `statut` rend la valeur brute.
Hdmi hdmi_lire(const char *dossier, std::string &statut);
// Température (thermal_zone0), charge du processeur depuis l'appel
// précédent (/proc/stat), mémoire (MemTotal moins MemAvailable) et temps
// depuis le démarrage (/proc/uptime).
Systeme etat_systeme_lire();
// Charge entre deux relevés de /proc/stat (« cpu » : user nice system idle
// iowait irq softirq…), en pour cent ; -1 si rien n'a avancé.
int charge_processeur(const std::string &avant, const std::string &apres);
// Gadget USB : `gadget` (/sys/kernel/config/usb_gadget/g0) et `udc`
// (/sys/class/udc, l'état « configured » quand un ordinateur l'a reconnu).
// Fonctions lues comme le serveur de Sipeed (service/vm/virtual_devices.go) :
// configs/c.1/ncm.usb0, functions/mass_storage.disk1, uac2.usb0, et le
// fichier monté sur functions/mass_storage.disk0/lun.0/file.
Usb usb_lire(const char *gadget, const char *udc);
// « état<TAB>ip<TAB>nom » écrit par le serveur (service/rigel/distance.go).
Distance distance_lire(const char *chemin);
// Demande au serveur d'oublier l'appareil `id` : un fichier vide à son nom
// dans `dossier`, traité en moins d'une seconde. Faux si l'id est malformé.
bool appareil_oublier(const char *dossier, const std::string &id);
// Ligne de la sonde : « ip<TAB>dhcp<TAB>bonjour<TAB>modèle<TAB>nom<TAB>système ».
// Rend le nom affiché et le système (5e et 6e champs) ; faux s'ils manquent
// (ancien serveur à 4 champs, ou rien de sûr).
bool hote_depuis(const std::string &contenu, std::string &nom, std::string &systeme);
// Demande d'accord écrite par le serveur (service/rigel/accord.go) :
// « id<TAB>application<TAB>question<TAB>échéance » (secondes Unix). Faux si la
// ligne est mal formée (identifiant de 1 à 32 signes hexadécimaux).
bool accord_depuis(const std::string &contenu, Accord &a);
// Donnees de page correspondantes. Le nom de la machine n'est donné que si
// le câble USB est reconnu (usb.hote) : le bail DHCP reste après débranchement.
Donnees donnees(const Etat &e);

} // namespace materiel
