// pages.hpp
// Fabriques des pages de l'interface. Chaque fabrique construit un écran LVGL
// complet à partir des données et réglages courants ; la navigation (app.cpp)
// reconstruit la page quand une donnée ou la langue change.
#pragma once
#include "lvgl.h"
#include "applis.hpp"

#include <string>
#include <vector>

lv_obj_t *page_accueil();
lv_obj_t *page_agent();
lv_obj_t *page_associer();
lv_obj_t *page_reglages();
lv_obj_t *page_wifi();
lv_obj_t *page_wifi_ap();
lv_obj_t *page_wifi_reseaux();
lv_obj_t *page_wifi_mdp();
lv_obj_t *page_wifi_enregistres();
lv_obj_t *page_plus();
lv_obj_t *page_applis();
lv_obj_t *page_appareils();
lv_obj_t *page_appareil();
lv_obj_t *page_ordinateur();
lv_obj_t *page_usb();
lv_obj_t *page_ssh();
lv_obj_t *page_distance();
// Confirmation « Quitter l'application ? » et rectangles de ses deux boutons.
lv_obj_t *page_appli_quitter();
void appli_quitter_boutons(lv_area_t &annuler, lv_area_t &quitter);
lv_obj_t *page_langue();
lv_obj_t *page_langue_milieu();
lv_obj_t *page_langue_fin();
lv_obj_t *page_maj();
lv_obj_t *page_ecran();
lv_obj_t *page_a_propos();
lv_obj_t *page_basculer();
lv_obj_t *page_reinitialiser();
lv_obj_t *page_calibrer();
lv_obj_t *page_calib_verif();

// Étalonnage du toucher : grille de 3 x 3 croix en paysage d'usine (284 x 240),
// à 24 px des bords (hors des coins arrondis de la vitre, rayon d'environ
// 19 px estimé sur la photo de la mire), et au centre.
constexpr int32_t CALIB_X[3] = { 24, 142, 259 };
constexpr int32_t CALIB_Y[3] = { 24, 120, 215 };
struct EtatCalib {
	int cible = 0;  // 0 à 8, ligne x 3 + colonne
	int appuis = 0; // 0 à 2 sur la croix en cours
	bool point = false;
	int32_t px = 0, py = 0; // dernier appui de la vérification (coordonnées LVGL)
};
void calib_etat(const EtatCalib &e);

// Données affichées. Sur le boîtier, fournies par donnees_appareil.cpp ;
// dans l'outil de rendu, trois jeux (normal, long, vide).
// nullptr ou "" = inconnu : la page affiche l'état « pas encore là ».
struct Donnees {
	const char *systeme;   // « macOS 27 »
	const char *machine;   // nom de la machine pilotée ; vide = aucun ordinateur connu
	const char *ip;        // adresse IP du boîtier, IPv4, 15 caractères au plus ; vide = hors réseau
	const char *commande;  // commande demandée par l'IA
	const char *ssid;      // nom du Wi-Fi, 32 octets au plus (norme 802.11)
	const char *appareil;  // appareil connecté ; nullptr = nom traduit d'exemple ; "" = aucun
	// Qualité du Wi-Fi, 1 faible à 4 excellente (0 inconnue), et bande en GHz.
	int wifi_niveau = 0, wifi_ghz = 0;
	// true dans les rendus : montre aussi les fonctions dessinées mais pas encore
	// branchées (vérification des mises à jour). false sur le boîtier : une ligne
	// qui ne fait rien n'est pas affichée.
	bool demo = true;
};
void donnees_choisir(const Donnees &d);
const Donnees &donnees_actuelles();
// Demande d'accord d'une application (service/rigel/accord.go) : affichée par
// l'écran Agent, réponse Autoriser ou Refuser. actif faux : aucune demande.
struct Accord {
	std::string id, appli, question;
	long long expire = 0; // secondes Unix ; refus automatique ensuite
	bool actif = false;
};
void accord_choisir(const Accord &a);
const Accord &accord();
// Entrée HDMI (puce LT7911 du boîtier) : un signal et sa définition. Avec un
// signal mais sans nom de machine, l'accueil montre « Ordinateur » et la
// définition au lieu de « Aucun ordinateur ».
struct Hdmi {
	bool signal = false;
	int largeur = 0, hauteur = 0, ips = 0;
	bool operator==(const Hdmi &) const = default;
};
void hdmi_choisir(const Hdmi &h);
// Gadget USB du boîtier (/sys/kernel/config/usb_gadget/g0) : ordinateur relié
// (UDC « configured »), fonctions activées, image montée.
struct Usb {
	bool lu = false;   // gadget lisible
	bool hote = false; // un ordinateur a configuré le gadget
	bool reseau = false, disque = false, son = false;
	std::string image; // fichier monté sur le disque 0, sans le dossier
	bool operator==(const Usb &) const = default;
};
void usb_choisir(const Usb &u);
// SSH : service ssh actif ou non ; lu = l'état a pu être lu.
void ssh_choisir(bool actif, bool lu);
// Tailscale (écrit par le serveur) : état de tailscaled, adresse, nom.
// NetBird has a file of its own with the same three fields.
struct Distance {
	std::string etat, ip, nom;
	bool operator==(const Distance &) const = default;
};
void distance_choisir(const Distance &tailscale, const Distance &netbird = {});

