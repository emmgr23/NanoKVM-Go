// app.cpp
// Navigation : trois pages au premier niveau (Accueil, Associer, Réglages)
// parcourues en glissant à gauche ou à droite ; des sous-pages ouvertes par
// un toucher et refermées par le chevron ou un glissement vers la droite ;
// la veille après le délai choisi sans toucher.
#include "app.hpp"

#include <cstring>

namespace {

Hote g_hote;
Ecran g_ecran = Ecran::ACCUEIL;
// Pile des écrans ouverts sous la page courante (retour). 8 niveaux : la plus
// longue chaîne actuelle est Réglages, Plus, Langue (3).
Ecran g_pile[8];
int g_profondeur = 0;
// Page de premier niveau à laquelle on revient après la veille.
Ecran g_dernier_niveau1 = Ecran::ACCUEIL;
// Luminosité appliquée avant la veille, pour la rétablir au réveil.
bool g_en_veille = false;
// Minute affichée (pour rafraîchir l'heure à chaque changement de minute).
char g_minute[8] = "";

const Ecran NIVEAU1[3] = { Ecran::ACCUEIL, Ecran::ASSOCIER, Ecran::REGLAGES };

int index_niveau1(Ecran e)
{
	for (int i = 0; i < 3; ++i)
		if (NIVEAU1[i] == e)
			return i;
	return -1;
}

lv_obj_t *fabriquer(Ecran e)
{
	switch (e) {
	case Ecran::ACCUEIL: return page_accueil();
	case Ecran::ASSOCIER: return page_associer();
	case Ecran::REGLAGES: return page_reglages();
	case Ecran::AGENT: return page_agent();
	case Ecran::WIFI: return page_wifi();
	case Ecran::ECRAN: return page_ecran();
	case Ecran::PLUS: return page_plus();
	case Ecran::LANGUE: return page_langue();
	case Ecran::MAJ: return page_maj();
	case Ecran::A_PROPOS: return page_a_propos();
	case Ecran::VEILLE: return page_veille();
	case Ecran::BASCULER: return page_basculer();
	case Ecran::REINIT: return page_reinitialiser();
	}
	return page_accueil();
}

void sur_geste(lv_event_t *e);

// Affiche l'écran `e`. `sens` : +1 la nouvelle page arrive par la droite
// (on avance), -1 par la gauche (on revient), 0 sans glissement (fondu court).
void afficher(Ecran e, int sens)
{
	g_ecran = e;
	if (index_niveau1(e) >= 0)
		g_dernier_niveau1 = e;
	lv_obj_t *s = fabriquer(e);
	lv_obj_add_event_cb(s, sur_geste, LV_EVENT_GESTURE, nullptr);
	std::strcpy(g_minute, heure_texte());
	lv_screen_load_anim_t anim = LV_SCR_LOAD_ANIM_NONE;
	// 180 ms : assez pour que l'œil suive d'où vient la page, assez court
	// pour ne jamais faire attendre (l'animation d'iOS dure environ 350 ms
	// sur un écran 3 fois plus large).
	uint32_t duree = 0;
	if (g_hote.animations) {
		if (sens > 0)
			anim = LV_SCR_LOAD_ANIM_MOVE_LEFT;
		else if (sens < 0)
			anim = LV_SCR_LOAD_ANIM_MOVE_RIGHT;
		else
			anim = LV_SCR_LOAD_ANIM_FADE_IN;
		duree = sens ? 180 : 120;
	}
	lv_screen_load_anim(s, anim, duree, 0, true);
}

void ouvrir(Ecran e)
{
	if (g_profondeur < 8)
		g_pile[g_profondeur++] = g_ecran;
	afficher(e, +1);
}

void retour()
{
	if (g_profondeur == 0)
		return;
	afficher(g_pile[--g_profondeur], -1);
}

void enregistrer()
{
	if (g_hote.enregistrer)
		g_hote.enregistrer(langue_actuelle(), reglages());
}

void veille()
{
	if (g_en_veille)
		return;
	g_en_veille = true;
	g_profondeur = 0;
	afficher(Ecran::VEILLE, 0);
	// En veille, le rétroéclairage descend au minimum permis par kvm_ui (20 %).
	if (g_hote.luminosite)
		g_hote.luminosite(20);
}

void reveil()
{
	g_en_veille = false;
	if (g_hote.luminosite)
		g_hote.luminosite(reglages().luminosite);
	afficher(g_dernier_niveau1, 0);
}

// Action différée : la page qui a reçu le toucher est détruite par le
// changement d'écran ; on ne la détruit pas pendant son propre événement.
struct Demande {
	Action a;
	int arg;
};

void executer(void *p)
{
	const auto d = *static_cast<Demande *>(p);
	lv_free(p);
	switch (d.a) {
	case Action::RETOUR: retour(); break;
	case Action::REVEIL: reveil(); break;
	case Action::OUVRIR_WIFI: ouvrir(Ecran::WIFI); break;
	case Action::OUVRIR_ECRAN: ouvrir(Ecran::ECRAN); break;
	case Action::OUVRIR_PLUS: ouvrir(Ecran::PLUS); break;
	case Action::OUVRIR_LANGUE: ouvrir(Ecran::LANGUE); break;
	case Action::OUVRIR_MAJ: ouvrir(Ecran::MAJ); break;
	case Action::OUVRIR_A_PROPOS: ouvrir(Ecran::A_PROPOS); break;
	case Action::OUVRIR_ASSOCIER:
		// Associer est une page de premier niveau : on y glisse, sans pile.
		g_profondeur = 0;
		afficher(Ecran::ASSOCIER, +1);
		break;
	case Action::CHOISIR_LANGUE:
		if (d.arg >= 0 && d.arg < NB_LANGUES && static_cast<Langue>(d.arg) != langue_actuelle()) {
			langue_choisir(static_cast<Langue>(d.arg));
			enregistrer();
			// La page se reconstruit dans la nouvelle langue, sans glissement :
			// on reste au même endroit, seuls les mots changent.
			afficher(Ecran::LANGUE, 0);
		}
		break;
	case Action::LUMINOSITE: {
		Reglages r = reglages();
		r.luminosite = d.arg;
		reglages_choisir(r);
		if (g_hote.luminosite)
			g_hote.luminosite(d.arg);
		enregistrer();
		// La page se reconstruit pour montrer le cran choisi.
		afficher(Ecran::ECRAN, 0);
		break;
	}
	case Action::VEILLE: {
		Reglages r = reglages();
		r.veille = d.arg;
		reglages_choisir(r);
		enregistrer();
		afficher(Ecran::ECRAN, 0);
		break;
	}
	case Action::OUVRIR_BASCULER: ouvrir(Ecran::BASCULER); break;
	case Action::BASCULER_SIPEED:
		if (g_hote.basculer_sipeed)
			g_hote.basculer_sipeed();
		break;
	case Action::OUVRIR_REINIT:
		reinit_etat(EtatReinit::AUCUN);
		ouvrir(Ecran::REINIT);
		break;
	case Action::REINITIALISER:
		reinit_etat(g_hote.reinitialiser && g_hote.reinitialiser() ? EtatReinit::EN_COURS : EtatReinit::ECHEC);
		afficher(Ecran::REINIT, 0);
		break;
	case Action::REFUSER:
	case Action::AUTORISER:
		// Pas encore de demandes réelles : on referme l'écran Agent.
		g_profondeur = 0;
		afficher(g_dernier_niveau1, 0);
		break;
	}
}

void actionner(Action a, int arg)
{
	auto *p = static_cast<Demande *>(lv_malloc(sizeof(Demande)));
	*p = Demande { a, arg };
	lv_async_call(executer, p);
}

void geste_differe(void *p)
{
	const auto dir = static_cast<lv_dir_t>(reinterpret_cast<intptr_t>(p));
	if (g_ecran == Ecran::VEILLE) {
		reveil();
		return;
	}
	const int i = index_niveau1(g_ecran);
	if (i >= 0) {
		// Premier niveau : gauche = page suivante, droite = précédente.
		// Aux extrémités, rien (pas de boucle : on sait où sont les bords).
		if (dir == LV_DIR_LEFT && i < 2)
			afficher(NIVEAU1[i + 1], +1);
		else if (dir == LV_DIR_RIGHT && i > 0)
			afficher(NIVEAU1[i - 1], -1);
	} else if (dir == LV_DIR_RIGHT) {
		// Sous-page : glisser vers la droite revient, comme sur iPhone.
		retour();
	}
}

void sur_geste(lv_event_t *e)
{
	(void)e;
	lv_indev_t *in = lv_indev_active();
	if (!in)
		return;
	const lv_dir_t dir = lv_indev_get_gesture_dir(in);
	// Le geste ne doit pas aussi produire un clic sur ce qui est sous le doigt.
	lv_indev_wait_release(in);
	lv_async_call(geste_differe, reinterpret_cast<void *>(static_cast<intptr_t>(dir)));
}

} // namespace

