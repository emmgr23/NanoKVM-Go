// app.cpp
// Navigation : trois pages au premier niveau (Accueil, Associer, Réglages)
// parcourues en glissant à gauche ou à droite ; des sous-pages ouvertes par
// un toucher et refermées par le chevron ou un glissement vers la droite ;
// la veille après le délai choisi sans toucher.
#include "app.hpp"
#include "journal.hpp"
#include "theme.hpp"

#include <algorithm>
#include <cstring>
#include <ctime>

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
// Expiration du code d'appairage affiché (secondes Unix, 0 : aucun).
long long g_appair_expire = 0;
// Ouverture de la page KVM Remote : un appareil associé après cet instant
// vient du QR affiché, la page se referme alors seule.
long long g_appair_debut = 0;
// Minute affichée (pour rafraîchir l'heure à chaque changement de minute).
char g_minute[8] = "";

// Deux pages qu'on fait défiler. Associer (le QR code) n'en fait plus partie :
// elle s'ouvre seulement depuis la carte « KVM Remote, Associer » de l'accueil
// (demande d'Emm le 30/11).
constexpr int NB_NIVEAU1 = 2;
const Ecran NIVEAU1[NB_NIVEAU1] = { Ecran::ACCUEIL, Ecran::REGLAGES };

int index_niveau1(Ecran e)
{
	for (int i = 0; i < NB_NIVEAU1; ++i)
		if (NIVEAU1[i] == e)
			return i;
	return -1;
}

uint32_t g_demarrage_ms = 0;
// Point d'accès ouvert par la page Wi-Fi par téléphone, son nom et l'instant
// d'ouverture.
bool g_ap_ouvert = false;
std::string g_ap_ssid;
uint32_t g_ap_debut = 0;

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
	case Ecran::APPLIS: return page_applis();
	case Ecran::APPAREILS: return page_appareils();
	case Ecran::APPAREIL: return page_appareil();
	case Ecran::ORDINATEUR: return page_ordinateur();
	case Ecran::USB: return page_usb();
	case Ecran::SSH: return page_ssh();
	case Ecran::DISTANCE: return page_distance();
	case Ecran::LANGUE: return page_langue();
	case Ecran::MAJ: return page_maj();
	case Ecran::A_PROPOS: return page_a_propos();
	case Ecran::BASCULER: return page_basculer();
	case Ecran::REINIT: return page_reinitialiser();
	case Ecran::CALIB: return page_calibrer();
	case Ecran::CALIB_VERIF: return page_calib_verif();
	case Ecran::PIN: return page_pin();
	case Ecran::IA: return page_ia();
	case Ecran::MEMOIRE: return page_memoire();
	case Ecran::DEMARRAGE: return page_demarrage();
	case Ecran::WIFI_AP: return page_wifi_ap();
	case Ecran::WIFI_RESEAUX: return page_wifi_reseaux();
	case Ecran::WIFI_MDP: return page_wifi_mdp();
	case Ecran::WIFI_ENREGISTRES: return page_wifi_enregistres();
	}
	return page_accueil();
}

void sur_geste(lv_event_t *e);
void geste_differe(void *p);
void sur_appui_calib(lv_event_t *e);

// Affiche l'écran `e`. `sens` : +1 la nouvelle page arrive par la droite
// (on avance), -1 par la gauche (on revient), 0 sans glissement (fondu court).
// Liste des appareils relue chez l'hôte (fiches du serveur) ; sans hôte, la
// liste déjà posée (démonstration, tests) reste.
void appareils_relire()
{
	if (!g_hote.appareils_lire)
		return;
	std::vector<Appareil> liste;
	if (g_hote.appareils_lire(liste))
		appareils_choisir(liste, static_cast<long long>(std::time(nullptr)));
}

void appairage_nouveau()
{
	std::string code, empreinte;
	long long expire = 0;
	if (g_hote.appairage_ouvrir && g_hote.appairage_ouvrir(code, empreinte, expire)) {
		g_appair_expire = expire;
		associer_choisir(code, empreinte);
	} else {
		g_appair_expire = 0;
		associer_choisir("", "");
	}
}

// ---- Code du boîtier (Q8) ----
// Déverrouillé jusqu'à la prochaine veille. 5 codes faux de suite : 30 s
// d'attente, puis 5 nouveaux essais (un code de 4 chiffres demande alors
// plus de 16 heures pour être trouvé au hasard : 10 000 / 5 x 30 s / 2).
bool g_pin_ouvert = false;
Ecran g_pin_cible = Ecran::ACCUEIL;
std::string g_pin_saisie;
int g_pin_echecs = 0;
uint32_t g_pin_blocage = 0;
constexpr int PIN_ESSAIS = 5;
constexpr uint32_t PIN_ATTENTE_MS = 30000;

std::string pin_attendu() { return g_hote.pin_lire ? g_hote.pin_lire() : std::string(); }
bool pin_demande(Ecran e)
{
	if (g_pin_ouvert || e == Ecran::ACCUEIL || e == Ecran::AGENT || e == Ecran::PIN)
		return false;
	return !pin_attendu().empty();
}
int pin_attente_s()
{
	if (!g_pin_blocage)
		return 0;
	const uint32_t passe = lv_tick_elaps(g_pin_blocage);
	return passe >= PIN_ATTENTE_MS ? 0 : static_cast<int>((PIN_ATTENTE_MS - passe + 999) / 1000);
}
void pin_montrer(int message)
{
	pin_etat(g_pin_saisie, static_cast<int>(pin_attendu().size()), message, pin_attente_s());
}
// Starts the entry of the code; `cible` is the page shown once it is right.
void pin_demander(Ecran cible)
{
	g_pin_cible = cible;
	g_pin_saisie.clear();
	pin_montrer(pin_attente_s() ? 2 : 0);
	journal(Niveau::INFO, "pin", "code asked before page %s", nom_ecran(cible));
}

// ---- Public mode ----
// Without a code there would be no way to unlock: the switch then does nothing.
Verrou verrou_actuel()
{
	if (!reglages().publique || pin_attendu().empty())
		return Verrou::SANS;
	return g_pin_ouvert ? Verrou::OUVERT : Verrou::FERME;
}
// Unlocked and untouched for this long: locked again, also when standby is
// set to "never" (standby itself locks after 1 or 5 min).
constexpr uint32_t VERROU_MS = 5u * 60u * 1000u;

// Vrai pendant une frappe au clavier du Wi-Fi : la page se redessine sans
// fondu (120 ms de fondu par touche faisaient traîner la saisie).
bool g_sans_anim = false;

