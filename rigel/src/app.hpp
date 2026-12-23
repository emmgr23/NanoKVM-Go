// app.hpp
// Navigation de l'interface : quelle page est affichée, ce que fait chaque
// toucher et chaque glissement. Indépendant du matériel : le boîtier
// (main_appareil.cpp) et le test de navigation (main.cpp) fournissent l'hôte.
#pragma once
#include "i18n.hpp"
#include "pages.hpp"

enum class Ecran {
	ACCUEIL, ASSOCIER, REGLAGES, // premier niveau, parcouru en glissant
	AGENT,                       // par dessus, quand une demande arrive
	WIFI, ECRAN, PLUS, LANGUE, MAJ, A_PROPOS, BASCULER, REINIT, CALIB, CALIB_VERIF, APPLIS, APPAREILS,
	APPAREIL, ORDINATEUR, USB, SSH, DISTANCE, // sous-pages
	PIN, // code du boîtier, avant toute page autre que l'accueil (Q8)
	IA, MEMOIRE, // pages IA et Mémoire des Réglages (03/12)
	DEMARRAGE, // écran Orion puis Rigel au lancement (19/12)
	WIFI_AP,   // réglage du Wi-Fi depuis un téléphone (19/12)
	WIFI_RESEAUX, WIFI_MDP, WIFI_ENREGISTRES, // Wi-Fi choisi sur l'écran du boîtier (23/12)
};
const char *nom_ecran(Ecran e);

// Ce que la navigation demande au matériel.
struct Hote {
	// Enregistre langue et réglages (fichier sur le boîtier, rien en test).
	void (*enregistrer)(Langue langue, const Reglages &r) = nullptr;
	// Applique une luminosité en pour cent (rétroéclairage sur le boîtier).
	void (*luminosite)(int pour_cent) = nullptr;
	// Tourne l'affichage de quarts de tour (0 à 3) depuis la position d'usine.
	void (*orientation)(int quarts) = nullptr;
	// Passe sur l'interface de Sipeed jusqu'au prochain redémarrage (boîtier :
	// marque dans /run puis sortie, le garde-fou fait le reste).
	void (*basculer_sipeed)() = nullptr;
	// Lance la remise à zéro de Sipeed (boîtier : reset_to_default.sh, détaché).
	// Vrai si le script a démarré.
	bool (*reinitialiser)() = nullptr;
	// Wi-Fi depuis un téléphone (19/12) : le boîtier ouvre son propre point
	// d'accès (nom et mot de passe rendus), le téléphone s'y connecte puis
	// choisit le réseau sur la page web du serveur. Fermer : point d'accès
	// coupé, retour au réseau enregistré.
	bool (*wifi_ap_ouvrir)(std::string &ssid, std::string &mdp) = nullptr;
	void (*wifi_ap_fermer)() = nullptr;
	// Wi-Fi choisi sur l'écran (23/12). Recherche lancée sans attendre ;
	// lecture : -1 en cours, 0 liste rendue, 1 échec. Connexion lancée sans
	// attendre ; lecture : -1 en cours, 0 connecté, 1 échec (l'hôte remet
	// alors le réseau d'avant).
	void (*wifi_scan_lancer)() = nullptr;
	int (*wifi_scan_lire)(std::vector<ReseauWifi> &liste) = nullptr;
	void (*wifi_connecter)(const std::string &ssid, const std::string &mdp) = nullptr;
	int (*wifi_connexion_lire)() = nullptr;
	// Réseaux enregistrés : lecture lancée sans attendre, puis -1 en cours,
	// 0 liste rendue, 1 échec ; oublier relance la lecture une fois fait.
	void (*wifi_enregistres_lancer)() = nullptr;
	int (*wifi_enregistres_lire)(std::vector<std::string> &liste) = nullptr;
	void (*wifi_oublier)(const std::string &ssid) = nullptr;
	// Valeurs brutes de la dalle tactile au dernier appui (avant correction).
	bool (*toucher_brut)(int32_t &x, int32_t &y) = nullptr;
	// Correction du toucher : 0 = suspendre (valeurs brutes), 1 = essayer la
	// grille donnée, 2 = enregistrer la grille en cours, 3 = abandonner (revenir
	// à la correction enregistrée). ax, ay : positions brutes de la grille
	// (croissantes) ; dx, dy : écarts [i x 3 + j], i sur x brut, j sur y brut.
	void (*correction)(int action, const float *ax, const float *ay, const float *dx, const float *dy) = nullptr;
	// Dossier des applications au format de Sipeed (/kvmcomm/apps sur le
	// boîtier) ; nullptr en test : la page montre la liste de démonstration.
	const char *applis_racine = nullptr;
	// Lance une application en plein écran et rend la main à sa sortie (boîtier).
	void (*lancer_appli)(const Appli &a) = nullptr;
	// Fuseau horaire : lit le mode et le fuseau en cours ; écrit le mode
	// (le serveur du boîtier applique le mode automatique).
	void (*fuseau_lire)(bool &automatique, std::string &zone) = nullptr;
	void (*fuseau_mode)(bool automatique) = nullptr;
	// Appairage : tire un code à usage unique (le serveur le vérifie dans
	// /run/rigel/appairage), rend aussi l'empreinte du certificat et l'heure
	// d'expiration (secondes Unix) ; false si impossible. fermer l'efface.
	bool (*appairage_ouvrir)(std::string &code, std::string &empreinte, long long &expire) = nullptr;
	void (*appairage_fermer)() = nullptr;
	// Appareils associés : lecture de la liste, oubli d'un appareil (vrai si
	// la fiche est effacée). nullptr en test : liste de démonstration.
	bool (*appareils_lire)(std::vector<Appareil> &liste) = nullptr;
	bool (*appareil_oublier)(const std::string &id) = nullptr;
	// Demande au serveur d'installer la mise à jour publiée.
	bool (*maj_installer)() = nullptr;
	// Réponse à une demande d'accord d'une application (boîtier : fichier
	// /run/rigel/accord/reponse lu par le serveur).
	void (*accord_repondre)(const std::string &id, bool oui) = nullptr;
	// Code du boîtier (Q8, réglé depuis la page web) : chaîne vide = aucun.
	// Boîtier : /etc/kvm/rigel_pin.
	std::string (*pin_lire)() = nullptr;
	// Demande au serveur pour l'IA (« confiance=lecture », « mcp=0 »,
	// « memfab=1 ») : /run/rigel/ia_demande sur le boîtier.
	void (*ia_demander)(const std::string &ligne) = nullptr;
	// Glissements animés entre pages (boîtier) ou instantanés (test).
	bool animations = true;
};

