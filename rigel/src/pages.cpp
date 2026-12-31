// pages.cpp
// Pages de l'interface tactile Rigel. Rendu exact sur l'écran réel (même
// LVGL 9.2, même lv_conf.h que kvm_ui, même canevas 270 x 240). Les pages ne
// décident rien : un toucher appelle l'actionneur branché par app.cpp.
#include "pages.hpp"

#include <algorithm>
#include <functional>
#include <cstdlib>
#include <initializer_list>
#include <vector>
#include "theme.hpp"
#include "../icons/icons.h"
#include "../icons/orion_logo.h"
#include "i18n.hpp"

#include <cstdio>
#include <cstring>
#include <ctime>

using namespace theme;

namespace {
Donnees g_d = { "macOS 27", "MacBook Pro", "192.168.1.42", "brew upgrade --cask obs", "Maison-5G", nullptr };
Reglages g_r;
EtatReinit g_reinit = EtatReinit::AUCUN;
EtatCalib g_cal;
Actionneur g_act = nullptr;
const char *nom_appareil() { return g_d.appareil ? g_d.appareil : tr(T::NOM_IPHONE); }
bool vide(const char *t) { return !t || !*t; }
// Tiret long affiché pour une valeur inconnue (une IP absente, un réseau non trouvé).
const char *ou_tiret(const char *t) { return vide(t) ? "\xE2\x80\x94" : t; }

// Texte borné à une ligne de largeur `w`, points de suspension au delà.
// La hauteur suit la police : une ligne exactement.
lv_obj_t *borner(lv_obj_t *l, int32_t w)
{
	const lv_font_t *f = lv_obj_get_style_text_font(l, 0);
	// Texte d'origine gardé à côté : en mode DOT, LVGL réécrit le texte du
	// libellé avec les points de suspension, le contrôle doit mesurer l'original.
	lv_obj_set_user_data(l, lv_strdup(lv_label_get_text(l)));
	lv_label_set_long_mode(l, LV_LABEL_LONG_DOT);
	lv_obj_set_size(l, w, lv_font_get_line_height(f));
	lv_obj_add_flag(l, PEUT_TRONQUER);
	return l;
}
} // namespace

void donnees_choisir(const Donnees &d) { g_d = d; }
const Donnees &donnees_actuelles() { return g_d; }
namespace {
Accord g_accord;
}
void accord_choisir(const Accord &a) { g_accord = a; }
const Accord &accord() { return g_accord; }

namespace {
std::vector<Appli> g_applis;
}
void applis_choisir(const std::vector<Appli> &a) { g_applis = a; }

namespace {
std::vector<Appareil> g_appareils;
long long g_appareils_maintenant = 0;
int g_appareil_ouvert = -1;

const lv_image_dsc_t *icone_appareil(const Appareil &a)
{
	if (a.type == "ipad")
		return &ic_tablet_s;
	if (a.type == "mac")
		return &ic_laptop_s;
	return &ic_phone_m;
}

// « En ligne », ou depuis quand on ne l'a plus vu : minutes jusqu'à 59,
// heures jusqu'à 47, puis jours.
void texte_vu(char *b, size_t n, const Appareil &a)
{
	if (a.en_ligne) {
		std::snprintf(b, n, "%s", tr(T::EN_LIGNE));
		return;
	}
	if (a.vu <= 0) {
		std::snprintf(b, n, "-");
		return;
	}
	const long long s = g_appareils_maintenant > a.vu ? g_appareils_maintenant - a.vu : 0;
	if (s < 3600)
		std::snprintf(b, n, tr(T::IL_Y_A_MIN), static_cast<int>(LV_MAX(1, s / 60)));
	else if (s < 48 * 3600)
		std::snprintf(b, n, tr(T::IL_Y_A_H), static_cast<int>(s / 3600));
	else
		std::snprintf(b, n, tr(T::IL_Y_A_J), static_cast<int>(s / 86400));
}
} // namespace

void appareils_choisir(const std::vector<Appareil> &a, long long maintenant)
{
	g_appareils = a;
	g_appareils_maintenant = maintenant;
}
const std::vector<Appareil> &appareils() { return g_appareils; }
long long appareils_maintenant() { return g_appareils_maintenant; }
void appareil_ouvrir(int rang) { g_appareil_ouvert = rang; }
int appareil_ouvert() { return g_appareil_ouvert; }

namespace {
bool g_fuseau_auto = true;
std::string g_fuseau_zone;
}
namespace {
lv_obj_t *g_zone_ecran = nullptr; // zone qui défile de la page Écran
}
int32_t ecran_defilement()
{
	return g_zone_ecran && lv_obj_is_valid(g_zone_ecran) ? lv_obj_get_scroll_y(g_zone_ecran) : 0;
}
void ecran_defiler(int32_t y)
{
	if (g_zone_ecran && lv_obj_is_valid(g_zone_ecran))
		lv_obj_scroll_to_y(g_zone_ecran, y, LV_ANIM_OFF);
}
void ecran_defiler_bas()
{
	if (g_zone_ecran && lv_obj_is_valid(g_zone_ecran))
		lv_obj_scroll_to_y(g_zone_ecran, LV_COORD_MAX, LV_ANIM_OFF);
}

std::string g_modele, g_systeme, g_build;
std::string g_orion; // version de la base Orion, vide sans Orion (17/12)
Systeme g_sys;
void systeme_choisir(const Systeme &s) { g_sys = s; }
// Auto : 10 s par disposition, assez pour lire une vue (à 3 ou 4 s, on n'a
// pas le temps de lire une ligne), et seulement après 30 s sans toucher :
// l'écran ne change pas sous le doigt.
constexpr int DUREE_VUE_S = 10;
constexpr uint32_t CALME_AUTO_MS = 30000;
bool g_veille = false;
void veille_active(bool v) { g_veille = v; }
Verrou g_verrou = Verrou::SANS;
void verrou_choisir(Verrou v) { g_verrou = v; }
bool publique() { return g_verrou == Verrou::FERME; }
int accueil_vue()
{
	// The full home screen is all names and addresses: while locked, the
	// dashboard takes its place.
	const int complet = publique() ? 2 : 0;
	const int m = g_r.economiseur;
	if (m >= 0 && m < 3)
		return m ? m : complet;
	if (lv_display_get_inactive_time(nullptr) < CALME_AUTO_MS)
		return complet;
	const int v = static_cast<int>((std::time(nullptr) / DUREE_VUE_S) % 3);
	return v ? v : complet;
}
Hdmi g_hdmi;
void hdmi_choisir(const Hdmi &h) { g_hdmi = h; }
Usb g_usb;
void usb_choisir(const Usb &u) { g_usb = u; }
bool g_ssh_actif = false, g_ssh_lu = false;
void ssh_choisir(bool actif, bool lu)
{
	g_ssh_actif = actif;
	g_ssh_lu = lu;
}
Distance g_distance, g_netbird;
void distance_choisir(const Distance &tailscale, const Distance &netbird)
{
	g_distance = tailscale;
	g_netbird = netbird;
}
// State of a VPN as words, and as the colour of its dot.
static const char *texte_reseau(const std::string &e)
{
	if (e.empty())
		return tr(T::NON_INSTALLE);
	if (e == "NeedsLogin" || e == "NeedsMachineAuth")
		return tr(T::CONNEXION_REQUISE);
	return tr(e == "Running" ? T::CONNECTE : T::DECONNECTE);
}
static int point_reseau(const std::string &e)
{
	return e == "Running" ? 1 : e == "NeedsLogin" || e == "NeedsMachineAuth" ? 2 : 0;
}
// Notification de mise à jour : version annoncée, instant du premier
// affichage, fermée (touchée ou page Mises à jour ouverte). Montrée 8 s, assez
// pour la lire deux fois ; l'accueil peut se reconstruire entre-temps (heure,
// réseau), elle reste alors jusqu'au bout de ses 8 s.
constexpr uint32_t DUREE_NOTIF_MS = 8000;
std::string g_maj, g_maj_vue, g_maj_courante;
long long g_maj_taille = 0;
bool g_maj_hors_ligne = false;
MajEtat g_maj_etat = MajEtat::AUCUN;
uint32_t g_maj_debut = 0;
bool g_maj_fermee = false;
void maj_disponible(const std::string &version)
{
	g_maj = version;
	// Plus de mise à jour (installée) : la prochaine sera annoncée.
	if (version.empty())
		g_maj_vue.clear();
}
const std::string &maj_version() { return g_maj; }
// Annonce posée sur l'accueil : appareil associé (genre vide) ou alerte du
// boîtier (genre = type d'alerte, service/rigel/alertes.go).
std::string g_annonce, g_annonce_genre, g_annonce_detail;
uint32_t g_annonce_debut = 0;
void annonce_associe(const std::string &nom)
{
	g_annonce = nom;
	g_annonce_genre.clear();
	g_annonce_detail.clear();
	g_annonce_debut = lv_tick_get();
}
void annonce_alerte(const std::string &type, const std::string &detail)
{
	g_annonce = type.empty() ? std::string() : "alerte";
	g_annonce_genre = type;
	g_annonce_detail = detail;
	g_annonce_debut = lv_tick_get();
}
// Activité de l'IA (/run/rigel/ia_activite) : dernier geste et son instant.
std::string g_ia_texte;
long long g_ia_instant = 0;
void ia_activite_choisir(const std::string &texte, long long instant)
{
	g_ia_texte = texte;
	g_ia_instant = instant;
}
void maj_annoncee()
{
	g_maj_vue = g_maj;
	g_maj_fermee = true;
}
void maj_infos(const std::string &courante, long long taille, bool hors_ligne, MajEtat etat)
{
	g_maj_courante = courante;
	g_maj_taille = taille;
	g_maj_hors_ligne = hors_ligne;
	g_maj_etat = etat;
}
void maj_etat_choisir(MajEtat etat) { g_maj_etat = etat; }
bool maj_a_annoncer()
{
	if (g_maj.empty())
		return false;
	return g_maj_vue != g_maj || (!g_maj_fermee && lv_tick_elaps(g_maj_debut) < DUREE_NOTIF_MS);
}
void boitier_afficher(const std::string &modele, const std::string &systeme)
{
	g_modele = modele;
	g_systeme = systeme;
}
void build_afficher(const std::string &build) { g_build = build; }
void orion_afficher(const std::string &orion) { g_orion = orion; }
void fuseau_afficher(bool automatique, const std::string &zone)
{
	g_fuseau_auto = automatique;
	g_fuseau_zone = zone;
}
const std::vector<Appli> &applis() { return g_applis; }
void reglages_choisir(const Reglages &r) { g_r = r; }
const Reglages &reglages() { return g_r; }
void reinit_etat(EtatReinit e) { g_reinit = e; }
namespace {
std::string g_ap_ssid, g_ap_mdp;
int g_ap_etape = 0;
} // namespace
void wifi_ap_choisir(const std::string &ssid, const std::string &mdp)
{
	g_ap_ssid = ssid;
	g_ap_mdp = mdp;
	g_ap_etape = 0;
}
void wifi_ap_etape(int etape) { g_ap_etape = etape ? 1 : 0; }
namespace {
std::vector<ReseauWifi> g_reseaux;
int g_reseaux_etat = 0;
SaisieAffichee g_saisie;
std::vector<std::string> g_enregistres;
int g_enregistres_etat = 0, g_enregistres_confirmer = -1;
} // namespace
void wifi_enregistres_choisir(const std::vector<std::string> &l, int etat, int confirmer)
{
	g_enregistres = l;
	g_enregistres_etat = etat;
	g_enregistres_confirmer = confirmer;
}
const std::vector<std::string> &wifi_enregistres() { return g_enregistres; }
void wifi_reseaux_choisir(const std::vector<ReseauWifi> &l, int etat)
{
	g_reseaux = l;
	g_reseaux_etat = etat;
}
const std::vector<ReseauWifi> &wifi_reseaux() { return g_reseaux; }
void wifi_saisie_choisir(const SaisieAffichee &a) { g_saisie = a; }

// Pavé de téléphone : chaque touche porte ses lettres puis son chiffre, comme
// sur un vieux portable (« abc2 ») : les chiffres s'écrivent sans changer de
// page, contrairement au pavé de Sipeed. La page des symboles répartit les
// 32 signes de ponctuation de l'ASCII par trois. Avec l'espace, tout ce qu'un
// mot de passe WPA2 peut contenir (95 caractères imprimables) s'écrit.
std::string pave_lettres(int page, int rang, bool majuscules)
{
	static const char *LETTRES[16] = { ".@_-1", "abc2", "def3", "", "ghi4", "jkl5", "mno6", "",
					   "pqrs7", "tuv8", "wxyz9", "", ",?!*", " 0", "#$%&", "" };
	static const char *SIGNES[16] = { ".,?", "!'\"", "@#$", "", "%&*", "()-", "_+=", ":;~",
					  "/\\|", "<>^", "[]`", "", "{}", " 0", "", "" };
	if (rang < 0 || rang > 15)
		return {};
	std::string l = (page == 1 ? SIGNES : LETTRES)[rang];
	if (majuscules)
		for (char &c : l)
			if (c >= 'a' && c <= 'z')
				c = static_cast<char>(c - 'a' + 'A');
	return l;
}
void calib_etat(const EtatCalib &e) { g_cal = e; }
void actions_brancher(Actionneur a) { g_act = a; }

