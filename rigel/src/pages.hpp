// pages.hpp
// Fabriques des pages de l'interface. Chaque fabrique construit un écran LVGL
// complet à partir des données et réglages courants ; la navigation (app.cpp)
// reconstruit la page quand une donnée ou la langue change.
#pragma once
#include "lvgl.h"

lv_obj_t *page_accueil();
lv_obj_t *page_agent();
lv_obj_t *page_associer();
lv_obj_t *page_reglages();
lv_obj_t *page_wifi();
lv_obj_t *page_veille();
lv_obj_t *page_plus();
lv_obj_t *page_langue();
lv_obj_t *page_langue_milieu();
lv_obj_t *page_langue_fin();
lv_obj_t *page_maj();
lv_obj_t *page_ecran();
lv_obj_t *page_a_propos();
lv_obj_t *page_basculer();
lv_obj_t *page_reinitialiser();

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
	// true dans les rendus : montre aussi les fonctions dessinées mais pas encore
	// branchées (vérification des mises à jour). false sur le boîtier : une ligne
	// qui ne fait rien n'est pas affichée.
	bool demo = true;
};
void donnees_choisir(const Donnees &d);

// Réglages de l'utilisateur, enregistrés sur le boîtier par l'hôte.
struct Reglages {
	int luminosite = 75; // pour cent : 25, 50, 75 ou 100 (kvm_ui accepte 20 à 100, app_config_defaults.hpp)
	int veille = 0;      // 0 = après 1 min, 1 = après 5 min, 2 = jamais
};
void reglages_choisir(const Reglages &r);
// État de la page Réinitialiser : confirmation, script lancé, ou échec.
enum class EtatReinit { AUCUN, EN_COURS, ECHEC };
void reinit_etat(EtatReinit e);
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
	OUVRIR_A_PROPOS,
	OUVRIR_ASSOCIER,
	CHOISIR_LANGUE,
	LUMINOSITE,
	VEILLE,
	REFUSER,
	AUTORISER,
	OUVRIR_BASCULER,  // page de confirmation
	BASCULER_SIPEED,  // confirmé : passer sur l'interface de Sipeed
	OUVRIR_REINIT,    // page de confirmation de la remise à zéro
	REINITIALISER,    // confirmé : lancer reset_to_default.sh de Sipeed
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

// Adresse du code source, encodée dans le QR code de la page À propos.
constexpr const char *URL_SOURCE = "https://github.com/emmgr23/rigel-nanokvm-go-firmware";
// Fiche App Store de KVM Remote (lien court universel), QR de la page Associer.
constexpr const char *URL_APP = "https://apps.apple.com/app/id6825457720";
constexpr const char *VERSION_RIGEL = "0.2.4";