void app_demarrer(const Hote &h);
// À appeler régulièrement (chaque tour de boucle) : met en veille après le
// délai choisi sans toucher, et rafraîchit l'heure une fois par minute.
void app_tic();
// Nouvelles données (IP, réseau, machine) : la page affichée est reconstruite
// si elles ont changé.
void app_donnees(const Donnees &d);
// État du système (économiseur « Système ») : redessine la veille si elle le montre.
void app_systeme(const Systeme &s);
Ecran app_ecran();
// Demande d'accord arrivée : l'écran se réveille et la montre (écran Agent).
void app_accord(const Accord &a);
// Une application demande à s'ouvrir en plein écran (QR code) : lancée comme
// depuis la page Apps, si elle est installée ; faux sinon.
bool app_lancer(const std::string &dossier);
// Réglages changés hors de l'écran (page web, /var/lib/rigel/rigel.conf) :
// appliqués et la page reconstruite ; rien si rien n'a changé.
void app_reglages_externes(Langue l, const Reglages &r);
// Alerte levée par le serveur (/run/rigel/alerte) : l'écran se réveille et
// l'accueil la montre 8 s.
void app_alerte(const std::string &type, const std::string &detail);
// Activité de l'IA (/run/rigel/ia_activite), relue toutes les 300 ms.
void app_ia(const std::string &texte, long long instant);
// État de l'IA et de Memory Fabric (/run/rigel/ia_etat), relu chaque seconde.
void app_etat_ia(const EtatIA &e);