// Remote access VPNs the screen shows: Tailscale and NetBird when in use,
// Tailscale alone ("not set up") when neither is. A Tailscale that was never
// logged in is not in use next to NetBird.
struct Acces {
	const char *nom;
	const Distance *d;
};
inline int acces_distants(const Distance &tailscale, const Distance &netbird, Acces (&liste)[2])
{
	const bool nb = !netbird.etat.empty();
	const std::string &e = tailscale.etat;
	const bool sans_compte = e == "NeedsLogin" || e == "NeedsMachineAuth" || e == "NoState";
	const bool ts = !e.empty() && !(nb && sans_compte);
	int n = 0;
	if (ts || !nb)
		liste[n++] = { "Tailscale", &tailscale };
	if (nb)
		liste[n++] = { "NetBird", &netbird };
	return n;
}
// Home row and settings tile: the connected VPN, Tailscale first.
inline Acces acces_principal(const Distance &tailscale, const Distance &netbird)
{
	Acces liste[2];
	const int n = acces_distants(tailscale, netbird, liste);
	for (int i = 0; i < n; ++i)
		if (liste[i].d->etat == "Running")
			return liste[i];
	return liste[0];
}
// Applications montrées par la page Apps (liste de /kvmcomm/apps, ou démonstration).
void applis_choisir(const std::vector<Appli> &a);