namespace {

// Objet nu : ni bordure, ni marge interne, ni défilement. Toute la mise en
// page est explicite, au pixel, parce que l'écran est minuscule.
lv_obj_t *boite(lv_obj_t *p, int32_t x, int32_t y, int32_t w, int32_t h, lv_color_t c, int32_t r)
{
	lv_obj_t *o = lv_obj_create(p);
	lv_obj_remove_style_all(o);
	lv_obj_set_pos(o, x, y);
	lv_obj_set_size(o, w, h);
	lv_obj_set_style_bg_color(o, c, 0);
	lv_obj_set_style_bg_opa(o, LV_OPA_COVER, 0);
	lv_obj_set_style_radius(o, r, 0);
	lv_obj_remove_flag(o, LV_OBJ_FLAG_SCROLLABLE);
	// Pas cliquable par défaut : seules les zones marquées par cible() captent
	// le doigt, sinon un filet ou un point volerait le toucher d'un bouton.
	lv_obj_remove_flag(o, LV_OBJ_FLAG_CLICKABLE);
	return o;
}

// Rend un objet touchable : action à l'appui relâché, fond éclairci pendant
// l'appui (retour immédiat sous le doigt, comme une cellule d'iOS).
// Point où le doigt s'est posé, pour reconnaître au lâcher un glissement.
lv_point_t g_pose = { 0, 0 };
void sur_pose(lv_event_t *)
{
	if (lv_indev_t *in = lv_indev_active())
		lv_indev_get_point(in, &g_pose);
}

// Toucher contre glissement (23/12) : glisser lentement depuis la carte
// Ordinateur de l'accueil l'ouvrait (LVGL ne reconnaît un geste qu'au delà
// de 50 px parcourus assez vite, sinon c'est un clic). Au lâcher : plus de
// 40 px surtout en largeur, c'est un glissement vers la page voisine ; plus
// de 24 px dans un autre sens, rien ; sinon le clic. 24 px : 3 fois le
// tremblement du doigt et le décalage du toucher mesurés le 02/12 (4 à 9 px).
constexpr int32_t GLISSE_PX = 40, BOUGE_PX = 24;
void sur_clic(lv_event_t *e)
{
	if (!g_act)
		return;
	lv_point_t p = g_pose;
	if (lv_indev_t *in = lv_indev_active())
		lv_indev_get_point(in, &p);
	const int32_t dx = p.x - g_pose.x, dy = p.y - g_pose.y;
	const int32_t ax = dx < 0 ? -dx : dx, ay = dy < 0 ? -dy : dy;
	if (ax > GLISSE_PX && ax > 2 * ay) {
		g_act(Action::GLISSER, dx < 0 ? LV_DIR_LEFT : LV_DIR_RIGHT);
		return;
	}
	if (ax > BOUGE_PX || ay > BOUGE_PX)
		return;
	const intptr_t code = reinterpret_cast<intptr_t>(lv_event_get_user_data(e));
	g_act(static_cast<Action>(code >> 16), static_cast<int>(code & 0xFFFF));
}

lv_obj_t *cible(lv_obj_t *o, Action a, int argument = 0, lv_color_t appui = surface2())
{
	lv_obj_add_flag(o, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_add_flag(o, EST_CIBLE);
	lv_obj_set_style_bg_color(o, appui, LV_STATE_PRESSED);
	lv_obj_set_style_bg_opa(o, LV_OPA_COVER, LV_STATE_PRESSED);
	const intptr_t code = (static_cast<intptr_t>(a) << 16) | (argument & 0xFFFF);
	lv_obj_add_event_cb(o, sur_pose, LV_EVENT_PRESSED, nullptr);
	lv_obj_add_event_cb(o, sur_clic, LV_EVENT_CLICKED, reinterpret_cast<void *>(code));
	return o;
}

// Appui maintenu (19/12) : la réinitialisation partait sur un toucher, et
// un doigt posé par mégarde en tenant le boîtier l'a lancée. Il faut
// maintenant garder le doigt 2 s ; une barre remplit le bouton pendant
// l'appui et repart à zéro si le doigt glisse ou se lève avant.
constexpr uint32_t MAINTIEN_MS = 2000;
struct Maintien {
	uint32_t debut = 0;
	bool fait = false;
};
Maintien g_maintien;

void sur_maintien(lv_event_t *e)
{
	lv_obj_t *o = static_cast<lv_obj_t *>(lv_event_get_current_target(e));
	lv_obj_t *barre = static_cast<lv_obj_t *>(lv_obj_get_user_data(o));
	const lv_event_code_t c = lv_event_get_code(e);
	if (c == LV_EVENT_PRESSED) {
		g_maintien = { lv_tick_get(), false };
		return;
	}
	if (c == LV_EVENT_PRESSING) {
		if (g_maintien.fait || !g_maintien.debut)
			return;
		const uint32_t passe = LV_MIN(lv_tick_elaps(g_maintien.debut), MAINTIEN_MS);
		if (barre)
			lv_obj_set_width(barre, lv_obj_get_width(o) * static_cast<int32_t>(passe) / static_cast<int32_t>(MAINTIEN_MS));
		if (passe >= MAINTIEN_MS && g_act) {
			g_maintien.fait = true;
			const intptr_t code = reinterpret_cast<intptr_t>(lv_event_get_user_data(e));
			g_act(static_cast<Action>(code >> 16), static_cast<int>(code & 0xFFFF));
		}
		return;
	}
	// Relâché, glissé hors du bouton : on recommence de zéro.
	if (barre && !g_maintien.fait)
		lv_obj_set_width(barre, 0);
	g_maintien.debut = 0;
}

lv_obj_t *cible_maintenue(lv_obj_t *o, Action a, lv_color_t remplissage)
{
	lv_obj_add_flag(o, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_add_flag(o, EST_CIBLE);
	lv_obj_t *barre = lv_obj_create(o);
	lv_obj_remove_style_all(barre);
	lv_obj_add_flag(barre, LV_OBJ_FLAG_IGNORE_LAYOUT);
	lv_obj_remove_flag(barre, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_set_pos(barre, 0, 0);
	lv_obj_set_size(barre, 0, LV_PCT(100));
	lv_obj_set_style_bg_color(barre, remplissage, 0);
	// 40 % : le texte du bouton reste lisible par dessus.
	lv_obj_set_style_bg_opa(barre, LV_OPA_40, 0);
	lv_obj_move_to_index(barre, 0);
	lv_obj_set_user_data(o, barre);
	const intptr_t code = static_cast<intptr_t>(a) << 16;
	for (lv_event_code_t c : { LV_EVENT_PRESSED, LV_EVENT_PRESSING, LV_EVENT_RELEASED, LV_EVENT_PRESS_LOST })
		lv_obj_add_event_cb(o, sur_maintien, c, reinterpret_cast<void *>(code));
	return o;
}

// Zone tactile transparente, posée AVANT les textes qu'elle couvre (dessinée dessous).
lv_obj_t *zone(lv_obj_t *p, int32_t x, int32_t y, int32_t w, int32_t h, int32_t r, Action a, int argument = 0)
{
	lv_obj_t *z = boite(p, x, y, w, h, surface(), r);
	lv_obj_set_style_bg_opa(z, LV_OPA_TRANSP, 0);
	return cible(z, a, argument);
}

// Zones du haut de l'écran (25/12, Emm : « je me manque, il appuie
// derrière »). Journal du 25/12 en portrait : 8 appuis visant la pastille
// Mise à jour (dessinée de y 6 à 28) sont tombés à y 29, 30, 34, 35, 40,
// 46, 51 et 58 ; 6 sur 8 ont ouvert la carte Ordinateur, qui commence à
// y 34. Le doigt touche donc 10 à 30 px sous ce qu'il vise. Ces zones
// descendent sous le dessin et passent AU-DESSUS du contenu au chargement
// de la page : en haut de l'écran, c'est le bouton du haut qui gagne.
constexpr int32_t H_HAUT = 60;   // couvre les 8 appuis mesurés (le plus bas à 58)
constexpr int32_t H_ENTETE = 52; // retour : 14 px sous le contenu (38), comme la barre d'état

void haut_devant(lv_event_t *e)
{
	lv_obj_t *z = static_cast<lv_obj_t *>(lv_event_get_user_data(e));
	lv_obj_move_foreground(z);
	// Un calque (notification) reste au-dessus de tout.
	lv_obj_t *s = lv_obj_get_parent(z);
	for (uint32_t i = 0, n = lv_obj_get_child_count(s); i < n; ++i) {
		lv_obj_t *c = lv_obj_get_child(s, static_cast<int32_t>(i));
		if (lv_obj_has_flag(c, EST_CALQUE)) {
			lv_obj_move_foreground(c);
			--i;
			--n;
		}
	}
}

// La zone, devant, ne se colore pas : elle passe l'appui au dessin qu'elle sert.
void haut_appui(lv_event_t *e)
{
	lv_obj_t *v = static_cast<lv_obj_t *>(lv_event_get_user_data(e));
	if (lv_event_get_code(e) == LV_EVENT_PRESSED)
		lv_obj_add_state(v, LV_STATE_PRESSED);
	else
		lv_obj_remove_state(v, LV_STATE_PRESSED);
}

lv_obj_t *zone_haute(lv_obj_t *s, int32_t x, int32_t w, int32_t h, Action a, lv_obj_t *visuel)
{
	lv_obj_t *z = zone(s, x, 0, w, h, 0, a);
	lv_obj_set_style_bg_opa(z, LV_OPA_TRANSP, LV_STATE_PRESSED);
	if (visuel) {
		lv_obj_set_style_bg_opa(visuel, LV_OPA_60, LV_STATE_PRESSED);
		for (lv_event_code_t c : { LV_EVENT_PRESSED, LV_EVENT_RELEASED, LV_EVENT_PRESS_LOST })
			lv_obj_add_event_cb(z, haut_appui, c, visuel);
	}
	lv_obj_add_event_cb(s, haut_devant, LV_EVENT_SCREEN_LOAD_START, z);
	return z;
}

lv_obj_t *texte_(lv_obj_t *p, const char *t, const lv_font_t *f, lv_color_t c, int32_t x, int32_t y)
{
	lv_obj_t *l = lv_label_create(p);
	lv_label_set_text(l, t);
	lv_obj_set_style_text_font(l, f, 0);
	lv_obj_set_style_text_color(l, c, 0);
	lv_obj_set_pos(l, x, y);
	return l;
}

lv_obj_t *icone(lv_obj_t *p, const lv_image_dsc_t *img, lv_color_t c, int32_t x, int32_t y)
{
	lv_obj_t *i = lv_image_create(p);
	lv_image_set_src(i, img);
	lv_obj_set_style_image_recolor(i, c, 0);
	lv_obj_set_style_image_recolor_opa(i, LV_OPA_COVER, 0);
	lv_obj_set_pos(i, x, y);
	return i;
}

lv_obj_t *point(lv_obj_t *p, lv_color_t c, int32_t x, int32_t y, int32_t d)
{
	lv_obj_t *o = boite(p, x, y, d, d, c, LV_RADIUS_CIRCLE);
	lv_obj_add_flag(o, EST_POINT);
	return o;
}

lv_obj_t *ecran_vide()
{
	lv_obj_t *s = lv_obj_create(nullptr);
	lv_obj_remove_style_all(s);
	lv_obj_set_style_bg_color(s, fond(), 0);
	lv_obj_set_style_bg_opa(s, LV_OPA_COVER, 0);
	lv_obj_remove_flag(s, LV_OBJ_FLAG_SCROLLABLE);
	return s;
}

// Rond de 28 px en haut de l'écran, dans une zone de 40 px de large (le rond
// plus 6 px de chaque côté) et H_HAUT de haut. The icon is 14 or 16 px.
constexpr int32_t ROND = 28, PAS_ROND = 40;
void rond_haut(lv_obj_t *s, int32_t x, const lv_image_dsc_t *ic, lv_color_t bg, lv_color_t fg, Action a)
{
	lv_obj_t *r = boite(s, x, 2 + Y_ETAT, ROND, ROND, bg, LV_RADIUS_CIRCLE);
	lv_obj_remove_flag(r, LV_OBJ_FLAG_CLICKABLE);
	icone(r, ic, fg, 7, 7);
	zone_haute(s, x - 6, PAS_ROND, H_HAUT, a, r);
}
// The lock of public mode: in the accent color it asks for the code, in the
// color of the menu button it locks.
void rond_verrou(lv_obj_t *s, int32_t x)
{
	if (publique())
		rond_haut(s, x, &ic_lock_s, accent(), sur_accent(), Action::DEVERROUILLER);
	else
		rond_haut(s, x, &ic_lock_s, surface2(), texte(), Action::VERROUILLER);
}

// Barre d'état : heure à gauche, état des liens à droite (Wi-Fi, câble vers
// la cible, appareil connecté). 14 px d'icône, 8 px d'écart.
void barre_etat(lv_obj_t *s, bool app_connectee, bool bouton_menu = false, bool bouton_verrou = false)
{
	texte_(s, heure_texte(), F_600_13(), texte(), MARGE_ETAT, 8 + Y_ETAT);
	icone(s, &ic_wifi_s, vide(g_d.ssid) ? texte3() : texte2(), W - MARGE_ETAT - 14 - 22 - 22, 9 + Y_ETAT);
	icone(s, &ic_cable_s, texte2(), W - MARGE_ETAT - 14 - 22, 9 + Y_ETAT);
	icone(s, &ic_phone_s, app_connectee ? vert() : texte3(), W - MARGE_ETAT - 14, 9 + Y_ETAT);
	// Mise à jour disponible : pastille couleur d'accent entre l'heure et les
	// icônes, qui ouvre la page Mises à jour. Elle a de la place de x 70
	// (après « 10:42 », décalé avec l'heure) jusqu'à 8 px avant l'icône Wi-Fi ; si le libellé n'y
	// tient pas, la flèche seule.
	// Bouton du menu (23/12, demande d'Emm) : rond de 28 px à gauche des
	// icônes, il ouvre les Réglages sans glisser. En glissant depuis la carte
	// Ordinateur, le doigt l'ouvrait au lieu de changer de page.
	// Public mode adds the lock: left of the menu, or in its place while
	// locked, when every page asks for the code anyway.
	const int32_t x_icones = W - MARGE_ETAT - 14 - 44;
	int32_t x_rond = x_icones - 8 - ROND, ronds = 0;
	if (bouton_menu && !publique())
		rond_haut(s, x_rond - PAS_ROND * ronds++, &ic_grid_s, surface2(), texte(), Action::OUVRIR_REGLAGES);
	if (bouton_verrou && g_verrou != Verrou::SANS)
		rond_verrou(s, x_rond - PAS_ROND * ronds++);
	x_rond -= PAS_ROND * (ronds - 1); // the leftmost one
	// L'icône d'appareil ouvre la page Appareils (30/11) : du bord de l'icône
	// moins 13 px jusqu'au bord de l'écran. 46 px de haut seulement : le
	// chevron de la carte Ordinateur est dessiné dessous, de y 50 à 62.
	const int32_t x_appareil = W - MARGE_ETAT - 14 - 13;
	zone_haute(s, x_appareil, W - x_appareil, 46, Action::OUVRIR_APPAREILS, nullptr);
	// With two round buttons in portrait there is no room for the update pill
	// (28 px at least); the card and the Updates page still show it.
	const int32_t x0 = 60 + (MARGE_ETAT - MARGE), x1 = (ronds ? x_rond : x_icones) - 8;
	if (!g_maj.empty() && x1 - x0 >= 28) {
		const char *mot = tr(T::MAJ_COURT);
		const int32_t lt = lv_text_get_width(mot, lv_strlen(mot), F_600_13(), 0);
		const bool avec_mot = 8 + 12 + 5 + lt + 10 <= x1 - x0;
		const int32_t lp = avec_mot ? 8 + 12 + 5 + lt + 10 : 28;
		lv_obj_t *p = boite(s, x0, 6 + Y_ETAT, lp, 22, accent(), 11);
		icone(p, &ic_download_s, sur_accent(), 8, 5);
		if (avec_mot)
			texte_(p, mot, F_600_13(), sur_accent(), 8 + 12 + 5, 2);
		// Toute la place libre : de 2 px après l'heure jusqu'à la zone voisine
		// (menu ou appareil). En portrait : 60 px de large au lieu de 36.
		const char *h = heure_texte();
		const int32_t xa = MARGE_ETAT + lv_text_get_width(h, lv_strlen(h), F_600_13(), 0) + 2;
		const int32_t xb = ronds ? x_rond - 6 : W - MARGE_ETAT - 14 - 13;
		zone_haute(s, xa, xb - xa, H_HAUT, Action::OUVRIR_MAJ, p);
	}
}

// Points de pagination : la page active est une pilule de 14 px, les autres
// des points de 4 px. 4 pages au premier niveau.
void pagination(lv_obj_t *s, int actif, int total)
{
	const int32_t gap = 6, d = 4, large = 14;
	int32_t largeur = (total - 1) * (d + gap) + large;
	int32_t x = (W - largeur) / 2;
	for (int i = 0; i < total; ++i) {
		int32_t w = i == actif ? large : d;
		boite(s, x, H - 10, w, d, i == actif ? texte() : texte3(), LV_RADIUS_CIRCLE);
		x += w + gap;
	}
}

// Pastille de canal : point d'état + nom. Active = texte clair et point vert.
lv_obj_t *pastille(lv_obj_t *p, const char *nom, bool active, int32_t x, int32_t y)
{
	lv_obj_t *c = boite(p, x, y, 0, 22, active ? surface2() : surface(), 11);
	lv_obj_set_width(c, LV_SIZE_CONTENT);
	lv_obj_set_style_border_width(c, 1, 0);
	lv_obj_set_style_border_color(c, active ? filet() : surface2(), 0);
	lv_obj_set_style_pad_left(c, 9, 0);
	lv_obj_set_style_pad_right(c, 10, 0);
	point(c, active ? vert() : texte3(), 0, 8, 6);
	texte_(c, nom, F_600_13(), active ? texte() : texte3(), 11, 3);
	return c;
}

// Bouton : icône et libellé centrés ensemble, 8 px d'écart, par flex.
// Le contenu garde au moins 10 px de chaque côté (le contrôle de bord en exige 6).
// Si un libellé est trop long dans une langue (« Разрешить » en russe sur un
// demi-bouton de 119 px), le texte passe de 15 à 13 px ; s'il ne tient toujours
// pas, l'icône disparaît. Les boutons d'une même rangée décident ensemble :
// on passe tous leurs libellés dans `voisins`, pour qu'ils aient la même taille
// de texte et tous une icône, ou aucun.
struct Gabarit {
	const lv_font_t *police;
	bool icone;
};

Gabarit gabarit(int32_t w, const lv_image_dsc_t *ic, std::initializer_list<const char *> libelles)
{
	const int32_t place = w - 2 * 10;
	const int32_t icone_w = static_cast<int32_t>(ic->header.w) + 8;
	auto tient = [&](const lv_font_t *f, int32_t avec) {
		for (const char *t : libelles)
			if (avec + lv_text_get_width(t, lv_strlen(t), f, 0) > place)
				return false;
		return true;
	};
	if (tient(F_600_15(), icone_w))
		return { F_600_15(), true };
	if (tient(F_600_13(), icone_w))
		return { F_600_13(), true };
	return { F_600_13(), false };
}

lv_obj_t *bouton(lv_obj_t *p, int32_t x, int32_t y, int32_t w, int32_t h, lv_color_t bg, lv_color_t fg,
		 const lv_image_dsc_t *ic, const char *t, std::initializer_list<const char *> voisins = {})
{
	std::vector<const char *> tous(voisins);
	tous.push_back(t);
	// On teste chaque libellé de la rangée et on garde le gabarit le plus contraint.
	Gabarit g = { F_600_15(), true };
	for (const char *u : tous) {
		const Gabarit gu = gabarit(w, ic, { u });
		if (gu.police == F_600_13())
			g.police = F_600_13();
		if (!gu.icone)
			g.icone = false;
	}
	lv_obj_t *b = boite(p, x, y, w, h, bg, RAYON_PETIT);
	lv_obj_set_flex_flow(b, LV_FLEX_FLOW_ROW);
	lv_obj_set_flex_align(b, LV_FLEX_ALIGN_CENTER, LV_FLEX_ALIGN_CENTER, LV_FLEX_ALIGN_CENTER);
	lv_obj_set_style_pad_column(b, 8, 0);
	if (g.icone) {
		lv_obj_t *i = lv_image_create(b);
		lv_image_set_src(i, ic);
		lv_obj_set_style_image_recolor(i, fg, 0);
		lv_obj_set_style_image_recolor_opa(i, LV_OPA_COVER, 0);
	}
	lv_obj_t *l = lv_label_create(b);
	lv_label_set_text(l, t);
	lv_obj_set_style_text_font(l, g.police, 0);
	lv_obj_set_style_text_color(l, fg, 0);
	return b;
}

} // namespace

// 1. ACCUEIL : la machine pilotée, comment on lui parle, qui est connecté.
// Notification « Mise à jour disponible », posée sur le haut de l'accueil une
// fois par version : carte de 52 px sous la barre d'état, qui ouvre la page
// Mises à jour ; elle s'efface seule après 8 s (assez pour la lire deux fois).
void notif_supprimee(lv_event_t *e) { lv_timer_delete(static_cast<lv_timer_t *>(lv_event_get_user_data(e))); }
void notif_expiree(lv_timer_t *x)
{
	// La minuterie se termine seule après ce passage : on retire d'abord le
	// lien inverse pour que la suppression de la carte ne la supprime pas.
	lv_obj_t *carte = static_cast<lv_obj_t *>(lv_timer_get_user_data(x));
	lv_obj_remove_event_cb(carte, notif_supprimee);
	lv_obj_delete(carte);
}
// Appareil associé : nom et instant, montré 5 s (assez pour le lire, sans
// gêner la suite).
constexpr uint32_t DUREE_ANNONCE_MS = 5000;
// Alerte : 8 s, comme la notification de mise à jour (assez pour la lire
// deux fois) ; le détail complet reste dans le journal.
constexpr uint32_t DUREE_ALERTE_MS = 8000;
uint32_t duree_annonce() { return g_annonce_genre.empty() ? DUREE_ANNONCE_MS : DUREE_ALERTE_MS; }
bool annonce_active() { return !g_annonce.empty() && lv_tick_elaps(g_annonce_debut) < duree_annonce(); }

// Titre traduit d'une alerte ; « mac_injoignable » avec le détail « ok »
// annonce le retour du Mac.
const char *titre_alerte(const std::string &type, const std::string &detail)
{
	if (type == "mac_injoignable")
		return tr(detail == "ok" ? T::AL_REVENU : T::AL_INJOIGNABLE);
	if (type == "mac_redemarre")
		return tr(T::AL_REDEMARRE);
	if (type == "batterie")
		return tr(T::AL_BATTERIE);
	if (type == "disque")
		return tr(T::AL_DISQUE);
	if (type == "ecran_fige")
		return tr(T::AL_FIGE);
	if (type == "intrusion")
		return tr(T::AL_INTRUSION);
	if (type == "stockage")
		return tr(T::AL_STOCKAGE);
	if (type == "redemarrage")
		return tr(T::AL_KVM_REDEMARRE);
	if (type == "reseau")
		return tr(T::AL_SANS_WIFI);
	return tr(T::AL_APP);
}

// Carte posée sur le haut de l'accueil, comme la notification de mise à jour,
// avec une coche verte ; elle s'efface seule.
void annonce_dessiner(lv_obj_t *s)
{
	const uint32_t duree = duree_annonce();
	const uint32_t reste = duree - LV_MIN(lv_tick_elaps(g_annonce_debut), duree - 1);
	const int32_t w = W - 2 * MARGE;
	const bool alerte = !g_annonce_genre.empty();
	const bool bonne = !alerte || (g_annonce_genre == "mac_injoignable" && g_annonce_detail == "ok");
	lv_obj_t *voile = boite(s, 0, 32, W, H - 32, lv_color_hex(0x000000), 0);
	lv_obj_set_style_bg_opa(voile, 140, 0); // 55 % de 255
	lv_obj_remove_flag(voile, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_add_flag(voile, EST_CALQUE);
	lv_obj_t *n = boite(voile, MARGE, 2, w, 52, surface2(), RAYON);
	lv_obj_set_style_border_width(n, 1, 0);
	lv_obj_set_style_border_color(n, bonne ? vert() : ambre(), 0);
	lv_obj_t *rond = boite(n, 12, 12, 28, 28, bonne ? vert() : ambre(), LV_RADIUS_CIRCLE);
	icone(rond, bonne ? &ic_check : &ic_alerte, fond(), 5, 5);
	char b[96];
	if (alerte)
		std::snprintf(b, sizeof b, "%s", titre_alerte(g_annonce_genre, g_annonce_detail));
	else
		std::snprintf(b, sizeof b, tr(T::ASSOCIE_OK), g_annonce.c_str());
	borner(texte_(n, b, F_600_13(), texte(), 50, 8), w - 50 - 12);
	// Sous-titre : le détail court de l'alerte (heure, pourcentage), sinon
	// le renvoi au journal ; « KVM Remote » pour un appareil associé.
	// 22/12 : le redémarrage seul montrait le registre brut « 0x00000000 »,
	// qu'Emm ne pouvait pas lire ; une valeur en hexadécimal renvoie au
	// journal. Pas de réseau : où le régler.
	const bool brut = g_annonce_detail.rfind("0x", 0) == 0;
	std::string sous;
	if (!alerte)
		sous = "KVM Remote";
	else if (g_annonce_genre == "reseau")
		sous = std::string("Wi-Fi > ") + tr(T::WIFI_IPHONE);
	else if (!g_annonce_detail.empty() && g_annonce_detail != "ok" && !brut && !publique())
		sous = g_annonce_detail;
	else
		sous = tr(T::AL_JOURNAL);
	borner(texte_(n, sous.c_str(), F_500_12(), texte2(), 50, 28), w - 50 - 12);
	lv_timer_t *tm = lv_timer_create(notif_expiree, reste, voile);
	lv_timer_set_repeat_count(tm, 1);
	lv_obj_add_event_cb(voile, notif_supprimee, LV_EVENT_DELETE, tm);
}

// Bandeau « Claude agit sur le Mac » en bas de l'accueil, tant que le dernier
// geste de l'IA date de moins de 15 s (un appel act_and_wait dure jusqu'à
// 10 s, la marge couvre l'écart entre deux gestes).
constexpr long long DUREE_IA_S = 15;
bool ia_active(long long maintenant) { return !g_ia_texte.empty() && maintenant - g_ia_instant < DUREE_IA_S; }
void ia_dessiner(lv_obj_t *s)
{
	// Deux lignes comme l'annonce : le titre, puis le geste (tronqué au
	// besoin, le texte entier est au journal sous la source « ia »).
	const int32_t w = W - 2 * MARGE, h = 48;
	lv_obj_t *n = boite(s, MARGE, H - h - 26, w, h, surface2(), RAYON);
	lv_obj_set_style_border_width(n, 1, 0);
	lv_obj_set_style_border_color(n, accent(), 0);
	lv_obj_remove_flag(n, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_add_flag(n, EST_CALQUE);
	lv_obj_t *rond = boite(n, 10, 10, 28, 28, accent(), LV_RADIUS_CIRCLE);
	icone(rond, &ic_sparkles_s, sur_accent(), 6, 6);
	// Public mode, locked: the title alone, the action may quote anything.
	borner(texte_(n, tr(T::IA_AGIT), F_600_13(), texte(), 48, publique() ? 15 : 6), w - 48 - 12);
	if (!publique())
		borner(texte_(n, g_ia_texte.c_str(), F_500_12(), texte2(), 48, 25), w - 48 - 12);
}

void notification_maj(lv_obj_t *s)
{
	if (g_maj_vue != g_maj) {
		g_maj_vue = g_maj;
		g_maj_debut = lv_tick_get();
		g_maj_fermee = false;
	}
	const uint32_t reste = DUREE_NOTIF_MS - LV_MIN(lv_tick_elaps(g_maj_debut), DUREE_NOTIF_MS - 1);
	const int32_t w = W - 2 * MARGE;
	// Voile noir à 55 % sous la carte, de la barre d'état au bas de l'écran :
	// le haut de la carte de l'ordinateur, coupé par la notification, passe
	// au second plan. Non cliquable : un appui le traverse.
	lv_obj_t *voile = boite(s, 0, 32, W, H - 32, lv_color_hex(0x000000), 0);
	lv_obj_set_style_bg_opa(voile, 140, 0); // 55 % de 255
	lv_obj_remove_flag(voile, LV_OBJ_FLAG_CLICKABLE);
	lv_obj_add_flag(voile, EST_CALQUE);
	lv_obj_t *n = boite(voile, MARGE, 2, w, 52, surface2(), RAYON);
	lv_obj_set_style_border_width(n, 1, 0);
	lv_obj_set_style_border_color(n, accent(), 0);
	lv_obj_set_style_shadow_width(n, 24, 0);
	lv_obj_set_style_shadow_color(n, lv_color_hex(0x000000), 0);
	lv_obj_set_style_shadow_opa(n, LV_OPA_60, 0);
	lv_obj_t *rond = boite(n, 12, 12, 28, 28, accent(), LV_RADIUS_CIRCLE);
	icone(rond, &ic_download_s, sur_accent(), 8, 8);
	// Deux lignes : « Mise à jour disponible » puis « Rigel 0.3.1 ». Le titre
	// a la place de x 50 à 6 px avant le chevron (w - 26) ; « Доступно
	// обновление » en 13 px n'y tient pas en portrait (136 px), il passe en
	// 12 puis en 11 px.
	const char *titre = tr(T::MAJ_DISPO);
	const int32_t place = w - 26 - 6 - 50;
	const lv_font_t *ft = F_500_11();
	for (const lv_font_t *f : { F_600_13(), F_500_12() })
		if (lv_text_get_width(titre, lv_strlen(titre), f, 0) <= place) {
			ft = f;
			break;
		}
	texte_(n, titre, ft, texte(), 50, 8);
	char b[48];
	std::snprintf(b, sizeof b, "Rigel %s", g_maj.c_str());
	texte_(n, b, F_500_12(), texte2(), 50, 28);
	icone(n, &ic_next, texte3(), w - 26, 18);
	zone(n, 0, 0, w, 52, RAYON, Action::OUVRIR_MAJ);
	// Un seul passage : LVGL supprime la minuterie après (repeat_count 1). Elle
	// est liée à la carte : si la page disparaît avant (changement d'écran),
	// la minuterie part avec elle et ne touche jamais un objet réutilisé.
	lv_timer_t *tm = lv_timer_create(notif_expiree, reste, voile);
	lv_timer_set_repeat_count(tm, 1);
	lv_obj_add_event_cb(voile, notif_supprimee, LV_EVENT_DELETE, tm);
}

namespace {
// Texte de pourcentage : espace avant « % » sauf en anglais, japonais et
// chinois, où l'usage colle le signe au nombre.
void texte_pourcent(char *b, size_t n, int v)
{
	const Langue l = langue_actuelle();
	const bool colle = l == Langue::EN || l == Langue::JA || l == Langue::ZH;
	std::snprintf(b, n, colle ? "%d%%" : "%d %%", v);
}

// A computer on the cable: its name is known, or HDMI has a signal.
bool ordinateur_present() { return !vide(g_d.machine) || g_hdmi.signal; }

// Accueil « Horloge » : l'heure en grand, la date, puis l'adresse du
// boîtier et l'appareil KVM Remote connecté sur une ligne.
void accueil_horloge(lv_obj_t *s)
{
	lv_obj_t *h = texte_(s, heure_texte(), &inter_600_44, titre(), 0, 58);
	lv_obj_set_width(h, W);
	lv_obj_set_style_text_align(h, LV_TEXT_ALIGN_CENTER, 0);
	lv_obj_t *d = texte_(s, date_texte(), F_500_13(), texte2(), 0, 116);
	lv_obj_set_width(d, W);
	lv_obj_set_style_text_align(d, LV_TEXT_ALIGN_CENTER, 0);

	if (g_verrou != Verrou::SANS)
		rond_verrou(s, W - MARGE_ETAT - ROND);

	// Pastille d'état : l'adresse du boîtier, puis l'appareil KVM Remote en
	// ligne (point vert) s'il y en a un. Chaque élément se place après la
	// largeur réelle du précédent, quelle que soit la langue.
	// Public mode, locked: only whether a computer is connected.
	const Appareil *en_ligne = nullptr;
	for (const Appareil &ap : g_appareils)
		if (ap.en_ligne && !en_ligne)
			en_ligne = &ap;
	lv_obj_t *e = boite(s, 0, 170, 0, 28, surface(), 14);
	lv_obj_set_width(e, LV_SIZE_CONTENT);
	lv_obj_set_style_pad_left(e, 12, 0);
	lv_obj_set_style_pad_right(e, 12, 0);
	if (publique()) {
		point(e, ordinateur_present() ? vert() : texte3(), 0, 11, 6);
		texte_(e, tr(ordinateur_present() ? T::ORDINATEUR : T::AUCUNE_MACHINE), F_500_12(), texte2(), 12, 6);
		lv_obj_update_layout(e);
		lv_obj_set_x(e, (W - lv_obj_get_width(e)) / 2);
		return;
	}
	icone(e, &ic_wifi_s, vide(g_d.ip) ? texte3() : texte2(), 0, 6);
	lv_obj_t *t1 = texte_(e, vide(g_d.ip) ? tr(T::HORS_RESEAU) : g_d.ip, F_500_12(), texte2(), 22, 6);
	if (en_ligne) {
		lv_obj_update_layout(t1);
		const int32_t xp = 22 + lv_obj_get_width(t1) + 14;
		point(e, vert(), xp, 11, 6);
		borner(texte_(e, en_ligne->nom.c_str(), F_500_12(), texte2(), xp + 12, 6), W - 2 * MARGE - 24 - xp - 12);
	}
	lv_obj_update_layout(e);
	lv_obj_set_x(e, (W - lv_obj_get_width(e)) / 2);
}


// Accueil « Tableau de bord » : la barre d'état, quatre tuiles de 68 px,
// deux par rangée, 8 px d'écart (34 + 68 + 8 + 68 = 178), puis le Wi-Fi et
// l'adresse sur une ligne de 36 px (186 à 222, la pagination est à 230).
void accueil_tableau(lv_obj_t *s)
{
	bool un_en_ligne = false;
	for (const Appareil &ap : g_appareils)
		un_en_ligne = un_en_ligne || ap.en_ligne;
	barre_etat(s, un_en_ligne, true, true);
	const int32_t w = W - 2 * MARGE, tw = (w - 8) / 2, th = 68;
	char t[4][40];
	if (g_sys.temperature >= 0)
		std::snprintf(t[0], sizeof t[0], "%d \xC2\xB0" "C", g_sys.temperature);
	else
		std::snprintf(t[0], sizeof t[0], "-");
	if (g_sys.processeur >= 0)
		texte_pourcent(t[1], sizeof t[1], g_sys.processeur);
	else
		std::snprintf(t[1], sizeof t[1], "-");
	// Mémoire en pour cent de MemTotal : « 177 / 341 Mo » ne tenait pas dans
	// une tuile de portrait (rendus du 01/12, 3 langues).
	if (g_sys.memoire_totale_ko > 0)
		texte_pourcent(t[2], sizeof t[2],
			       static_cast<int>((100 * g_sys.memoire_utilisee_ko + g_sys.memoire_totale_ko / 2) /
						g_sys.memoire_totale_ko));
	else
		std::snprintf(t[2], sizeof t[2], "-");
	if (g_sys.allume_s >= 0) {
		const long long j = g_sys.allume_s / 86400, h = g_sys.allume_s % 86400 / 3600, m = g_sys.allume_s % 3600 / 60;
		if (j > 0)
			std::snprintf(t[3], sizeof t[3], tr(T::DUREE_JH), static_cast<int>(j), static_cast<int>(h));
		else
			std::snprintf(t[3], sizeof t[3], tr(T::DUREE_HM), static_cast<int>(h), static_cast<int>(m));
	} else {
		std::snprintf(t[3], sizeof t[3], "-");
	}
	// Température : ambre au-delà de 70 °C, rouge au-delà de 85 °C (seuils
	// courants des puces ARM, à confirmer par mesure sur le Go+).
	const lv_color_t ct = g_sys.temperature > 85 ? rouge() : g_sys.temperature > 70 ? ambre() : texte();
	const T noms[4] = { T::TEMPERATURE, T::PROCESSEUR, T::MEMOIRE_VIVE, T::ALLUME_DEPUIS };
	for (int i = 0; i < 4; ++i) {
		lv_obj_t *c = boite(s, MARGE + (i % 2) * (tw + 8), 34 + (i / 2) * (th + 8), tw, th, surface(), RAYON);
		texte_(c, tr(noms[i]), F_500_11(), texte3(), 12, 12);
		// 18 px, ou 15 si la valeur ne tient pas (« 3 д 4 ч » en portrait).
		const lv_font_t *f = lv_text_get_width(t[i], lv_strlen(t[i]), F_600_18(), 0) <= tw - 24 ? F_600_18() : F_600_15();
		borner(texte_(c, t[i], f, i == 0 ? ct : texte(), 12, 32), tw - 24);
	}
	lv_obj_t *r = boite(s, MARGE, 186, w, 36, surface(), RAYON_PETIT);
	if (publique()) {
		// Locked: whether a computer is connected, instead of the network.
		const bool oui = ordinateur_present();
		icone(r, &ic_monitor_s, oui ? texte2() : texte3(), 11, 10);
		lv_obj_t *o = texte_(r, tr(oui ? T::ORDINATEUR : T::AUCUNE_MACHINE), F_500_12(), texte2(), 36, 10);
		if (oui) {
			lv_obj_t *c = texte_(r, tr(T::CONNECTE), F_600_13(), texte(), 0, 9);
			lv_obj_update_layout(c);
			lv_obj_set_x(c, w - 12 - lv_obj_get_width(c));
			borner(o, w - 12 - lv_obj_get_width(c) - 8 - 36);
		} else {
			borner(o, w - 12 - 36);
		}
		return;
	}
	icone(r, &ic_wifi_s, vide(g_d.ssid) ? texte3() : texte2(), 12, 10);
	lv_obj_t *n = texte_(r, vide(g_d.ssid) ? "-" : g_d.ssid, F_500_12(), texte2(), 36, 10);
	lv_obj_t *ip = texte_(r, vide(g_d.ip) ? "-" : g_d.ip, F_600_13(), texte(), 0, 9);
	lv_obj_update_layout(ip);
	lv_obj_set_x(ip, w - 12 - lv_obj_get_width(ip));
	// Le nom du Wi-Fi s'arrête 8 px avant l'adresse, qui n'est jamais tronquée.
	borner(n, w - 12 - lv_obj_get_width(ip) - 8 - 36);
}
} // namespace


namespace {
// Accueil « Complet » : l'ordinateur, le réseau et les appareils.
void accueil_complet(lv_obj_t *s)
{
	bool un_en_ligne = g_appareils.empty() && g_d.demo && !vide(nom_appareil());
	for (const Appareil &ap : g_appareils)
		un_en_ligne = un_en_ligne || ap.en_ligne;
	barre_etat(s, un_en_ligne, false, true);

	// 26/12, demande d'Emm : carte de l'ordinateur plus fine pour faire tenir
	// plus d'informations, sans cible trop petite. Quatre blocs :
	//  - l'ordinateur sur deux lignes (nom, puis système, définition, cadence) ;
	//  - trois lignes d'informations, chacune sa propre cible (Adresse ouvre
	//    le Wi-Fi, KVM Remote les appareils, Tailscale l'accès à distance) ;
	//  - la barre des Réglages (demande du 24/12, gardée).
	// Hauteurs : 36 px par ligne en portrait, 32 en paysage, les 32 px d'une
	// cible au doigt ; tout finit au-dessus des points de page (H - 10).
	const bool p = portrait();
	const int32_t wc = W - 2 * MARGE;
	const int32_t y_carte = p ? 40 : 36, h_carte = p ? 56 : 48;
	const int32_t h_ligne = p ? 36 : 32;
	const int32_t y_info = y_carte + h_carte + 6;
	const int32_t y_barre = y_info + 3 * h_ligne + 6;
	const int32_t h_barre = LV_MIN(p ? 36 : 32, H - 14 - y_barre);

	// Carte de l'ordinateur : toute la carte ouvre la page Ordinateur. Sans
	// icône : le nom et sa ligne partent de x 12 et ont 24 px de plus (rendu
	// du 26/12 : « 60 i/s » coupé en portrait avec l'icône).
	const bool rien = !ordinateur_present();
	const int32_t wt = wc - 12 - 34; // jusqu'au chevron (16 px) moins 18 px
	const char *nom = rien ? tr(T::AUCUNE_MACHINE) : !vide(g_d.machine) ? g_d.machine : tr(T::ORDINATEUR);
	char ligne[96];
	if (rien) {
		// L'aide (« Branche un ordinateur en HDMI et en USB ») tient en
		// portrait sur deux lignes ; en paysage, une seule ligne de 214 px ne
		// la contient dans aucune langue (rendu du 26/12) : « HDMI · USB ».
		std::snprintf(ligne, sizeof ligne, "%s", p ? tr(T::AUCUNE_MACHINE_AIDE) : "HDMI \xC2\xB7 USB");
	} else {
		char def[48];
		if (g_hdmi.signal)
			std::snprintf(def, sizeof def, "%dx%d \xC2\xB7 %d %s", g_hdmi.largeur, g_hdmi.hauteur, g_hdmi.ips, tr(T::IPS));
		else
			std::snprintf(def, sizeof def, "3456x2234 \xC2\xB7 60 %s", tr(T::IPS));
		// Système devant (« macOS 27 ») s'il tient sur la ligne, sinon la
		// définition seule : elle n'est jamais coupée.
		const char *sys = !vide(g_d.machine) && !vide(g_d.systeme) ? g_d.systeme : "HDMI";
		std::snprintf(ligne, sizeof ligne, "%s \xC2\xB7 %s", sys, def);
		if (lv_text_get_width(ligne, lv_strlen(ligne), F_500_11(), 0) > wt)
			std::snprintf(ligne, sizeof ligne, "%s", def);
	}
	// Nom en 18 px en portrait s'il tient, sinon 15 (« Ningún ordenador »).
	const lv_font_t *fn = p && lv_text_get_width(nom, lv_strlen(nom), F_600_18(), 0) <= wt ? F_600_18() : F_600_15();
	const int32_t hn = lv_font_get_line_height(fn), hl = lv_font_get_line_height(F_500_11());
	// Sans ordinateur, en portrait : l'aide revient à la ligne et la carte
	// grandit d'autant (18 px de libre au-dessus des points de page).
	lv_obj_t *c = boite(s, MARGE, y_carte, wc, h_carte, surface(), RAYON_PETIT);
	cible(c, Action::OUVRIR_ORDINATEUR, 0, surface2());
	lv_obj_t *tn = texte_(c, nom, fn, rien ? texte() : titre(), 12, 0);
	borner(tn, wt);
	lv_obj_t *tl = texte_(c, ligne, F_500_11(), texte2(), 12, 0);
	lv_obj_set_width(tl, wt);
	int32_t h_aide = hl;
	if (rien && p) {
		lv_label_set_long_mode(tl, LV_LABEL_LONG_WRAP);
		lv_obj_update_layout(tl);
		h_aide = lv_obj_get_height(tl);
	} else {
		lv_label_set_long_mode(tl, LV_LABEL_LONG_DOT);
		lv_obj_set_height(tl, hl); // une ligne : sans hauteur, LONG_DOT revient à la ligne
	}
	const int32_t h_c = LV_MAX(h_carte, hn + h_aide + 2 + 2 * (p ? 9 : 6));
	lv_obj_set_height(c, h_c);
	const int32_t yn = (h_c - hn - 2 - h_aide) / 2;
	lv_obj_set_y(tn, yn);
	lv_obj_set_y(tl, yn + hn + 2);
	icone(c, &ic_next, texte3(), wc - 28, (h_c - 16) / 2);
	const int32_t dy = h_c - h_carte; // les blocs suivants descendent d'autant

	// Trois lignes d'informations dans une carte, légende à gauche, valeur à
	// droite, comme les réglages d'iOS. L'IP n'est jamais tronquée.
	lv_obj_t *a = boite(s, MARGE, y_info + dy, wc, 3 * h_ligne, surface(), RAYON_PETIT);
	lv_obj_set_style_clip_corner(a, true, 0);
	struct Ligne {
		const lv_image_dsc_t *ic;
		lv_color_t teinte;
		const char *legende, *valeur;
		bool tronquable;
		lv_color_t couleur_valeur;
		Action action;
	};
	// KVM Remote : aucun appareil, « Associer » en couleur ; un en ligne,
	// « Connecté » et son nom ; tous hors ligne, leur nombre en gris.
	const Appareil *en_ligne = nullptr;
	for (const Appareil &ap : g_appareils)
		if (ap.en_ligne && !en_ligne)
			en_ligne = &ap;
	char nombre[48];
	if (g_appareils.size() == 1)
		std::snprintf(nombre, sizeof nombre, "%s", tr(T::APPAREIL_UN));
	else
		std::snprintf(nombre, sizeof nombre, tr(T::APPAREILS_N), static_cast<int>(g_appareils.size()));
	const bool exemple = g_appareils.empty() && g_d.demo && !vide(nom_appareil());
	Ligne remote { &ic_phone_s, texte3(), "KVM Remote", tr(T::ASSOCIER), false, accent(), Action::OUVRIR_APPAREILS };
	if (en_ligne)
		remote = Ligne { &ic_phone_s, vert(), tr(T::CONNECTE), en_ligne->nom.c_str(), true, texte(), Action::OUVRIR_APPAREILS };
	else if (exemple)
		remote = Ligne { &ic_phone_s, vert(), tr(T::CONNECTE), nom_appareil(), true, texte(), Action::OUVRIR_APPAREILS };
	else if (!g_appareils.empty())
		remote = Ligne { &ic_phone_s, texte3(), "KVM Remote", nombre, false, texte2(), Action::OUVRIR_APPAREILS };
	// Remote access: the address of the connected VPN, else its state.
	const Acces acces = acces_principal(g_distance, g_netbird);
	const bool vpn = acces.d->etat == "Running" && !acces.d->ip.empty();
	const Ligne lignes[3] = {
		{ &ic_wifi_s, texte3(), tr(T::ADRESSE), vide(g_d.ip) ? tr(T::HORS_RESEAU) : g_d.ip, false, texte(), Action::OUVRIR_WIFI },
		remote,
		{ &ic_globe_s, vpn ? vert() : texte3(), acces.nom, vpn ? acces.d->ip.c_str() : texte_reseau(acces.d->etat),
		  false, vpn ? texte() : texte2(), Action::OUVRIR_DISTANCE },
	};
	const int32_t f = lv_font_get_line_height(F_600_13());
	for (int i = 0; i < 3; ++i) {
		const int32_t y = i * h_ligne;
		// Chaque ligne est sa propre cible, toute la largeur et toute sa hauteur.
		lv_obj_t *r = boite(a, 0, y, wc, h_ligne, surface(), 0);
		cible(r, lignes[i].action, 0, surface2());
		icone(r, lignes[i].ic, lignes[i].teinte, 12, (h_ligne - 14) / 2);
		lv_obj_t *leg = texte_(r, lignes[i].legende, F_500_12(), texte3(), 32, (h_ligne - f) / 2 + 1);
		lv_obj_update_layout(leg);
		const int32_t x0 = 32 + lv_obj_get_width(leg) + 12;
		// Un état traduit (« Nicht eingerichtet ») passe en 12 puis 11 px
		// plutôt que d'être coupé ; un nom d'appareil, lui, peut l'être.
		const lv_font_t *fv = F_600_13();
		const char *tv = lignes[i].valeur;
		for (const lv_font_t *g : { F_500_12(), F_500_11() })
			if (lv_text_get_width(tv, lv_strlen(tv), fv, 0) > wc - 12 - x0)
				fv = g;
		lv_obj_t *v = texte_(r, tv, fv, lignes[i].couleur_valeur, 0, (h_ligne - lv_font_get_line_height(fv)) / 2);
		if (lignes[i].tronquable)
			borner(v, wc - 12 - x0);
		lv_obj_set_style_text_align(v, LV_TEXT_ALIGN_RIGHT, 0);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, wc - 12 - lv_obj_get_width(v));
		if (i)
			boite(a, 32, y, wc - 44, 1, filet(), 0);
	}

	// Barre des Réglages : toute la largeur.
	lv_obj_t *b = boite(s, MARGE, y_barre + dy, wc, h_barre, surface(), RAYON_PETIT);
	cible(b, Action::OUVRIR_REGLAGES, 0, surface2());
	icone(b, &ic_grid_s, accent(), 12, (h_barre - 14) / 2);
	borner(texte_(b, tr(T::REGLAGES), F_600_13(), texte(), 34, (h_barre - 17) / 2), wc - 34 - 36);
	icone(b, &ic_next, texte3(), wc - 30, (h_barre - 16) / 2);
}
} // namespace

// 1. ACCUEIL : disposition choisie dans la page Écran (Complet, Horloge,
// Tableau de bord, ou les trois à tour de rôle). Plus d'économiseur séparé
// (demande d'Emm le 01/12) : en veille, l'accueil reste et l'éclairage baisse.
lv_obj_t *page_accueil()
{
	lv_obj_t *s = ecran_vide();
	switch (accueil_vue()) {
	case 1: accueil_horloge(s); break;
	case 2: accueil_tableau(s); break;
	default: accueil_complet(s); break;
	}
	// Deux pages au premier niveau : Accueil et Réglages, on passe de l'une à
	// l'autre en glissant ; l'écran Agent apparaît par dessus quand une
	// demande arrive.
	pagination(s, 0, 2);
	// Public mode, locked: no card with the name of a paired device or the
	// version of an update; the update card comes after the code.
	if (annonce_active()) {
		if (!publique() || !g_annonce_genre.empty())
			annonce_dessiner(s);
	} else if (maj_a_annoncer() && !publique()) {
		notification_maj(s);
	}
	if (ia_active(static_cast<long long>(std::time(nullptr))))
		ia_dessiner(s);
	// En veille, tout l'écran réveille, sans éclairage à l'appui : le premier
	// toucher ne fait que réveiller, il n'ouvre rien par mégarde.
	if (g_veille) {
		lv_obj_t *z = zone(s, 0, 0, W, H, 0, Action::REVEIL);
		lv_obj_set_style_bg_opa(z, LV_OPA_TRANSP, LV_STATE_PRESSED);
	}
	return s;
}

// 2. AGENT : une demande d'autorisation, approuvable sur le boîtier même.
lv_obj_t *page_agent()
{
	lv_obj_t *s = ecran_vide();
	barre_etat(s, true);

	// Carte 34 à 170, boutons 178 à 222 : la pagination commence à 230.
	lv_obj_t *c = boite(s, MARGE, 34, W - 2 * MARGE, 136, surface(), RAYON);
	const int32_t w2 = (W - 2 * MARGE - 10) / 2;
	if (publique()) {
		// Locked: only that a request is waiting. Deny works at once; who
		// asks, the question and Allow come after the code.
		icone(c, &ic_lock_s, accent(), 14, 14);
		borner(texte_(c, tr(T::DEMANDE_ATTEND), F_600_13(), texte(), 36, 14), W - 2 * MARGE - 50);
		lv_obj_t *t = texte_(c, tr(T::DEMANDE_CODE), F_500_12(), texte2(), 14, 42);
		lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
		lv_obj_set_width(t, W - 2 * MARGE - 28);
		lv_obj_set_style_text_line_space(t, 2, 0);
		cible(bouton(s, MARGE, 178, w2, 44, surface2(), texte(), &ic_x, tr(T::REFUSER), { tr(T::MONTRER) }),
		      Action::REFUSER, 0, surface());
		cible(bouton(s, MARGE + w2 + 10, 178, w2, 44, texte(), fond(), &ic_lock_s, tr(T::MONTRER), { tr(T::REFUSER) }),
		      Action::DEVERROUILLER, 0, texte2());
		return s;
	}
	// Demande d'accord d'une application : son nom en titre, sa question à
	// la place de la commande, et une mise en garde générale.
	const bool acc = g_accord.actif;
	icone(c, acc ? &ic_shield_s : &ic_sparkles_s, accent(), 14, 14);
	lv_obj_t *titre_ = texte_(c, acc ? g_accord.appli.c_str() : tr(T::AGENT_TITRE), F_600_13(), texte(), 36, 14);
	lv_obj_set_width(titre_, W - 2 * MARGE - 50);
	lv_label_set_long_mode(titre_, LV_LABEL_LONG_DOT);
	// Origine sur une ligne, ou deux en portrait si elle ne tient pas : la
	// suite de la carte descend d'autant (le portrait a 30 px de plus).
	lv_obj_t *orig = texte_(c, tr(acc ? T::ACCORD_ORIGINE : T::AGENT_ORIGINE), F_500_11(), texte3(), 14, 34);
	lv_obj_set_width(orig, W - 2 * MARGE - 28);
	lv_label_set_long_mode(orig, portrait() ? LV_LABEL_LONG_WRAP : LV_LABEL_LONG_DOT);
	if (!portrait()) {
		lv_obj_set_user_data(orig, lv_strdup(lv_label_get_text(orig)));
		lv_obj_add_flag(orig, PEUT_TRONQUER);
	}
	lv_obj_update_layout(orig);
	const int32_t dy = lv_obj_get_height(orig) - lv_font_get_line_height(F_500_11());
	lv_obj_set_height(c, 136 + dy);

	// La commande à autoriser s'affiche sur DEUX lignes (environ 46 caractères
	// en JetBrains Mono 12) : on n'approuve pas une commande qu'on ne voit pas.
	// Au delà, points de suspension ; la commande complète reste dans l'app.
	lv_obj_t *cmd = boite(c, 10, 54 + dy, W - 2 * MARGE - 20, 52, surface2(), 10);
	int32_t plus = 0; // hauteur ajoutée par une question de plus de deux lignes
	if (acc) {
		// La question est montrée en entier (on n'autorise pas ce qu'on ne lit
		// pas) : 120 octets au plus côté serveur, soit 4 lignes ; la boîte et
		// la carte grandissent d'autant.
		lv_obj_t *t = texte_(cmd, g_accord.question.c_str(), F_500_12(), texte(), 10, 8);
		lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
		lv_obj_set_width(t, W - 2 * MARGE - 20 - 20);
		lv_obj_set_style_text_line_space(t, 2, 0);
		lv_obj_update_layout(t);
		plus = std::max<int32_t>(0, lv_obj_get_height(t) + 16 - 52);
		lv_obj_set_height(cmd, 52 + plus);
		lv_obj_set_height(c, 136 + dy + plus);
	} else {
		texte_(cmd, "$", &mono_500_12, texte3(), 10, 10);
		lv_obj_t *t = texte_(cmd, g_d.commande, &mono_500_12, texte(), 24, 10);
		lv_obj_set_user_data(t, lv_strdup(g_d.commande));
		lv_label_set_long_mode(t, LV_LABEL_LONG_DOT);
		lv_obj_set_size(t, W - 2 * MARGE - 20 - 34, 2 * lv_font_get_line_height(&mono_500_12) + 2);
		lv_obj_set_style_text_line_space(t, 2, 0);
		lv_obj_add_flag(t, PEUT_TRONQUER);
	}

	icone(c, &ic_shield_s, ambre(), 14, 114 + dy + plus);
	texte_(c, tr(acc ? T::ACCORD_RISQUE : T::AGENT_RISQUE), F_500_12(), texte2(), 34, 113 + dy + plus);

	// Boutons à 8 px sous la carte (178 en paysage).
	const int32_t yb = 34 + 136 + dy + plus + 8;
	cible(bouton(s, MARGE, yb, w2, 44, surface2(), texte(), &ic_x, tr(T::REFUSER), { tr(T::AUTORISER) }),
	      Action::REFUSER, 0, surface());
	cible(bouton(s, MARGE + w2 + 10, yb, w2, 44, texte(), fond(), &ic_check, tr(T::AUTORISER), { tr(T::REFUSER) }),
	      Action::AUTORISER, 0, texte2());
	// Pas de points de pagination : l'écran Agent passe par dessus les pages,
	// il ne fait pas partie de celles qu'on parcourt en glissant.
	return s;
}

void en_tete(lv_obj_t *s, const char *titre); // plus bas, avec les sous-pages

namespace {
std::string g_appair_code;      // « 8F2K41QXZM », vide sans appairage en cours
std::string g_appair_empreinte; // SHA-256 du certificat HTTPS, en hexadécimal
}
void associer_choisir(const std::string &code, const std::string &empreinte)
{
	g_appair_code = code;
	g_appair_empreinte = empreinte;
}

// 3. ASSOCIER : un QR code que l'app KVM Remote lit pour se configurer seule
// (adresse, empreinte du certificat, jeton d'association).
lv_obj_t *page_associer()
{
	lv_obj_t *s = ecran_vide();
	// Sous-page ouverte depuis l'accueil : en-tête avec retour (32 px, la
	// carte commence à 34 comme avant sous la barre d'état).
	en_tete(s, "KVM Remote");

	// Avec un code d'appairage (tiré par l'hôte à l'ouverture, 2 min, usage
	// unique) : le QR porte l'adresse, l'empreinte du certificat et le code,
	// que KVM Remote envoie à /api/auth/pair. Lien universel (30/11) : avec
	// l'app, iOS l'ouvre directement ; sans, la page renvoie sur l'App Store.
	// Tout est après le « # » : jamais envoyé au serveur de la page. Sans code (pas d'hôte, ou
	// échec) : le QR ouvre la fiche App Store et l'adresse est écrite en bas.
	const bool appairage = g_d.demo || !g_appair_code.empty();
	char charge_buf[256];
	const char *charge = URL_APP;
	if (g_d.demo) {
		charge = "https://emmgr23.github.io/pair#h=192.168.1.42&fp=4f1c9a&t=8F2K41QXZM";
	} else if (appairage) {
		std::snprintf(charge_buf, sizeof charge_buf, "https://emmgr23.github.io/pair#h=%s&fp=%s&t=%s", g_d.ip,
			      g_appair_empreinte.c_str(), g_appair_code.c_str());
		charge = charge_buf;
	}
	// Code lisible, par groupes de 4 (« 8F2K 41QX ZM ») : à taper à la main
	// si l'appareil photo ne lit pas le QR.
	char code_txt[24] = "8F2K 41QX ZM";
	if (!g_d.demo && appairage) {
		size_t j = 0;
		for (size_t i = 0; i < g_appair_code.size() && j + 2 < sizeof code_txt; ++i) {
			if (i && i % 4 == 0)
				code_txt[j++] = ' ';
			code_txt[j++] = g_appair_code[i];
		}
		code_txt[j] = 0;
	}
	// QR : 104 px de modules dans un carré blanc de 120, 8 px de marge
	// blanche, le minimum que les lecteurs exigent autour du code.
	auto qr_dans = [&](lv_obj_t *parent, int32_t x, int32_t y) {
		lv_obj_t *fondqr = boite(parent, x, y, 120, 120, lv_color_hex(0xFFFFFF), 12);
		lv_obj_t *qr = lv_qrcode_create(fondqr);
		lv_qrcode_set_size(qr, 104);
		lv_qrcode_set_dark_color(qr, lv_color_hex(0x000000));
		lv_qrcode_set_light_color(qr, lv_color_hex(0xFFFFFF));
		lv_qrcode_update(qr, charge, lv_strlen(charge));
		lv_obj_set_pos(qr, 8, 8);
	};
	const int32_t wc = W - 2 * MARGE;

	if (portrait()) {
		// Portrait (216 x 222 de carte) : QR centré en haut, puis le titre, le
		// texte en une phrase qui revient à la ligne, et l'adresse en bas.
		lv_obj_t *c = boite(s, MARGE, 34, wc, 222, surface(), RAYON);
		qr_dans(c, (wc - 120) / 2, 12);
		lv_obj_t *t = texte_(c, tr(T::ASSOCIER), F_600_15(), texte(), 14, 142);
		lv_obj_update_layout(t);
		// Les deux lignes du paysage (« Installe\nKVM Remote ») deviennent
		// une phrase : le retour à la ligne se fait selon la largeur.
		char phrase[192];
		std::snprintf(phrase, sizeof phrase, "%s", tr(appairage ? T::ASSOCIER_AIDE : T::APP_INSTALLER));
		for (char *q = phrase; *q; ++q)
			if (*q == '\n')
				*q = ' ';
		lv_obj_t *l = texte_(c, phrase, F_500_12(), texte2(), 14, 142 + lv_obj_get_height(t) + 4);
		lv_obj_set_width(l, wc - 28);
		lv_label_set_long_mode(l, LV_LABEL_LONG_WRAP);
		lv_obj_set_style_text_line_space(l, 2, 0);
		if (appairage) {
			icone(c, &ic_lock_s, texte3(), 14, 196);
			texte_(c, code_txt, &mono_500_12, texte(), 34, 196);
		} else {
			icone(c, &ic_wifi_s, texte3(), 14, 196);
			texte_(c, ou_tiret(g_d.ip), F_600_13(), texte(), 34, 194);
		}
		return s;
	}

	lv_obj_t *c = boite(s, MARGE, 34, wc, 184, surface(), RAYON);
	qr_dans(c, 12, 32);
	texte_(c, tr(T::ASSOCIER), F_600_18(), texte(), 144, 32);
	if (appairage) {
		lv_obj_t *l = texte_(c, tr(T::ASSOCIER_AIDE), F_500_12(), texte2(), 144, 58);
		lv_obj_set_style_text_line_space(l, 2, 0);
		texte_(c, tr(T::CODE), F_500_11(), texte3(), 144, 104);
		texte_(c, code_txt, &mono_500_12, texte(), 144, 120);
		icone(c, &ic_lock_s, texte3(), 12, 162);
		texte_(c, tr(g_d.demo ? T::ASSOCIER_PIED : T::ASSOCIER_UNIQUE), F_500_11(), texte3(), 32, 162);
	} else {
		lv_obj_t *l = texte_(c, tr(T::APP_INSTALLER), F_500_12(), texte2(), 144, 58);
		lv_obj_set_style_text_line_space(l, 2, 0);
		lv_obj_t *l2 = texte_(c, tr(T::APP_AJOUTER), F_500_12(), texte3(), 144, 100);
		lv_obj_set_style_text_line_space(l2, 2, 0);
		// Adresse en entier, jamais tronquée (15 caractères au plus).
		icone(c, &ic_wifi_s, texte3(), 12, 162);
		lv_obj_t *leg = texte_(c, tr(T::ADRESSE), F_500_11(), texte3(), 32, 162);
		lv_obj_update_layout(leg);
		texte_(c, ou_tiret(g_d.ip), F_600_13(), texte(), 32 + lv_obj_get_width(leg) + 8, 160);
	}
	return s;
}

// 4. RÉGLAGES : neuf tuiles, un point vert pour ce qui est actif.
lv_obj_t *page_reglages()
{
	lv_obj_t *s = ecran_vide();
	texte_(s, tr(T::REGLAGES), F_600_18(), texte(), MARGE, 6);
	lv_obj_t *hr = texte_(s, heure_texte(), F_600_13(), texte2(), 0, 9);
	lv_obj_update_layout(hr);
	lv_obj_set_x(hr, W - MARGE - lv_obj_get_width(hr));

	struct Tuile {
		const lv_image_dsc_t *ic;
		const char *nom;
		bool actif;
		Action action; // RETOUR = pas encore de page derrière cette tuile
	};
	const Action rien = Action::RETOUR;
	const Tuile tuiles[9] = {
		{ &ic_wifi, tr(T::T_WIFI), true, Action::OUVRIR_WIFI },	{ &ic_usb, tr(T::T_USB), true, Action::OUVRIR_USB },
		{ &ic_terminal, tr(T::T_SSH), true, Action::OUVRIR_SSH },		{ &ic_sparkles, tr(T::T_IA), true, Action::OUVRIR_IA },
		{ &ic_history, tr(T::T_MEMOIRE), false, Action::OUVRIR_MEMOIRE },		{ &ic_sun, tr(T::T_ECRAN), false, Action::OUVRIR_ECRAN },
		{ &ic_globe, tr(T::T_DISTANCE), true, Action::OUVRIR_DISTANCE },		{ &ic_grid, tr(T::T_APPS), false, Action::OUVRIR_APPLIS },
		{ &ic_more, tr(T::T_PLUS), false, Action::OUVRIR_PLUS },
	};
	// 3 colonnes et 2 écarts de 6 : 82 px en paysage (12 + 260 + 12 = 284),
	// plus étroites en portrait (marges et écarts ci-dessous).
	// En portrait, marges de 6 et écarts de 4 : tuiles de 73 px, 61 px de
	// texte entre les 6 px de bord (« Программы » en 11 px n'entrait pas dans
	// 59 px ; mesuré par le contrôle BORD).
	const int32_t mx = portrait() ? 6 : MARGE, gap = portrait() ? 4 : 6, y0 = 38;
	// Hauteur : 56 px en paysage ; en portrait (284 px), les 3 rangées
	// prennent la hauteur jusqu'à 22 px du bas (la pagination est à 274) :
	// (284 - 38 - 22 - 2 x 4) / 3 = 72 px.
	const int32_t tw = (W - 2 * mx - 2 * gap) / 3, th = portrait() ? (H - y0 - 22 - 2 * gap) / 3 : 56;
	for (int i = 0; i < 9; ++i) {
		int32_t x = mx + (i % 3) * (tw + gap);
		int32_t y = y0 + (i / 3) * (th + gap);
		lv_obj_t *t = boite(s, x, y, tw, th, surface(), RAYON_PETIT);
		if (tuiles[i].action != Action::RETOUR)
			cible(t, tuiles[i].action);
		// Sur le boîtier (hors démo), une tuile sans page derrière est grisée, et
		// seul le Wi-Fi a un vrai point d'état (connecté = un réseau connu).
		const bool eteinte = !g_d.demo && tuiles[i].action == rien;
		// Points d'état sur le boîtier : Wi-Fi associé, ordinateur relié en
		// USB, SSH actif, Tailscale ou NetBird connecté.
		const bool reel = (i == 0 && !vide(g_d.ssid)) || (i == 1 && g_usb.hote) || (i == 2 && g_ssh_actif) ||
				  (i == 6 && acces_principal(g_distance, g_netbird).d->etat == "Running");
		const bool actif = g_d.demo ? tuiles[i].actif : reel;
		// Icône et nom recentrés dans la hauteur de la tuile (+4 px en portrait).
		const int32_t dy = (th - 56) / 2;
		icone(t, tuiles[i].ic, eteinte ? texte3() : texte(), (tw - 22) / 2, 9 + dy);
		lv_obj_t *l = texte_(t, tuiles[i].nom, F_500_11(), eteinte ? texte3() : texte2(), 0, 36 + dy);
		lv_obj_set_width(l, tw);
		lv_obj_set_style_text_align(l, LV_TEXT_ALIGN_CENTER, 0);
		if (actif)
			point(t, vert(), tw - 12, 8, 5);
	}
	pagination(s, 1, 2);
	return s;
}

// 5. WI-FI : le réseau actuel, puis les deux façons d'en changer.
void en_tete(lv_obj_t *s, const char *titre);
lv_obj_t *page_wifi()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, "Wi-Fi");

	lv_obj_t *c = boite(s, MARGE, 38, W - 2 * MARGE, 90, surface(), RAYON);
	texte_(c, tr(T::WIFI_ACTUEL), F_500_11(), texte3(), 14, 12);
	// IP en entier sur la ligne de légende, alignée à droite : elle n'est
	// jamais tronquée, contrairement au nom du réseau (32 octets au plus).
	lv_obj_t *ip = texte_(c, ou_tiret(g_d.ip), F_500_11(), texte3(), 0, 12);
	lv_obj_update_layout(ip);
	lv_obj_set_x(ip, W - 2 * MARGE - 14 - lv_obj_get_width(ip));
	borner(texte_(c, ou_tiret(g_d.ssid), F_700_22(), texte(), 14, 28), W - 2 * MARGE - 28);
	// Qualité et bande, lues sur le boîtier depuis le 22/12 (exemple dans
	// les rendus : excellente, 5 GHz).
	const int niveau = g_d.demo ? 4 : g_d.wifi_niveau;
	const int ghz = g_d.demo ? 5 : g_d.wifi_ghz;
	if (niveau > 0) {
		static const T noms[] = { T::WIFI_FAIBLE, T::WIFI_MOYEN, T::WIFI_BON, T::WIFI_QUALITE };
		icone(c, &ic_signal_s, niveau >= 3 ? vert() : niveau == 2 ? ambre() : rouge(), 14, 63);
		char q[64];
		if (ghz > 0)
			std::snprintf(q, sizeof q, "%s  \xC2\xB7  %s GHz", tr(noms[niveau - 1]), ghz == 2 ? "2.4" : ghz == 5 ? "5" : "6");
		else
			std::snprintf(q, sizeof q, "%s", tr(noms[niveau - 1]));
		texte_(c, q, F_500_12(), texte2(), 34, 62);
	}

	// Choisir un réseau (23/12) : sur l'écran du boîtier, liste puis mot de
	// passe au clavier. Le réglage par le Wi-Fi du boîtier depuis un
	// téléphone (19/12) échouait à la vérification du mot de passe (journal
	// de hostapd : 27 essais de l'iPhone refusés), Emm l'a écarté. Ligne de 44 px.
	lv_obj_t *l = boite(s, MARGE, 136, W - 2 * MARGE, 44, surface(), RAYON);
	zone(l, 0, 0, W - 2 * MARGE, 44, RAYON, Action::OUVRIR_WIFI_RESEAUX);
	borner(texte_(l, tr(T::WIFI_CHOISIR), F_600_13(), texte(), 14, 13), W - 2 * MARGE - 50);
	icone(l, &ic_next, texte3(), W - 2 * MARGE - 28, 14);
	// Réseaux enregistrés (23/12, demande d'Emm) : les voir et les oublier.
	lv_obj_t *e = boite(s, MARGE, 188, W - 2 * MARGE, 44, surface(), RAYON);
	zone(e, 0, 0, W - 2 * MARGE, 44, RAYON, Action::OUVRIR_WIFI_ENREGISTRES);
	borner(texte_(e, tr(T::WIFI_ENREGISTRES), F_600_13(), texte(), 14, 13), W - 2 * MARGE - 50);
	icone(e, &ic_next, texte3(), W - 2 * MARGE - 28, 14);
	return s;
}

// Réseaux enregistrés (23/12) : une ligne de 44 px par réseau. Celui en
// cours porte « Connecté » et ne s'oublie pas d'ici (le boîtier perdrait le
// réseau qui sert à le joindre). Les autres ont une corbeille ; la toucher
// demande « Oublier ce réseau ? » sur la ligne, un second toucher sur le
// bouton rouge oublie, un toucher ailleurs sur la ligne annule.
lv_obj_t *page_wifi_enregistres()
{
	lv_obj_t *s = ecran_vide();
	// Titre court : « Réseaux enregistrés » ne tenait pas en portrait.
	en_tete(s, "Wi-Fi");
	const int32_t w = W - 2 * MARGE, h = 44;
	const std::vector<std::string> demo = { "Maison-5G", "Maison-2G", "Bureau" };
	const std::vector<std::string> &l = g_d.demo ? demo : g_enregistres;
	const int etat = g_d.demo ? 1 : g_enregistres_etat;
	if (etat != 1 || l.empty()) {
		lv_obj_t *c = boite(s, MARGE, 38, w, 44, surface(), RAYON);
		const T m = etat == 0 ? T::WIFI_RECHERCHE : etat == 2 ? T::WIFI_ECHEC : T::WIFI_AUCUN_ENREGISTRE;
		borner(texte_(c, etat == 0 ? "\xE2\x80\xA6" : tr(m), F_600_13(), etat == 2 ? rouge() : texte2(), 14, 13), w - 28);
		return s;
	}
	const int32_t lignes = (H - 38 - 8) / h;
	const int n = static_cast<int>(l.size());
	lv_obj_t *c = boite(s, MARGE, 38, w, LV_MIN(n, lignes) * h, surface(), RAYON);
	lv_obj_add_flag(c, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(c, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(c, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_clip_corner(c, true, 0);
	lv_obj_set_scroll_snap_y(c, LV_SCROLL_SNAP_START);
	const int confirmer = g_enregistres_confirmer;
	for (int i = 0; i < n; ++i) {
		const int32_t y = i * h;
		const std::string &nom = l[static_cast<size_t>(i)];
		const bool actuel = !vide(g_d.ssid) && nom == g_d.ssid;
		if (i + 1 < n)
			boite(c, 14, y + h - 1, w - 28, 1, filet(), 0);
		if (actuel) {
			icone(c, &ic_wifi_s, accent(), 14, y + 15);
			lv_obj_t *t = texte_(c, tr(T::WIFI_CONNECTE), F_500_11(), accent(), 0, y + 16);
			lv_obj_update_layout(t);
			const int32_t lt = lv_obj_get_width(t);
			lv_obj_set_x(t, w - 14 - lt);
			borner(texte_(c, nom.c_str(), F_600_13(), texte(), 40, y + 13), w - 40 - lt - 24);
			continue;
		}
		if (i == confirmer) {
			// Toute la ligne annule ; le bouton rouge de 76 x 32 oublie.
			lv_obj_t *z = zone(c, 0, y, w, h, 0, Action::WIFI_OUBLIER_DEMANDE, 0xFF);
			lv_obj_add_flag(z, LV_OBJ_FLAG_SNAPPABLE);
			borner(texte_(c, tr(T::WIFI_OUBLIER_Q), F_600_13(), rouge(), 14, y + 13), w - 14 - 76 - 16);
			lv_obj_t *b = boite(c, w - 8 - 76, y + 6, 76, 32, rouge(), RAYON_PETIT);
			cible(b, Action::WIFI_OUBLIER, i, surface2());
			lv_obj_t *t = texte_(b, tr(T::WIFI_OUBLIER), F_600_13(), sur_accent(), 0, 0);
			lv_obj_center(t);
			borner(t, 70);
			continue;
		}
		lv_obj_t *z = zone(c, w - 48, y, 48, h, 0, Action::WIFI_OUBLIER_DEMANDE, i);
		lv_obj_add_flag(z, LV_OBJ_FLAG_SNAPPABLE);
		icone(c, &ic_wifi_s, texte3(), 14, y + 15);
		borner(texte_(c, nom.c_str(), F_600_13(), texte(), 40, y + 13), w - 40 - 56);
		icone(c, &ic_trash_s, texte2(), w - 14 - 14, y + 15);
	}
	return s;
}

// Réseaux trouvés (23/12) : lignes de 40 px dans une carte qui défile,
// signal en couleur, cadenas pour un réseau protégé, coche sur le réseau en
// cours. Dernière ligne : chercher à nouveau.
lv_obj_t *page_wifi_reseaux()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, "Wi-Fi");
	const int32_t w = W - 2 * MARGE, h = 40;
	const std::vector<ReseauWifi> demo = { { "Maison-5G", -48, 5, false, false },
					       { "Maison-2G", -61, 2, false, true },
					       { "Livebox-7A21", -70, 2, false },
					       { "Cafe libre", -78, 2, true },
					       { "Voisin", -84, 5, false } };
	const std::vector<ReseauWifi> &l = g_d.demo ? demo : g_reseaux;
	const int etat = g_d.demo ? 1 : g_reseaux_etat;
	if (etat == 0 || l.empty()) {
		lv_obj_t *c = boite(s, MARGE, 38, w, etat == 0 ? 44 : 88, surface(), RAYON);
		borner(texte_(c, tr(etat == 0 ? T::WIFI_RECHERCHE : T::WIFI_AUCUN), F_600_13(), etat == 2 ? rouge() : texte2(), 14, 13),
		       w - 28);
		if (etat != 0) {
			boite(c, 14, 43, w - 28, 1, filet(), 0);
			zone(c, 0, 44, w, 44, 0, Action::WIFI_RESCANNER);
			icone(c, &ic_refresh_s, accent(), 14, 44 + 15);
			borner(texte_(c, tr(T::WIFI_ACTUALISER), F_600_13(), theme::titre(), 40, 44 + 13), w - 54);
		}
		return s;
	}
	// Autant de lignes entières que la place en laisse sous l'en-tête
	// (5 en portrait, 4 en paysage), le reste défile.
	const int32_t lignes = (H - 38 - 8) / h;
	const int n = static_cast<int>(l.size()) + 1;
	lv_obj_t *c = boite(s, MARGE, 38, w, LV_MIN(n, lignes) * h, surface(), RAYON);
	lv_obj_add_flag(c, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(c, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(c, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_clip_corner(c, true, 0);
	lv_obj_set_scroll_snap_y(c, LV_SCROLL_SNAP_START);
	for (int i = 0; i < n; ++i) {
		const int32_t y = i * h;
		lv_obj_t *z = zone(c, 0, y, w, h, 0, i + 1 < n ? Action::CHOISIR_RESEAU : Action::WIFI_RESCANNER, i);
		lv_obj_add_flag(z, LV_OBJ_FLAG_SNAPPABLE);
		if (i + 1 == n) {
			icone(c, &ic_refresh_s, accent(), 14, y + 13);
			borner(texte_(c, tr(T::WIFI_ACTUALISER), F_600_13(), theme::titre(), 40, y + 11), w - 54);
			break;
		}
		const ReseauWifi &r = l[static_cast<size_t>(i)];
		// Seuils du signal : ceux de la page Wi-Fi (22/12), -67 dBm et plus
		// en vert, -75 en ambre, en dessous en rouge.
		icone(c, &ic_signal_s, r.signal >= -67 ? vert() : r.signal >= -75 ? ambre() : rouge(), 14, y + 13);
		const bool actuel = !vide(g_d.ssid) && r.ssid == g_d.ssid;
		// Réseau enregistré : « Enregistré » en petit sous le nom ; le
		// toucher s'y connecte sans redemander le mot de passe.
		if (r.enregistre && !actuel) {
			borner(texte_(c, r.ssid.c_str(), F_600_13(), texte(), 40, y + 4), w - 40 - 52);
			texte_(c, tr(T::WIFI_ENREGISTRE), F_500_11(), accent(), 40, y + 22);
		} else {
			borner(texte_(c, r.ssid.c_str(), F_600_13(), texte(), 40, y + 11), w - 40 - 52);
		}
		if (!r.ouvert)
			icone(c, &ic_lock_s, texte3(), w - 46, y + 13);
		icone(c, actuel ? &ic_check : &ic_next, actuel ? accent() : texte3(), w - 28, y + 11);
		boite(c, 40, y + h - 1, w - 40 - 14, 1, filet(), 0);
	}
	lv_obj_set_style_pad_bottom(c, 0, 0);
	return s;
}

namespace {
// Signe de l'espace : crochet couché de 14 x 5 px centré en (cx, cy).
void espace_dessiner(lv_obj_t *p, int32_t cx, int32_t cy, lv_color_t c)
{
	boite(p, cx - 7, cy + 1, 14, 2, c, 0);
	boite(p, cx - 7, cy - 2, 2, 4, c, 0);
	boite(p, cx + 5, cy - 2, 2, 4, c, 0);
}
} // namespace

// Mot de passe (23/12, deuxième version). La première (pavé à frappe
// multiple sous un en-tête) était trop petite : 51 x 40 px par touche, et
// le journal du soir montre 77 appuis pour 3 lettres, dont 31 sur la bande
// des lettres en attente, que le doigt essayait de toucher pour choisir.
// Maintenant :
//  - plus d'en-tête : retour rond en haut à gauche, le champ à côté, le nom
//    du réseau en petit dessous ; le pavé prend tout le reste (touches de
//    51 px de haut en portrait, 40 en paysage, au lieu de 40 et 33) ;
//  - toucher une touche ouvre, à la place du pavé, ses lettres et son
//    chiffre en très grandes cases (70 x 99 px en portrait) : on touche
//    celle qu'on veut, chiffre compris, sans compter les appuis.
lv_obj_t *page_wifi_mdp()
{
	lv_obj_t *s = ecran_vide();
	SaisieAffichee a = g_saisie;
	if (g_d.demo && a.ssid.empty()) {
		a.ssid = "Maison-5G";
		a.texte = "maison202";
	}
	// Retour : le même rond de 30 px que les en-têtes ; zone jusqu'au champ
	// (x 44) et jusqu'à H_ENTETE, le clavier ne commence qu'à y 62.
	lv_obj_t *rond = boite(s, X_RETOUR, 5, 30, 30, surface2(), LV_RADIUS_CIRCLE);
	lv_obj_remove_flag(rond, LV_OBJ_FLAG_CLICKABLE);
	zone_haute(s, 0, 44, H_ENTETE, Action::RETOUR, rond);
	icone(rond, &ic_back, texte(), 6, 6);

	// Champ : de 44 px au bord droit moins la marge, 34 px de haut.
	const int32_t xc = 44, wc = W - MARGE - xc;
	lv_obj_t *champ = boite(s, xc, 3, wc, 34, surface(), RAYON_PETIT);
	const lv_font_t *f = F_600_15();
	const int32_t hf = lv_font_get_line_height(f), yt = (34 - hf) / 2;
	std::string vu = a.texte;
	while (!vu.empty() && lv_text_get_width(vu.c_str(), vu.size(), f, 0) > wc - 24 - 4)
		vu.erase(0, 1);
	if (vu.empty()) {
		texte_(champ, tr(T::WIFI_MDP), f, texte3(), 12, yt);
	} else {
		lv_obj_t *t = texte_(champ, vu.c_str(), f, texte(), 12, yt);
		lv_obj_update_layout(t);
		boite(champ, 12 + lv_obj_get_width(t) + 1, yt, 2, hf, accent(), 0);
	}
	// Sous le champ : connexion, refus, ou le nom du réseau.
	if (a.connexion) {
		const T m = a.connexion == 1 ? T::WIFI_CONNEXION : a.connexion == 3 ? T::WIFI_COURT : T::WIFI_ECHEC;
		borner(texte_(s, tr(m), F_500_12(), a.connexion == 1 ? texte2() : rouge(), xc + 2, 41), wc - 2);
	} else {
		borner(texte_(s, a.ssid.c_str(), F_500_12(), texte3(), xc + 2, 41), wc - 2);
	}

	// Pavé : de y 62 jusqu'à 6 px du bas, 4 rangées, 4 px entre elles.
	const int32_t km = 8, g = 6, gv = 4, y0 = 62;
	const int32_t kw = (W - 2 * km - 3 * g) / 4;
	const int32_t kh = (H - 6 - y0 - 3 * gv) / 4;

	if (!a.attente.empty()) {
		// Choix : les signes de la touche en grandes cases, 3 par rangée, et
		// une case pour fermer sans rien écrire.
		const int n = static_cast<int>(a.attente.size()) + 1;
		const int rangs = (n + 2) / 3;
		const int32_t cw = (W - 2 * km - 2 * g) / 3;
		const int32_t ch = (H - 6 - y0 - (rangs - 1) * g) / rangs;
		for (int i = 0; i < n; ++i) {
			const int32_t x = km + (i % 3) * (cw + g), y = y0 + (i / 3) * (ch + g);
			const bool fermer = i == n - 1;
			lv_obj_t *b = boite(s, x, y, cw, ch, fermer ? surface2() : surface(), 10);
			cible(b, Action::CHOISIR_SIGNE, fermer ? 0xFF : i, fermer ? surface() : surface2());
			if (fermer) {
				icone(b, &ic_x, texte2(), (cw - 24) / 2, (ch - 24) / 2);
				continue;
			}
			const char c = a.attente[static_cast<size_t>(i)];
			if (c == ' ') {
				espace_dessiner(b, cw / 2, ch / 2, texte());
				continue;
			}
			const char lib[2] = { c, 0 };
			// Le chiffre en couleur d'accent : on le repère d'un coup d'œil.
			lv_obj_t *t = texte_(b, lib, F_700_22(), c >= '0' && c <= '9' ? accent() : texte(), 0, 0);
			lv_obj_center(t);
		}
		return s;
	}

	for (int r = 0; r < 16; ++r) {
		const int32_t xk = km + (r % 4) * (kw + g), yk = y0 + (r / 4) * (kh + gv);
		if (r == PAVE_OK) {
			lv_obj_t *ok = boite(s, xk, yk, kw, kh, accent(), 8);
			cible(ok, Action::WIFI_CONNECTER, 0, surface2());
			icone(ok, &ic_check, sur_accent(), (kw - 18) / 2, (kh - 18) / 2);
			continue;
		}
		// La page des symboles n'a pas de majuscule : la touche y porte « :;~ ».
		if (r == PAVE_EFFACER || r == PAVE_PAGE || (r == PAVE_MAJ && a.page == 0)) {
			const bool allume = r == PAVE_MAJ && a.maj > 0;
			lv_obj_t *b = boite(s, xk, yk, kw, kh, allume ? accent() : surface2(), 8);
			const Action act = r == PAVE_EFFACER ? Action::TOUCHE_EFFACER : r == PAVE_MAJ ? Action::CLAVIER_MAJ : Action::CLAVIER_COUCHE;
			cible(b, act, r == PAVE_PAGE ? (a.page == 0 ? 1 : 0) : 0, allume ? surface2() : surface());
			if (r == PAVE_EFFACER) {
				icone(b, &ic_effacer, texte(), (kw - 18) / 2, (kh - 18) / 2);
			} else {
				// Majuscule verrouillée : « AA » ; pour la lettre suivante : « Aa ».
				const char *lib = r == PAVE_MAJ ? (a.maj == 2 ? "AA" : "Aa") : a.page == 0 ? "#+=" : "abc";
				lv_obj_t *t = texte_(b, lib, F_600_15(), allume ? sur_accent() : texte(), 0, 0);
				lv_obj_center(t);
			}
			continue;
		}
		const std::string l = pave_lettres(a.page, r, a.maj > 0);
		if (l.empty())
			continue;
		lv_obj_t *b = boite(s, xk, yk, kw, kh, surface(), 8);
		cible(b, Action::TOUCHE, r, surface2());
		// Comme sur un vieux portable : le chiffre en grand, les lettres en
		// petit dessous ; l'espace est dessinée (crochet couché, la police
		// n'a pas le signe « ␣ ») ; les symboles en entier.
		std::string chiffre, lettres = l;
		if (l.size() > 1 && l.back() >= '0' && l.back() <= '9') {
			chiffre = l.substr(l.size() - 1);
			lettres = l.substr(0, l.size() - 1);
		}
		if (chiffre.empty()) {
			lv_obj_t *t = texte_(b, lettres.c_str(), F_600_15(), texte(), 0, 0);
			lv_obj_center(t);
			continue;
		}
		// Chiffre de 18 px et lettres de 12 px, centrés ensemble.
		const int32_t hc = lv_font_get_line_height(F_600_18()), hl = lv_font_get_line_height(F_500_12());
		const int32_t yc = (kh - hc - hl) / 2;
		lv_obj_t *tc = texte_(b, chiffre.c_str(), F_600_18(), texte(), 0, yc);
		lv_obj_set_width(tc, kw);
		lv_obj_set_style_text_align(tc, LV_TEXT_ALIGN_CENTER, 0);
		if (lettres == " ") {
			espace_dessiner(b, kw / 2, yc + hc + hl / 2 - 1, texte2());
		} else {
			lv_obj_t *tl = texte_(b, lettres.c_str(), F_500_12(), texte2(), 0, yc + hc);
			lv_obj_set_width(tl, kw);
			lv_obj_set_style_text_align(tl, LV_TEXT_ALIGN_CENTER, 0);
		}
	}
	return s;
}

// Wi-Fi depuis un téléphone (19/12). Étape 1 : le QR « WIFI: » fait rejoindre
// le point d'accès du boîtier (nom et mot de passe écrits dessous, pour un
// appareil sans lecteur). Étape 2 : le QR ouvre la page du serveur qui liste
// les réseaux (http://192.168.12.1, adresse du point d'accès fixée par
// wifi.sh de Sipeed), le mot de passe du point d'accès dans l'adresse pour
// que la page s'ouvre sans le redemander.
lv_obj_t *page_wifi_ap()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, "Wi-Fi");
	const int32_t wc = W - 2 * MARGE;
	const std::string ssid = g_d.demo ? "Rigel-8fbf" : g_ap_ssid;
	const std::string mdp = g_d.demo ? "k7mq3xp9ta" : g_ap_mdp;
	if (ssid.empty() || mdp.empty()) {
		lv_obj_t *c = boite(s, MARGE, 38, wc, 60, surface(), RAYON);
		lv_obj_t *m = texte_(c, tr(T::WIFI_AP_ECHEC), F_600_13(), rouge(), 14, 12);
		lv_obj_set_width(m, wc - 28);
		lv_label_set_long_mode(m, LV_LABEL_LONG_WRAP);
		return s;
	}
	const bool etape2 = g_ap_etape == 1;
	std::string charge;
	if (etape2) {
		charge = "http://192.168.12.1/#/wifi?p=" + mdp;
	} else {
		// Échappement du format WIFI: (\ ; , : ") ; le nom et le mot de
		// passe tirés par l'hôte n'en contiennent pas, on reste prudent.
		auto echapper = [](const std::string &v) {
			std::string r;
			for (char ch : v) {
				if (ch == '\\' || ch == ';' || ch == ',' || ch == ':' || ch == '"')
					r += '\\';
				r += ch;
			}
			return r;
		};
		charge = "WIFI:T:WPA;S:" + echapper(ssid) + ";P:" + echapper(mdp) + ";;";
	}
	char identifiants[96];
	std::snprintf(identifiants, sizeof identifiants, "%s\n%s", ssid.c_str(), mdp.c_str());
	// Même QR que la page KVM Remote : 104 px de modules dans un carré blanc
	// de 120, 8 px de marge blanche.
	auto qr_dans = [&](lv_obj_t *parent, int32_t x, int32_t y) {
		lv_obj_t *fondqr = boite(parent, x, y, 120, 120, lv_color_hex(0xFFFFFF), 12);
		lv_obj_t *qr = lv_qrcode_create(fondqr);
		lv_qrcode_set_size(qr, 104);
		lv_qrcode_set_dark_color(qr, lv_color_hex(0x000000));
		lv_qrcode_set_light_color(qr, lv_color_hex(0xFFFFFF));
		lv_qrcode_update(qr, charge.c_str(), charge.size());
		lv_obj_set_pos(qr, 8, 8);
	};
	const T titre = etape2 ? T::WIFI_AP_ETAPE2 : T::WIFI_AP_ETAPE1;
	const T aide = etape2 ? T::WIFI_AP_ETAPE2_AIDE : T::WIFI_AP_ETAPE1_AIDE;
	const T bascule = etape2 ? T::WIFI_AP_PRECEDENT : T::WIFI_AP_SUIVANT;
	// Ligne de bascule d'étape : 32 px en bas de la carte, toute la largeur.
	auto ligne_etape = [&](lv_obj_t *c, int32_t y) {
		zone(c, 0, y - 8, wc, 32, RAYON, Action::WIFI_AP_ETAPE, etape2 ? 0 : 1);
		lv_obj_t *t = texte_(c, tr(bascule), F_600_13(), theme::titre(), 14, y);
		lv_obj_update_layout(t);
		icone(c, etape2 ? &ic_back : &ic_next, theme::titre(), 14 + lv_obj_get_width(t) + 6, y + 1);
	};
	if (portrait()) {
		lv_obj_t *c = boite(s, MARGE, 34, wc, 240, surface(), RAYON);
		qr_dans(c, (wc - 120) / 2, 10);
		lv_obj_t *t = texte_(c, tr(titre), F_600_13(), texte(), 14, 138);
		lv_obj_set_width(t, wc - 28);
		lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
		lv_obj_update_layout(t);
		int32_t y = 138 + lv_obj_get_height(t) + 2;
		lv_obj_t *a = texte_(c, etape2 ? tr(aide) : identifiants, etape2 ? F_500_12() : &mono_500_12, texte2(), 14, y);
		lv_obj_set_width(a, wc - 28);
		lv_label_set_long_mode(a, LV_LABEL_LONG_WRAP);
		ligne_etape(c, 240 - 26);
		return s;
	}
	lv_obj_t *c = boite(s, MARGE, 34, wc, 200, surface(), RAYON);
	qr_dans(c, 12, 12);
	const int32_t xt = 144, wt = wc - xt - 10;
	lv_obj_t *t = texte_(c, tr(titre), F_600_13(), texte(), xt, 12);
	lv_obj_set_width(t, wt);
	lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
	lv_obj_update_layout(t);
	int32_t y = 12 + lv_obj_get_height(t) + 4;
	lv_obj_t *a = texte_(c, tr(aide), F_500_11(), texte2(), xt, y);
	lv_obj_set_width(a, wt);
	lv_label_set_long_mode(a, LV_LABEL_LONG_WRAP);
	lv_obj_set_style_text_line_space(a, 1, 0);
	if (!etape2) {
		lv_obj_update_layout(a);
		y += lv_obj_get_height(a) + 4;
		lv_obj_t *id = texte_(c, identifiants, &mono_500_12, texte(), xt, y);
		lv_obj_set_width(id, wt);
		lv_label_set_long_mode(id, LV_LABEL_LONG_WRAP);
	}
	ligne_etape(c, 200 - 30);
	return s;
}

// En-tête des sous-pages : chevron de retour et titre. La zone de retour
// couvre le chevron et le titre (32 px de haut, au moins la cible minimale) :
// viser la flèche de 16 px au doigt serait pénible.
void en_tete(lv_obj_t *s, const char *titre)
{
	// Retour (03/12, Emm : « dur à attraper », et on vise le chevron) : le
	// chevron est maintenant un vrai bouton rond de 30 px, et toute la bande
	// du bouton et du titre revient en arrière, du bord gauche de l'écran à
	// 12 px après le titre, sur 40 px de haut (le contenu commence à 38 et
	// passe par-dessus sur les 2 derniers). Le tactile se décale de 4 à 9 px
	// selon l'endroit (journal du 02/12, « raw » contre « corrected ») : la
	// marge autour du dessin couvre cet écart.
	const int32_t lt = lv_text_get_width(titre, lv_strlen(titre), F_600_18(), 0);
	const int32_t x_titre = X_RETOUR + 36;
	// Rond en x X_RETOUR, y 5 : loin de la courbe du coin, et son bas (35)
	// reste au-dessus du contenu (38).
	lv_obj_t *rond = boite(s, X_RETOUR, 5, 30, 30, surface2(), LV_RADIUS_CIRCLE);
	lv_obj_remove_flag(rond, LV_OBJ_FLAG_CLICKABLE);
	zone_haute(s, 0, LV_MIN(W, x_titre + lt + 12), H_ENTETE, Action::RETOUR, rond);
	icone(rond, &ic_back, texte(), 6, 6);
	borner(texte_(s, titre, F_600_18(), theme::titre(), x_titre, 8), W - x_titre - MARGE);
}

namespace {

// Ligne de liste de 44 px : libellé à gauche, valeur grise et chevron à droite.
// 44 px : la cible tactile minimale recommandée pour un doigt (HIG d'Apple).
void ligne_liste(lv_obj_t *liste, int32_t y, const lv_image_dsc_t *ic, const char *nom, const char *valeur,
		 bool pastille_maj, bool filet_dessous, Action action, int32_t h = 44)
{
	const int32_t w = W - 2 * MARGE;
	// Icônes de 16 px et texte de 13 px centrés dans la ligne : décalage
	// (h - 16) / 2, soit 14 px pour une ligne de 44.
	const int32_t dy = (h - 16) / 2;
	zone(liste, 0, y, w, h, 0, action);
	icone(liste, ic, texte2(), 14, y + dy);
	texte_(liste, nom, F_600_13(), texte(), 40, y + dy - 1);
	if (pastille_maj) {
		// Pastille ronde « 1 » : une mise à jour attend.
		lv_obj_t *p = boite(liste, w - 52, y + dy - 1, 18, 18, accent(), LV_RADIUS_CIRCLE);
		lv_obj_t *n = texte_(p, "1", F_600_13(), sur_accent(), 0, 0);
		lv_obj_center(n);
	} else if (valeur) {
		lv_obj_t *v = texte_(liste, valeur, F_500_12(), texte2(), 0, y + dy);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, w - 30 - lv_obj_get_width(v));
	}
	icone(liste, &ic_next, texte3(), w - 26, y + dy);
	if (filet_dessous)
		boite(liste, 40, y + h - 1, w - 40 - 14, 1, filet(), 0);
}

} // namespace

// 7. PLUS : ce qui ne tient pas dans la grille des réglages.
lv_obj_t *page_plus()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::PLUS));
	// Cinq lignes : Mises à jour est branchée depuis le 01/12 (Releases du
	// fork) ; avant, elle n'apparaissait qu'en démo.
	const int n = 5;
	// 5 lignes passent à 40 px en paysage (38 + 200 = 238) pour tenir dans
	// les 240 px, sans défilement. En portrait (284 px), 5 lignes de 44
	// tiennent : 38 + 220 = 258.
	const int32_t h = (n > 4 && !portrait()) ? 40 : 44;
	lv_obj_t *l = boite(s, MARGE, 38, W - 2 * MARGE, n * h, surface(), RAYON);
	lv_obj_set_style_clip_corner(l, true, 0);
	int32_t y = 0;
	ligne_liste(l, y, &ic_languages_s, tr(T::LANGUE), nom_langue(langue_actuelle()), false, true, Action::OUVRIR_LANGUE, h);
	y += h;
	// Pastille « 1 » seulement quand une version plus récente est publiée.
	ligne_liste(l, y, &ic_refresh_s, tr(T::MISES_A_JOUR), nullptr, !g_maj.empty(), true, Action::OUVRIR_MAJ, h);
	y += h;
	ligne_liste(l, y, &ic_refresh_s, tr(T::INTERFACE_SIPEED), nullptr, false, true, Action::OUVRIR_BASCULER, h);
	y += h;
	ligne_liste(l, y, &ic_reset_s, tr(T::REINITIALISER), nullptr, false, true, Action::OUVRIR_REINIT, h);
	y += h;
	ligne_liste(l, y, &ic_info_s, tr(T::A_PROPOS), g_maj_courante.empty() ? VERSION_RIGEL : g_maj_courante.c_str(), false,
		    false, Action::OUVRIR_A_PROPOS, h);
	return s;
}