// ---- Wi-Fi choisi sur l'écran (23/12) ----
struct SaisieWifi {
	std::string ssid, mdp;     // mdp : texte validé
	int page = 0, maj = 0;     // page 0 lettres, 1 symboles ; maj 0, 1 suivante, 2 verrouillée
	int connexion = 0;         // 0 rien, 1 en cours, 2 échouée, 3 trop court
	int touche = -1;           // touche dont les signes sont ouverts en grand, -1 aucune
	bool ouvert = false;
	bool recherche = false; // recherche des réseaux en cours chez l'hôte
	bool lecture = false;   // lecture des réseaux enregistrés en cours
	int confirmer = -1;     // ligne des enregistrés qui demande « Oublier ? »
	uint32_t lu = 0;        // dernier coup d'œil à l'hôte
};
SaisieWifi g_wifi;
// Mot de passe WPA2 : 8 à 63 caractères (norme IEEE 802.11i).
constexpr size_t MDP_MIN = 8, MDP_MAX = 63;
std::string lettres_touche(int t) { return pave_lettres(g_wifi.page, t, g_wifi.maj > 0); }
void saisie_montrer()
{
	SaisieAffichee a;
	a.ssid = g_wifi.ssid;
	a.texte = g_wifi.mdp;
	a.attente = g_wifi.touche >= 0 ? lettres_touche(g_wifi.touche) : std::string();
	a.page = g_wifi.page;
	a.maj = g_wifi.maj;
	a.connexion = g_wifi.connexion;
	wifi_saisie_choisir(a);
}
// Écrit un signe ; une majuscule « pour la suivante » retombe après une lettre.
void signe_ecrire(char c)
{
	if (g_wifi.mdp.size() < MDP_MAX)
		g_wifi.mdp += c;
	if (g_wifi.maj == 1 && c >= 'A' && c <= 'Z')
		g_wifi.maj = 0;
}
void afficher(Ecran e, int sens);
void saisie_redessiner()
{
	saisie_montrer();
	g_sans_anim = true;
	afficher(Ecran::WIFI_MDP, 0);
	g_sans_anim = false;
}
void wifi_rechercher()
{
	wifi_reseaux_choisir({}, 0);
	g_wifi.recherche = g_hote.wifi_scan_lancer != nullptr;
	if (g_hote.wifi_scan_lancer)
		g_hote.wifi_scan_lancer();
	else
		wifi_reseaux_choisir({}, 2);
	g_wifi.lu = lv_tick_get();
}

