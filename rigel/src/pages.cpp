// pages.cpp
// Pages de l'interface tactile Rigel. Rendu exact sur l'écran réel (même
// LVGL 9.2, même lv_conf.h que kvm_ui, même canevas 270 x 240). Les pages ne
// décident rien : un toucher appelle l'actionneur branché par app.cpp.
#include "pages.hpp"

#include <algorithm>
#include <cstdlib>
#include <initializer_list>
#include <vector>
#include "theme.hpp"
#include "../icons/icons.h"
#include "i18n.hpp"

#include <cstdio>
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

std::string g_modele, g_systeme;
Systeme g_sys;
void systeme_choisir(const Systeme &s) { g_sys = s; }
// À tour de rôle : 10 s par vue, assez pour lire les quatre lignes d'une vue.
constexpr int DUREE_VUE_S = 10;
int veille_vue()
{
	const int m = g_r.economiseur;
	if (m >= 0 && m < 3)
		return m;
	return static_cast<int>((std::time(nullptr) / DUREE_VUE_S) % 3);
}
Hdmi g_hdmi;
void hdmi_choisir(const Hdmi &h) { g_hdmi = h; }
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
void fuseau_afficher(bool automatique, const std::string &zone)
{
	g_fuseau_auto = automatique;
	g_fuseau_zone = zone;
}
const std::vector<Appli> &applis() { return g_applis; }
void reglages_choisir(const Reglages &r) { g_r = r; }
const Reglages &reglages() { return g_r; }
void reinit_etat(EtatReinit e) { g_reinit = e; }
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
void sur_clic(lv_event_t *e)
{
	if (!g_act)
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
	lv_obj_add_event_cb(o, sur_clic, LV_EVENT_CLICKED, reinterpret_cast<void *>(code));
	return o;
}