// APPAREILS : les appareils KVM Remote associés (30/11). Une ligne par
// appareil (icône du type, nom, « En ligne » en vert ou « il y a 3 h »), puis
// « Associer un appareil », toujours là ; sous la carte, une ligne qui dit où
// trouver l'app. La liste défile au delà de ce qui tient sous l'en-tête.
lv_obj_t *page_appareils()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::APPAREILS));
	const int32_t y0 = 34;
	const int32_t w = W - 2 * MARGE;
	lv_obj_t *z = lv_obj_create(s);
	lv_obj_remove_style_all(z);
	lv_obj_set_pos(z, 0, y0);
	lv_obj_set_size(z, W, H - y0);
	lv_obj_add_flag(z, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(z, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(z, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_pad_bottom(z, 10, 0);

	// 44 px par ligne (cible au doigt) ; 4 px sous l'en-tête.
	constexpr int32_t h = 44;
	const int n = static_cast<int>(g_appareils.size());
	lv_obj_t *l = boite(z, MARGE, 4, w, (n + 1) * h, surface(), RAYON);
	lv_obj_set_style_clip_corner(l, true, 0);
	for (int i = 0; i < n; ++i) {
		const Appareil &ap = g_appareils[static_cast<size_t>(i)];
		const int32_t y = i * h;
		zone(l, 0, y, w, h, 0, Action::OUVRIR_APPAREIL, i);
		icone(l, icone_appareil(ap), ap.en_ligne ? vert() : texte2(), 14, y + 14);
		// Deux lignes, comme les réglages d'iOS : le nom en haut sur toute la
		// largeur, l'état dessous (6 px de marge en haut et en bas, contrôle BORD).
		char vu[48];
		texte_vu(vu, sizeof vu, ap);
		lv_obj_t *t = texte_(l, ap.nom.c_str(), F_600_13(), texte(), 40, y + 6);
		borner(t, w - 30 - 40 - 6);
		texte_(l, vu, F_500_11(), ap.en_ligne ? vert() : texte3(), 40, y + 24);
		icone(l, &ic_next, texte3(), w - 26, y + 14);
		boite(l, 40, y + h - 1, w - 40 - 14, 1, filet(), 0);
	}
	// Dernière ligne : associer un appareil (page du QR code).
	const int32_t ya = n * h;
	zone(l, 0, ya, w, h, 0, Action::OUVRIR_ASSOCIER);
	icone(l, &ic_plus_s, accent(), 14, ya + 14);
	texte_(l, tr(T::ASSOCIER_APPAREIL), F_600_13(), accent(), 40, ya + 13);

	// Où trouver l'app : une phrase, 12 px sous la carte, sur toute la largeur.
	lv_obj_t *aide = texte_(z, tr(T::APPAREILS_AIDE), F_500_12(), texte3(), MARGE + 4, 4 + (n + 1) * h + 12);
	lv_obj_set_width(aide, w - 8);
	lv_label_set_long_mode(aide, LV_LABEL_LONG_WRAP);
	lv_obj_set_style_text_line_space(aide, 2, 0);
	return s;
}

// APPAREIL : une fiche (type, date d'association, dernière connexion) et
// l'oubli, avec Annuler à côté : la page sert elle-même de confirmation,
// comme la remise à zéro.
lv_obj_t *page_appareil()
{
	lv_obj_t *s = ecran_vide();
	const bool valide = g_appareil_ouvert >= 0 && g_appareil_ouvert < static_cast<int>(g_appareils.size());
	static const Appareil vide_ {};
	const Appareil &ap = valide ? g_appareils[static_cast<size_t>(g_appareil_ouvert)] : vide_;
	en_tete(s, valide ? ap.nom.c_str() : tr(T::APPAREILS));
	const int32_t w = W - 2 * MARGE;
	// Mêmes boutons que la remise à zéro : 40 px, 8 px du bas.
	const int32_t yb = H - 48;

	// Deux lignes d'information de 29 px (légende grise, valeur à droite).
	lv_obj_t *c = boite(s, MARGE, 38, w, 58, surface(), RAYON_PETIT);
	char date[48] = "-";
	if (ap.associe > 0) {
		const time_t t = static_cast<time_t>(ap.associe);
		struct tm tmv;
		localtime_r(&t, &tmv);
		std::strftime(date, sizeof date, "%d/%m/%Y", &tmv);
	}
	char vu[48];
	texte_vu(vu, sizeof vu, ap);
	const char *legendes[2] = { tr(T::ASSOCIE_LE), tr(T::DERNIERE_CONNEXION) };
	const char *valeurs[2] = { date, vu };
	for (int i = 0; i < 2; ++i) {
		const int32_t y = i * 29;
		texte_(c, legendes[i], F_500_12(), texte3(), 14, y + 7);
		lv_obj_t *v = texte_(c, valeurs[i], F_600_13(), i == 1 && ap.en_ligne ? vert() : texte(), 0, y + 6);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, w - 14 - lv_obj_get_width(v));
	}
	boite(c, 14, 29, w - 28, 1, filet(), 0);

	// Ce que fait l'oubli, entre la fiche et les boutons.
	lv_obj_t *t = texte_(s, tr(T::OUBLIER_TITRE), F_600_15(), texte(), MARGE + 4, 38 + 58 + 14);
	lv_obj_update_layout(t);
	lv_obj_t *a = texte_(s, tr(T::OUBLIER_AIDE), F_500_12(), texte2(), MARGE + 4, 38 + 58 + 14 + lv_obj_get_height(t) + 4);
	lv_obj_set_width(a, w - 8);
	lv_label_set_long_mode(a, LV_LABEL_LONG_WRAP);
	lv_obj_set_style_text_line_space(a, 2, 0);

	const int32_t w2 = (w - 10) / 2;
	cible(bouton(s, MARGE, yb, w2, 40, surface2(), texte(), &ic_x, tr(T::ANNULER), { tr(T::OUBLIER) }),
	      Action::RETOUR, 0, surface());
	if (valide)
		cible(bouton(s, MARGE + w2 + 10, yb, w2, 40, rouge(), fond(), &ic_trash_s, tr(T::OUBLIER), { tr(T::ANNULER) }),
		      Action::OUBLIER_APPAREIL, 0, texte2());
	return s;
}

// Pages d'état (01/12) : une liste de lignes « libellé, valeur » dans une
// zone qui défile, et une ligne d'aide dessous. Lecture seule : les réglages
// eux-mêmes restent sur la page web (activer SSH y demande une
// vérification que l'écran n'a pas).
namespace {
struct Info {
	const char *nom;
	const char *valeur;
	int etat; // -1 : pas de point ; 0 : gris ; 1 : vert ; 2 : ambre
};

// apres : contrôles posés sous la carte (pages IA et Mémoire), reçoit la
// zone qui défile et le y sous la carte, rend le y suivant.
lv_obj_t *page_infos(const char *titre, const Info *l, int n, const char *aide,
		     const std::function<int32_t(lv_obj_t *, int32_t)> &apres = nullptr)
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, titre);
	const int32_t y0 = 38, w = W - 2 * MARGE;
	lv_obj_t *z = lv_obj_create(s);
	lv_obj_remove_style_all(z);
	lv_obj_set_pos(z, 0, y0);
	lv_obj_set_size(z, W, H - y0);
	lv_obj_add_flag(z, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(z, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(z, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_pad_bottom(z, 12, 0);
	// Lignes de 40 px : libellé 12 px à gauche, valeur 13 px à droite, point
	// d'état de 6 px 8 px avant la valeur. Une valeur qui ne tient pas à
	// droite, même en 12 px (nom d'image, commande SSH), passe sous le
	// libellé sur toute la largeur : ligne de 58 px, deux lignes de texte au plus.
	const int32_t h = 40, h2 = 58;
	struct Place {
		int32_t y, haut;
		bool dessous;
		const lv_font_t *f;
	};
	std::vector<Place> pl;
	int32_t total = 0;
	for (int i = 0; i < n; ++i) {
		const int32_t ln = lv_text_get_width(l[i].nom, lv_strlen(l[i].nom), F_500_12(), 0);
		const int32_t place = w - 14 - (14 + ln + 10) - (l[i].etat >= 0 ? 14 : 0);
		const int32_t l13 = lv_text_get_width(l[i].valeur, lv_strlen(l[i].valeur), F_600_13(), 0);
		const int32_t l12 = lv_text_get_width(l[i].valeur, lv_strlen(l[i].valeur), F_500_12(), 0);
		Place p { total, h, false, F_600_13() };
		if (l13 > place) {
			if (l12 <= place)
				p.f = F_500_12();
			else
				p = Place { total, h2, true, F_600_13() };
		}
		pl.push_back(p);
		total += p.haut;
	}
	lv_obj_t *c = boite(z, MARGE, 0, w, total, surface(), RAYON);
	for (int i = 0; i < n; ++i) {
		const Place &p = pl[static_cast<size_t>(i)];
		texte_(c, l[i].nom, F_500_12(), texte2(), 14, p.y + 12);
		if (p.dessous) {
			lv_obj_t *v = texte_(c, l[i].valeur, p.f, texte(), 14, p.y + 30);
			lv_obj_set_width(v, w - 28);
			lv_label_set_long_mode(v, LV_LABEL_LONG_DOT);
			lv_obj_set_height(v, lv_font_get_line_height(p.f));
		} else {
			lv_obj_t *v = texte_(c, l[i].valeur, p.f, texte(), 0, p.y + 11);
			lv_obj_update_layout(v);
			const int32_t xv = w - 14 - lv_obj_get_width(v);
			lv_obj_set_x(v, xv);
			if (l[i].etat >= 0) {
				const lv_color_t pc = l[i].etat == 1 ? vert() : l[i].etat == 2 ? ambre() : texte3();
				point(c, pc, xv - 14, p.y + 17, 6);
			}
		}
		if (i < n - 1)
			boite(c, 14, p.y + p.haut - 1, w - 28, 1, filet(), 0);
	}
	int32_t y_suite = total;
	if (apres)
		y_suite = apres(z, total + 10);
	if (aide) {
		lv_obj_t *a = texte_(z, aide, F_500_11(), texte3(), MARGE + 2, y_suite + 10);
		lv_obj_set_width(a, w - 4);
		lv_label_set_long_mode(a, LV_LABEL_LONG_WRAP);
	}
	return s;
}
} // namespace

// ORDINATEUR : l'entrée HDMI (puce LT7911) et la liaison USB avec l'ordinateur.
lv_obj_t *page_ordinateur()
{
	char def[32] = "-", ips[32] = "-";
	if (g_hdmi.signal) {
		std::snprintf(def, sizeof def, "%d x %d", g_hdmi.largeur, g_hdmi.hauteur);
		std::snprintf(ips, sizeof ips, "%d %s", g_hdmi.ips, tr(T::IPS));
	}
	const Info l[4] = {
		{ tr(T::SIGNAL_HDMI), tr(g_hdmi.signal ? T::RECU : T::AUCUN), g_hdmi.signal ? 1 : 0 },
		{ tr(T::DEFINITION), def, -1 },
		{ tr(T::CADENCE), ips, -1 },
		{ tr(T::LIAISON_USB), g_usb.lu ? tr(g_usb.hote ? T::RELIE : T::NON_RELIE) : "-", g_usb.lu ? (g_usb.hote ? 1 : 0) : -1 },
	};
	return page_infos(tr(T::ORDINATEUR), l, 4, nullptr);
}

// ---- IA et Mémoire (03/12) : état lu dans /run/rigel/ia_etat ----
namespace {
EtatIA g_ia;

// « il y a 3 min », « il y a 2 h 5 min » ; « - » sans date.
std::string il_y_a(long long t)
{
	if (t <= 0)
		return "-";
	long long d = static_cast<long long>(std::time(nullptr)) - t;
	if (d < 0)
		d = 0;
	char duree[32], b[48];
	if (d < 3600)
		std::snprintf(duree, sizeof duree, "%lld min", d / 60);
	else if (d < 86400)
		std::snprintf(duree, sizeof duree, tr(T::DUREE_HM), static_cast<int>(d / 3600), static_cast<int>(d % 3600 / 60));
	else
		std::snprintf(duree, sizeof duree, tr(T::DUREE_JH), static_cast<int>(d / 86400), static_cast<int>(d % 86400 / 3600));
	std::snprintf(b, sizeof b, tr(T::IL_Y_A), duree);
	return b;
}

// Bouton pleine largeur de 44 px (cible minimale au doigt), texte centré.
int32_t bouton_large(lv_obj_t *z, int32_t y, const char *t, lv_color_t couleur, Action a, int arg)
{
	const int32_t w = W - 2 * MARGE;
	lv_obj_t *o = boite(z, MARGE, y, w, 44, surface(), RAYON_PETIT);
	cible(o, a, arg, surface2());
	lv_obj_t *l = texte_(o, t, F_600_13(), couleur, 0, 0);
	lv_obj_center(l);
	return y + 44;
}
} // namespace

void ia_etat_choisir(const EtatIA &e) { g_ia = e; }

// IA : service MCP, niveau de confiance (ia.go) et dernier geste de l'IA.
lv_obj_t *page_ia()
{
	static std::string derniere;
	derniere = g_ia.derniere.empty() ? std::string("-") : g_ia.derniere + "  ·  " + il_y_a(g_ia.derniere_t);
	const Info l[2] = {
		{ tr(T::IA_MCP), g_ia.lu ? tr(g_ia.mcp ? T::ACTIVE : T::DESACTIVE) : "-", g_ia.lu ? (g_ia.mcp ? 1 : 0) : -1 },
		{ tr(T::IA_DERNIERE), derniere.c_str(), -1 },
	};
	return page_infos(tr(T::T_IA), l, 2, g_ia.mcp ? nullptr : tr(T::IA_WEB), [](lv_obj_t *z, int32_t y) {
		texte_(z, tr(T::IA_CONFIANCE), F_500_12(), texte3(), MARGE, y);
		y += 18;
		// Trois tuiles de 44 px : lecture seule, demander sur cet écran, autonome.
		static const T NOMS[3] = { T::CONF_LECTURE, T::CONF_DEMANDER, T::CONF_AUTONOME };
		const int choisi = g_ia.confiance == "lecture" ? 0 : g_ia.confiance == "autonome" ? 2 : 1;
		const int32_t w = W - 2 * MARGE, ecart = 6, tw = (w - 2 * ecart) / 3;
		// Une seule police pour les trois, la plus grande qui laisse 6 px de
		// chaque côté du plus long mot (contrôle BORD) : 13, 12 puis 11 px.
		const lv_font_t *polices[3] = { F_600_13(), F_500_12(), F_500_11() };
		const lv_font_t *f = polices[2];
		for (const lv_font_t *essai : polices) {
			bool tient = true;
			for (int i = 0; i < 3; ++i)
				tient = tient && lv_text_get_width(tr(NOMS[i]), lv_strlen(tr(NOMS[i])), essai, 0) <= tw - 12;
			if (tient) {
				f = essai;
				break;
			}
		}
		for (int i = 0; i < 3; ++i) {
			const bool on = i == choisi;
			lv_obj_t *o = boite(z, MARGE + i * (tw + ecart), y, tw, 44, on ? theme::choisi() : surface(), RAYON_PETIT);
			if (!on)
				cible(o, Action::IA_CONFIANCE, i, surface2());
			lv_obj_t *t = texte_(o, tr(NOMS[i]), f, on ? sur_choisi() : texte(), 0, 0);
			lv_obj_center(t);
		}
		y += 44;
		// Couper le MCP d'ici ; l'allumer demande le mot de passe sur la page
		// web (action sensible de Sipeed), donc pas depuis l'écran.
		if (g_ia.mcp)
			y = bouton_large(z, y + 10, tr(T::IA_COUPER), rouge(), Action::IA_MCP_COUPER, 0);
		return y;
	});
}

// MÉMOIRE : Memory Fabric (memfab), sa taille sur la carte et sa dernière écriture.
lv_obj_t *page_memoire()
{
	static char taille[32];
	static std::string derniere;
	if (g_ia.memfab_octets >= 0)
		std::snprintf(taille, sizeof taille, "%lld %s", (g_ia.memfab_octets + 524288) / 1048576, tr(T::UNITE_MO));
	else
		std::snprintf(taille, sizeof taille, "-");
	derniere = il_y_a(g_ia.memfab_derniere);
	const Info l[3] = {
		{ "Memory Fabric", g_ia.lu ? tr(g_ia.memfab ? T::ACTIVE : T::DESACTIVE) : "-", g_ia.lu ? (g_ia.memfab ? 1 : 0) : -1 },
		{ tr(T::MEM_TAILLE), taille, -1 },
		{ tr(T::MEM_DERNIERE), derniere.c_str(), -1 },
	};
	return page_infos(tr(T::T_MEMOIRE), l, 3, nullptr, [](lv_obj_t *z, int32_t y) {
		if (!g_ia.lu)
			return y;
		return bouton_large(z, y, tr(g_ia.memfab ? T::MEM_COUPER : T::MEM_ACTIVER), g_ia.memfab ? rouge() : texte(),
				    Action::IA_MEMFAB, g_ia.memfab ? 0 : 1);
	});
}

// USB : ce que le boîtier présente à l'ordinateur par le câble USB.
lv_obj_t *page_usb()
{
	auto oui_non = [](bool b) { return tr(b ? T::ACTIVE : T::DESACTIVE); };
	const Info l[6] = {
		{ tr(T::LIAISON_USB), g_usb.lu ? tr(g_usb.hote ? T::RELIE : T::NON_RELIE) : "-", g_usb.lu ? (g_usb.hote ? 1 : 0) : -1 },
		{ tr(T::CLAVIER_SOURIS), g_usb.lu ? tr(T::ACTIFS) : "-", g_usb.lu ? 1 : -1 },
		{ tr(T::RESEAU_USB), g_usb.lu ? oui_non(g_usb.reseau) : "-", g_usb.lu ? (g_usb.reseau ? 1 : 0) : -1 },
		{ tr(T::DISQUE_VIRTUEL), g_usb.lu ? oui_non(g_usb.disque) : "-", g_usb.lu ? (g_usb.disque ? 1 : 0) : -1 },
		{ tr(T::IMAGE_MONTEE), g_usb.image.empty() ? tr(T::AUCUN) : g_usb.image.c_str(), -1 },
		{ tr(T::SON_USB), g_usb.lu ? oui_non(g_usb.son) : "-", g_usb.lu ? (g_usb.son ? 1 : 0) : -1 },
	};
	return page_infos(tr(T::T_USB), l, 6, tr(T::REGLER_WEB));
}

// SSH : service actif ou non, et la commande à taper quand il l'est.
lv_obj_t *page_ssh()
{
	char cmd[48] = "-";
	if (g_ssh_actif && !vide(g_d.ip))
		std::snprintf(cmd, sizeof cmd, "ssh root@%s", g_d.ip);
	const Info l[2] = {
		{ tr(T::ETAT), g_ssh_lu ? tr(g_ssh_actif ? T::ACTIVE : T::DESACTIVE) : "-", g_ssh_lu ? (g_ssh_actif ? 1 : 0) : -1 },
		{ tr(T::COMMANDE_SSH), cmd, -1 },
	};
	return page_infos(tr(T::T_SSH), l, 2, tr(T::REGLER_WEB));
}

// DISTANCE : Tailscale and NetBird, the ways to the box away from home.
lv_obj_t *page_distance()
{
	Acces a[2];
	if (acces_distants(g_distance, g_netbird, a) == 1) {
		const Distance &d = *a[0].d;
		const Info l[3] = {
			{ a[0].nom, texte_reseau(d.etat), point_reseau(d.etat) },
			{ tr(T::ADRESSE), d.ip.empty() ? "-" : d.ip.c_str(), -1 },
			{ tr(T::NOM_RESEAU), d.nom.empty() ? "-" : d.nom.c_str(), -1 },
		};
		return page_infos(tr(T::T_DISTANCE), l, 3, tr(T::REGLER_WEB));
	}
	// Both: for each, the address (or the state) and the name.
	Info l[4];
	for (int i = 0; i < 2; ++i) {
		const Distance &d = *a[i].d;
		const bool connecte = d.etat == "Running" && !d.ip.empty();
		l[2 * i] = { a[i].nom, connecte ? d.ip.c_str() : texte_reseau(d.etat), point_reseau(d.etat) };
		l[2 * i + 1] = { tr(T::NOM_RESEAU), d.nom.empty() ? "-" : d.nom.c_str(), -1 };
	}
	return page_infos(tr(T::T_DISTANCE), l, 4, tr(T::REGLER_WEB));
}


// APPS : les applications installées au format de Sipeed (/kvmcomm/apps),
// lancées en plein écran comme dans l'interface de Sipeed (17_APPLICATIONS.md, A0).
// Lignes de 40 px, comme la liste des langues ; la liste défile au delà de ce
// qui tient sous l'en-tête.
lv_obj_t *page_applis()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::T_APPS));
	const int32_t h = 40, w = W - 2 * MARGE;
	const int n = static_cast<int>(g_applis.size());
	if (n == 0) {
		// Rien d'installé : deux lignes centrées, la seconde dit où en installer.
		lv_obj_t *t = texte_(s, tr(T::APPLIS_VIDE), F_600_15(), texte(), 0, 0);
		lv_obj_set_width(t, W - 2 * MARGE);
		lv_obj_set_style_text_align(t, LV_TEXT_ALIGN_CENTER, 0);
		lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
		lv_obj_t *a = texte_(s, tr(T::APPLIS_AIDE), F_500_12(), texte2(), 0, 0);
		lv_obj_set_width(a, W - 2 * MARGE);
		lv_obj_set_style_text_align(a, LV_TEXT_ALIGN_CENTER, 0);
		lv_label_set_long_mode(a, LV_LABEL_LONG_WRAP);
		lv_obj_update_layout(s);
		// Bloc centré dans la place sous l'en-tête (38 px), 8 px entre les deux textes.
		const int32_t ht = lv_obj_get_height(t), ha = lv_obj_get_height(a);
		const int32_t y = 38 + (H - 38 - ht - 8 - ha) / 2;
		lv_obj_set_pos(t, MARGE, y);
		lv_obj_set_pos(a, MARGE, y + ht + 8);
		return s;
	}
	// Lignes entières seulement : (240 - 38 - 10) / 40 = 4 en paysage,
	// (284 - 38 - 10) / 40 = 5 en portrait ; 10 px de marge sous la liste.
	const int visibles = std::min(n, static_cast<int>((H - 38 - 10) / h));
	lv_obj_t *l = boite(s, MARGE, 38, w, visibles * h, surface(), RAYON);
	lv_obj_set_style_clip_corner(l, true, 0);
	if (n > visibles) {
		lv_obj_add_flag(l, LV_OBJ_FLAG_SCROLLABLE);
		lv_obj_set_scroll_dir(l, LV_DIR_VER);
		lv_obj_set_scrollbar_mode(l, LV_SCROLLBAR_MODE_ACTIVE);
		// Pas d'aimantation ici : mesuré au test de navigation du 29/11, après un
		// défilement jusqu'en bas, LVGL alignait la dernière ligne en haut de la
		// liste et laissait 120 px vides dessous.
	}
	for (int i = 0; i < n; ++i) {
		zone(l, 0, i * h, w, h, 0, Action::LANCER_APPLI, i);
		icone(l, &ic_grid_s, texte2(), 14, i * h + 12);
		// Nom venu d'app.json : longueur non bornée par nous, tronqué si besoin.
		// 40 px à gauche (icône), 32 px à droite (chevron).
		borner(texte_(l, g_applis[i].nom.c_str(), F_600_13(), texte(), 40, i * h + 11), w - 40 - 32);
		icone(l, &ic_next, texte3(), w - 26, i * h + 12);
		if (i < n - 1)
			boite(l, 40, i * h + h - 1, w - 40 - 14, 1, filet(), 0);
	}
	return s;
}