const char *nom_ecran(Ecran e)
{
	switch (e) {
	case Ecran::ACCUEIL: return "accueil";
	case Ecran::ASSOCIER: return "associer";
	case Ecran::REGLAGES: return "reglages";
	case Ecran::AGENT: return "agent";
	case Ecran::WIFI: return "wifi";
	case Ecran::ECRAN: return "ecran";
	case Ecran::PLUS: return "plus";
	case Ecran::LANGUE: return "langue";
	case Ecran::MAJ: return "maj";
	case Ecran::A_PROPOS: return "a_propos";
	case Ecran::VEILLE: return "veille";
	case Ecran::BASCULER: return "basculer";
	case Ecran::REINIT: return "reinit";
	}
	return "?";
}

void app_demarrer(const Hote &h)
{
	g_hote = h;
	actions_brancher(actionner);
	if (g_hote.luminosite)
		g_hote.luminosite(reglages().luminosite);
	g_profondeur = 0;
	g_en_veille = false;
	afficher(Ecran::ACCUEIL, 0);
}

void app_tic()
{
	// Veille : 1 min, 5 min, ou jamais.
	static const uint32_t DELAIS_MS[3] = { 60u * 1000u, 5u * 60u * 1000u, 0u };
	const uint32_t delai = DELAIS_MS[reglages().veille];
	if (!g_en_veille && delai && lv_display_get_inactive_time(nullptr) > delai)
		veille();
	// Heure : on reconstruit la page quand la minute change, seulement sur les
	// pages qui l'affichent, et jamais pendant qu'un doigt est posé.
	const bool montre_heure = g_ecran == Ecran::ACCUEIL || g_ecran == Ecran::ASSOCIER ||
				  g_ecran == Ecran::REGLAGES || g_ecran == Ecran::AGENT || g_ecran == Ecran::VEILLE;
	if (montre_heure && std::strcmp(g_minute, heure_texte()) != 0 &&
	    lv_display_get_inactive_time(nullptr) > 1000)
		afficher(g_ecran, 0);
}

void app_donnees(const Donnees &d)
{
	donnees_choisir(d);
	// Pas de reconstruction pendant un toucher ni sur les pages qui n'en
	// montrent pas ; l'appelant ne transmet que des données qui ont changé.
	if (g_ecran == Ecran::LANGUE || g_ecran == Ecran::ECRAN)
		return;
	if (lv_display_get_inactive_time(nullptr) > 1000)
		afficher(g_ecran, 0);
}

Ecran app_ecran() { return g_ecran; }