void afficher(Ecran e, int sens)
{
	if (pin_demande(e)) {
		pin_demander(e);
		e = Ecran::PIN;
	}
	verrou_choisir(verrou_actuel());
	// Quitter la page du Wi-Fi par téléphone (vers une autre page que la
	// sienne) coupe le point d'accès et revient au réseau enregistré.
	if (g_ecran == Ecran::WIFI_AP && e != Ecran::WIFI_AP && g_ap_ouvert) {
		if (g_hote.wifi_ap_fermer)
			g_hote.wifi_ap_fermer();
		g_ap_ouvert = false;
	}
	// Quitter la page KVM Remote efface le code : il ne vaut que tant qu'il
	// est à l'écran.
	if (g_ecran == Ecran::ASSOCIER && e != Ecran::ASSOCIER && g_appair_expire) {
		if (g_hote.appairage_fermer)
			g_hote.appairage_fermer();
		g_appair_expire = 0;
		associer_choisir("", "");
	}
	if (e != g_ecran)
		journal(Niveau::INFO, "ecran", "page %s", nom_ecran(e));
	g_ecran = e;
	if (index_niveau1(e) >= 0)
		g_dernier_niveau1 = e;
	lv_obj_t *s = fabriquer(e);
	lv_obj_add_event_cb(s, sur_geste, LV_EVENT_GESTURE, nullptr);
	if (e == Ecran::CALIB || e == Ecran::CALIB_VERIF)
		lv_obj_add_event_cb(s, sur_appui_calib, LV_EVENT_PRESSED, nullptr);
	std::strcpy(g_minute, heure_texte());
	lv_screen_load_anim_t anim = LV_SCR_LOAD_ANIM_NONE;
	// 180 ms : assez pour que l'œil suive d'où vient la page, assez court
	// pour ne jamais faire attendre (l'animation d'iOS dure environ 350 ms
	// sur un écran 3 fois plus large).
	uint32_t duree = 0;
	if (g_hote.animations && !g_sans_anim) {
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

// ---- Étalonnage du toucher ----
// Toujours en paysage d'usine : les formules de la grille (x LVGL = brut y,
// y LVGL = 239 - brut x, mesurées le 29/11) valent pour cette orientation.
// L'orientation choisie revient à la sortie.
EtatCalib g_cal;
int g_cal_orientation = 0;
int32_t g_cal_bx[3], g_cal_by[3];
float g_cal_mx[9], g_cal_my[9];

void calib_orientation(int q)
{
	theme::format_choisir(q & 1);
	if (g_hote.orientation)
		g_hote.orientation(q);
}

void calib_debut()
{
	g_cal = EtatCalib {};
	calib_etat(g_cal);
	if (g_hote.correction)
		g_hote.correction(0, nullptr, nullptr, nullptr, nullptr);
}

void calib_fin(int action)
{
	if (g_hote.correction)
		g_hote.correction(action, nullptr, nullptr, nullptr, nullptr);
	if (g_cal_orientation != 0)
		calib_orientation(g_cal_orientation);
}

// Médiane de trois : un appui à côté sur les trois ne déplace pas la mesure
// (avec la moyenne, un écart de 15 px en devenait un de 5).
int32_t mediane3(const int32_t *v)
{
	int32_t t[3] = { v[0], v[1], v[2] };
	std::sort(t, t + 3);
	return t[1];
}

void calib_reconstruire(void *) { afficher(g_ecran, 0); }

void sur_appui_calib(lv_event_t *)
{
	if (g_ecran == Ecran::CALIB_VERIF) {
		lv_indev_t *in = lv_indev_active();
		if (!in)
			return;
		lv_point_t p;
		lv_indev_get_point(in, &p);
		g_cal.point = true;
		g_cal.px = p.x;
		g_cal.py = p.y;
		calib_etat(g_cal);
		lv_async_call(calib_reconstruire, nullptr);
		return;
	}
	int32_t x = 0, y = 0;
	if (!g_hote.toucher_brut || !g_hote.toucher_brut(x, y))
		return;
	g_cal_bx[g_cal.appuis] = x;
	g_cal_by[g_cal.appuis] = y;
	if (++g_cal.appuis == 3) {
		g_cal_mx[g_cal.cible] = static_cast<float>(mediane3(g_cal_bx));
		g_cal_my[g_cal.cible] = static_cast<float>(mediane3(g_cal_by));
		g_cal.appuis = 0;
		if (++g_cal.cible == 9) {
			// Grille brute croissante : x brut = 239 - y logique, y brut = x
			// logique. Écart = attendu - mesuré.
			float ax[3], ay[3], dx[9], dy[9];
			for (int i = 0; i < 3; ++i) {
				ax[i] = 239.f - static_cast<float>(CALIB_Y[2 - i]);
				ay[i] = static_cast<float>(CALIB_X[i]);
			}
			for (int i = 0; i < 3; ++i)
				for (int j = 0; j < 3; ++j) {
					const int k = (2 - i) * 3 + j;
					dx[i * 3 + j] = ax[i] - g_cal_mx[k];
					dy[i * 3 + j] = ay[j] - g_cal_my[k];
				}
			float pire = 0;
			for (int i = 0; i < 9; ++i)
				pire = std::max(pire, std::max(dx[i] < 0 ? -dx[i] : dx[i], dy[i] < 0 ? -dy[i] : dy[i]));
			journal(Niveau::INFO, "toucher", "calibration measured, largest correction %.1f px", pire);
			for (int i = 0; i < 3; ++i)
				journal(Niveau::DEBUG, "toucher", "grid row %d: %+.1f,%+.1f  %+.1f,%+.1f  %+.1f,%+.1f", i, dx[i * 3],
					dy[i * 3], dx[i * 3 + 1], dy[i * 3 + 1], dx[i * 3 + 2], dy[i * 3 + 2]);
			if (g_hote.correction)
				g_hote.correction(1, ax, ay, dx, dy);
			calib_etat(g_cal);
			g_ecran = Ecran::CALIB_VERIF;
			lv_async_call(calib_reconstruire, nullptr);
			return;
		}
	}
	calib_etat(g_cal);
	lv_async_call(calib_reconstruire, nullptr);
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
	g_pin_ouvert = false;
	journal(Niveau::INFO, "ecran", "standby after %u s idle", lv_display_get_inactive_time(nullptr) / 1000u);
	g_profondeur = 0;
	// Plus d'économiseur séparé (01/12) : l'accueil reste, avec une zone qui
	// réveille au premier toucher.
	veille_active(true);
	afficher(Ecran::ACCUEIL, 0);
	// En veille, le rétroéclairage descend au minimum permis par kvm_ui (20 %).
	if (g_hote.luminosite)
		g_hote.luminosite(20);
}

// Public mode: back to the locked home screen, or to the request that waits
// for an answer.
void verrouiller(const char *raison)
{
	if (g_ecran == Ecran::CALIB || g_ecran == Ecran::CALIB_VERIF)
		calib_fin(3);
	journal(Niveau::INFO, "ecran", "locked %s", raison);
	g_pin_ouvert = false;
	g_profondeur = 0;
	g_dernier_niveau1 = Ecran::ACCUEIL;
	afficher(accord().actif ? Ecran::AGENT : Ecran::ACCUEIL, 0);
}

void reveil()
{
	g_en_veille = false;
	veille_active(false);
	// Le réveil revient sur une page de premier niveau : la pile des
	// sous-pages repart de zéro (sinon elle grossissait à chaque veille prise
	// sur une sous-page, et ouvrir() cessait d'empiler après 8).
	g_profondeur = 0;
	if (g_hote.luminosite)
		g_hote.luminosite(reglages().luminosite);
	afficher(Ecran::ACCUEIL, 0);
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
	case Action::PIN_CHIFFRE:
	case Action::PIN_EFFACER: {
		const std::string attendu = pin_attendu();
		if (pin_attente_s()) {
			pin_montrer(2);
			afficher(Ecran::PIN, 0);
			break;
		}
		g_pin_blocage = 0;
		if (d.a == Action::PIN_EFFACER) {
			if (!g_pin_saisie.empty())
				g_pin_saisie.pop_back();
		} else if (g_pin_saisie.size() < attendu.size()) {
			g_pin_saisie += static_cast<char>('0' + (d.arg % 10));
		}
		if (!attendu.empty() && g_pin_saisie.size() == attendu.size()) {
			if (g_pin_saisie == attendu) {
				journal(Niveau::INFO, "pin", "code accepted");
				g_pin_ouvert = true;
				g_pin_echecs = 0;
				g_pin_saisie.clear();
				g_profondeur = 0;
				// The request may have expired while the code was typed.
				if (g_pin_cible == Ecran::AGENT && !accord().actif)
					g_pin_cible = Ecran::ACCUEIL;
				afficher(g_pin_cible, +1);
				break;
			}
			journal(Niveau::AVERT, "pin", "wrong code (%d)", g_pin_echecs + 1);
			g_pin_saisie.clear();
			if (++g_pin_echecs >= PIN_ESSAIS) {
				g_pin_echecs = 0;
				g_pin_blocage = lv_tick_get();
				pin_montrer(2);
			} else {
				pin_montrer(1);
			}
		} else {
			pin_montrer(0);
		}
		afficher(Ecran::PIN, 0);
		break;
	}
	case Action::RETOUR:
		if (g_ecran == Ecran::PIN) {
			g_profondeur = 0;
			afficher(g_pin_cible == Ecran::AGENT && accord().actif ? Ecran::AGENT : Ecran::ACCUEIL, -1);
			break;
		}
		if (g_ecran == Ecran::CALIB || g_ecran == Ecran::CALIB_VERIF)
			calib_fin(3);
		retour();
		break;
	case Action::OUVRIR_CALIB:
		g_cal_orientation = reglages().orientation;
		if (g_cal_orientation != 0)
			calib_orientation(0);
		calib_debut();
		ouvrir(Ecran::CALIB);
		break;
	case Action::CALIB_RECOMMENCER:
		calib_debut();
		afficher(Ecran::CALIB, 0);
		break;
	case Action::CALIB_ENREGISTRER:
		journal(Niveau::INFO, "toucher", "calibration saved");
		calib_fin(2);
		retour();
		break;
	case Action::REVEIL: reveil(); break;
	case Action::DEVERROUILLER:
	case Action::VERROUILLER:
		// The first touch in standby only wakes the screen.
		if (g_en_veille)
			reveil();
		else if (d.a == Action::VERROUILLER)
			verrouiller("with the button");
		else if (verrou_actuel() == Verrou::FERME) {
			pin_demander(g_ecran);
			afficher(Ecran::PIN, +1);
		} else {
			afficher(g_ecran, 0); // the code was removed meanwhile
		}
		break;
	case Action::OUVRIR_WIFI: ouvrir(Ecran::WIFI); break;
	case Action::OUVRIR_REGLAGES: afficher(Ecran::REGLAGES, +1); break;
	case Action::GLISSER: geste_differe(reinterpret_cast<void *>(static_cast<intptr_t>(d.arg))); break;
	case Action::OUVRIR_WIFI_RESEAUX:
		wifi_rechercher();
		ouvrir(Ecran::WIFI_RESEAUX);
		break;
	case Action::WIFI_RESCANNER:
		wifi_rechercher();
		afficher(Ecran::WIFI_RESEAUX, 0);
		break;
	case Action::OUVRIR_WIFI_ENREGISTRES:
	case Action::WIFI_OUBLIER_DEMANDE:
	case Action::WIFI_OUBLIER: {
		if (d.a == Action::WIFI_OUBLIER_DEMANDE) {
			g_wifi.confirmer = d.arg == 0xFF ? -1 : d.arg;
		} else if (d.a == Action::WIFI_OUBLIER) {
			const auto &l = wifi_enregistres();
			if (d.arg < 0 || d.arg >= static_cast<int>(l.size()) || !g_hote.wifi_oublier)
				break;
			journal(Niveau::INFO, "wifi", "saved network %s forgotten on the screen", l[static_cast<size_t>(d.arg)].c_str());
			g_hote.wifi_oublier(l[static_cast<size_t>(d.arg)]);
			g_wifi.confirmer = -1;
			g_wifi.lecture = true;
			g_wifi.lu = lv_tick_get();
			wifi_enregistres_choisir({}, 0, -1);
		} else {
			g_wifi.confirmer = -1;
			g_wifi.lecture = g_hote.wifi_enregistres_lancer != nullptr;
			if (g_hote.wifi_enregistres_lancer)
				g_hote.wifi_enregistres_lancer();
			wifi_enregistres_choisir({}, g_wifi.lecture ? 0 : 2, -1);
			g_wifi.lu = lv_tick_get();
			ouvrir(Ecran::WIFI_ENREGISTRES);
			break;
		}
		wifi_enregistres_choisir(wifi_enregistres(), g_wifi.lecture ? 0 : 1, g_wifi.confirmer);
		afficher(Ecran::WIFI_ENREGISTRES, 0);
		break;
	}
	case Action::CHOISIR_RESEAU: {
		const auto &l = wifi_reseaux();
		if (d.arg < 0 || d.arg >= static_cast<int>(l.size()))
			break;
		g_wifi.ssid = l[static_cast<size_t>(d.arg)].ssid;
		g_wifi.ouvert = l[static_cast<size_t>(d.arg)].ouvert;
		g_wifi.mdp.clear();
		g_wifi.page = 0;
		g_wifi.maj = 0;
		g_wifi.touche = -1;
		g_wifi.connexion = 0;
		journal(Niveau::INFO, "wifi", "network %s chosen on the screen", g_wifi.ssid.c_str());
		const ReseauWifi &choisi = l[static_cast<size_t>(d.arg)];
		// Réseau en cours : rien à faire.
		const char *ssid_actuel = donnees_actuelles().ssid;
		if (ssid_actuel && *ssid_actuel && choisi.ssid == ssid_actuel)
			break;
		// Réseau sans mot de passe, ou déjà enregistré (23/12) : connexion
		// tout de suite, avec le mot de passe gardé par le boîtier. S'il ne
		// marche plus, la page montre l'échec et le pavé pour le retaper.
		if ((g_wifi.ouvert || choisi.enregistre) && g_hote.wifi_connecter) {
			g_wifi.connexion = 1;
			g_hote.wifi_connecter(g_wifi.ssid, "");
			g_wifi.lu = lv_tick_get();
		}
		saisie_montrer();
		ouvrir(Ecran::WIFI_MDP);
		break;
	}
	case Action::TOUCHE:
	case Action::TOUCHE_EFFACER:
	case Action::CLAVIER_COUCHE:
	case Action::CLAVIER_MAJ:
	case Action::CHOISIR_SIGNE: {
		if (g_wifi.connexion == 1)
			break; // connexion en cours : le clavier attend
		if (d.a == Action::TOUCHE) {
			const std::string l = lettres_touche(d.arg);
			if (l.empty())
				break;
			// Un seul signe : écrit tout de suite ; sinon ses signes s'ouvrent
			// en grandes cases.
			if (l.size() == 1)
				signe_ecrire(l[0]);
			else
				g_wifi.touche = d.arg;
		} else if (d.a == Action::CHOISIR_SIGNE) {
			const std::string l = g_wifi.touche >= 0 ? lettres_touche(g_wifi.touche) : std::string();
			if (d.arg >= 0 && d.arg < static_cast<int>(l.size()))
				signe_ecrire(l[static_cast<size_t>(d.arg)]);
			g_wifi.touche = -1;
		} else if (d.a == Action::TOUCHE_EFFACER) {
			if (!g_wifi.mdp.empty())
				g_wifi.mdp.pop_back();
		} else if (d.a == Action::CLAVIER_COUCHE) {
			g_wifi.page = d.arg ? 1 : 0;
		} else {
			// Majuscule : suivante, puis verrouillée, puis retirée.
			g_wifi.maj = (g_wifi.maj + 1) % 3;
		}
		g_wifi.connexion = 0;
		saisie_redessiner();
		break;
	}
	case Action::WIFI_CONNECTER:
		if (g_wifi.connexion == 1)
			break;
		g_wifi.touche = -1;
		if (!g_wifi.ouvert && g_wifi.mdp.size() < MDP_MIN) {
			g_wifi.connexion = 3; // trop court : WPA2 en demande 8
		} else if (g_hote.wifi_connecter) {
			g_wifi.connexion = 1;
			journal(Niveau::INFO, "wifi", "connecting to %s (password of %zu characters)", g_wifi.ssid.c_str(), g_wifi.mdp.size());
			g_hote.wifi_connecter(g_wifi.ssid, g_wifi.mdp);
			g_wifi.lu = lv_tick_get();
		} else {
			g_wifi.connexion = 2;
		}
		saisie_redessiner();
		break;
	case Action::OUVRIR_WIFI_AP: {
		std::string ssid, mdp;
		g_ap_ouvert = g_hote.wifi_ap_ouvrir && g_hote.wifi_ap_ouvrir(ssid, mdp);
		if (!g_ap_ouvert)
			ssid.clear();
		g_ap_ssid = ssid;
		g_ap_debut = lv_tick_get();
		wifi_ap_choisir(ssid, mdp);
		journal(g_ap_ouvert ? Niveau::INFO : Niveau::AVERT, "wifi", g_ap_ouvert ? "hotspot %s opened for phone setup" : "hotspot could not be opened%s", ssid.c_str());
		ouvrir(Ecran::WIFI_AP);
		break;
	}
	case Action::WIFI_AP_ETAPE:
		wifi_ap_etape(d.arg);
		afficher(Ecran::WIFI_AP, 0);
		break;
	case Action::OUVRIR_ECRAN: {
		// Fuseau relu à chaque ouverture : le mode automatique a pu le changer.
		if (g_hote.fuseau_lire) {
			bool a = true;
			std::string zone;
			g_hote.fuseau_lire(a, zone);
			fuseau_afficher(a, zone);
		}
		ouvrir(Ecran::ECRAN);
		break;
	}
	case Action::OUVRIR_PLUS: ouvrir(Ecran::PLUS); break;
	case Action::OUVRIR_IA: ouvrir(Ecran::IA); break;
	case Action::OUVRIR_MEMOIRE: ouvrir(Ecran::MEMOIRE); break;
	case Action::IA_CONFIANCE: {
		static const char *NIVEAUX[3] = { "lecture", "approuve", "autonome" };
		const int i = d.arg < 0 || d.arg > 2 ? 1 : d.arg;
		journal(Niveau::INFO, "ia", "trust level %s chosen on the screen", NIVEAUX[i]);
		if (g_hote.ia_demander)
			g_hote.ia_demander(std::string("confiance=") + NIVEAUX[i]);
		break;
	}
	case Action::IA_MCP_COUPER:
		journal(Niveau::INFO, "ia", "MCP service turned off on the screen");
		if (g_hote.ia_demander)
			g_hote.ia_demander("mcp=0");
		break;
	case Action::IA_MEMFAB:
		journal(Niveau::INFO, "ia", "Memory Fabric %s on the screen", d.arg ? "turned on" : "turned off");
		if (g_hote.ia_demander)
			g_hote.ia_demander(d.arg ? "memfab=1" : "memfab=0");
		break;
	case Action::FUSEAU: {
		const bool automatique = d.arg == 0;
		if (g_hote.fuseau_mode)
			g_hote.fuseau_mode(automatique);
		journal(Niveau::INFO, "reglages", "time zone mode %s", automatique ? "auto" : "manual");
		bool a = automatique;
		std::string zone;
		if (g_hote.fuseau_lire)
			g_hote.fuseau_lire(a, zone);
		else
			zone = "Europe/Lisbon"; // test : pas de système à lire
		fuseau_afficher(automatique, zone);
		// La page se reconstruit ; la rangée du fuseau est en bas de la zone qui
		// défile : on y revient, pour garder sous le doigt ce qu'on vient de toucher.
		afficher(Ecran::ECRAN, 0);
		ecran_defiler_bas();
		break;
	}
	case Action::OUVRIR_APPAREILS:
		appareils_relire();
		ouvrir(Ecran::APPAREILS);
		break;
	case Action::OUVRIR_APPAREIL:
		if (d.arg >= 0 && d.arg < static_cast<int>(appareils().size())) {
			appareil_ouvrir(d.arg);
			ouvrir(Ecran::APPAREIL);
		}
		break;
	case Action::OUBLIER_APPAREIL: {
		const int i = appareil_ouvert();
		if (i >= 0 && i < static_cast<int>(appareils().size())) {
			const Appareil a = appareils()[static_cast<size_t>(i)];
			const bool ok = g_hote.appareil_oublier ? g_hote.appareil_oublier(a.id) : true;
			journal(ok ? Niveau::INFO : Niveau::ERREUR, "appareils", "forget %s (%s): %s", a.id.c_str(),
				a.nom.c_str(), ok ? "done" : "failed");
			if (!g_hote.appareils_lire && ok) {
				// Test : pas de serveur, la liste perd l'appareil ici.
				std::vector<Appareil> reste = appareils();
				reste.erase(reste.begin() + i);
				appareils_choisir(reste, appareils_maintenant());
			}
		}
		appareils_relire();
		retour();
		break;
	}
	case Action::OUVRIR_APPLIS:
		// Relue à chaque ouverture : une application installée depuis la page
		// web apparaît sans redémarrer Rigel.
		if (g_hote.applis_racine)
			applis_choisir(applis_lister(g_hote.applis_racine));
		journal(Niveau::INFO, "applis", "%zu apps listed", applis().size());
		ouvrir(Ecran::APPLIS);
		break;
	case Action::LANCER_APPLI:
		if (d.arg >= 0 && d.arg < static_cast<int>(applis().size())) {
			const Appli a = applis()[static_cast<size_t>(d.arg)];
			journal(Niveau::INFO, "applis", "launch %s", a.dossier.c_str());
			if (g_hote.lancer_appli) {
				g_hote.lancer_appli(a);
				// Retour de l'application : l'écran est redessiné en entier, elle
				// a écrit directement dans le framebuffer.
				afficher(Ecran::APPLIS, 0);
			}
		}
		break;
	case Action::OUVRIR_LANGUE: ouvrir(Ecran::LANGUE); break;
	case Action::INSTALLER_MAJ: {
		const bool ok = g_hote.maj_installer ? g_hote.maj_installer() : true;
		journal(ok ? Niveau::INFO : Niveau::ERREUR, "maj", "install %s requested: %s", maj_version().c_str(),
			ok ? "sent" : "failed");
		if (!g_hote.maj_installer) // Test : pas de serveur, l'état passe ici.
			maj_etat_choisir(MajEtat::EN_COURS);
		afficher(Ecran::MAJ, 0);
		break;
	}
	case Action::OUVRIR_ORDINATEUR: ouvrir(Ecran::ORDINATEUR); break;
	case Action::OUVRIR_USB: ouvrir(Ecran::USB); break;
	case Action::OUVRIR_SSH: ouvrir(Ecran::SSH); break;
	case Action::OUVRIR_DISTANCE: ouvrir(Ecran::DISTANCE); break;
	case Action::OUVRIR_MAJ:
		maj_annoncee();
		ouvrir(Ecran::MAJ);
		break;
	case Action::OUVRIR_A_PROPOS: ouvrir(Ecran::A_PROPOS); break;
	case Action::OUVRIR_ASSOCIER:
		// Sous-page de l'accueil : retour par la flèche ou en glissant à droite.
		g_appair_debut = static_cast<long long>(std::time(nullptr));
		appairage_nouveau();
		ouvrir(Ecran::ASSOCIER);
		break;
	case Action::CHOISIR_LANGUE:
		if (d.arg >= 0 && d.arg < NB_LANGUES && static_cast<Langue>(d.arg) != langue_actuelle()) {
			langue_choisir(static_cast<Langue>(d.arg));
			journal(Niveau::INFO, "reglages", "language %d", d.arg);
			enregistrer();
			// La page se reconstruit dans la nouvelle langue, sans glissement :
			// on reste au même endroit, seuls les mots changent.
			afficher(Ecran::LANGUE, 0);
		}
		break;
	case Action::LUMINOSITE: {
		journal(Niveau::INFO, "reglages", "brightness %d %%", d.arg);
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
	case Action::ORIENTATION: {
		journal(Niveau::INFO, "reglages", "orientation %d deg", 90 * (d.arg & 3));
		Reglages r = reglages();
		r.orientation = d.arg & 3;
		reglages_choisir(r);
		// Le format (paysage ou portrait) change avant la reconstruction de la
		// page ; l'hôte tourne l'affichage physique.
		theme::format_choisir(r.orientation & 1);
		if (g_hote.orientation)
			g_hote.orientation(r.orientation);
		enregistrer();
		afficher(Ecran::ECRAN, 0);
		break;
	}
	case Action::VEILLE: {
		journal(Niveau::INFO, "reglages", "standby delay choice %d", d.arg);
		Reglages r = reglages();
		r.veille = d.arg;
		reglages_choisir(r);
		enregistrer();
		afficher(Ecran::ECRAN, 0);
		break;
	}
	case Action::ECONOMISEUR:
	case Action::THEME: {
		Reglages r = reglages();
		if (d.a == Action::THEME) {
			r.theme = d.arg & 3;
			theme::theme_choisir(r.theme);
			journal(Niveau::INFO, "reglages", "theme %d", r.theme);
		} else {
			r.economiseur = d.arg & 3;
			journal(Niveau::INFO, "reglages", "screen saver %d", r.economiseur);
		}
		reglages_choisir(r);
		enregistrer();
		// La page se reconstruit (aux nouvelles couleurs) au même endroit de
		// la zone qui défile : la rangée touchée reste sous le doigt.
		const int32_t y = ecran_defilement();
		afficher(Ecran::ECRAN, 0);
		ecran_defiler(y);
		break;
	}
	case Action::OUVRIR_BASCULER: ouvrir(Ecran::BASCULER); break;
	case Action::BASCULER_SIPEED:
		journal(Niveau::INFO, "reglages", "switch to Sipeed's interface requested");
		if (g_hote.basculer_sipeed)
			g_hote.basculer_sipeed();
		break;
	case Action::OUVRIR_REINIT:
		reinit_etat(EtatReinit::AUCUN);
		ouvrir(Ecran::REINIT);
		break;
	case Action::REINITIALISER:
		journal(Niveau::AVERT, "reglages", "factory reset requested");
		reinit_etat(g_hote.reinitialiser && g_hote.reinitialiser() ? EtatReinit::EN_COURS : EtatReinit::ECHEC);
		afficher(Ecran::REINIT, 0);
		break;
	case Action::REFUSER:
	case Action::AUTORISER:
		// Public mode: nothing is allowed while the screen is locked.
		if (d.a == Action::AUTORISER && verrou_actuel() == Verrou::FERME) {
			afficher(Ecran::AGENT, 0);
			break;
		}
		// Demande d'accord d'une application : la réponse part au serveur.
		if (accord().actif) {
			const bool oui = d.a == Action::AUTORISER;
			journal(Niveau::INFO, "accord", "%s %s: %s", oui ? "allowed" : "denied", accord().appli.c_str(),
				accord().question.c_str());
			if (g_hote.accord_repondre)
				g_hote.accord_repondre(accord().id, oui);
			accord_choisir(Accord {});
		}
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
	// Pendant l'étalonnage, un appui qui glisse un peu n'est pas un geste.
	if (g_ecran == Ecran::CALIB || g_ecran == Ecran::CALIB_VERIF)
		return;
	if (g_en_veille) {
		reveil();
		return;
	}
	const int i = index_niveau1(g_ecran);
	if (i >= 0) {
		// Premier niveau : gauche = page suivante, droite = précédente.
		// Aux extrémités, rien (pas de boucle : on sait où sont les bords).
		if (dir == LV_DIR_LEFT && i < NB_NIVEAU1 - 1)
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
	case Ecran::BASCULER: return "basculer";
	case Ecran::REINIT: return "reinit";
	case Ecran::CALIB: return "calib";
	case Ecran::CALIB_VERIF: return "calib_verif";
	case Ecran::PIN: return "pin";
	case Ecran::IA: return "ia";
	case Ecran::MEMOIRE: return "memoire";
	case Ecran::DEMARRAGE: return "demarrage";
	case Ecran::WIFI_AP: return "wifi_ap";
	case Ecran::WIFI_RESEAUX: return "wifi_reseaux";
	case Ecran::WIFI_MDP: return "wifi_mdp";
	case Ecran::WIFI_ENREGISTRES: return "wifi_enregistres";
	case Ecran::APPLIS: return "applis";
	case Ecran::APPAREILS: return "appareils";
	case Ecran::APPAREIL: return "appareil";
	case Ecran::ORDINATEUR: return "ordinateur";
	case Ecran::USB: return "usb";
	case Ecran::SSH: return "ssh";
	case Ecran::DISTANCE: return "distance";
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
	// Écran de démarrage (demande d'Emm, 19/12) : Orion et sa version, puis
	// Rigel et la sienne, avant l'accueil. 2,5 s : le temps de lire deux
	// lignes, pas assez pour faire attendre.
	g_demarrage_ms = lv_tick_get();
	afficher(Ecran::DEMARRAGE, 0);
}

void app_tic()
{
	// 2 500 ms d'écran de démarrage, puis l'accueil.
	if (g_ecran == Ecran::DEMARRAGE && lv_tick_elaps(g_demarrage_ms) >= 2500) {
		afficher(Ecran::ACCUEIL, 0);
		return;
	}
	// Veille : 1 min, 5 min, ou jamais.
	static const uint32_t DELAIS_MS[3] = { 60u * 1000u, 5u * 60u * 1000u, 0u };
	const uint32_t delai = DELAIS_MS[reglages().veille];
	const bool calib = g_ecran == Ecran::CALIB || g_ecran == Ecran::CALIB_VERIF;
	// Code d'appairage expiré (3 s avant, pour ne jamais montrer un code mort
	// qu'on n'aurait pas le temps d'envoyer) : un nouveau, sans glissement.
	// Pendant que le QR est affiché, la liste des appareils est relue chaque
	// seconde : dès qu'une fiche plus récente que l'ouverture de la page
	// apparaît (scan réussi), retour à l'accueil avec l'annonce (demande
	// d'Emm le 01/12 : le QR restait affiché après l'association). 2 s de
	// marge : horloges du serveur et de l'écran lues à des instants différents.
	static long long derniere_lecture = 0;
	const long long maintenant = static_cast<long long>(std::time(nullptr));
	if (g_ecran == Ecran::ASSOCIER && g_appair_debut && maintenant != derniere_lecture) {
		derniere_lecture = maintenant;
		appareils_relire();
		for (const Appareil &a : appareils())
			if (a.associe >= g_appair_debut - 2) {
				journal(Niveau::INFO, "appairage", "paired %s (%s): back to home", a.id.c_str(), a.nom.c_str());
				annonce_associe(a.nom);
				g_appair_debut = 0;
				g_profondeur = 0;
				afficher(Ecran::ACCUEIL, 0);
				return;
			}
	}
	if (g_ecran == Ecran::ASSOCIER && g_appair_expire && std::time(nullptr) >= g_appair_expire - 3) {
		appairage_nouveau();
		afficher(Ecran::ASSOCIER, 0);
	}
	// Demande d'accord sans réponse à l'échéance : refusée.
	if (accord().actif && maintenant >= accord().expire) {
		journal(Niveau::INFO, "accord", "no answer for %s: denied", accord().appli.c_str());
		if (g_hote.accord_repondre)
			g_hote.accord_repondre(accord().id, false);
		accord_choisir(Accord {});
		if (g_ecran == Ecran::AGENT) {
			g_profondeur = 0;
			afficher(g_dernier_niveau1, 0);
		}
	}
	// Wi-Fi par téléphone (20/12) : la veille, au bout de 60 s sans toucher,
	// quittait la page et coupait le point d'accès pendant qu'Emm tapait le
	// mot de passe sur l'iPhone (journal du boîtier : point d'accès arrêté
	// 60 s après son ouverture, deux fois). Pas de veille tant qu'il est
	// ouvert ; il se ferme seul après 10 min sans toucher, pour ne pas rester
	// ouvert à côté d'un boîtier oublié.
	const bool ap_ouvert = g_ecran == Ecran::WIFI_AP && g_ap_ouvert;
	constexpr uint32_t AP_OUBLIE_MS = 10u * 60u * 1000u;
	if (ap_ouvert && lv_display_get_inactive_time(nullptr) > AP_OUBLIE_MS) {
		journal(Niveau::INFO, "wifi", "hotspot closed after 10 min without a touch");
		retour();
	}
	// Wi-Fi choisi sur l'écran : un coup d'œil à l'hôte toutes les 300 ms
	// pendant une recherche ou une connexion.
	if (g_wifi.recherche && g_hote.wifi_scan_lire && lv_tick_elaps(g_wifi.lu) > 300) {
		g_wifi.lu = lv_tick_get();
		std::vector<ReseauWifi> l;
		const int r = g_hote.wifi_scan_lire(l);
		if (r >= 0) {
			g_wifi.recherche = false;
			wifi_reseaux_choisir(l, r == 0 ? 1 : 2);
			journal(r == 0 ? Niveau::INFO : Niveau::AVERT, "wifi", "scan: %zu networks%s", l.size(), r == 0 ? "" : " (failed)");
			if (g_ecran == Ecran::WIFI_RESEAUX)
				afficher(Ecran::WIFI_RESEAUX, 0);
		}
	}
	if (g_wifi.lecture && g_hote.wifi_enregistres_lire && lv_tick_elaps(g_wifi.lu) > 300) {
		g_wifi.lu = lv_tick_get();
		std::vector<std::string> l;
		const int r = g_hote.wifi_enregistres_lire(l);
		if (r >= 0) {
			g_wifi.lecture = false;
			wifi_enregistres_choisir(l, r == 0 ? 1 : 2, -1);
			if (g_ecran == Ecran::WIFI_ENREGISTRES)
				afficher(Ecran::WIFI_ENREGISTRES, 0);
		}
	}
	if (g_wifi.connexion == 1 && g_hote.wifi_connexion_lire && lv_tick_elaps(g_wifi.lu) > 300) {
		g_wifi.lu = lv_tick_get();
		const int r = g_hote.wifi_connexion_lire();
		if (r >= 0) {
			g_wifi.connexion = r == 0 ? 0 : 2;
			journal(r == 0 ? Niveau::INFO : Niveau::AVERT, "wifi", r == 0 ? "connected to %s from the screen" : "could not connect to %s, previous network restored",
				g_wifi.ssid.c_str());
			saisie_montrer();
			if (g_ecran == Ecran::WIFI_MDP) {
				if (r == 0) {
					// Retour à la page Wi-Fi (deux niveaux), qui montre le réseau.
					if (g_profondeur >= 2)
						--g_profondeur;
					retour();
				} else {
					afficher(Ecran::WIFI_MDP, 0);
				}
			}
		}
	}
	// Pas de veille pendant une connexion : la réponse doit rester visible.
	const bool wifi_occupe = g_wifi.connexion == 1 && g_ecran == Ecran::WIFI_MDP;
	if (!g_en_veille && !calib && !ap_ouvert && !wifi_occupe && delai && lv_display_get_inactive_time(nullptr) > delai && !accord().actif)
		veille();
	// Public mode: the phone setup and a connection in progress go on, they
	// end by themselves.
	if (g_pin_ouvert && !g_en_veille && !ap_ouvert && !wifi_occupe && lv_display_get_inactive_time(nullptr) > VERROU_MS &&
	    verrou_actuel() == Verrou::OUVERT)
		verrouiller("after 5 min without a touch");
	// Heure : on reconstruit la page quand la minute change, seulement sur les
	// pages qui l'affichent, et jamais pendant qu'un doigt est posé.
	const bool montre_heure = g_ecran == Ecran::ACCUEIL ||
				  g_ecran == Ecran::REGLAGES || g_ecran == Ecran::AGENT;
	// Accueil en Auto (ou après 30 s sans toucher) : une autre disposition
	// toutes les 10 s, et retour à « Complet » au premier toucher.
	static int vue = -1;
	const bool vue_changee = g_ecran == Ecran::ACCUEIL && accueil_vue() != vue;
	if (g_ecran == Ecran::ACCUEIL)
		vue = accueil_vue();
	if (((montre_heure && std::strcmp(g_minute, heure_texte()) != 0) || vue_changee) &&
	    lv_display_get_inactive_time(nullptr) > 1000)
		afficher(g_ecran, 0);
}

void app_donnees(const Donnees &d)
{
	donnees_choisir(d);
	// Wi-Fi réglé depuis le téléphone : le boîtier a rejoint un réseau qui
	// n'est pas son propre point d'accès. 5 s de garde après l'ouverture :
	// le temps que l'ancien réseau soit bien coupé. Retour à la page Wi-Fi,
	// qui montre le nouveau réseau.
	if (g_ecran == Ecran::WIFI_AP && g_ap_ouvert && d.ssid && *d.ssid && g_ap_ssid != d.ssid &&
	    lv_tick_elaps(g_ap_debut) > 5000) {
		journal(Niveau::INFO, "wifi", "connected to %s from the phone setup", d.ssid);
		if (g_hote.wifi_ap_fermer)
			g_hote.wifi_ap_fermer();
		g_ap_ouvert = false;
		retour();
		return;
	}
	// Pas de reconstruction pendant un toucher ni sur les pages qui n'en
	// montrent pas ; l'appelant ne transmet que des données qui ont changé.
	// La page du Wi-Fi par téléphone ne change pas avec les données : la
	// reconstruire ferait clignoter le QR.
	// Liste des réseaux (elle défile) et clavier (frappe en cours) : pas de
	// reconstruction non plus.
	if (g_ecran == Ecran::LANGUE || g_ecran == Ecran::ECRAN || g_ecran == Ecran::WIFI_AP ||
	    g_ecran == Ecran::WIFI_RESEAUX || g_ecran == Ecran::WIFI_MDP || g_ecran == Ecran::WIFI_ENREGISTRES)
		return;
	if (lv_display_get_inactive_time(nullptr) > 1000)
		afficher(g_ecran, 0);
}

void app_systeme(const Systeme &s)
{
	systeme_choisir(s);
	if (g_ecran == Ecran::ACCUEIL && accueil_vue() == 2 && lv_display_get_inactive_time(nullptr) > 1000)
		afficher(Ecran::ACCUEIL, 0);
}

Ecran app_ecran() { return g_ecran; }

void app_accord(const Accord &a)
{
	accord_choisir(a);
	if (g_en_veille) {
		g_en_veille = false;
		veille_active(false);
		if (g_hote.luminosite)
			g_hote.luminosite(reglages().luminosite);
	}
	journal(Niveau::INFO, "accord", "%s asks: %s", a.appli.c_str(), a.question.c_str());
	g_profondeur = 0;
	afficher(Ecran::AGENT, 0);
}

void app_reglages_externes(Langue l, const Reglages &r)
{
	const Reglages avant = reglages();
	const bool meme = l == langue_actuelle() && avant.luminosite == r.luminosite && avant.veille == r.veille &&
			  avant.orientation == r.orientation && avant.theme == r.theme && avant.economiseur == r.economiseur &&
			  avant.publique == r.publique;
	if (meme)
		return;
	journal(Niveau::INFO, "reglages", "changed from the web page: brightness %d %%, standby %d, orientation %d, theme %d",
		r.luminosite, r.veille, r.orientation, r.theme);
	langue_choisir(l);
	reglages_choisir(r);
	theme::theme_choisir(r.theme);
	if (r.orientation != avant.orientation) {
		theme::format_choisir(r.orientation & 1);
		if (g_hote.orientation)
			g_hote.orientation(r.orientation);
	}
	if (g_hote.luminosite && !g_en_veille)
		g_hote.luminosite(r.luminosite);
	// Pas de demande d'accord ni d'application en cours : la page affichée se
	// reconstruit aux nouveaux réglages, au même endroit.
	afficher(g_ecran, 0);
}

void app_alerte(const std::string &type, const std::string &detail)
{
	journal(Niveau::INFO, "alerte", "%s %s: shown on the home screen", type.c_str(), detail.c_str());
	if (g_en_veille) {
		g_en_veille = false;
		veille_active(false);
		if (g_hote.luminosite)
			g_hote.luminosite(reglages().luminosite);
	}
	annonce_alerte(type, detail);
	// Sur l'accueil, la carte apparaît tout de suite ; ailleurs (réglages,
	// demande d'accord), elle attend le retour à l'accueil, dans ses 8 s.
	if (g_ecran == Ecran::ACCUEIL)
		afficher(Ecran::ACCUEIL, 0);
}

void app_etat_ia(const EtatIA &e)
{
	static EtatIA avant;
	const bool change = e.lu != avant.lu || e.mcp != avant.mcp || e.memfab != avant.memfab ||
			    e.confiance != avant.confiance || e.derniere_t != avant.derniere_t ||
			    e.memfab_octets / 1048576 != avant.memfab_octets / 1048576 || e.memfab_derniere != avant.memfab_derniere;
	ia_etat_choisir(e);
	avant = e;
	if (change && !g_en_veille && (g_ecran == Ecran::IA || g_ecran == Ecran::MEMOIRE))
		afficher(g_ecran, 0);
}

void app_ia(const std::string &texte, long long instant)
{
	static bool montre = false;
	ia_activite_choisir(texte, instant);
	const bool actif = !texte.empty() && static_cast<long long>(std::time(nullptr)) - instant < 15;
	// Redessin à l'apparition, à chaque nouveau geste et à la disparition.
	static long long dernier = 0;
	if (g_ecran == Ecran::ACCUEIL && !g_en_veille && (actif != montre || (actif && instant != dernier)))
		afficher(Ecran::ACCUEIL, 0);
	montre = actif;
	dernier = instant;
}

bool app_lancer(const std::string &dossier)
{
	if (!g_hote.applis_racine || !g_hote.lancer_appli)
		return false;
	applis_choisir(applis_lister(g_hote.applis_racine));
	for (const Appli &a : applis())
		if (a.dossier == dossier) {
			if (g_en_veille) {
				g_en_veille = false;
				veille_active(false);
				if (g_hote.luminosite)
					g_hote.luminosite(reglages().luminosite);
			}
			journal(Niveau::INFO, "applis", "launch %s on request", a.dossier.c_str());
			g_hote.lancer_appli(a);
			// L'application a écrit directement dans le framebuffer.
			afficher(g_ecran, 0);
			return true;
		}
	journal(Niveau::AVERT, "applis", "launch request for %s: not installed", dossier.c_str());
	return false;
}