// Confirmation de sortie d'une application (geste réservé du bord, comme
// l'interface de Sipeed). Dessinée par-dessus l'application mise en pause ; les
// appuis sont lus par l'hôte, d'où des rectangles de boutons connus d'avance.
void appli_quitter_boutons(lv_area_t &annuler, lv_area_t &quitter)
{
	// Carte de 128 px centrée ; boutons de 44 px (au dessus des 32 px d'une
	// cible au doigt), 14 px des bords de la carte, 10 px entre eux.
	const int32_t ch = 128, cy = (H - ch) / 2, w = W - 2 * MARGE;
	const int32_t wb = (w - 2 * 14 - 10) / 2, yb = cy + ch - 14 - 44;
	annuler = { MARGE + 14, yb, MARGE + 14 + wb - 1, yb + 44 - 1 };
	quitter = { MARGE + 14 + wb + 10, yb, MARGE + 14 + 2 * wb + 10 - 1, yb + 44 - 1 };
}

lv_obj_t *page_appli_quitter()
{
	lv_obj_t *s = ecran_vide();
	const int32_t ch = 128, cy = (H - ch) / 2, w = W - 2 * MARGE;
	lv_obj_t *c = boite(s, MARGE, cy, w, ch, surface(), RAYON);
	lv_obj_t *t = texte_(c, tr(T::APPLI_QUITTER), F_600_15(), texte(), 14, 20);
	lv_obj_set_width(t, w - 28);
	lv_obj_set_style_text_align(t, LV_TEXT_ALIGN_CENTER, 0);
	lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
	lv_area_t a, q;
	appli_quitter_boutons(a, q);
	// Annuler revient à l'application : flèche de retour ; Quitter la ferme : croix.
	bouton(s, a.x1, a.y1, lv_area_get_width(&a), 44, surface2(), texte(), &ic_back, tr(T::ANNULER), { tr(T::QUITTER) });
	bouton(s, q.x1, q.y1, lv_area_get_width(&q), 44, rouge(), fond(), &ic_x, tr(T::QUITTER), { tr(T::ANNULER) });
	return s;
}