// Appareil associé par le QR code (KVM Remote) : fiche gardée par le serveur.
struct Appareil {
	std::string id;   // identifiant de la fiche (serveur)
	std::string nom;  // « iPhone », « iPad », nom du Mac
	std::string type; // « iphone », « ipad », « mac » : choisit l'icône
	long long associe = 0; // secondes Unix
	long long vu = 0;      // dernier signal, secondes Unix (0 : jamais)
	bool en_ligne = false; // signal de moins de 150 s
	bool operator==(const Appareil &) const = default;
};
// Liste montrée par l'accueil et la page Appareils, et « maintenant » pour
// écrire « il y a 3 h » (fixé dans les rendus, pour des images stables).
void appareils_choisir(const std::vector<Appareil> &a, long long maintenant);
const std::vector<Appareil> &appareils();
// Rang de l'appareil ouvert par la page de détail.
void appareil_ouvrir(int rang);
int appareil_ouvert();
long long appareils_maintenant();
const std::vector<Appli> &applis();
// Fuseau horaire montré par la page Écran : mode et nom (Europe/Lisbon).
void fuseau_afficher(bool automatique, const std::string &zone);
// Page À propos : modèle du boîtier (« NanoKVM Go+ ») et version du système
// de Sipeed (/boot/ver, « v1.0.10 ») ; vides : « - ».
void boitier_afficher(const std::string &modele, const std::string &systeme);
// Numéro du build de Rigel (« 24 · a1b2c3d ») ; vide : ligne masquée.
void build_afficher(const std::string &build);
void orion_afficher(const std::string &orion);
// Mise à jour de Rigel disponible (« 0.3.1 ») ; vide : aucune. Montrée par une
// pastille dans la barre d'état et, une fois par version, par une notification
// en haut de l'accueil.
void maj_disponible(const std::string &version);
// Page Mises à jour : version installée, taille du paquet publié (octets),
// vérification impossible (pas de réseau), état d'une installation demandée.
enum class MajEtat { AUCUN, EN_COURS, ECHEC };
void maj_infos(const std::string &courante, long long taille, bool hors_ligne, MajEtat etat);
void maj_etat_choisir(MajEtat etat);
const std::string &maj_version();
// La notification de l'accueil a été vue (fermée, touchée ou expirée).
void maj_annoncee();
// Appareil tout juste associé par le QR (01/12, demande d'Emm) : carte
// « iPhone est associé » sur l'accueil pendant 5 s.
void annonce_associe(const std::string &nom);
// Alerte du boîtier (02/12) : carte ambre de 8 s sur l'accueil ; type vide
// pour l'effacer.
void annonce_alerte(const std::string &type, const std::string &detail);
// Dernier geste de l'IA sur le Mac et son instant (secondes Unix) : bandeau
// en bas de l'accueil pendant 15 s.
void ia_activite_choisir(const std::string &texte, long long instant);
// Saisie du code du boîtier : chiffres tapés, longueur attendue (4 à 8), et
// message (0 rien, 1 code faux, 2 trop d'essais : attendre).
void pin_etat(const std::string &saisie, int longueur, int message, int attente_s);
lv_obj_t *page_pin();
// État de l'IA et de Memory Fabric, écrit par le serveur dans
// /run/rigel/ia_etat (service/rigel/ia_ecran.go).
struct EtatIA {
	bool lu = false, mcp = false, memfab = false;
	std::string confiance = "approuve";
	std::string derniere;           // dernier geste de l'IA
	long long derniere_t = 0;       // son instant (secondes Unix)
	long long memfab_octets = -1;   // taille de /var/lib/memfab
	long long memfab_derniere = 0;  // dernière écriture de la mémoire
};
void ia_etat_choisir(const EtatIA &e);
lv_obj_t *page_ia();
lv_obj_t *page_memoire();
// Écran de démarrage : logo et version d'Orion, puis Rigel et sa version (19/12).
lv_obj_t *page_demarrage();
bool maj_a_annoncer();
// Page Écran : fait défiler sa zone tout en bas (après un choix de fuseau).
void ecran_defiler_bas();
// Défilement de la page Écran, gardé quand elle se reconstruit.
int32_t ecran_defilement();
void ecran_defiler(int32_t y);
// Page KVM Remote : code d'appairage en cours (vide : QR de l'App Store).
void associer_choisir(const std::string &code, const std::string &empreinte);