// Zone tactile transparente, posée AVANT les textes qu'elle couvre (dessinée dessous).
lv_obj_t *zone(lv_obj_t *p, int32_t x, int32_t y, int32_t w, int32_t h, int32_t r, Action a, int argument = 0)
{
	lv_obj_t *z = boite(p, x, y, w, h, surface(), r);
	lv_obj_set_style_bg_opa(z, LV_OPA_TRANSP, 0);
	return cible(z, a, argument);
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

// Barre d'état : heure à gauche, état des liens à droite (Wi-Fi, câble vers
// la cible, appareil connecté). 14 px d'icône, 8 px d'écart.
void barre_etat(lv_obj_t *s, bool app_connectee)
{
	texte_(s, heure_texte(), F_600_13(), texte(), MARGE, 8);
	icone(s, &ic_wifi_s, vide(g_d.ssid) ? texte3() : texte2(), W - MARGE - 14 - 22 - 22, 9);
	icone(s, &ic_cable_s, texte2(), W - MARGE - 14 - 22, 9);
	icone(s, &ic_phone_s, app_connectee ? vert() : texte3(), W - MARGE - 14, 9);
	// Mise à jour disponible : pastille couleur d'accent entre l'heure et les
	// icônes, qui ouvre la page Mises à jour. Elle a de la place de x 60
	// (après « 10:42 ») jusqu'à 8 px avant l'icône Wi-Fi ; si le libellé n'y
	// tient pas, la flèche seule.
	if (!g_maj.empty()) {
		const int32_t x0 = 60, x1 = W - MARGE - 14 - 44 - 8;
		const char *mot = tr(T::MAJ_COURT);
		const int32_t lt = lv_text_get_width(mot, lv_strlen(mot), F_600_13(), 0);
		const bool avec_mot = 8 + 12 + 5 + lt + 10 <= x1 - x0;
		const int32_t lp = avec_mot ? 8 + 12 + 5 + lt + 10 : 28;
		lv_obj_t *p = boite(s, x0, 6, lp, 22, accent(), 11);
		icone(p, &ic_download_s, sur_accent(), 8, 5);
		if (avec_mot)
			texte_(p, mot, F_600_13(), sur_accent(), 8 + 12 + 5, 2);
		// Cible de 32 px de haut, la pastille plus 4 px de chaque côté.
		zone(s, x0 - 4, 0, lp + 8, 32, RAYON_PETIT, Action::OUVRIR_MAJ);
	}
	// L'icône d'appareil ouvre la page Appareils (demande d'Emm le 30/11) :
	// zone de 40 x 32 autour d'elle, la cible minimale au doigt, sans
	// déborder sur la première carte (y 34).
	zone(s, W - MARGE - 14 - 13, 0, 40, 32, RAYON_PETIT, Action::OUVRIR_APPAREILS);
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

lv_obj_t *page_accueil()
{
	lv_obj_t *s = ecran_vide();
	bool un_en_ligne = g_appareils.empty() && g_d.demo && !vide(nom_appareil());
	for (const Appareil &ap : g_appareils)
		un_en_ligne = un_en_ligne || ap.en_ligne;
	barre_etat(s, un_en_ligne);

	lv_obj_t *c = boite(s, MARGE, 34, W - 2 * MARGE, 120, surface(), RAYON);
	if (vide(g_d.machine) && !g_hdmi.signal) {
		// Aucun ordinateur connu : on le dit, et comment en brancher un. La
		// carte ne mène nulle part (l'association est dans la page Appareils,
		// par la ligne du bas ou l'icône en haut à droite).
		icone(c, &ic_monitor, texte3(), 14, 14);
		// 22 px, ou 18 si le titre ne tient pas dans la carte (portrait :
		// « Ningún ordenador » en 22 px dépasse les 188 px de texte).
		const lv_font_t *ft = lv_text_get_width(tr(T::AUCUNE_MACHINE), lv_strlen(tr(T::AUCUNE_MACHINE)),
						      F_700_22(), 0) <= W - 2 * MARGE - 28
					      ? F_700_22()
					      : F_600_18();
		texte_(c, tr(T::AUCUNE_MACHINE), ft, texte(), 14, 38);
		lv_obj_t *aide = texte_(c, tr(T::AUCUNE_MACHINE_AIDE), F_500_12(), texte2(), 14, 68);
		// Retour à la ligne : en portrait (216 px de carte), la phrase ne tient
		// pas toujours sur une ligne.
		lv_obj_set_width(aide, W - 2 * MARGE - 28);
		lv_label_set_long_mode(aide, LV_LABEL_LONG_WRAP);
		lv_obj_set_style_text_line_space(aide, 2, 0);
	} else {
		icone(c, &ic_monitor, texte2(), 14, 14);
		// Carte de 246 px, 14 de marge de chaque côté : 218 px pour le nom.
		// Sans nom de machine (le boîtier ne le connaît pas) : « HDMI » et
		// « Ordinateur », avec la définition reçue.
		const bool nom = !vide(g_d.machine);
		borner(texte_(c, nom ? g_d.systeme : "HDMI", F_500_12(), texte2(), 38, 16), W - 2 * MARGE - 38 - 14);
		borner(texte_(c, nom ? g_d.machine : tr(T::ORDINATEUR), F_700_22(), titre(), 14, 38), W - 2 * MARGE - 28);
		char ligne[64];
		// En portrait (188 px de texte), un seul espace autour des points.
		const char *sep = portrait() ? " \xC2\xB7 " : "  \xC2\xB7  ";
		if (g_hdmi.signal)
			std::snprintf(ligne, sizeof ligne, "%d x %d%s%d %s", g_hdmi.largeur, g_hdmi.hauteur, sep, g_hdmi.ips,
				      tr(T::IPS));
		else
			std::snprintf(ligne, sizeof ligne, "3456 x 2234%s60 %s%sH.265", sep, tr(T::IPS), sep);
		texte_(c, ligne, F_500_12(), texte2(), 14, 66);
		// Canaux de l'IA : dessinés, pas encore branchés ; rendus seulement.
		if (g_d.demo) {
			lv_obj_t *t = pastille(c, tr(T::CANAL_TEXTE), true, 14, 88);
			lv_obj_update_layout(t);
			pastille(c, tr(T::CANAL_VISION), false, 14 + lv_obj_get_width(t) + 6, 88);
		}
	}

	// Une carte, deux lignes de 29 px (légende à gauche, valeur à droite),
	// comme les réglages d'iOS : chaque valeur dispose de presque toute la
	// largeur. L'IP n'est jamais tronquée ; le nom de l'appareil prend le reste.
	const int32_t wc = W - 2 * MARGE;
	// 58 px : deux lignes de 29 ; 6 px de marge haute et basse (contrôle BORD).
	lv_obj_t *a = boite(s, MARGE, 162, wc, 58, surface(), RAYON_PETIT);
	lv_obj_set_style_clip_corner(a, true, 0);
	struct Ligne {
		const lv_image_dsc_t *ic;
		lv_color_t teinte;
		const char *legende, *valeur;
		bool tronquable;
		lv_color_t couleur_valeur;
	};
	// Seconde ligne : les appareils KVM Remote associés (30/11). Aucun :
	// « Associer » en couleur ; un en ligne : « Connecté » et son nom ; tous hors
	// ligne : leur nombre, en gris. Toute la carte (58 px) ouvre la page
	// Appareils : une ligne de 29 px serait sous les 32 px d'une cible au doigt.
	const Appareil *en_ligne = nullptr;
	for (const Appareil &ap : g_appareils)
		if (ap.en_ligne && !en_ligne)
			en_ligne = &ap;
	char nombre[48];
	if (g_appareils.size() == 1)
		std::snprintf(nombre, sizeof nombre, "%s", tr(T::APPAREIL_UN));
	else
		std::snprintf(nombre, sizeof nombre, tr(T::APPAREILS_N), static_cast<int>(g_appareils.size()));
	// Rendus de démonstration sans liste : l'ancien nom d'exemple (« iPhone d'Emma »).
	const bool exemple = g_appareils.empty() && g_d.demo && !vide(nom_appareil());
	Ligne seconde { &ic_phone_s, texte3(), "KVM Remote", tr(T::ASSOCIER), false, accent() };
	if (en_ligne)
		seconde = Ligne { &ic_phone_s, vert(), tr(T::CONNECTE), en_ligne->nom.c_str(), true, texte() };
	else if (exemple)
		seconde = Ligne { &ic_phone_s, vert(), tr(T::CONNECTE), nom_appareil(), true, texte() };
	else if (!g_appareils.empty())
		seconde = Ligne { &ic_phone_s, texte3(), "KVM Remote", nombre, false, texte2() };
	const Ligne lignes[2] = {
		{ &ic_wifi_s, texte3(), tr(T::ADRESSE), ou_tiret(g_d.ip), false, texte() },
		seconde,
	};
	cible(a, Action::OUVRIR_APPAREILS);
	for (int i = 0; i < 2; ++i) {
		const int32_t y = i * 29;
		icone(a, lignes[i].ic, lignes[i].teinte, 12, y + 7);
		lv_obj_t *leg = texte_(a, lignes[i].legende, F_500_12(), texte3(), 32, y + 7);
		lv_obj_update_layout(leg);
		// Valeur : depuis la fin de la légende + 12 px jusqu'au bord - 12 px.
		const int32_t x0 = 32 + lv_obj_get_width(leg) + 12;
		// y + 6 : 6 px sous le haut de la carte, la marge minimale du contrôle.
		lv_obj_t *v = texte_(a, lignes[i].valeur, F_600_13(), lignes[i].couleur_valeur, 0, y + 6);
		if (lignes[i].tronquable)
			borner(v, wc - 12 - x0);
		lv_obj_set_style_text_align(v, LV_TEXT_ALIGN_RIGHT, 0);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, wc - 12 - lv_obj_get_width(v));
	}
	boite(a, 32, 29, wc - 44, 1, filet(), 0);

	// Trois pages au premier niveau : Accueil, Associer, Réglages. On passe de
	// l'une à l'autre en glissant ; l'écran Agent apparaît par dessus quand
	// une demande arrive.
	pagination(s, 0, 2);
	if (maj_a_annoncer())
		notification_maj(s);
	return s;
}

// 2. AGENT : une demande d'autorisation, approuvable sur le boîtier même.
lv_obj_t *page_agent()
{
	lv_obj_t *s = ecran_vide();
	barre_etat(s, true);

	// Carte 34 à 170, boutons 178 à 222 : la pagination commence à 230.
	lv_obj_t *c = boite(s, MARGE, 34, W - 2 * MARGE, 136, surface(), RAYON);
	icone(c, &ic_sparkles_s, accent(), 14, 14);
	texte_(c, tr(T::AGENT_TITRE), F_600_13(), texte(), 36, 14);
	// Origine sur une ligne, ou deux en portrait si elle ne tient pas : la
	// suite de la carte descend d'autant (le portrait a 30 px de plus).
	lv_obj_t *orig = texte_(c, tr(T::AGENT_ORIGINE), F_500_11(), texte3(), 14, 34);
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
	texte_(cmd, "$", &mono_500_12, texte3(), 10, 10);
	lv_obj_t *t = texte_(cmd, g_d.commande, &mono_500_12, texte(), 24, 10);
	lv_obj_set_user_data(t, lv_strdup(g_d.commande));
	lv_label_set_long_mode(t, LV_LABEL_LONG_DOT);
	lv_obj_set_size(t, W - 2 * MARGE - 20 - 34, 2 * lv_font_get_line_height(&mono_500_12) + 2);
	lv_obj_set_style_text_line_space(t, 2, 0);
	lv_obj_add_flag(t, PEUT_TRONQUER);

	icone(c, &ic_shield_s, ambre(), 14, 114 + dy);
	texte_(c, tr(T::AGENT_RISQUE), F_500_12(), texte2(), 34, 113 + dy);

	const int32_t w2 = (W - 2 * MARGE - 10) / 2;
	// Boutons à 8 px sous la carte (178 en paysage).
	const int32_t yb = 34 + 136 + dy + 8;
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
		{ &ic_wifi, tr(T::T_WIFI), true, Action::OUVRIR_WIFI },	{ &ic_usb, tr(T::T_USB), true, rien },
		{ &ic_terminal, tr(T::T_SSH), true, rien },		{ &ic_sparkles, tr(T::T_IA), true, rien },
		{ &ic_history, tr(T::T_MEMOIRE), false, rien },		{ &ic_sun, tr(T::T_ECRAN), false, Action::OUVRIR_ECRAN },
		{ &ic_globe, tr(T::T_DISTANCE), true, rien },		{ &ic_grid, tr(T::T_APPS), false, Action::OUVRIR_APPLIS },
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
		const bool actif = g_d.demo ? tuiles[i].actif : (i == 0 && !vide(g_d.ssid));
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
	if (g_d.demo) {
		// Qualité et bande : dessinées, pas encore lues sur le boîtier.
		icone(c, &ic_signal_s, vert(), 14, 63);
		char q[64];
		std::snprintf(q, sizeof q, "%s  \xC2\xB7  5 GHz", tr(T::WIFI_QUALITE));
		texte_(c, q, F_500_12(), texte2(), 34, 62);
	}

	if (g_d.demo) {
		// Changer de réseau : dessiné, pas encore branché sur wifi.sh de Sipeed.
		lv_obj_t *l = boite(s, MARGE, 136, W - 2 * MARGE, 84, surface(), RAYON);
		texte_(l, tr(T::WIFI_CHANGER), F_600_13(), texte(), 14, 13);
		icone(l, &ic_next, texte3(), W - 2 * MARGE - 28, 14);
		boite(l, 14, 41, W - 2 * MARGE - 28, 1, filet(), 0);
		texte_(l, tr(T::WIFI_IPHONE), F_600_13(), texte(), 14, 55);
		icone(l, &ic_next, texte3(), W - 2 * MARGE - 28, 56);
	}
	return s;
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

// Vue Horloge : l'heure en grand, l'état de la machine en une ligne.
void veille_horloge(lv_obj_t *s)
{
	lv_obj_t *h = texte_(s, heure_texte(), &inter_600_44, titre(), 0, 58);
	lv_obj_set_width(h, W);
	lv_obj_set_style_text_align(h, LV_TEXT_ALIGN_CENTER, 0);
	lv_obj_t *d = texte_(s, date_texte(), F_500_13(), texte2(), 0, 116);
	lv_obj_set_width(d, W);
	lv_obj_set_style_text_align(d, LV_TEXT_ALIGN_CENTER, 0);

	// État de la machine : seulement quand une machine est connue ; sinon la
	// veille ne montre que l'heure et la date.
	if (vide(g_d.machine))
		return;
	lv_obj_t *e = boite(s, 0, 176, 0, 28, surface(), 14);
	lv_obj_set_width(e, LV_SIZE_CONTENT);
	lv_obj_set_style_pad_left(e, 12, 0);
	lv_obj_set_style_pad_right(e, 12, 0);
	// Cadenas 14 px + 6 px, texte, 14 px, point 6 px + 6 px, texte : chaque
	// élément se place après la largeur réelle du précédent, quelle que soit la langue.
	icone(e, &ic_lock_s, texte2(), 0, 7);
	lv_obj_t *t1 = texte_(e, tr(T::MAC_VERROUILLE), F_500_12(), texte2(), 20, 6);
	lv_obj_update_layout(t1);
	const int32_t xp = 20 + lv_obj_get_width(t1) + 14;
	point(e, vert(), xp, 11, 6);
	texte_(e, tr(T::TEXTE_PRET), F_500_12(), texte2(), xp + 12, 6);
	lv_obj_update_layout(e);
	lv_obj_set_x(e, (W - lv_obj_get_width(e)) / 2);
}


// En-tête des vues Réseau et Système : l'heure en 22 px et la date dessous,
// à gauche ; la carte commence à y 72.
void veille_en_tete(lv_obj_t *s)
{
	texte_(s, heure_texte(), F_700_22(), titre(), MARGE + 2, 14);
	texte_(s, date_texte(), F_500_12(), texte2(), MARGE + 2, 44);
}

// Vue Réseau : comment joindre le boîtier et qui y est branché, quatre
// lignes de 34 px (4 x 34 + 8 = 144 px, de y 72 à 216 : dans les 240).
void veille_reseau(lv_obj_t *s)
{
	veille_en_tete(s);
	const int32_t w = W - 2 * MARGE;
	lv_obj_t *c = boite(s, MARGE, 72, w, 4 * 34 + 8, surface(), RAYON);
	const Appareil *en_ligne = nullptr;
	for (const Appareil &ap : g_appareils)
		if (ap.en_ligne && !en_ligne)
			en_ligne = &ap;
	char nombre[48], ecran[40];
	if (g_appareils.empty())
		std::snprintf(nombre, sizeof nombre, "%s", tr(T::AUCUN));
	else if (g_appareils.size() == 1)
		std::snprintf(nombre, sizeof nombre, "%s", tr(T::APPAREIL_UN));
	else
		std::snprintf(nombre, sizeof nombre, tr(T::APPAREILS_N), static_cast<int>(g_appareils.size()));
	if (g_hdmi.signal)
		std::snprintf(ecran, sizeof ecran, "%d x %d", g_hdmi.largeur, g_hdmi.hauteur);
	else
		std::snprintf(ecran, sizeof ecran, "%s", vide(g_d.machine) ? tr(T::AUCUN) : g_d.machine);
	struct {
		const lv_image_dsc_t *ic;
		const char *nom, *valeur;
		lv_color_t teinte;
	} lignes[4] = {
		{ &ic_wifi_s, tr(T::T_WIFI), vide(g_d.ssid) ? "-" : g_d.ssid, texte2() },
		{ &ic_globe_s, tr(T::ADRESSE), vide(g_d.ip) ? "-" : g_d.ip, texte2() },
		{ &ic_phone_s, "KVM Remote", en_ligne ? en_ligne->nom.c_str() : nombre, en_ligne ? vert() : texte2() },
		{ &ic_monitor_s, tr(T::ORDINATEUR), ecran, g_hdmi.signal ? vert() : texte2() },
	};
	for (int i = 0; i < 4; ++i) {
		const int32_t y = 4 + i * 34;
		icone(c, lignes[i].ic, lignes[i].teinte, 14, y + 9);
		lv_obj_t *n = texte_(c, lignes[i].nom, F_500_12(), texte2(), 38, y + 10);
		lv_obj_update_layout(n);
		// La valeur prend le reste de la ligne, 8 px après le libellé.
		const int32_t xn = 38 + lv_obj_get_width(n) + 8;
		// 13 px, ou 12 si la valeur ne tient pas après un long libellé
		// (« Комп’ютер » et « 1920 x 1080 » en portrait).
		const lv_font_t *fv = lv_text_get_width(lignes[i].valeur, lv_strlen(lignes[i].valeur), F_600_13(), 0) <=
					      w - 14 - xn
					      ? F_600_13()
					      : F_500_12();
		lv_obj_t *v = texte_(c, lignes[i].valeur, fv, texte(), 0, y + 9);
		borner(v, w - 14 - xn);
		// Valeur calée à droite dans sa boîte (borner fixe la largeur).
		lv_obj_set_style_text_align(v, LV_TEXT_ALIGN_RIGHT, 0);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, w - 14 - lv_obj_get_width(v));
		if (i < 3)
			boite(c, 38, y + 33, w - 38 - 14, 1, filet(), 0);
	}
}

// Vue Système : quatre tuiles de 68 px, deux par rangée, 8 px d'écart
// (72 + 68 + 8 + 68 = 216).
void veille_systeme(lv_obj_t *s)
{
	veille_en_tete(s);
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
		lv_obj_t *c = boite(s, MARGE + (i % 2) * (tw + 8), 72 + (i / 2) * (th + 8), tw, th, surface(), RAYON);
		texte_(c, tr(noms[i]), F_500_11(), texte3(), 12, 12);
		// 18 px, ou 15 si la valeur ne tient pas (« 3 д 4 ч » en portrait).
		const lv_font_t *f = lv_text_get_width(t[i], lv_strlen(t[i]), F_600_18(), 0) <= tw - 24 ? F_600_18() : F_600_15();
		borner(texte_(c, t[i], f, i == 0 ? ct : texte(), 12, 32), tw - 24);
	}
}
} // namespace