// 8. LANGUE : chaque langue écrite dans sa propre langue, coche sur l'actuelle.
// Neuf langues ne tiennent pas en 240 px : la liste défile. Elle montre 4 lignes
// entières de 40 px (160 px), pour qu'aucune ligne ne soit coupée au repos.
// 40 px par ligne : au dessus des 32 px minimum d'une cible tactile au doigt
// sur un écran de cette taille, et assez pour 9 lignes sans pagination.
namespace {
lv_obj_t *page_langue_defilee(int32_t defilement)
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::LANGUE));
	const int32_t h = 40, w = W - 2 * MARGE;
	// Ordre : langues latines, puis cyrilliques, puis asiatiques.
	const Langue ordre[NB_LANGUES] = { Langue::EN, Langue::FR, Langue::ES, Langue::PT, Langue::DE,
					   Langue::RU, Langue::UK, Langue::JA, Langue::ZH };
	lv_obj_t *l = boite(s, MARGE, 38, w, 4 * h, surface(), RAYON);
	lv_obj_add_flag(l, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(l, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(l, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_clip_corner(l, true, 0);
	// Aimantation : après un défilement, la liste s'arrête toujours sur une
	// ligne entière (le haut d'une zone de 40 px), jamais sur une ligne coupée.
	lv_obj_set_scroll_snap_y(l, LV_SCROLL_SNAP_START);
	for (int i = 0; i < NB_LANGUES; ++i) {
		const bool choisie = ordre[i] == langue_actuelle();
		// Le nom d'une langue s'écrit avec la police de cette langue : « 日本語 »
		// en japonais même quand l'interface est en chinois, et inversement.
		const Langue avant = langue_actuelle();
		langue_choisir(ordre[i]);
		const lv_font_t *f = F_600_13();
		langue_choisir(avant);
		// Chaque ligne est une zone touchable de 40 px ; glisser dessus fait
		// défiler la liste (le défilement remonte au parent), toucher choisit.
		lv_obj_t *z = zone(l, 0, i * h, w, h, 0, Action::CHOISIR_LANGUE, static_cast<int>(ordre[i]));
		lv_obj_add_flag(z, LV_OBJ_FLAG_SNAPPABLE);
		texte_(l, nom_langue(ordre[i]), f, choisie ? texte() : texte2(), 14, i * h + 11);
		if (choisie)
			icone(l, &ic_check, accent(), w - 32, i * h + 11);
		if (i < NB_LANGUES - 1)
			boite(l, 14, i * h + h - 1, w - 28, 1, filet(), 0);
	}
	// Marge sous la dernière ligne : le défilement s'arrête quand elle occupe
	// ses 40 px entiers, au lieu de coller son texte au coin arrondi du bas.
	lv_obj_set_style_pad_bottom(l, h - 11 - lv_font_get_line_height(F_600_13()), 0);
	lv_obj_update_layout(l);
	lv_obj_scroll_to_y(l, defilement, LV_ANIM_OFF);
	lv_obj_t *p = texte_(s, tr(T::LANGUE_PIED), F_500_11(), texte3(), 0, 210);
	lv_obj_set_width(p, W);
	lv_obj_set_style_text_align(p, LV_TEXT_ALIGN_CENTER, 0);
	return s;
}
} // namespace

// À l'ouverture, la langue choisie est visible : la liste défile juste assez
// pour qu'elle soit dans les 4 lignes affichées (après un choix en bas de la
// liste, la coche reste sous les yeux).
lv_obj_t *page_langue()
{
	const Langue ordre[NB_LANGUES] = { Langue::EN, Langue::FR, Langue::ES, Langue::PT, Langue::DE,
					   Langue::RU, Langue::UK, Langue::JA, Langue::ZH };
	int i = 0;
	while (i < NB_LANGUES && ordre[i] != langue_actuelle())
		++i;
	return page_langue_defilee(i > 3 ? (i - 3) * 40 : 0);
}
// Pour le contrôle : la liste au milieu (lignes 3 à 6) et en bas (lignes 6 à 9).
lv_obj_t *page_langue_milieu() { return page_langue_defilee(2 * 40); }
lv_obj_t *page_langue_fin() { return page_langue_defilee(LV_COORD_MAX); }

// 9. MISES À JOUR : version installée, version publiée (Releases GitHub du
// fork, vérifiées par le serveur toutes les heures), installation.
lv_obj_t *page_maj()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::MISES_A_JOUR));
	const int32_t w = W - 2 * MARGE;

	// 60 px : légende sur la première ligne, version sur la seconde.
	lv_obj_t *c1 = boite(s, MARGE, 38, w, 60, surface(), RAYON);
	texte_(c1, tr(T::VERSION_INSTALLEE), F_500_11(), texte3(), 14, 10);
	texte_(c1, g_maj_courante.empty() ? "-" : g_maj_courante.c_str(), F_600_18(), texte(), 14, 28);

	// Carte du bas : la nouvelle version, ou « à jour », ou le défaut de réseau.
	lv_obj_t *c2 = boite(s, MARGE, 106, w, 90, surface(), RAYON);
	if (!g_maj.empty()) {
		point(c2, accent(), 14, 14, 6);
		texte_(c2, tr(T::NOUVELLE_VERSION), F_500_11(), texte2(), 26, 10);
		texte_(c2, g_maj.c_str(), F_700_22(), texte(), 14, 28);
		if (g_maj_taille > 0) {
			// Mégaoctets de 1 048 576 octets, arrondis au plus proche.
			char b[32];
			std::snprintf(b, sizeof b, "%lld %s", (g_maj_taille + 524288) / 1048576, tr(T::UNITE_MO));
			lv_obj_t *t = texte_(c2, b, F_500_12(), texte2(), 0, 36);
			lv_obj_update_layout(t);
			lv_obj_set_x(t, w - 14 - lv_obj_get_width(t));
		}
		if (g_maj_etat == MajEtat::ECHEC) {
			icone(c2, &ic_x, rouge(), 14, 64);
			texte_(c2, tr(T::MAJ_ECHEC), F_500_12(), rouge(), 36, 64);
		}
	} else {
		const bool hors_ligne = g_maj_hors_ligne;
		const bool sans_verif = g_maj_taille < 0; // automatic checks are off
		icone(c2, hors_ligne ? &ic_x : sans_verif ? &ic_refresh_s : &ic_check,
		      hors_ligne || sans_verif ? texte3() : vert(), 14, 37);
		const T message = hors_ligne ? T::MAJ_HORS_LIGNE : sans_verif ? T::MAJ_SANS_VERIF : T::A_JOUR;
		lv_obj_t *t = texte_(c2, tr(message), F_600_13(), texte(), 40, 36);
		lv_obj_set_width(t, w - 40 - 14);
		lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
	}

	if (!g_maj.empty()) {
		if (g_maj_etat == MajEtat::EN_COURS)
			bouton(s, MARGE, 204, w, 32, surface2(), texte2(), &ic_refresh_s, tr(T::INSTALLATION));
		else
			cible(bouton(s, MARGE, 204, w, 32, texte(), fond(), &ic_download, tr(T::INSTALLER)), Action::INSTALLER_MAJ, 0,
			      texte2());
	}
	return s;
}

