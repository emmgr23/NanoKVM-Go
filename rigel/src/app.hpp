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
	WIFI, ECRAN, PLUS, LANGUE, MAJ, A_PROPOS, BASCULER, REINIT, // sous-pages
	VEILLE,
};
const char *nom_ecran(Ecran e);

// Ce que la navigation demande au matériel.
struct Hote {
	// Enregistre langue et réglages (fichier sur le boîtier, rien en test).
	void (*enregistrer)(Langue langue, const Reglages &r) = nullptr;
	// Applique une luminosité en pour cent (rétroéclairage sur le boîtier).
	void (*luminosite)(int pour_cent) = nullptr;
	// Passe sur l'interface de Sipeed jusqu'au prochain redémarrage (boîtier :
	// marque dans /run puis sortie, le garde-fou fait le reste).
	void (*basculer_sipeed)() = nullptr;
	// Lance la remise à zéro de Sipeed (boîtier : reset_to_default.sh, détaché).
	// Vrai si le script a démarré.
	bool (*reinitialiser)() = nullptr;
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
Ecran app_ecran();