// Réglages de l'utilisateur, enregistrés sur le boîtier par l'hôte.
struct Reglages {
	int luminosite = 75; // pour cent : 25, 50, 75 ou 100 (kvm_ui accepte 20 à 100, app_config_defaults.hpp)
	int veille = 0;      // 0 = après 1 min, 1 = après 5 min, 2 = jamais
	// Quart de tours depuis la position d'usine (paysage de Sipeed) : 0, 1,
	// 2 ou 3, soit 0°, 90°, 180° et 270°. 1 et 3 : portrait 240 x 270.
	int orientation = 0;
	// Thème (theme::Theme : 0 sombre, 1 clair, 2 cyberpunk, 3 néon) et
	// disposition de l'accueil (0 complet, 1 horloge, 2 tableau de bord,
	// 3 auto), demandes d'Emm le 01/12. La clé garde son nom d'origine.
	// Cyberpunk par défaut (2), demande d'Emm le 02/12, comme l'interface web.
	int theme = 2;
	int economiseur = 0;
	// Public mode, set on the web page. Has no effect without a screen code.
	bool publique = false;
};
void reglages_choisir(const Reglages &r);
// État du boîtier pour l'accueil « Tableau de bord » ; -1 : illisible.
struct Systeme {
	int temperature = -1; // degrés Celsius
	int processeur = -1;  // pour cent, sur les 5 dernières secondes
	long long memoire_utilisee_ko = -1, memoire_totale_ko = -1;
	long long allume_s = -1;
	bool operator==(const Systeme &) const = default;
};
void systeme_choisir(const Systeme &s);
// Disposition de l'accueil montrée maintenant (0 complet, 1 horloge, 2 tableau
// de bord) : le réglage, ou en Auto une toutes les 10 s après 30 s sans toucher.
int accueil_vue();
// Public mode. SANS: switched off, or no code set: the pages are as they are
// without it. FERME: the code was not entered: the home screen and an approval
// show no name, address or text. OUVERT: the code was entered: everything is
// shown, and the home screen has a lock button.
enum class Verrou { SANS, FERME, OUVERT };
void verrou_choisir(Verrou v);
// Veille : l'accueil reste affiché, éclairage baissé ; un toucher réveille.
void veille_active(bool v);
// État de la page Réinitialiser : confirmation, script lancé, ou échec.
enum class EtatReinit { AUCUN, EN_COURS, ECHEC };
void reinit_etat(EtatReinit e);
// Point d'accès du boîtier : nom et mot de passe (vides si l'ouverture a
// échoué), étape affichée.
void wifi_ap_choisir(const std::string &ssid, const std::string &mdp);
void wifi_ap_etape(int etape);
// Wi-Fi choisi sur l'écran du boîtier (23/12, à la place du réglage par
// téléphone) : réseaux trouvés, puis mot de passe tapé sur un clavier.
struct ReseauWifi {
	std::string ssid;
	int signal = 0;     // dBm
	int ghz = 0;        // 2, 5 ou 6 ; 0 inconnu
	bool ouvert = false; // sans mot de passe
	bool enregistre = false; // déjà enregistré sur le boîtier
};
// etat : 0 recherche en cours, 1 liste prête, 2 recherche échouée.
void wifi_reseaux_choisir(const std::vector<ReseauWifi> &l, int etat);
const std::vector<ReseauWifi> &wifi_reseaux();
// Réseaux enregistrés (23/12) : noms, état (0 lecture en cours, 1 liste,
// 2 échec) et rang de la ligne qui demande « Oublier ? » (-1 aucune).
void wifi_enregistres_choisir(const std::vector<std::string> &l, int etat, int confirmer);
const std::vector<std::string> &wifi_enregistres();
// Saisie au pavé de téléphone (23/12) : texte validé, signes de la touche
// ouverte en grandes cases (vide si aucune ; indice ne sert plus), page (0 lettres, 1 symboles), majuscule (0 non, 1 pour
// la lettre suivante, 2 verrouillée), connexion (0 rien, 1 en cours,
// 2 échouée, 3 mot de passe trop court).
struct SaisieAffichee {
	std::string ssid, texte, attente;
	int indice = 0, page = 0, maj = 0, connexion = 0;
};
void wifi_saisie_choisir(const SaisieAffichee &a);
// Touches du pavé : 4 colonnes sur 4 rangées, rang = rangée x 4 + colonne.
// Lettres de la touche dans la page (chaîne vide pour une touche de
// fonction ou absente), en majuscules si demandé.
std::string pave_lettres(int page, int rang, bool majuscules);
// Rang des touches de fonction.
constexpr int PAVE_EFFACER = 3, PAVE_MAJ = 7, PAVE_PAGE = 11, PAVE_OK = 15;
const Reglages &reglages();