// 10. ÉCRAN : luminosité du rétroéclairage en quatre crans, délai de mise en veille.
namespace {

} // namespace

lv_obj_t *page_ecran()
{
	lv_obj_t *s = ecran_vide();
	// En-tête compact : la place va aux boutons (demande d'Emm le 28/11 :
	// les segments de 24 px demandaient 4 ou 5 essais au doigt).
	// Même bouton retour que en_tete (03/12), en 28 px : du bord gauche à
	// 12 px après le titre, sur 32 px (la zone qui défile commence à 32).
	const int32_t lt = lv_text_get_width(tr(T::ECRAN_TITRE), lv_strlen(tr(T::ECRAN_TITRE)), F_600_15(), 0);
	const int32_t x_titre = X_RETOUR + 34;
	// Rond en x X_RETOUR, y 3 : bas à 31, avant la zone qui défile (32).
	lv_obj_t *rond = boite(s, X_RETOUR, 3, 28, 28, surface2(), LV_RADIUS_CIRCLE);
	lv_obj_remove_flag(rond, LV_OBJ_FLAG_CLICKABLE);
	// 46 px : 14 px sous le contenu (32), le même débord que les autres en-têtes.
	zone_haute(s, 0, LV_MIN(W, x_titre + lt + 12), 46, Action::RETOUR, rond);
	icone(rond, &ic_back, texte(), 5, 5);
	texte_(s, tr(T::ECRAN_TITRE), F_600_15(), texte(), x_titre, 7);

	// Contenu dans une zone qui défile sous l'en-tête (y 32 à H) : trois
	// rangées de tuiles de 52 px ne tiennent pas dans 240 px (il en faudrait
	// 270). Les positions ci-dessous restent celles de l'écran (y absolu),
	// la zone retire ses 32 px.
	const int32_t y0 = 32;
	lv_obj_t *z = lv_obj_create(s);
	lv_obj_remove_style_all(z);
	lv_obj_set_pos(z, 0, y0);
	lv_obj_set_size(z, W, H - y0);
	lv_obj_add_flag(z, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(z, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(z, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_pad_bottom(z, 12, 0);
	g_zone_ecran = z;

	// Grosses tuiles indépendantes de 52 px de haut, 6 px d'écart : une
	// rangée de 4 fait 57 px de large par tuile en paysage (49 en portrait),
	// une rangée de 3, 78 px (68). 52 px : plus que les 44 points qu'Apple
	// recommande au doigt.
	const int32_t w = W - 2 * MARGE, haut = 52, ecart = 6;
	auto rangee = [&](int32_t y, const char *const *choix, int n, int choisi, Action a, const int *valeurs) {
		const int32_t tw = (w - (n - 1) * ecart) / n;
		// Une seule police pour toute la rangée, la plus grande qui laisse 6 px
		// de chaque côté du plus long choix (contrôle BORD) : 15 px, puis 13,
		// puis 12. En portrait, « 100 % » en 15 px (44 px) ne tient pas dans
		// une tuile de 49 ; des tailles mélangées dans une rangée se voyaient.
		const lv_font_t *polices[3] = { F_600_15(), F_600_13(), F_500_12() };
		const lv_font_t *f = polices[2];
		for (const lv_font_t *essai : polices) {
			bool tient = true;
			for (int i = 0; i < n; ++i)
				tient = tient && lv_text_get_width(choix[i], lv_strlen(choix[i]), essai, 0) <= tw - 12;
			if (tient) {
				f = essai;
				break;
			}
		}
		for (int i = 0; i < n; ++i) {
			const bool on = choisi == i;
			lv_obj_t *o = boite(z, MARGE + i * (tw + ecart), y - y0, tw, haut, on ? theme::choisi() : surface(), RAYON_PETIT);
			if (!on)
				cible(o, a, valeurs ? valeurs[i] : i, surface2());
			lv_obj_t *t = texte_(o, choix[i], f, on ? sur_choisi() : texte(), 0, 0);
			lv_obj_center(t);
		}
	};
	auto legende = [&](const char *t, int32_t y) { texte_(z, t, F_500_12(), texte3(), MARGE, y - y0); };

	// Luminosité en quatre crans (le curseur entrait en conflit avec le geste
	// « glisser à droite = retour »). 25 % au plus bas, au-dessus des 20 %
	// minimum de kvm_ui.
	static const int CRANS[4] = { 25, 50, 75, 100 };
	char crans_txt[4][16];
	const char *crans[4];
	int cran = 0;
	for (int i = 0; i < 4; ++i) {
		texte_pourcent(crans_txt[i], sizeof crans_txt[i], CRANS[i]);
		crans[i] = crans_txt[i];
		// Cran le plus proche du réglage enregistré (70 % d'une ancienne
		// version s'affiche sur 75 %).
		if (std::abs(CRANS[i] - g_r.luminosite) < std::abs(CRANS[cran] - g_r.luminosite))
			cran = i;
	}
	legende(tr(T::LUMINOSITE), 36);
	rangee(54, crans, 4, cran, Action::LUMINOSITE, CRANS);

	const char *choix[3] = { tr(T::MIN_1), tr(T::MIN_5), tr(T::JAMAIS) };
	legende(tr(T::VEILLE_AUTO), 116);
	rangee(134, choix, 3, g_r.veille, Action::VEILLE, nullptr);

	// Écran d'accueil et thème : deux rangées de deux tuiles chacun ;
	// quatre tuiles de 57 px n'auraient pas la place de « Cyberpunk » ou de
	// « Système » (6 px de chaque côté, contrôle BORD). Rangées à 6 px
	// d'écart comme les tuiles, 14 px avant la légende suivante.
	auto deux_rangees = [&](int32_t y, const char *const *noms, int choisi, Action a) {
		static const int HAUT[2] = { 0, 1 }, BAS[2] = { 2, 3 };
		rangee(y, noms, 2, choisi < 2 ? choisi : -1, a, HAUT);
		rangee(y + haut + ecart, noms + 2, 2, choisi >= 2 ? choisi - 2 : -1, a, BAS);
	};
	const char *ecos[4] = { tr(T::DISPO_COMPLET), tr(T::ECO_HORLOGE), tr(T::DISPO_TABLEAU), tr(T::ECO_ALTERNER) };
	legende(tr(T::ECONOMISEUR), 200);
	deux_rangees(218, ecos, g_r.economiseur, Action::ECONOMISEUR);
	const char *themes[4] = { tr(T::THEME_SOMBRE), tr(T::THEME_CLAIR), "Cyberpunk", tr(T::THEME_NEON) };
	legende(tr(T::THEME), 342);
	deux_rangees(360, themes, g_r.theme, Action::THEME);
	// Tout ce qui suit descend de 288 px (2 x 144 : légende, deux rangées).
	const int32_t D = 288;

	// Orientation : quarts de tour depuis la position d'usine. Le Go+ n'a pas
	// d'accéléromètre (mesuré : /sys/bus/iio n'a que l'ADC), d'où un choix
	// manuel.
	static const char *const ANGLES[4] = { "0\xC2\xB0", "90\xC2\xB0", "180\xC2\xB0", "270\xC2\xB0" };
	legende(tr(T::ORIENTATION), 196 + D);
	rangee(214 + D, ANGLES, 4, g_r.orientation, Action::ORIENTATION, nullptr);

	// Étalonnage du toucher : une ligne de liste, 14 px sous la rangée.
	lv_obj_t *l = boite(z, MARGE, 280 + D - y0, w, 44, surface(), RAYON);
	lv_obj_set_style_clip_corner(l, true, 0);
	ligne_liste(l, 0, &ic_cible_s, tr(T::CALIB_TITRE), nullptr, false, false, Action::OUVRIR_CALIB);

	// Fuseau horaire : Automatique (d'après l'adresse internet du boîtier,
	// service/rigel/fuseau.go) ou Manuel (choisi sur la page web). Même rangée
	// de grosses tuiles, 14 px sous la ligne d'étalonnage (280 + 44 + 14 = 338).
	const char *modes[2] = { tr(T::AUTOMATIQUE), tr(T::MANUEL) };
	legende(tr(T::FUSEAU), 338 + D);
	rangee(356 + D, modes, 2, g_fuseau_auto ? 0 : 1, Action::FUSEAU, nullptr);
	// Fuseau en cours, puis une ligne d'aide qui dit d'où il vient.
	lv_obj_t *fz = texte_(z, g_fuseau_zone.empty() ? "-" : g_fuseau_zone.c_str(), F_600_13(), texte(), MARGE, 416 + D - y0);
	borner(fz, w);
	lv_obj_t *fa = texte_(z, tr(g_fuseau_auto ? T::FUSEAU_AIDE : T::FUSEAU_AIDE_MANUEL), F_500_12(), texte3(), MARGE, 436 + D - y0);
	lv_obj_set_width(fa, w);
	lv_label_set_long_mode(fa, LV_LABEL_LONG_WRAP);
	lv_obj_update_layout(fa);

	// Pied 26 px sous l'aide.
	lv_obj_t *p = texte_(z, tr(T::ENREGISTRE), F_500_11(), texte3(), 0, 436 + D + lv_obj_get_height(fa) + 26 - y0);
	lv_obj_set_width(p, W);
	lv_obj_set_style_text_align(p, LV_TEXT_ALIGN_CENTER, 0);
	return s;
}

// 14. ÉTALONNAGE : une croix à la fois, trois appuis chacune. Toujours en
// paysage d'usine (284 x 240) ; la consigne tient entre la rangée haute des
// croix (y 12 à 36) et la croix du centre (y 108 à 132).
namespace {
void croix(lv_obj_t *s, int32_t x, int32_t y, int32_t taille, lv_color_t c)
{
	// Deux traits de 2 px croisés en (x, y), et un rond de 6 px au centre.
	lv_obj_t *h = boite(s, x - taille / 2, y - 1, taille, 2, c, 0);
	lv_obj_t *v = boite(s, x - 1, y - taille / 2, 2, taille, c, 0);
	lv_obj_t *r = boite(s, x - 3, y - 3, 6, 6, c, LV_RADIUS_CIRCLE);
	(void)h;
	(void)v;
	(void)r;
}
} // namespace

lv_obj_t *page_calibrer()
{
	lv_obj_t *s = ecran_vide();
	const int c = g_cal.cible < 9 ? g_cal.cible : 8;
	// Croix de 29 px : assez grande pour viser, ses bras restent à 9 px des
	// bords (24 - 14 = 10).
	croix(s, CALIB_X[c % 3], CALIB_Y[c / 3], 29, texte());

	// Consigne en 18 px (lisible à bout de bras, retour d'Emm le 29/11 : « c'est
	// écrit en tout petit »), centrée, sur deux lignes au plus, dans 188 px :
	// elle ne passe pas sous les croix de gauche et de droite (x 10 à 38 et
	// 245 à 273).
	lv_obj_t *t = texte_(s, tr(T::CALIB_CONSIGNE), F_600_18(), texte(), 48, 42);
	lv_obj_set_width(t, W - 96);
	lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
	lv_obj_set_style_text_align(t, LV_TEXT_ALIGN_CENTER, 0);
	lv_obj_set_style_text_line_space(t, 2, 0);
	// Rappel du sens sous le compteur (y 184 à 200) : au-dessus, il touchait
	// la croix du centre (y 105 à 135) ; la croix du bas commence à 201.
	lv_obj_t *cable = texte_(s, tr(T::CALIB_CABLE), F_500_13(), texte3(), 48, 184);
	lv_obj_set_width(cable, W - 96);
	lv_obj_set_style_text_align(cable, LV_TEXT_ALIGN_CENTER, 0);

	// Annuler : 112 x 36 en bas au centre (y 202 à 238), entre les croix du
	// bas à gauche et à droite (x 10 à 38, 245 à 273). Masqué quand la croix à
	// viser est celle du bas au centre, pour qu'aucun appui n'y tombe.
	if (c != 7) {
		lv_obj_t *b = boite(s, (W - 112) / 2, 202, 112, 36, surface(), RAYON_PETIT);
		cible(b, Action::RETOUR, 0, surface2());
		lv_obj_t *bt = texte_(b, tr(T::ANNULER), F_600_13(), texte2(), 0, 0);
		lv_obj_center(bt);
	}

	// Trois ronds de 12 px, un par appui (plein = fait), entre la croix du
	// centre (y 132) et la rangée basse (y 200).
	const int32_t d = 12, ecart = 10, larg = 3 * d + 2 * ecart;
	for (int i = 0; i < 3; ++i) {
		lv_obj_t *o = boite(s, (W - larg) / 2 + i * (d + ecart), 146, d, d, i < g_cal.appuis ? accent() : surface2(),
				    LV_RADIUS_CIRCLE);
		(void)o;
	}
	char n[48];
	std::snprintf(n, sizeof n, tr(T::CALIB_CROIX), c + 1);
	lv_obj_t *num = texte_(s, n, F_500_13(), texte2(), 48, 166);
	lv_obj_set_width(num, W - 96);
	lv_obj_set_style_text_align(num, LV_TEXT_ALIGN_CENTER, 0);
	return s;
}

// 15. VÉRIFICATION : les cinq repères de la mire ; chaque appui hors des
// boutons pose un point rouge là où le boîtier le comprend, correction
// essayée comprise. Enregistrer garde la correction, Recommencer refait les
// neuf croix.
lv_obj_t *page_calib_verif()
{
	lv_obj_t *s = ecran_vide();
	const int32_t reperes[5][2] = { { 24, 24 }, { W - 25, 24 }, { 24, 140 }, { W - 25, 140 }, { W / 2, 96 } };
	for (const auto &r : reperes)
		croix(s, r[0], r[1], 21, texte3());
	lv_obj_t *t = texte_(s, tr(T::CALIB_VERIF), F_600_15(), texte(), 48, 44);
	lv_obj_set_width(t, W - 96);
	lv_label_set_long_mode(t, LV_LABEL_LONG_WRAP);
	lv_obj_set_style_text_align(t, LV_TEXT_ALIGN_CENTER, 0);
	lv_obj_t *a = texte_(s, tr(T::CALIB_VERIF_AIDE), F_500_12(), texte3(), 48, 112);
	lv_obj_set_width(a, W - 96);
	lv_label_set_long_mode(a, LV_LABEL_LONG_WRAP);
	lv_obj_set_style_text_align(a, LV_TEXT_ALIGN_CENTER, 0);
	if (g_cal.point)
		boite(s, g_cal.px - 5, g_cal.py - 5, 10, 10, rouge(), LV_RADIUS_CIRCLE);

	// Boutons de 40 px à 8 px du bas, comme la bascule.
	const int32_t w2 = (W - 2 * MARGE - 10) / 2, yb = H - 48;
	cible(bouton(s, MARGE, yb, w2, 40, surface2(), texte(), &ic_reset_s, tr(T::RECOMMENCER), { tr(T::ENREGISTRER) }),
	      Action::CALIB_RECOMMENCER, 0, surface());
	cible(bouton(s, MARGE + w2 + 10, yb, w2, 40, texte(), fond(), &ic_check, tr(T::ENREGISTRER), { tr(T::RECOMMENCER) }),
	      Action::CALIB_ENREGISTRER, 0, texte2());
	return s;
}

// 11. À PROPOS : version, licence, et un QR code vers le code source.
lv_obj_t *page_a_propos()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::A_PROPOS));
	const int32_t w = W - 2 * MARGE;

	// Zone qui défile sous l'en-tête (y 32 à H) : les informations d'abord,
	// le QR du code source dessous. Les deux cartes font 116 + 8 + 170 px,
	// plus que les 208 px de l'écran en paysage. Positions en y absolu, la
	// zone retire ses 32 px.
	const int32_t y0 = 32;
	lv_obj_t *z = lv_obj_create(s);
	lv_obj_remove_style_all(z);
	lv_obj_set_pos(z, 0, y0);
	lv_obj_set_size(z, W, H - y0);
	lv_obj_add_flag(z, LV_OBJ_FLAG_SCROLLABLE);
	lv_obj_set_scroll_dir(z, LV_DIR_VER);
	lv_obj_set_scrollbar_mode(z, LV_SCROLLBAR_MODE_ACTIVE);
	lv_obj_set_style_pad_bottom(z, 12, 0);

	// Lignes de 36 px : libellé à gauche, valeur à droite, filet entre elles.
	// 13 px centrés : décalage (36 - 16) / 2 = 10. La quatrième, le numéro du
	// build (demande d'Emm le 02/12), n'apparaît que si le paquet le porte.
	// Ligne Orion (17/12) : la base Orion, seulement si elle est posée.
	const struct {
		const char *nom, *valeur;
	} infos[5] = {
		{ "Rigel", g_maj_courante.empty() ? VERSION_RIGEL : g_maj_courante.c_str() },
		{ tr(T::BUILD), g_build.c_str() },
		{ "Orion", g_orion.c_str() },
		{ tr(T::MODELE), g_modele.empty() ? "-" : g_modele.c_str() },
		{ tr(T::SYSTEME), g_systeme.empty() ? "-" : g_systeme.c_str() },
	};
	int n = 0;
	int ordre[5];
	for (int i = 0; i < 5; ++i)
		if ((i != 1 || !g_build.empty()) && (i != 2 || !g_orion.empty()))
			ordre[n++] = i;
	lv_obj_t *ci = boite(z, MARGE, 38 - y0, w, n * 36 + 8, surface(), RAYON);
	for (int k = 0; k < n; ++k) {
		const int i = ordre[k];
		const int32_t y = 4 + k * 36;
		texte_(ci, infos[i].nom, F_500_12(), texte2(), 14, y + 10);
		lv_obj_t *v = texte_(ci, infos[i].valeur, F_600_13(), texte(), 0, y + 9);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, w - 14 - lv_obj_get_width(v));
		if (k < n - 1)
			boite(ci, 14, y + 35, w - 28, 1, filet(), 0);
	}

	lv_obj_t *c = boite(z, MARGE, 38 - y0 + n * 36 + 8 + 8, w, 170, surface(), RAYON);
	// Même QR que la page Associer : 104 px dans un carré blanc de 120.
	lv_obj_t *fondqr = boite(c, 12, 12, 120, 120, lv_color_hex(0xFFFFFF), 12);
	lv_obj_t *qr = lv_qrcode_create(fondqr);
	lv_qrcode_set_size(qr, 104);
	lv_qrcode_set_dark_color(qr, lv_color_hex(0x000000));
	lv_qrcode_set_light_color(qr, lv_color_hex(0xFFFFFF));
	lv_qrcode_update(qr, URL_SOURCE, lv_strlen(URL_SOURCE));
	lv_obj_set_pos(qr, 8, 8);
	texte_(c, tr(T::SCANNER_SOURCE), F_500_11(), texte3(), 12, 142);

	// La version est dans la carte du dessus : ici le nom et la licence.
	texte_(c, "Rigel", F_600_18(), texte(), 144, 12);
	texte_(c, tr(T::LICENCE), F_500_11(), texte3(), 144, 44);
	texte_(c, "GPL-3.0", F_600_13(), texte(), 144, 60);
	return s;
}

