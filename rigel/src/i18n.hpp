// i18n.hpp
// Les neuf langues de l'interface : anglais, français, espagnol, chinois simplifié,
// portugais, allemand, russe, ukrainien, japonais. Textes dans i18n/strings.json.
// Une clé par texte affiché ; la langue se change à chaud (`langue_choisir`),
// les pages se reconstruisent avec la nouvelle table.
#pragma once

enum class Langue { EN, FR, ES, ZH, PT, DE, RU, UK, JA };
constexpr int NB_LANGUES = 9;

enum class T {
	// Accueil
	ADRESSE, CONNECTE, CANAL_TEXTE, CANAL_VISION, IPS, NOM_IPHONE,
	// Agent
	AGENT_TITRE, AGENT_ORIGINE, AGENT_RISQUE, REFUSER, AUTORISER, ACCORD_ORIGINE, ACCORD_RISQUE,
	// Associer
	ASSOCIER, ASSOCIER_AIDE, CODE, ASSOCIER_PIED,
	// Réglages
	REGLAGES, T_WIFI, T_USB, T_SSH, T_IA, T_MEMOIRE, T_ECRAN, T_DISTANCE, T_APPS, T_PLUS,
	// Wi-Fi
	WIFI_ACTUEL, WIFI_QUALITE, WIFI_CHANGER, WIFI_IPHONE,
	WIFI_CHOISIR, WIFI_RECHERCHE, WIFI_AUCUN, WIFI_ACTUALISER, WIFI_MDP, WIFI_CONNEXION, WIFI_ECHEC, WIFI_COURT,
	WIFI_ENREGISTRES, WIFI_ENREGISTRE, WIFI_OUBLIER, WIFI_OUBLIER_Q, WIFI_CONNECTE, WIFI_AUCUN_ENREGISTRE,
	// Veille
	MAC_VERROUILLE, TEXTE_PRET,
	// Plus
	PLUS, LANGUE, MISES_A_JOUR, A_PROPOS, NOM_DE_LA_LANGUE,
	// Langue
	LANGUE_PIED,
	// Mises à jour
	VERSION_INSTALLEE, NOUVELLE_VERSION, INSTALLER,
	// Accueil sans ordinateur connu
	AUCUNE_MACHINE, AUCUNE_MACHINE_AIDE,
	// Date : noms séparés par « | » (dimanche en premier), et motif
	// (%W jour de la semaine, %D jour du mois, %M mois)
	JOURS, MOIS, FORMAT_DATE,
	// Associer sur le boîtier (avant le protocole d'association) : QR de
	// l'App Store, puis l'adresse du boîtier à ajouter dans l'app
	APP_INSTALLER, APP_AJOUTER,
	// À propos
	SCANNER_SOURCE, VERSION, LICENCE, MODELE, SYSTEME, MAJ_DISPO, MAJ_COURT, A_JOUR, INSTALLATION, MAJ_ECHEC, MAJ_ECHEC_SIGNATURE, MAJ_ECHEC_ESPACE, MAJ_ECHEC_PAQUET, MAJ_ECHEC_OCCUPE, MAJ_ECHEC_INTERROMPUE, MAJ_HORS_LIGNE, MAJ_SANS_VERIF, UNITE_MO, ORDINATEUR, ECONOMISEUR, ECO_HORLOGE, DISPO_COMPLET, DISPO_TABLEAU, HORS_RESEAU, SIGNAL_HDMI, RECU, DEFINITION, CADENCE, LIAISON_USB, RELIE, NON_RELIE, CLAVIER_SOURIS, ACTIFS, RESEAU_USB, ACTIVE, DESACTIVE, DISQUE_VIRTUEL, IMAGE_MONTEE, SON_USB, ETAT, COMMANDE_SSH, NOM_RESEAU, REGLER_WEB, DECONNECTE, NON_INSTALLE, CONNEXION_REQUISE, ASSOCIE_OK, ECO_ALTERNER, THEME, THEME_SOMBRE, THEME_CLAIR, THEME_NEON, TEMPERATURE, PROCESSEUR, MEMOIRE_VIVE, ALLUME_DEPUIS, DUREE_JH, DUREE_HM, AUCUN,
	// Bascule vers l'interface de Sipeed
	INTERFACE_SIPEED, BASCULER_TITRE, BASCULER_AIDE, BASCULER_VIDEO, ANNULER, BASCULER,
	REINITIALISER, REINIT_TITRE, REINIT_AIDE, REINIT_GARDE, REINIT_EN_COURS, REINIT_ECHEC, ORIENTATION,
	CALIB_TITRE, CALIB_CONSIGNE, CALIB_CABLE, CALIB_CROIX, CALIB_VERIF, CALIB_VERIF_AIDE, RECOMMENCER, ENREGISTRER,
	// Écran
	LUMINOSITE, VEILLE_AUTO, JAMAIS, MIN_1, MIN_5, ENREGISTRE, ECRAN_TITRE,
	// Applications (page Apps)
	APPLIS_VIDE, APPLIS_AIDE, APPLI_QUITTER, QUITTER,
	// Fuseau horaire (page Écran)
	FUSEAU, AUTOMATIQUE, MANUEL, FUSEAU_AIDE, FUSEAU_AIDE_MANUEL,
	// Appairage par QR code
	ASSOCIER_UNIQUE,
	// Appareils associés (30/11)
	APPAREILS, APPAREIL_UN, APPAREILS_N, EN_LIGNE, IL_Y_A_MIN, IL_Y_A_H, IL_Y_A_J, ASSOCIER_APPAREIL,
	APPAREILS_AIDE, ASSOCIE_LE, DERNIERE_CONNEXION, OUBLIER_TITRE, OUBLIER_AIDE, OUBLIER,
	// Numéro du build sur la page À propos (02/12)
	BUILD,
	// Alertes du boîtier sur l'accueil (02/12) et activité de l'IA
	AL_INJOIGNABLE, AL_REVENU, AL_REDEMARRE, AL_BATTERIE, AL_DISQUE, AL_FIGE, AL_INTRUSION, AL_STOCKAGE, AL_KVM_REDEMARRE, AL_APP, AL_JOURNAL, IA_AGIT,
	// Code du boîtier (Q8)
	PIN_TITRE, PIN_FAUX, PIN_ATTENDRE,
	// Pages IA et Mémoire du boîtier (03/12)
	IA_MCP, IA_DERNIERE, IA_CONFIANCE, CONF_LECTURE, CONF_DEMANDER, CONF_AUTONOME, IA_COUPER, IA_WEB, MEM_TAILLE, MEM_DERNIERE, MEM_ACTIVER, MEM_COUPER, IL_Y_A,
	// Réinitialisation par appui maintenu, réglage du Wi-Fi depuis un téléphone (19/12)
	REINIT_MAINTENIR, WIFI_AP_ETAPE1, WIFI_AP_ETAPE1_AIDE, WIFI_AP_ETAPE2, WIFI_AP_ETAPE2_AIDE, WIFI_AP_SUIVANT,
	WIFI_AP_PRECEDENT, WIFI_AP_ECHEC,
	// Alerte « pas de réseau » au démarrage (22/12)
	AL_SANS_WIFI,
	// Qualité du Wi-Fi lue sur le boîtier (22/12)
	WIFI_BON, WIFI_MOYEN, WIFI_FAIBLE,
	NB_TEXTES
};

void langue_choisir(Langue l);
Langue langue_actuelle();
const char *tr(T cle);
// Nom de chaque langue dans sa propre langue, pour la page Langue.
const char *nom_langue(Langue l);

// Heure « HH:MM » et date dans la langue choisie (« samedi 28 novembre »).
// Horloge du système ; horloge_fixer(t) fige l'instant pour les rendus et
// les tests (0 revient à l'horloge réelle).
#include <ctime>
void horloge_fixer(time_t instant);
const char *heure_texte();
const char *date_texte();