// Ce que l'utilisateur peut déclencher en touchant l'écran. Les pages ne
// décident rien : elles appellent l'actionneur branché par app.cpp, avec un
// argument (langue choisie, luminosité, délai de veille).
enum class Action : int {
	RETOUR,
	REVEIL,
	OUVRIR_WIFI,
	OUVRIR_ECRAN,
	OUVRIR_PLUS,
	OUVRIR_LANGUE,
	OUVRIR_MAJ,
	INSTALLER_MAJ,
	OUVRIR_A_PROPOS,
	OUVRIR_ASSOCIER,
	CHOISIR_LANGUE,
	LUMINOSITE,
	VEILLE,
	ECONOMISEUR,      // arg = disposition de l'accueil (0 à 3)
	THEME,            // arg = thème (0 à 3)
	REFUSER,
	AUTORISER,
	OUVRIR_BASCULER,  // page de confirmation
	BASCULER_SIPEED,  // confirmé : passer sur l'interface de Sipeed
	OUVRIR_REINIT,    // page de confirmation de la remise à zéro
	REINITIALISER,    // confirmé : lancer reset_to_default.sh de Sipeed
	ORIENTATION,      // arg = quarts de tour (0 à 3)
	OUVRIR_CALIB,     // étalonnage du toucher
	CALIB_RECOMMENCER,
	CALIB_ENREGISTRER,
	OUVRIR_APPLIS,    // liste des applications
	LANCER_APPLI,     // arg = rang dans la liste
	FUSEAU,           // arg 0 = automatique, 1 = manuel
	OUVRIR_APPAREILS, // liste des appareils associés
	OUVRIR_ORDINATEUR, // entrée HDMI et liaison USB
	OUVRIR_USB,
	OUVRIR_SSH,
	OUVRIR_DISTANCE,
	OUVRIR_APPAREIL,  // arg = rang dans la liste
	OUBLIER_APPAREIL, // confirmé : effacer la fiche de l'appareil ouvert
	OUVRIR_IA,        // page IA (03/12)
	OUVRIR_MEMOIRE,   // page Mémoire (03/12)
	IA_CONFIANCE,     // arg = 0 lecture, 1 demander, 2 autonome
	IA_MCP_COUPER,    // coupe le service MCP
	IA_MEMFAB,        // arg = 1 allumer, 0 couper Memory Fabric
	PIN_CHIFFRE,      // arg = chiffre (0 à 9) du code du boîtier
	OUVRIR_WIFI_AP,   // réglage du Wi-Fi depuis un téléphone (19/12)
	WIFI_AP_ETAPE,    // arg = étape affichée (0 : rejoindre, 1 : choisir)
	PIN_EFFACER,      // efface le dernier chiffre
	DEVERROUILLER,    // public mode: asks for the code, then shows this page in full
	VERROUILLER,      // public mode: locks now
	OUVRIR_WIFI_RESEAUX, // liste des réseaux trouvés (23/12)
	WIFI_RESCANNER,   // relance la recherche
	CHOISIR_RESEAU,   // arg = rang dans la liste
	TOUCHE,           // arg = rang de la touche du pavé (0 à 15)
	TOUCHE_EFFACER,
	CLAVIER_COUCHE,   // arg = page (0 lettres, 1 symboles)
	CLAVIER_MAJ,      // majuscule : suivante, verrouillée, retirée
	CHOISIR_SIGNE,    // arg = rang du signe dans la touche ouverte, 0xFF ferme
	OUVRIR_WIFI_ENREGISTRES,
	WIFI_OUBLIER_DEMANDE, // arg = rang de la ligne, 0xFF annule
	WIFI_OUBLIER,     // arg = rang de la ligne confirmée
	OUVRIR_REGLAGES,  // bouton du menu sur l'accueil (23/12)
	GLISSER,          // arg = direction LVGL d'un glissement lent pris pour un toucher
	WIFI_CONNECTER,
};
using Actionneur = void (*)(Action, int argument);
void actions_brancher(Actionneur a);

// Drapeau posé sur les textes qui ont le droit d'être tronqués (données
// venues de l'extérieur, longueur non bornée par nous).
constexpr lv_obj_flag_t PEUT_TRONQUER = LV_OBJ_FLAG_USER_1;
// Marque les points d'état (6 px) pour que le contrôle de mise en page les
// traite comme des feuilles, au même titre que textes et icônes.
constexpr lv_obj_flag_t EST_POINT = LV_OBJ_FLAG_USER_2;
// Marque les zones tactiles : le test de navigation les retrouve, et le
// contrôle vérifie qu'elles font au moins 32 px de haut.
constexpr lv_obj_flag_t EST_CIBLE = LV_OBJ_FLAG_USER_3;
// Calque posé exprès par-dessus la page (notification) : le contrôle ne
// compte pas ses recouvrements avec ce qui est dessous.
constexpr lv_obj_flag_t EST_CALQUE = LV_OBJ_FLAG_USER_4;

// Adresse du code source, encodée dans le QR code de la page À propos.
constexpr const char *URL_SOURCE = "https://github.com/emmgr23/rigel-nanokvm-go-firmware";
// Fiche App Store de KVM Remote (lien court universel), QR de la page Associer.
constexpr const char *URL_APP = "https://apps.apple.com/app/id6825457720";
constexpr const char *VERSION_RIGEL = "0.3.0";