// 12. BASCULER : confirmation avant de passer sur l'interface de Sipeed.
// Jusqu'au prochain redémarrage seulement : Rigel revient tout seul au
// branchement suivant, sans terminal (l'interface de Sipeed, elle, ne sait
// pas revenir à Rigel).
// ---- Code du boîtier (Q8) ----
namespace {
std::string g_pin_saisie;
int g_pin_longueur = 4, g_pin_message = 0, g_pin_attente = 0;
} // namespace
void pin_etat(const std::string &saisie, int longueur, int message, int attente_s)
{
	g_pin_saisie = saisie;
	g_pin_longueur = longueur;
	g_pin_message = message;
	g_pin_attente = attente_s;
}

lv_obj_t *page_pin()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::PIN_TITRE));
	const int32_t w = W - 2 * MARGE;
	// Clavier de 4 rangées de 32 px (hauteur minimale d'une cible) séparées
	// de 6 px (146 px) posé à 8 px du bas ; au-dessus, les points du code et
	// le message, sous l'en-tête.
	const int32_t hk = 32, ek = 6, yk = H - 8 - (4 * hk + 3 * ek);
	const int32_t wk = (w - 2 * ek) / 3;
	// Points : 10 px, espacés de 18 px, centrés entre l'en-tête et le clavier.
	const int32_t n = g_pin_longueur, larg = n * 10 + (n - 1) * 8;
	// Points 10 px sous l'en-tête (38 px) ; message 6 px sous les points.
	const int32_t yp = 38 + (yk - 38 - 10 - 22) / 2;
	for (int i = 0; i < n; ++i) {
		lv_obj_t *p = boite(s, (W - larg) / 2 + i * 18, yp, 10, 10,
				    i < static_cast<int>(g_pin_saisie.size()) ? texte() : surface2(), LV_RADIUS_CIRCLE);
		lv_obj_add_flag(p, EST_POINT);
	}
	if (g_pin_message) {
		char b[96];
		if (g_pin_message == 2)
			std::snprintf(b, sizeof b, tr(T::PIN_ATTENDRE), g_pin_attente);
		else
			std::snprintf(b, sizeof b, "%s", tr(T::PIN_FAUX));
		lv_obj_t *t = texte_(s, b, F_500_12(), rouge(), 0, yp + 16);
		borner(t, W);
		lv_obj_set_width(t, W);
		lv_obj_set_style_text_align(t, LV_TEXT_ALIGN_CENTER, 0);
	}
	static const char *TOUCHES[12] = { "1", "2", "3", "4", "5", "6", "7", "8", "9", "", "0", "" };
	for (int i = 0; i < 12; ++i) {
		const int32_t x = MARGE + (i % 3) * (wk + ek), y = yk + (i / 3) * (hk + ek);
		if (i == 9)
			continue; // case vide à gauche du zéro, comme sur un téléphone
		if (i == 11) {
			lv_obj_t *z = zone(s, x, y, wk, hk, RAYON, Action::PIN_EFFACER);
			icone(z, &ic_effacer, texte2(), (wk - 18) / 2, (hk - 18) / 2);
			continue;
		}
		lv_obj_t *z = zone(s, x, y, wk, hk, RAYON, Action::PIN_CHIFFRE, TOUCHES[i][0] - '0');
		lv_obj_set_style_bg_color(z, surface(), 0);
		lv_obj_set_style_bg_opa(z, LV_OPA_COVER, 0);
		lv_obj_t *t = texte_(z, TOUCHES[i], F_600_15(), texte(), 0, (hk - lv_font_get_line_height(F_600_15())) / 2);
		lv_obj_set_width(t, wk);
		lv_obj_set_style_text_align(t, LV_TEXT_ALIGN_CENTER, 0);
	}
	return s;
}