// 6. VEILLE : l'horloge, le réseau ou l'état du boîtier (réglage
// Économiseur d'écran de la page Écran). L'écran s'assombrit ensuite ; un
// toucher le réveille.
lv_obj_t *page_veille()
{
	lv_obj_t *s = ecran_vide();
	// Tout l'écran réveille, sans éclairage à l'appui : le premier toucher
	// ne fait que réveiller, il n'ouvre rien par mégarde.
	lv_obj_t *z = zone(s, 0, 0, W, H, 0, Action::REVEIL);
	lv_obj_set_style_bg_opa(z, LV_OPA_TRANSP, LV_STATE_PRESSED);
	switch (veille_vue()) {
	case 1: veille_reseau(s); break;
	case 2: veille_systeme(s); break;
	default: veille_horloge(s); break;
	}
	return s;
}

// En-tête des sous-pages : chevron de retour et titre. La zone de retour
// couvre le chevron et le titre (32 px de haut, au moins la cible minimale) :
// viser la flèche de 16 px au doigt serait pénible.
void en_tete(lv_obj_t *s, const char *titre)
{
	const int32_t lt = lv_text_get_width(titre, lv_strlen(titre), F_600_18(), 0);
	zone(s, MARGE - 8, 2, LV_MIN(W - 2 * MARGE, 8 + 20 + lt + 10), 32, RAYON_PETIT, Action::RETOUR);
	icone(s, &ic_back, texte(), MARGE - 2, 9);
	texte_(s, titre, F_600_18(), theme::titre(), MARGE + 20, 6);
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
// fork, vérifiées par le serveur toutes les 6 h), installation.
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
		icone(c2, hors_ligne ? &ic_x : &ic_check, hors_ligne ? texte3() : vert(), 14, 37);
		lv_obj_t *t = texte_(c2, tr(hors_ligne ? T::MAJ_HORS_LIGNE : T::A_JOUR), F_600_13(), texte(), 40, 36);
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
	const int32_t lt = lv_text_get_width(tr(T::ECRAN_TITRE), lv_strlen(tr(T::ECRAN_TITRE)), F_600_15(), 0);
	zone(s, MARGE - 8, 0, LV_MIN(W - 2 * MARGE, 8 + 20 + lt + 10), 32, RAYON_PETIT, Action::RETOUR);
	icone(s, &ic_back, texte(), MARGE - 2, 8);
	texte_(s, tr(T::ECRAN_TITRE), F_600_15(), texte(), MARGE + 20, 7);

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

	// Économiseur d'écran et thème : deux rangées de deux tuiles chacun ;
	// quatre tuiles de 57 px n'auraient pas la place de « Cyberpunk » ou de
	// « Système » (6 px de chaque côté, contrôle BORD). Rangées à 6 px
	// d'écart comme les tuiles, 14 px avant la légende suivante.
	auto deux_rangees = [&](int32_t y, const char *const *noms, int choisi, Action a) {
		static const int HAUT[2] = { 0, 1 }, BAS[2] = { 2, 3 };
		rangee(y, noms, 2, choisi < 2 ? choisi : -1, a, HAUT);
		rangee(y + haut + ecart, noms + 2, 2, choisi >= 2 ? choisi - 2 : -1, a, BAS);
	};
	const char *ecos[4] = { tr(T::ECO_HORLOGE), tr(T::ECO_RESEAU), tr(T::SYSTEME), tr(T::ECO_ALTERNER) };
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

	// Trois lignes de 36 px : libellé à gauche, valeur à droite, filet entre
	// elles. 13 px centrés : décalage (36 - 16) / 2 = 10.
	const struct {
		const char *nom, *valeur;
	} infos[3] = {
		{ "Rigel", g_maj_courante.empty() ? VERSION_RIGEL : g_maj_courante.c_str() },
		{ tr(T::MODELE), g_modele.empty() ? "-" : g_modele.c_str() },
		{ tr(T::SYSTEME), g_systeme.empty() ? "-" : g_systeme.c_str() },
	};
	lv_obj_t *ci = boite(z, MARGE, 38 - y0, w, 3 * 36 + 8, surface(), RAYON);
	for (int i = 0; i < 3; ++i) {
		const int32_t y = 4 + i * 36;
		texte_(ci, infos[i].nom, F_500_12(), texte2(), 14, y + 10);
		lv_obj_t *v = texte_(ci, infos[i].valeur, F_600_13(), texte(), 0, y + 9);
		lv_obj_update_layout(v);
		lv_obj_set_x(v, w - 14 - lv_obj_get_width(v));
		if (i < 2)
			boite(ci, 14, y + 35, w - 28, 1, filet(), 0);
	}

	lv_obj_t *c = boite(z, MARGE, 38 - y0 + 3 * 36 + 8 + 8, w, 170, surface(), RAYON);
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
	cible(bouton(s, MARGE + w2 + 10, yb, w2, 40, rouge(), fond(), &ic_reset_s, tr(T::REINITIALISER), { tr(T::ANNULER) }),
	      Action::REINITIALISER, 0, texte2());
	return s;
}