lv_obj_t *page_basculer()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::INTERFACE_SIPEED));
	const int32_t w = W - 2 * MARGE;

	// Carte de 38 à 184 : titre sur deux lignes au plus, puis les deux
	// précisions, chacune sur deux lignes au plus (218 px de large).
	// Boutons de 40 px à 8 px du bas (y 192 en paysage, 222 en portrait), carte
	// jusqu'à 8 px au-dessus : 146 px en paysage, 176 en portrait.
	const int32_t yb = H - 48;
	lv_obj_t *c = boite(s, MARGE, 38, w, yb - 8 - 38, surface(), RAYON);
	auto paragraphe = [&](const char *t, const lv_font_t *f, lv_color_t col, int32_t y) {
		lv_obj_t *l = texte_(c, t, f, col, 14, y);
		lv_obj_set_width(l, w - 28);
		lv_label_set_long_mode(l, LV_LABEL_LONG_WRAP);
		lv_obj_set_style_text_line_space(l, 2, 0);
		lv_obj_update_layout(l);
		return l;
	};
	lv_obj_t *t = paragraphe(tr(T::BASCULER_TITRE), F_600_15(), texte(), 12);
	int32_t y = 12 + lv_obj_get_height(t) + 8;
	lv_obj_t *a = paragraphe(tr(T::BASCULER_AIDE), F_500_12(), texte2(), y);
	y += lv_obj_get_height(a) + 6;
	paragraphe(tr(T::BASCULER_VIDEO), F_500_12(), texte3(), y);

	const int32_t w2 = (w - 10) / 2;
	// Boutons de 40 px à y 192 : 8 px sous la carte, 8 px au-dessus du bas.
	cible(bouton(s, MARGE, yb, w2, 40, surface2(), texte(), &ic_x, tr(T::ANNULER), { tr(T::BASCULER) }),
	      Action::RETOUR, 0, surface());
	cible(bouton(s, MARGE + w2 + 10, yb, w2, 40, texte(), fond(), &ic_refresh_s, tr(T::BASCULER), { tr(T::ANNULER) }),
	      Action::BASCULER_SIPEED, 0, texte2());
	return s;
}

// 13. RÉINITIALISER : confirmation, puis /kvmcomm/scripts/reset_to_default.sh
// de Sipeed, le même que le bouton Reset de son écran (page About). Le script
// garde les paquets installés (Rigel compris) et ne remet à zéro que l'état :
// réglages /etc/kvm, Wi-Fi, clés SSH, mot de passe root « sipeed ».
lv_obj_t *page_reinitialiser()
{
	lv_obj_t *s = ecran_vide();
	en_tete(s, tr(T::REINITIALISER));
	const int32_t w = W - 2 * MARGE;
	// Boutons de 40 px à 8 px du bas (y 192 en paysage, 222 en portrait), carte
	// jusqu'à 8 px au-dessus : 146 px en paysage, 176 en portrait.
	const int32_t yb = H - 48;
	lv_obj_t *c = boite(s, MARGE, 38, w, yb - 8 - 38, surface(), RAYON);
	auto paragraphe = [&](const char *t, const lv_font_t *f, lv_color_t col, int32_t y) {
		lv_obj_t *l = texte_(c, t, f, col, 14, y);
		lv_obj_set_width(l, w - 28);
		lv_label_set_long_mode(l, LV_LABEL_LONG_WRAP);
		lv_obj_set_style_text_line_space(l, 2, 0);
		lv_obj_update_layout(l);
		return l;
	};
	if (g_reinit != EtatReinit::AUCUN) {
		// Après confirmation : plus de bouton, un seul message. Le script
		// redémarre kvmcomm, qui relance l'écran tout seul.
		const bool ok = g_reinit == EtatReinit::EN_COURS;
		lv_obj_t *m = paragraphe(tr(ok ? T::REINIT_EN_COURS : T::REINIT_ECHEC), F_600_15(), ok ? texte() : rouge(), 12);
		// La carte suit le message : 12 px de marge en haut et en bas.
		lv_obj_set_height(c, lv_obj_get_height(m) + 24);
		return s;
	}
	lv_obj_t *t = paragraphe(tr(T::REINIT_TITRE), F_600_15(), texte(), 12);
	int32_t y = 12 + lv_obj_get_height(t) + 8;
	lv_obj_t *a = paragraphe(tr(T::REINIT_AIDE), F_500_12(), texte2(), y);
	y += lv_obj_get_height(a) + 6;
	paragraphe(tr(T::REINIT_GARDE), F_500_12(), texte3(), y);

	const int32_t w2 = (w - 10) / 2;
	// Mêmes boutons que la bascule (40 px à y 192) ; la confirmation en rouge,
	// car l'action efface des données.
	cible(bouton(s, MARGE, yb, w2, 40, surface2(), texte(), &ic_x, tr(T::ANNULER), { tr(T::REINITIALISER) }),
	      Action::RETOUR, 0, surface());
	cible_maintenue(bouton(s, MARGE + w2 + 10, yb, w2, 40, rouge(), fond(), &ic_reset_s, tr(T::REINIT_MAINTENIR),
			       { tr(T::ANNULER) }),
			Action::REINITIALISER, fond());
	return s;
}

// Écran de démarrage (demande d'Emm, 19/12) : « la mise à jour Orion », son
// logo et sa version, puis Rigel et la sienne, avant que tout démarre.
// Fond et bleu fixes, quel que soit le thème : c'est la marque d'Orion
// (canevas « Logo Orion » : fond #070B18, bleu #038AFF du mot d'Emm).
lv_obj_t *page_demarrage()
{
	lv_obj_t *s = lv_obj_create(nullptr);
	lv_obj_remove_style_all(s);
	lv_obj_set_style_bg_color(s, lv_color_hex(0x070B18), 0);
	lv_obj_set_style_bg_opa(s, LV_OPA_COVER, 0);
	lv_obj_remove_flag(s, LV_OBJ_FLAG_SCROLLABLE);
	const lv_color_t bleu = lv_color_hex(0x038AFF);
	const lv_color_t gris = lv_color_hex(0x8FA3C8); // 7,4:1 sur le fond
	// Pile verticale centrée : anneau 64, 10, mot 35, 6, version 15, 14,
	// filet 1, 14, KVM RIGEL 35, 4, version 15 = 213 px sur 240.
	const int32_t haut = 64 + 10 + 35 + 6 + 15 + 14 + 1 + 14 + 35 + 4 + 15;
	int32_t y = (H - haut) / 2;
	icone(s, &orion_anneau, bleu, (W - 64) / 2, y);
	y += 64 + 10;
	icone(s, &orion_mot, bleu, (W - 150) / 2, y);
	y += 35 + 6;
	// Sans Orion posé (version vide), le KVM tourne sur la base de Sipeed :
	// on le dit plutôt que d'inventer un numéro.
	std::string vo = g_orion.empty() ? std::string("Sipeed") : "v" + g_orion;
	lv_obj_t *l = texte_(s, vo.c_str(), F_500_12(), gris, 0, y);
	lv_obj_set_width(l, W);
	lv_obj_set_style_text_align(l, LV_TEXT_ALIGN_CENTER, 0);
	y += 15 + 14;
	boite(s, (W - 120) / 2, y, 120, 1, lv_color_hex(0x1C2440), 0);
	y += 1 + 14;
	// Marque « KVM RIGEL » de la page web (dessin cyberpunk, 19/12 : « c'est
	// pas Rigel, c'est KVM Rigel »), en couleurs : pas de recoloration.
	lv_obj_t *m = lv_image_create(s);
	lv_image_set_src(m, &rigel_mot);
	lv_obj_set_pos(m, (W - 176) / 2, y);
	y += 35 + 4;
	std::string vr = std::string("v") + VERSION_RIGEL;
	if (!g_build.empty())
		vr += std::string("  ·  ") + tr(T::BUILD) + " " + g_build.substr(0, g_build.find(' '));
	l = texte_(s, vr.c_str(), F_500_12(), gris, 0, y);
	lv_obj_set_width(l, W);
	lv_obj_set_style_text_align(l, LV_TEXT_ALIGN_CENTER, 0);
	return s;
}
