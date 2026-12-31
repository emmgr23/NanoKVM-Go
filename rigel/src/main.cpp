#include <algorithm>
// main.cpp
// Rendu sans écran des pages : un affichage LVGL en mémoire de 284 x 240 en
// RGB565 (le format du ST7789P3, lv_conf.h LV_COLOR_DEPTH 16), puis un PNG
// par page à la taille réelle et un agrandi x2 pour la relecture.
// Ensuite, un test de navigation : un doigt virtuel touche et glisse, et l'on
// vérifie après chaque geste la page affichée et les réglages enregistrés.
#include "lvgl.h"
// Lecture de la zone tactile étendue : LVGL 9.2 a un accesseur pour l'écrire
// mais pas pour la lire ; le champ est dans la structure privée.
#include "src/core/lv_obj_private.h"
#include "src/misc/lv_text_private.h"
#include "app.hpp"
#include "pages.hpp"
#include "theme.hpp"
#include "i18n.hpp"

#include <sys/stat.h>

#include <chrono>
#include <cstdio>
#include <thread>
#include <cstring>
#include <string>
#include <vector>
#include <functional>

#define STB_IMAGE_WRITE_IMPLEMENTATION
#include <stb_image_write.h>

namespace {

std::vector<uint16_t> g_image(theme::W *theme::H);

void flush(lv_display_t *disp, const lv_area_t *a, uint8_t *px)
{
	const auto *src = reinterpret_cast<const uint16_t *>(px);
	const int32_t w = lv_area_get_width(a);
	for (int32_t y = a->y1; y <= a->y2; ++y)
		for (int32_t x = a->x1; x <= a->x2; ++x)
			g_image[y * theme::W + x] = src[(y - a->y1) * w + (x - a->x1)];
	lv_display_flush_ready(disp);
}

void ecrire_png(const std::string &chemin, int zoom)
{
	const int w = theme::W * zoom, h = theme::H * zoom;
	std::vector<uint8_t> rgb(w * h * 3);
	for (int y = 0; y < h; ++y)
		for (int x = 0; x < w; ++x) {
			uint16_t p = g_image[(y / zoom) * theme::W + (x / zoom)];
			uint8_t *d = &rgb[(y * w + x) * 3];
			// RGB565 vers RGB888 : on répète les bits forts dans les faibles
			// pour que le blanc 0xFFFF donne bien 255 et pas 248.
			uint8_t r = (p >> 11) & 0x1F, g = (p >> 5) & 0x3F, b = p & 0x1F;
			d[0] = (r << 3) | (r >> 2);
			d[1] = (g << 2) | (g >> 4);
			d[2] = (b << 3) | (b >> 2);
		}
	stbi_write_png(chemin.c_str(), w, h, 3, rgb.data(), w * 3);
}


// ---------------------------------------------------------------------------
// CONTRÔLE DE MISE EN PAGE. Pour chaque texte et chaque icône de la page :
//  - TRONQUÉ : le texte demande plus de place que sa boîte (points de
//    suspension). Interdit avec les données normales ; permis avec les données
//    longues seulement sur les textes marqués PEUT_TRONQUER.
//  - DÉBORDE : la boîte sort de son parent ou de l'écran.
//  - CHEVAUCHE : deux feuilles (texte ou icône) se recouvrent.
//  - BORD : un texte à moins de 6 px du bord de sa carte. 6 px : la moitié de
//    la marge de 12 de la grille ; en dessous, l'arrondi de 12 à 16 px des
//    cartes mange visuellement le texte.
// ---------------------------------------------------------------------------
int g_defauts = 0;

void signaler(const char *page, const char *type, const char *texte)
{
	std::printf("  [%s] %s : %s\n", page, type, texte);
	++g_defauts;
}

void controler(lv_obj_t *ecran, const char *page, bool donnees_longues)
{
	std::vector<lv_obj_t *> feuilles;
	// CIBLE : une zone touchable fait au moins 32 px de haut et de large, zone
	// étendue comprise (32 px : environ 4 mm sur cet écran de 203 ppi, sous
	// le doigt le plus fin ; Apple recommande 44 points sur iPhone).
	std::function<void(lv_obj_t *)> cibles = [&](lv_obj_t *o) {
		if (lv_obj_has_flag(o, EST_CIBLE)) {
			lv_area_t a;
			lv_obj_get_coords(o, &a);
			const int32_t ext = o->spec_attr ? o->spec_attr->ext_click_pad : 0;
			if (lv_area_get_height(&a) + 2 * ext < 32 || lv_area_get_width(&a) + 2 * ext < 32)
				signaler(page, "CIBLE TROP PETITE", "(zone tactile)");
		}
		for (uint32_t i = 0; i < lv_obj_get_child_count(o); ++i)
			cibles(lv_obj_get_child(o, i));
	};
	cibles(ecran);
	std::function<void(lv_obj_t *)> parcourir = [&](lv_obj_t *o) {
		const uint32_t n = lv_obj_get_child_count(o);
		if (lv_obj_check_type(o, &lv_label_class) || lv_obj_check_type(o, &lv_image_class) ||
		    lv_obj_has_flag(o, EST_POINT))
			feuilles.push_back(o);
		for (uint32_t i = 0; i < n; ++i)
			parcourir(lv_obj_get_child(o, i));
	};
	parcourir(ecran);

	// Feuilles dans une liste qui défile : seules celles entièrement visibles
	// dans la fenêtre de la liste sont contrôlées ; les autres le sont dans
	// les rendus défilés (milieu, fin). LVGL découpe ce qui dépasse.
	auto visible = [](lv_obj_t *f) {
		lv_area_t a;
		lv_obj_get_coords(f, &a);
		for (lv_obj_t *o = lv_obj_get_parent(f); o; o = lv_obj_get_parent(o)) {
			if (lv_obj_has_flag(o, LV_OBJ_FLAG_SCROLLABLE) &&
			    (lv_obj_get_scroll_bottom(o) > 0 || lv_obj_get_scroll_top(o) > 0)) {
				lv_area_t c;
				lv_obj_get_coords(o, &c);
				if (a.y1 < c.y1 || a.y2 > c.y2)
					return false;
			}
		}
		return true;
	};
	std::vector<lv_obj_t *> vues;
	for (lv_obj_t *f : feuilles)
		if (visible(f))
			vues.push_back(f);
	feuilles = vues;
	for (lv_obj_t *f : feuilles) {
		lv_area_t a, p;
		lv_obj_get_coords(f, &a);
		lv_obj_t *parent = lv_obj_get_parent(f);
		lv_obj_get_coords(parent, &p);
		const bool est_texte = lv_obj_check_type(f, &lv_label_class);
		// Texte d'origine si le libellé est en mode DOT (gardé dans user_data
		// par borner) : LVGL a réécrit le texte affiché avec « ... ».
		const char *nom = lv_obj_has_flag(f, EST_POINT) ? "(point)"
				  : !est_texte ? "(icône)"
				  : lv_obj_get_user_data(f) ? static_cast<const char *>(lv_obj_get_user_data(f))
							     : lv_label_get_text(f);

		if (est_texte) {
			// GLYPHE MANQUANT : chaque caractère doit exister dans la police
			// ou dans sa chaîne de repli (sinon LVGL dessine un carré vide).
			{
				const lv_font_t *pf = lv_obj_get_style_text_font(f, 0);
				uint32_t i = 0;
				while (nom[i]) {
					const uint32_t cp = lv_text_encoded_next(nom, &i);
					if (cp == '\n' || cp == ' ')
						continue;
					lv_font_glyph_dsc_t g;
					if (!lv_font_get_glyph_dsc(pf, &g, cp, 0)) {
						char m[160];
						std::snprintf(m, sizeof m, "U+%04X dans « %s »", cp, nom);
						signaler(page, "GLYPHE MANQUANT", m);
						break;
					}
				}
			}
			// PONCTUATION EN DÉBUT DE LIGNE : en chinois et en japonais, une
			// ligne ne commence jamais par 。、，）」 ; LVGL ne le sait pas et
			// peut renvoyer le signe seul à la ligne (vu en portrait).
			if (lv_label_get_long_mode(f) == LV_LABEL_LONG_WRAP && f == lv_obj_get_child(parent, lv_obj_get_index(f))) {
				lv_obj_update_layout(f);
				const char *txt = lv_label_get_text(f);
				uint32_t i = 0, n = 0;
				while (txt[i]) {
					const uint32_t debut = i;
					const uint32_t cp = lv_text_encoded_next(txt, &i);
					if (n > 0 && (cp == 0x3002 || cp == 0x3001 || cp == 0xFF0C || cp == 0xFF09 || cp == 0x300D)) {
						lv_point_t pos;
						lv_label_get_letter_pos(f, n, &pos);
						if (pos.x == 0) {
							char m[200];
							std::snprintf(m, sizeof m, "« %s »", txt);
							signaler(page, "PONCTUATION EN DÉBUT DE LIGNE", m);
							break;
						}
					}
					(void)debut;
					++n;
				}
			}
			const lv_font_t *font = lv_obj_get_style_text_font(f, 0);
			lv_point_t besoin;
			lv_text_get_size(&besoin, nom, font, 0, lv_obj_get_style_text_line_space(f, 0), LV_COORD_MAX,
					 LV_TEXT_FLAG_NONE);
			// Texte à retour à la ligne, de largeur fixée : il ne peut pas être
			// coupé en largeur ; sa hauteur est vérifiée par DÉBORDE et BORD.
			const bool paragraphe = lv_label_get_long_mode(f) == LV_LABEL_LONG_WRAP &&
						lv_obj_get_style_width(f, 0) != LV_SIZE_CONTENT;
			if (!paragraphe && besoin.x > lv_area_get_width(&a) + 1) {
				bool permis = donnees_longues && lv_obj_has_flag(f, PEUT_TRONQUER);
				// Une adresse IP ne se tronque jamais, même marquée.
				int points = 0, chiffres = 0;
				for (const char *c = nom; *c; ++c) {
					points += *c == '.';
					chiffres += *c >= '0' && *c <= '9';
				}
				if (points >= 3 && chiffres >= 4)
					permis = false;
				if (!permis)
					signaler(page, "TRONQUÉ", nom);
			}
		}
		const bool dans_liste = lv_obj_has_flag(parent, LV_OBJ_FLAG_SCROLLABLE) &&
					(lv_obj_get_scroll_bottom(parent) > 0 || lv_obj_get_scroll_top(parent) > 0);
		if (a.x1 < p.x1 || a.x2 > p.x2 || (!dans_liste && (a.y1 < p.y1 || a.y2 > p.y2)))
			signaler(page, "DÉBORDE DU PARENT", nom);
		if (a.x1 < 0 || a.y1 < 0 || a.x2 >= theme::W || a.y2 >= theme::H)
			signaler(page, "SORT DE L'ÉCRAN", nom);
		// Règle BORD : sur le texte réellement dessiné (centré ou aligné dans sa
		// boîte), et seulement dans les vraies cartes : parent arrondi d'au moins
		// 12 px et haut d'au moins 32 px. Les pilules (segments, pastilles) ont
		// volontairement 3 px de marge verticale.
		if (est_texte && parent != ecran && lv_obj_get_style_bg_opa(parent, 0) > 0 &&
		    lv_obj_get_style_radius(parent, 0) >= 12 && lv_obj_get_style_radius(parent, 0) != LV_RADIUS_CIRCLE &&
		    lv_area_get_height(&p) >= 32) {
			const lv_font_t *font = lv_obj_get_style_text_font(f, 0);
			lv_point_t t;
			lv_text_get_size(&t, nom, font, 0, lv_obj_get_style_text_line_space(f, 0), LV_COORD_MAX, LV_TEXT_FLAG_NONE);
			lv_area_t d = a;
			const int32_t libre = lv_area_get_width(&a) - LV_MIN(t.x, lv_area_get_width(&a));
			if (lv_obj_get_style_text_align(f, 0) == LV_TEXT_ALIGN_CENTER) {
				d.x1 += libre / 2;
				d.x2 -= libre - libre / 2;
			}
			const int32_t m = LV_MIN(LV_MIN(d.x1 - p.x1, p.x2 - d.x2), LV_MIN(d.y1 - p.y1, p.y2 - d.y2));
			if (m < 6)
				signaler(page, "BORD", nom);
		}
	}
	for (size_t i = 0; i < feuilles.size(); ++i)
		for (size_t j = i + 1; j < feuilles.size(); ++j) {
			auto dans_calque = [](lv_obj_t *o) {
				for (; o; o = lv_obj_get_parent(o))
					if (lv_obj_has_flag(o, EST_CALQUE))
						return true;
				return false;
			};
			if (dans_calque(feuilles[i]) != dans_calque(feuilles[j]))
				continue;
			lv_area_t a, b, x;
			lv_obj_get_coords(feuilles[i], &a);
			lv_obj_get_coords(feuilles[j], &b);
			// Une icône posée dans le même bouton flex qu'un texte ne le touche pas ;
			// un recouvrement d'1 px dû à l'arrondi est ignoré.
			x.x1 = LV_MAX(a.x1, b.x1); x.y1 = LV_MAX(a.y1, b.y1);
			x.x2 = LV_MIN(a.x2, b.x2); x.y2 = LV_MIN(a.y2, b.y2);
			// Intersection calculée ici : lv_area_intersect est privée en LVGL 9.2.
			if (x.x2 - x.x1 >= 1 && x.y2 - x.y1 >= 1) {
				const char *n1 = lv_obj_check_type(feuilles[i], &lv_label_class) ? lv_label_get_text(feuilles[i])
					 : lv_obj_has_flag(feuilles[i], EST_POINT) ? "(point)" : "(icône)";
				const char *n2 = lv_obj_check_type(feuilles[j], &lv_label_class) ? lv_label_get_text(feuilles[j])
					 : lv_obj_has_flag(feuilles[j], EST_POINT) ? "(point)" : "(icône)";
				char m[160];
				std::snprintf(m, sizeof m, "« %s » et « %s »", n1, n2);
				signaler(page, "CHEVAUCHE", m);
			}
		}
}

bool g_longues = false;

// Page Réinitialiser après confirmation : script lancé, ou échec.
lv_obj_t *page_wifi_ap_etape2()
{
	wifi_ap_etape(1);
	lv_obj_t *s = page_wifi_ap();
	wifi_ap_etape(0);
	return s;
}

lv_obj_t *page_wifi_mdp_variante(int page, int maj, int connexion, bool attente)
{
	SaisieAffichee a;
	a.ssid = "Maison-5G";
	a.texte = "maison202";
	a.page = page;
	a.maj = maj;
	a.connexion = connexion;
	if (attente) {
		a.attente = pave_lettres(page, page ? 1 : 1, maj > 0);
		a.indice = 1;
	}
	wifi_saisie_choisir(a);
	lv_obj_t *s = page_wifi_mdp();
	wifi_saisie_choisir(SaisieAffichee {});
	return s;
}
lv_obj_t *page_wifi_mdp_c0() { return page_wifi_mdp_variante(0, 0, 0, true); }
lv_obj_t *page_wifi_mdp_c1() { return page_wifi_mdp_variante(0, 2, 0, true); }
lv_obj_t *page_wifi_mdp_c2() { return page_wifi_mdp_variante(1, 0, 0, false); }
lv_obj_t *page_wifi_mdp_c3() { return page_wifi_mdp_variante(1, 0, 0, true); }
lv_obj_t *page_wifi_mdp_cnx() { return page_wifi_mdp_variante(0, 0, 1, false); }
lv_obj_t *page_wifi_mdp_echec() { return page_wifi_mdp_variante(0, 0, 2, false); }

lv_obj_t *page_reinit_en_cours()
{
	reinit_etat(EtatReinit::EN_COURS);
	lv_obj_t *s = page_reinitialiser();
	reinit_etat(EtatReinit::AUCUN);
	return s;
}
// Étalonnage en cours (croix 5, un appui fait) et vérification avec un point.
lv_obj_t *page_calib_milieu()
{
	EtatCalib e;
	e.cible = 4;
	e.appuis = 1;
	calib_etat(e);
	return page_calibrer();
}
lv_obj_t *page_calib_point()
{
	EtatCalib e;
	e.point = true;
	e.px = 200;
	e.py = 70;
	calib_etat(e);
	return page_calib_verif();
}
// Applications : le catalogue de Sipeed (7 noms relus dans NanoKVM-Go-Apps le
// 29/11), plus un nom très long en données longues pour le troncage.
std::vector<Appli> applis_demo()
{
	std::vector<Appli> a;
	for (const char *n : { "Bad Apple", "Conway", "Crypto", "Hello World", "Nyan Cat", "Pomodoro", "Voice Bridge" })
		a.push_back({ "demo", n, "/kvmcomm/apps/demo/main.py" });
	if (g_longues)
		a.insert(a.begin() + 1, { "longue", "Application au nom vraiment beaucoup trop long pour la ligne", "" });
	return a;
}
// Page À propos : modèle et système mesurés sur le Go+ d'Emm (page web du
// boîtier, 01/12 : image v1.0.10).
lv_obj_t *page_a_propos_demo()
{
	boitier_afficher("NanoKVM Go+", "v1.0.10");
	build_afficher("24 · a1b2c3d");
	orion_afficher("1");
	return page_a_propos();
}
// Écran de démarrage (19/12) : Orion 3 et le build 50 d'Emm.
lv_obj_t *page_demarrage_demo()
{
	build_afficher("50 · 0f564fa");
	orion_afficher("4");
	return page_demarrage();
}
// Page Écran défilée jusqu'au fuseau horaire, en automatique puis en manuel.
lv_obj_t *page_ecran_fuseau()
{
	fuseau_afficher(true, "Europe/Lisbon");
	lv_obj_t *s = page_ecran();
	ecran_defiler_bas();
	return s;
}
lv_obj_t *page_ecran_fuseau_manuel()
{
	fuseau_afficher(false, g_longues ? "America/Argentina/ComodRivadavia" : "Asia/Shanghai");
	lv_obj_t *s = page_ecran();
	ecran_defiler_bas();
	fuseau_afficher(true, "Europe/Lisbon");
	return s;
}
// Appareils de démonstration : « maintenant » fixé (30/11/2026 16:00 UTC)
// pour des rendus stables.
constexpr long long MAINTENANT_DEMO = 1796054400;
std::vector<Appareil> appareils_demo(bool en_ligne)
{
	std::vector<Appareil> v;
	v.push_back({ "a1", "iPhone", "iphone", MAINTENANT_DEMO - 3 * 86400, en_ligne ? MAINTENANT_DEMO - 20 : MAINTENANT_DEMO - 3 * 3600, en_ligne });
	v.push_back({ "a2", "iPad", "ipad", MAINTENANT_DEMO - 10 * 86400, MAINTENANT_DEMO - 2 * 86400, false });
	v.push_back({ "a3", g_longues ? "MacBook Pro d’Emmanuel-Alexandre" : "MacBook Pro", "mac", MAINTENANT_DEMO - 86400,
		      MAINTENANT_DEMO - 25 * 60, false });
	return v;
}
lv_obj_t *page_accueil_appareil_en_ligne()
{
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	lv_obj_t *s = page_accueil();
	appareils_choisir({}, MAINTENANT_DEMO);
	return s;
}
// Page Mises à jour dans ses quatre états (paquet de 50 Mo, mesure à venir
// sur la première release).
lv_obj_t *page_maj_etat(const char *dispo, bool hors_ligne, MajEtat etat)
{
	maj_disponible(dispo);
	maj_infos("0.3.0", *dispo ? 52428800 : 0, hors_ligne, etat);
	lv_obj_t *s = page_maj();
	maj_disponible("");
	maj_infos("", 0, false, MajEtat::AUCUN);
	return s;
}
lv_obj_t *page_maj_dispo() { return page_maj_etat("0.3.1", false, MajEtat::AUCUN); }
lv_obj_t *page_maj_a_jour() { return page_maj_etat("", false, MajEtat::AUCUN); }
lv_obj_t *page_maj_hors_ligne() { return page_maj_etat("", true, MajEtat::AUCUN); }
lv_obj_t *page_maj_en_cours() { return page_maj_etat("0.3.1", false, MajEtat::EN_COURS); }
lv_obj_t *page_maj_echec() { return page_maj_etat("0.3.1", false, MajEtat::ECHEC); }
// Automatic checks off and nothing found by hand (size -1).
lv_obj_t *page_maj_sans_verif()
{
	maj_infos("0.3.0", -1, false, MajEtat::AUCUN);
	lv_obj_t *s = page_maj();
	maj_infos("", 0, false, MajEtat::AUCUN);
	return s;
}
// Dispositions de l'accueil Horloge et Tableau de bord, avec des valeurs
// comme sur le Go+ d'Emm (mémoire mesurée le 01/12 : 349 436 ko ; le reste
// est un exemple).
lv_obj_t *page_accueil_vue(int mode)
{
	Reglages r = reglages();
	const int avant = r.economiseur;
	r.economiseur = mode;
	reglages_choisir(r);
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	hdmi_choisir(Hdmi { true, 1920, 1080, 60 });
	systeme_choisir(Systeme { 52, 7, 182000, 349436, 3 * 86400 + 4 * 3600 });
	lv_obj_t *s = page_accueil();
	r.economiseur = avant;
	reglages_choisir(r);
	appareils_choisir({}, MAINTENANT_DEMO);
	hdmi_choisir(Hdmi {});
	return s;
}
lv_obj_t *page_accueil_horloge() { return page_accueil_vue(1); }
lv_obj_t *page_accueil_tableau() { return page_accueil_vue(2); }
// Public mode: the same home screens while locked, then unlocked with the
// lock button. "Full" shows the dashboard while locked.
lv_obj_t *page_verrou(Verrou v, lv_obj_t *(*f)())
{
	verrou_choisir(v);
	lv_obj_t *s = f();
	verrou_choisir(Verrou::SANS);
	return s;
}
lv_obj_t *page_public() { return page_verrou(Verrou::FERME, [] { return page_accueil_vue(0); }); }
lv_obj_t *page_public_horloge() { return page_verrou(Verrou::FERME, page_accueil_horloge); }
lv_obj_t *page_public_seul() { return page_verrou(Verrou::FERME, page_accueil); }
lv_obj_t *page_public_maj()
{
	maj_disponible("0.3.1");
	maj_annoncee();
	lv_obj_t *s = page_public();
	maj_disponible("");
	return s;
}
lv_obj_t *page_prive() { return page_verrou(Verrou::OUVERT, [] { return page_accueil_vue(0); }); }
lv_obj_t *page_prive_horloge() { return page_verrou(Verrou::OUVERT, page_accueil_horloge); }
lv_obj_t *page_prive_tableau_maj()
{
	maj_disponible("0.3.1");
	maj_annoncee();
	lv_obj_t *s = page_verrou(Verrou::OUVERT, page_accueil_tableau);
	maj_disponible("");
	return s;
}
// Pages d'état : un ordinateur en 1920 x 1080 relié en USB, réseau USB et
// image montée, SSH actif, Tailscale connecté (adresse et nom du Go+ d'Emm,
// journal de l'app du 01/12).
void etats_demo(bool oui)
{
	hdmi_choisir(oui ? Hdmi { true, 1920, 1080, 60 } : Hdmi {});
	usb_choisir(oui ? Usb { true, true, true, false, false, "debian-12.7.0-amd64-netinst.iso" } : Usb {});
	ssh_choisir(oui, oui);
	distance_choisir(oui ? Distance { "Running", "100.87.54.46", "kvm-8fbf" } : Distance {});
}
lv_obj_t *page_etat(lv_obj_t *(*f)())
{
	etats_demo(true);
	lv_obj_t *s = f();
	etats_demo(false);
	return s;
}
// Demande d'accord d'une application (trousseau du Mac), question longue
// pour vérifier la coupure en deux lignes.
lv_obj_t *page_agent_accord()
{
	accord_choisir(Accord { "a1b2c3d4", "Keychain", "Give the password of \"Maison-5G\" to the AI?", 1, true });
	lv_obj_t *s = page_agent();
	accord_choisir(Accord {});
	return s;
}
lv_obj_t *page_public_accord() { return page_verrou(Verrou::FERME, page_agent_accord); }
lv_obj_t *page_ordinateur_demo() { return page_etat(page_ordinateur); }
lv_obj_t *page_usb_demo() { return page_etat(page_usb); }
lv_obj_t *page_ssh_demo() { return page_etat(page_ssh); }
lv_obj_t *page_distance_demo() { return page_etat(page_distance); }
// Remote access with NetBird next to Tailscale, then NetBird alone.
lv_obj_t *page_netbird(lv_obj_t *(*f)(), const Distance &tailscale)
{
	distance_choisir(tailscale, Distance { "Running", "100.91.0.25", "kvm-8fbf.netbird.cloud" });
	lv_obj_t *s = f();
	distance_choisir({});
	return s;
}
lv_obj_t *page_distance_deux() { return page_netbird(page_distance, Distance { "Running", "100.87.54.46", "kvm-8fbf" }); }
lv_obj_t *page_distance_netbird() { return page_netbird(page_distance, {}); }
lv_obj_t *page_accueil_netbird() { return page_netbird(page_accueil, {}); }
// Page Écran au niveau de l'économiseur et du thème (y 200 : 168 px de défilement).
lv_obj_t *page_ecran_themes()
{
	lv_obj_t *s = page_ecran();
	ecran_defiler(168);
	return s;
}
// Accueil dans chaque thème.
lv_obj_t *page_accueil_theme(int t)
{
	theme::theme_choisir(t);
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	lv_obj_t *s = page_accueil();
	appareils_choisir({}, MAINTENANT_DEMO);
	theme::theme_choisir(0);
	return s;
}
lv_obj_t *page_accueil_clair() { return page_accueil_theme(1); }
// Pages IA et Mémoire (03/12), avec un état d'exemple.
EtatIA etat_ia_demo(bool mcp)
{
	EtatIA e;
	e.lu = true;
	e.mcp = mcp;
	e.memfab = true;
	e.confiance = "approuve";
	e.derniere = "mac_run: ls ~/Desktop";
	e.derniere_t = static_cast<long long>(std::time(nullptr)) - 300;
	e.memfab_octets = 214LL * 1048576;
	e.memfab_derniere = static_cast<long long>(std::time(nullptr)) - 120;
	return e;
}
lv_obj_t *page_ia_demo()
{
	ia_etat_choisir(etat_ia_demo(true));
	return page_ia();
}
lv_obj_t *page_ia_coupe()
{
	ia_etat_choisir(etat_ia_demo(false));
	return page_ia();
}
lv_obj_t *page_memoire_demo()
{
	ia_etat_choisir(etat_ia_demo(true));
	return page_memoire();
}
// Thème Anthracite (03/12) sur une page à en-tête : bouton retour et liste.
lv_obj_t *page_wifi_anthracite()
{
	theme::theme_choisir(1);
	lv_obj_t *s = page_wifi();
	theme::theme_choisir(0);
	return s;
}
lv_obj_t *page_accueil_cyberpunk() { return page_accueil_theme(2); }
lv_obj_t *page_accueil_neon() { return page_accueil_theme(3); }
// Accueil comme sur le boîtier : pas de nom de machine, une entrée HDMI.
lv_obj_t *page_accueil_hdmi()
{
	hdmi_choisir(Hdmi { true, 1920, 1080, 60 });
	lv_obj_t *s = page_accueil();
	hdmi_choisir(Hdmi {});
	return s;
}
// Accueil juste après un scan réussi : l'annonce de l'appareil associé.
lv_obj_t *page_accueil_associe()
{
	annonce_associe("iPhone");
	lv_obj_t *s = page_accueil();
	annonce_associe("");
	return s;
}
// Accueil avec une alerte (batterie du Mac), puis le retour du Mac, puis
// l'IA en train d'agir.
lv_obj_t *page_accueil_alerte()
{
	annonce_alerte("batterie", "12%");
	lv_obj_t *s = page_accueil();
	annonce_alerte("", "");
	return s;
}
lv_obj_t *page_accueil_alerte_revenu()
{
	annonce_alerte("mac_injoignable", "ok");
	lv_obj_t *s = page_accueil();
	annonce_alerte("", "");
	return s;
}
lv_obj_t *page_accueil_alerte_app()
{
	annonce_alerte("app", "");
	lv_obj_t *s = page_accueil();
	annonce_alerte("", "");
	return s;
}
lv_obj_t *page_public_alerte() { return page_verrou(Verrou::FERME, page_accueil_alerte); }
// Code du boîtier : deux chiffres tapés, puis un code faux, puis l'attente.
lv_obj_t *page_pin_saisie()
{
	pin_etat("12", 4, 0, 0);
	return page_pin();
}
lv_obj_t *page_pin_faux()
{
	pin_etat("", 6, 1, 0);
	return page_pin();
}
lv_obj_t *page_pin_attente()
{
	pin_etat("", 4, 2, 27);
	return page_pin();
}
lv_obj_t *page_accueil_ia()
{
	ia_activite_choisir("mac_run: ls ~/Desktop", static_cast<long long>(std::time(nullptr)));
	lv_obj_t *s = page_accueil();
	ia_activite_choisir("", 0);
	return s;
}
// Accueil avec une mise à jour : la notification (première fois), puis la
// pastille seule.
lv_obj_t *page_accueil_maj_notif()
{
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	maj_disponible("0.3.1");
	lv_obj_t *s = page_accueil();
	appareils_choisir({}, MAINTENANT_DEMO);
	maj_disponible("");
	return s;
}
lv_obj_t *page_accueil_maj_pastille()
{
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	maj_disponible("0.3.1");
	maj_annoncee();
	lv_obj_t *s = page_accueil();
	appareils_choisir({}, MAINTENANT_DEMO);
	maj_disponible("");
	return s;
}
lv_obj_t *page_accueil_appareils_hors_ligne()
{
	appareils_choisir(appareils_demo(false), MAINTENANT_DEMO);
	lv_obj_t *s = page_accueil();
	appareils_choisir({}, MAINTENANT_DEMO);
	return s;
}
lv_obj_t *page_appareils_liste()
{
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	lv_obj_t *s = page_appareils();
	appareils_choisir({}, MAINTENANT_DEMO);
	return s;
}
lv_obj_t *page_appareils_vide()
{
	appareils_choisir({}, MAINTENANT_DEMO);
	return page_appareils();
}
lv_obj_t *page_appareil_fiche()
{
	appareils_choisir(appareils_demo(false), MAINTENANT_DEMO);
	appareil_ouvrir(0);
	lv_obj_t *s = page_appareil();
	appareils_choisir({}, MAINTENANT_DEMO);
	return s;
}
lv_obj_t *page_applis_liste()
{
	applis_choisir(applis_demo());
	return page_applis();
}
lv_obj_t *page_applis_vide()
{
	applis_choisir({});
	return page_applis();
}
lv_obj_t *page_reinit_echec()
{
	reinit_etat(EtatReinit::ECHEC);
	lv_obj_t *s = page_reinitialiser();
	reinit_etat(EtatReinit::AUCUN);
	return s;
}

void rendre(lv_obj_t *(*fabrique)(), const std::string &dossier, const char *nom)
{
	lv_obj_t *ecran = fabrique();
	lv_screen_load(ecran);
	for (int i = 0; i < 5; ++i) {
		lv_tick_inc(20);
		lv_timer_handler();
	}
	lv_obj_invalidate(ecran);
	lv_refr_now(nullptr);
	controler(ecran, nom, g_longues);
	ecrire_png(dossier + "/" + nom + ".png", 1);
	ecrire_png(dossier + "/" + nom + "@2x.png", 2);
	lv_obj_delete(ecran);
}

// ---------------------------------------------------------------------------
// TEST DE NAVIGATION. Un pointeur virtuel remplace l'écran tactile ; chaque
// étape touche ou glisse, laisse tourner LVGL, puis vérifie la page affichée.
// ---------------------------------------------------------------------------
struct Doigt {
	int32_t x = 0, y = 0;
	bool pose = false;
} g_doigt;

void lire_doigt(lv_indev_t *, lv_indev_data_t *d)
{
	d->point.x = g_doigt.x;
	d->point.y = g_doigt.y;
	d->state = g_doigt.pose ? LV_INDEV_STATE_PRESSED : LV_INDEV_STATE_RELEASED;
}

// Laisse tourner LVGL `ms` millisecondes par pas de 10 ms. LVGL lit le
// pointeur toutes les LV_DEF_REFR_PERIOD (1000/25 = 40 ms dans lv_conf.h).
void attendre(int ms)
{
	for (int t = 0; t < ms; t += 10) {
		lv_tick_inc(10);
		lv_timer_handler();
	}
}

void toucher(int32_t x, int32_t y)
{
	g_doigt = { x, y, true };
	attendre(100);
	g_doigt.pose = false;
	attendre(300);
}

// Doigt gardé posé `ms` millisecondes (appui maintenu, 19/12).
void maintenir(int32_t x, int32_t y, uint32_t ms)
{
	g_doigt = { x, y, true };
	attendre(ms);
	g_doigt.pose = false;
	attendre(300);
}

// Glissement de (x0, y0) à (x1, y1) en 8 pas de 35 ms : environ 280 ms, un
// geste franc mais pas brusque.
void glisser(int32_t x0, int32_t y0, int32_t x1, int32_t y1)
{
	g_doigt = { x0, y0, true };
	attendre(70);
	for (int i = 1; i <= 8; ++i) {
		g_doigt.x = x0 + (x1 - x0) * i / 8;
		g_doigt.y = y0 + (y1 - y0) * i / 8;
		attendre(35);
	}
	g_doigt.pose = false;
	attendre(400);
}

int g_enregistrements = 0;
int g_bascules = 0;
std::string g_pin_test;
std::string pin_lire_test() { return g_pin_test; }
// Answers to approvals: the last id, and how many were allowed and denied.
std::string g_accord_id;
int g_accords_oui = 0, g_accords_non = 0;
void accord_repondre_test(const std::string &id, bool oui)
{
	g_accord_id = id;
	++(oui ? g_accords_oui : g_accords_non);
}
int g_lancements = 0;
// Appairage de test : codes numérotés, expiration réglable.
int g_appair_ouverts = 0, g_appair_fermes = 0;
long long g_appair_duree = 120;
bool appairage_ouvrir_test(std::string &code, std::string &empreinte, long long &expire)
{
	++g_appair_ouverts;
	code = "ABCDEFGHJ" + std::to_string(g_appair_ouverts % 10);
	// Empreinte de 64 chiffres comme sur le boîtier : le QR a sa vraie taille.
	empreinte = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08";
	expire = static_cast<long long>(std::time(nullptr)) + g_appair_duree;
	return true;
}
void appairage_fermer_test() { ++g_appair_fermes; }
std::string g_derniere_appli;
void lancer_appli_test(const Appli &a)
{
	++g_lancements;
	g_derniere_appli = a.nom;
}
void basculer_test() { ++g_bascules; }
int g_reinits = 0;
bool reinit_test() { ++g_reinits; return true; }
int g_ap_ouverts = 0, g_ap_fermes = 0;
bool wifi_ap_ouvrir_test(std::string &ssid, std::string &mdp)
{
	++g_ap_ouverts;
	ssid = "Rigel-test";
	mdp = "abcdefgh23";
	return true;
}
void wifi_ap_fermer_test() { ++g_ap_fermes; }
int g_scans = 0, g_scan_lu = 0, g_connexions = 0, g_connexion_lu = 0, g_connexion_rc = 0;
std::string g_ssid_envoye, g_mdp_envoye;
void scan_lancer_test() { ++g_scans; g_scan_lu = 0; }
int scan_lire_test(std::vector<ReseauWifi> &l)
{
	if (++g_scan_lu < 2)
		return -1; // première lecture : encore en cours
	l = { { "Maison", -50, 5, false }, { "Cafe", -70, 2, true }, { "Bureau", -72, 2, false, true } };
	return 0;
}
void connecter_test(const std::string &ssid, const std::string &mdp)
{
	++g_connexions;
	g_connexion_lu = 0;
	g_ssid_envoye = ssid;
	g_mdp_envoye = mdp;
}
int connexion_lire_test() { return ++g_connexion_lu < 2 ? -1 : g_connexion_rc; }
std::vector<std::string> g_enreg = { "Maison", "Bureau" };
std::string g_oublie;
int g_enreg_lu = 0;
void enreg_lancer_test() { g_enreg_lu = 0; }
int enreg_lire_test(std::vector<std::string> &l)
{
	if (++g_enreg_lu < 2)
		return -1;
	l = g_enreg;
	return 0;
}
void oublier_test(const std::string &n)
{
	g_oublie = n;
	g_enreg.erase(std::remove(g_enreg.begin(), g_enreg.end(), n), g_enreg.end());
	g_enreg_lu = 0;
}
int g_luminosite_appliquee = -1;
void enregistrer_test(Langue, const Reglages &) { ++g_enregistrements; }
void luminosite_test(int v) { g_luminosite_appliquee = v; }
int g_orientation_appliquee = -1;
// Toucher brut simulé : en paysage d'usine, brut x = 239 - y, brut y = x.
bool toucher_brut_test(int32_t &x, int32_t &y)
{
	x = 239 - g_doigt.y;
	y = g_doigt.x;
	return true;
}
int g_corrections[4] = { 0, 0, 0, 0 };
float g_corr_max = -1;
void correction_test(int action, const float *, const float *, const float *dx, const float *dy)
{
	++g_corrections[action & 3];
	if (action == 1) {
		g_corr_max = 0;
		for (int i = 0; i < 9; ++i)
			g_corr_max = std::max(g_corr_max, std::max(std::abs(dx[i]), std::abs(dy[i])));
	}
}
void orientation_test(int q) { g_orientation_appliquee = q; }

// Centre du texte exact « t » sur l'écran actif (recherche en profondeur) :
// faux si absent. Les coordonnées tiennent compte du défilement.
bool centre_texte(lv_obj_t *o, const char *t, int32_t &x, int32_t &y)
{
	if (lv_obj_check_type(o, &lv_label_class) && !std::strcmp(lv_label_get_text(o), t)) {
		lv_area_t a;
		lv_obj_get_coords(o, &a);
		x = (a.x1 + a.x2) / 2;
		y = (a.y1 + a.y2) / 2;
		return true;
	}
	for (uint32_t i = 0; i < lv_obj_get_child_count(o); ++i)
		if (centre_texte(lv_obj_get_child(o, i), t, x, y))
			return true;
	return false;
}

// Whether any label of the active screen contains one of these texts.
bool texte_montre(lv_obj_t *o, const std::vector<std::string> &textes)
{
	if (lv_obj_check_type(o, &lv_label_class))
		for (const std::string &t : textes)
			if (std::strstr(lv_label_get_text(o), t.c_str()))
				return true;
	for (uint32_t i = 0; i < lv_obj_get_child_count(o); ++i)
		if (texte_montre(lv_obj_get_child(o, i), textes))
			return true;
	return false;
}
// A page that was just asked for is active one refresh later.
bool montre(const std::vector<std::string> &textes)
{
	attendre(100);
	return texte_montre(lv_screen_active(), textes);
}

// Zone qui défile de la page active (premier enfant défilable de l'écran).
int32_t defilement_page()
{
	lv_obj_t *e = lv_screen_active();
	for (uint32_t i = 0; i < lv_obj_get_child_count(e); ++i) {
		lv_obj_t *c = lv_obj_get_child(e, i);
		if (lv_obj_has_flag(c, LV_OBJ_FLAG_SCROLLABLE) && lv_obj_get_child_count(c) > 4)
			return lv_obj_get_scroll_y(c);
	}
	return -1;
}

int g_etape = 0;
std::string g_dossier_nav;

void verifier(bool ok, const char *quoi)
{
	++g_etape;
	char nom[96];
	std::snprintf(nom, sizeof nom, "%02d_%s", g_etape, nom_ecran(app_ecran()));
	lv_refr_now(nullptr);
	ecrire_png(g_dossier_nav + "/" + nom + "@2x.png", 2);
	std::printf("  %s %02d %-44s -> %s\n", ok ? "ok  " : "ÉCHEC", g_etape, quoi, nom_ecran(app_ecran()));
	if (!ok)
		++g_defauts;
}

// La liste de la page Langue : l'enfant de l'écran qui a le plus d'enfants
// (les textes ont aussi le drapeau SCROLLABLE dans LVGL, il ne suffit pas).
lv_obj_t *liste_langues()
{
	lv_obj_t *e = lv_screen_active(), *r = nullptr;
	for (uint32_t i = 0; i < lv_obj_get_child_count(e); ++i) {
		lv_obj_t *c = lv_obj_get_child(e, i);
		if (!r || lv_obj_get_child_count(c) > lv_obj_get_child_count(r))
			r = c;
	}
	return r;
}

// Public mode. Starts with the code 1234 set and entered.
void test_mode_public()
{
	const Donnees avant = donnees_actuelles();
	const Reglages reglages_avant = reglages();
	const Donnees connu = { "macOS 27", "MacBook Pro", "192.168.1.42", "", "Maison-5G", "", false };
	appareils_choisir({ { "a1", "iPhone de Test", "iphone", 0, 0, true } }, 0);
	distance_choisir(Distance { "Running", "100.87.54.46", "kvm-8fbf" });
	hdmi_choisir(Hdmi { true, 1920, 1080, 60 });
	const std::vector<std::string> prives = { "macOS", "MacBook", "192.168.", "Maison", "iPhone", "100.87.", "kvm-8fbf", "1920" };
	const int32_t w = theme::W - 2 * theme::MARGE, wk = (w - 12) / 3, yk = theme::H - 8 - 146;
	auto saisir = [&](std::initializer_list<int> code) {
		for (int c : code) {
			const int i = c == 0 ? 10 : c - 1;
			toucher(theme::MARGE + (i % 3) * (wk + 6) + wk / 2, yk + (i / 3) * 38 + 16);
		}
	};
	auto regler = [](int accueil, int veille, bool publique) {
		Reglages r = reglages();
		r.economiseur = accueil;
		r.veille = veille;
		r.publique = publique;
		app_reglages_externes(langue_actuelle(), r);
	};
	auto passer = [](uint32_t ms) {
		lv_tick_inc(ms);
		app_tic();
		attendre(100);
	};
	// The lock on the home screen: 182 = 284 - 116 + 14, y 19 = 5 + 14.
	const int32_t xv = theme::W - 116 + 14, yv = 19;
	auto verrou = [&] { toucher(xv, yv); };

	// Switched off: standby locks the settings, the home screen stays as it is.
	regler(0, 0, false);
	glisser(60, 120, 220, 120);
	app_donnees(connu);
	passer(61000);
	toucher(135, 150);
	verifier(app_ecran() == Ecran::ACCUEIL && montre({ "MacBook" }) && montre({ "192.168.1.42" }),
		 "public mode off: the locked home screen shows name and address");
	verrou();
	verifier(app_ecran() == Ecran::ACCUEIL, "public mode off: no lock button");

	// Switched on: every home screen without a name or an address.
	for (int m = 0; m < 4; ++m) {
		regler(m, 2, true);
		attendre(200);
		verifier(app_ecran() == Ecran::ACCUEIL && !montre(prives) && montre({ tr(T::ORDINATEUR) }),
			 "locked: a computer is connected, no name, no address");
	}
	regler(0, 2, true);
	verifier(montre({ tr(T::TEMPERATURE) }), "locked, full home screen: the dashboard instead");
	hdmi_choisir(Hdmi {});
	app_donnees(Donnees { "", "", "192.168.1.42", "", "Maison-5G", "", false });
	attendre(1100);
	app_donnees(Donnees { "", "", "192.168.1.42", "", "Maison-5G", "", false });
	verifier(montre({ tr(T::AUCUNE_MACHINE) }) && !montre(prives), "locked: no computer");
	hdmi_choisir(Hdmi { true, 1920, 1080, 60 });
	app_donnees(connu);

	app_alerte("app", "Backup of Maison failed");
	verifier(montre({ tr(T::AL_APP) }) && !montre(prives), "locked: an alert without its detail");
	annonce_alerte("", "");
	annonce_associe("iPhone de Test");
	regler(0, 1, true); // any change redraws the page
	verifier(!montre(prives), "locked: no card for a paired device");
	annonce_associe("");
	regler(0, 2, true);
	app_ia("type_text: Maison", static_cast<long long>(std::time(nullptr)));
	verifier(montre({ tr(T::IA_AGIT) }) && !montre(prives) && !montre({ "type_text" }), "locked: the AI is active, not what it does");
	app_ia("", 0);

	// The lock button: the code, everything is shown, locked again.
	verrou();
	verifier(app_ecran() == Ecran::PIN, "locked: the lock asks for the code");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::ACCUEIL && !montre(prives), "back without a code: still locked");
	verrou();
	saisir({ 1, 2, 3, 4 });
	verifier(app_ecran() == Ecran::ACCUEIL && montre({ "MacBook" }) && montre({ "192.168.1.42" }), "right code: the full home screen");
	verrou();
	verifier(app_ecran() == Ecran::ACCUEIL && !montre(prives), "unlocked: the lock button locks");
	glisser(220, 120, 60, 120);
	verifier(app_ecran() == Ecran::PIN, "locked: the settings ask for the code");
	saisir({ 1, 2, 3, 4 });
	verifier(app_ecran() == Ecran::REGLAGES, "right code: the settings");

	// Standby "never": locked after five minutes, from any page.
	passer(4u * 60u * 1000u);
	verifier(app_ecran() == Ecran::REGLAGES, "standby never, 4 min: still unlocked");
	passer(61000);
	verifier(app_ecran() == Ecran::ACCUEIL && !montre(prives), "standby never, 5 min without a touch: locked");
	regler(0, 2, false);
	verrou();
	glisser(220, 120, 60, 120);
	saisir({ 1, 2, 3, 4 });
	passer(6u * 60u * 1000u);
	verifier(app_ecran() == Ecran::REGLAGES, "public mode off, standby never: stays unlocked as before");
	regler(0, 2, true);
	glisser(60, 120, 220, 120);
	verrou();

	// Approvals while locked.
	const long long bientot = static_cast<long long>(std::time(nullptr)) + 3600;
	const Accord demande { "a1b2c3d4", "Keychain", "Give the password of Maison to the AI?", bientot, true };
	const std::vector<std::string> question = { "Keychain", "password" };
	const int32_t y_boutons = 200, x_gauche = 70, x_droite = theme::W - 70;
	app_accord(demande);
	verifier(app_ecran() == Ecran::AGENT && montre({ tr(T::DEMANDE_ATTEND) }) && !montre(question) && !montre({ tr(T::AUTORISER) }),
		 "locked: a request waits, without its text and without Allow");
	toucher(x_gauche, y_boutons);
	verifier(g_accords_non == 1 && g_accord_id == "a1b2c3d4" && app_ecran() == Ecran::ACCUEIL, "locked: Deny works without the code");
	// Public mode switched on while the full request is shown: its Allow no
	// longer counts, the page is redrawn locked.
	regler(0, 2, false);
	app_accord(demande);
	verifier(montre(question) && montre({ tr(T::AUTORISER) }), "public mode off: the request in full without a code, as before");
	Reglages allume = reglages();
	allume.publique = true;
	reglages_choisir(allume);
	toucher(x_droite, y_boutons);
	verifier(g_accords_oui == 0 && accord().actif && app_ecran() == Ecran::AGENT && !montre(question), "locked meanwhile: Allow is refused");
	toucher(x_droite, y_boutons);
	verifier(app_ecran() == Ecran::PIN && g_accords_oui == 0, "locked: Show asks for the code");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::AGENT && !montre(question), "back without a code: the request still waits");
	toucher(x_droite, y_boutons);
	saisir({ 1, 2, 3, 4 });
	verifier(app_ecran() == Ecran::AGENT && montre(question) && g_accords_oui == 0, "right code: the question in full");
	toucher(x_droite, y_boutons);
	verifier(g_accords_oui == 1 && !accord().actif, "unlocked: Allow");
	verrou();
	Accord courte = demande;
	courte.expire = static_cast<long long>(std::time(nullptr)) + 3600;
	app_accord(courte);
	toucher(x_droite, y_boutons);
	courte.expire = 1; // expires while the code is typed
	accord_choisir(courte);
	app_tic();
	saisir({ 1, 2, 3, 4 });
	verifier(g_accords_non == 2 && app_ecran() == Ecran::ACCUEIL, "expired during the code: denied, then home");
	verrou();

	// Without a code there is nothing to lock.
	g_pin_test.clear();
	regler(1, 2, true);
	verifier(montre({ "192.168.1.42" }), "code removed: public mode has no effect");
	g_pin_test = "1234";

	appareils_choisir({}, 0);
	distance_choisir({});
	hdmi_choisir(Hdmi {});
	app_reglages_externes(langue_actuelle(), reglages_avant);
	app_donnees(avant);
}

void test_navigation(const std::string &dossier)
{
	g_dossier_nav = dossier + "/navigation";
	mkdir(g_dossier_nav.c_str(), 0755);
	lv_indev_t *in = lv_indev_create();
	lv_indev_set_type(in, LV_INDEV_TYPE_POINTER);
	lv_indev_set_read_cb(in, lire_doigt);

	langue_choisir(Langue::FR);
	reglages_choisir(Reglages {});
	Hote h;
	h.enregistrer = enregistrer_test;
	h.luminosite = luminosite_test;
	h.basculer_sipeed = basculer_test;
	h.reinitialiser = reinit_test;
	h.wifi_ap_ouvrir = wifi_ap_ouvrir_test;
	h.wifi_ap_fermer = wifi_ap_fermer_test;
	h.wifi_scan_lancer = scan_lancer_test;
	h.wifi_scan_lire = scan_lire_test;
	h.wifi_connecter = connecter_test;
	h.wifi_connexion_lire = connexion_lire_test;
	h.wifi_enregistres_lancer = enreg_lancer_test;
	h.wifi_enregistres_lire = enreg_lire_test;
	h.wifi_oublier = oublier_test;
	h.orientation = orientation_test;
	h.toucher_brut = toucher_brut_test;
	h.correction = correction_test;
	h.lancer_appli = lancer_appli_test;
	h.appairage_ouvrir = appairage_ouvrir_test;
	h.appairage_fermer = appairage_fermer_test;
	h.pin_lire = pin_lire_test;
	h.accord_repondre = accord_repondre_test;
	h.animations = false;
	app_demarrer(h);
	// Écran Orion puis Rigel (2 500 ms, 19/12) avant l'accueil.
	attendre(2600);
	app_tic(); // la boucle du boîtier l'appelle ; ici attendre() ne le fait pas
	using theme::MARGE;
	// Centres des tuiles de Réglages : 78 x 56, écarts de 6, départ (12, 38).
	auto tuile = [](int i, int32_t &x, int32_t &y) {
		x = MARGE + (i % 3) * 84 + 39;
		y = 38 + (i / 3) * 62 + 28;
	};
	int32_t x, y;
	verifier(app_ecran() == Ecran::ACCUEIL, "démarrage sur l'accueil");
	toucher(135, 80);
	verifier(app_ecran() == Ecran::ORDINATEUR, "carte de l'ordinateur : page Ordinateur");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::ACCUEIL, "Ordinateur : la flèche revient à l'accueil");
	// Zones du haut (25/12) : le doigt tombe 10 à 30 px sous ce qu'il vise
	// (journal d'Emm : appuis à y 29 à 58 pour une pastille dessinée de 6 à 28).
	toucher(135, 80);
	toucher(30, 46);
	verifier(app_ecran() == Ecran::ACCUEIL, "Ordinateur : retour touché à y 46, sous le rond");
	maj_disponible("0.3.2");
	maj_annoncee();
	toucher(135, 80);
	toucher(30, 18); // l'accueil se reconstruit avec la pastille
	toucher(80, 55);
	verifier(app_ecran() == Ecran::MAJ, "pastille Mise à jour touchée à y 55, sur le haut de la carte : Mises à jour");
	toucher(30, 46);
	verifier(app_ecran() == Ecran::ACCUEIL, "Mises à jour : retour touché à y 46");
	toucher(200, 80);
	verifier(app_ecran() == Ecran::ORDINATEUR, "carte Ordinateur, sous les zones du haut : page Ordinateur");
	maj_disponible("");
	toucher(30, 18);
	// 23/12 : un glissement lent depuis la carte Ordinateur (90 px en 900 ms,
	// trop lent pour un geste LVGL) l'ouvrait. Il doit changer de page.
	g_doigt = { 200, 80, true };
	attendre(70);
	for (int i = 1; i <= 9; ++i) {
		g_doigt.x = 200 - 10 * i;
		attendre(100);
	}
	g_doigt.pose = false;
	attendre(400);
	verifier(app_ecran() == Ecran::REGLAGES, "glissement lent sur la carte Ordinateur : Réglages, pas Ordinateur");
	glisser(60, 120, 220, 120);
	verifier(app_ecran() == Ecran::ACCUEIL, "retour à l'accueil");
	// Barre des Réglages en bas de l'accueil (24/12) : Réglages sans glisser.
	// En paysage : carte HDMI de 86 px, adresse de 58, barre de 32 à y 192.
	toucher(theme::W / 2, 192 + 16);
	verifier(app_ecran() == Ecran::REGLAGES, "barre des Réglages : Réglages");
	glisser(60, 120, 220, 120);
	glisser(220, 120, 60, 120);
	verifier(app_ecran() == Ecran::REGLAGES, "glisser à gauche : Réglages");
	glisser(220, 120, 60, 120);
	verifier(app_ecran() == Ecran::REGLAGES, "glisser au bord : on reste");
	// Apps : liste de démonstration (pas de dossier en test), toucher lance.
	applis_choisir(applis_demo());
	tuile(7, x, y);
	toucher(x, y);
	verifier(app_ecran() == Ecran::APPLIS, "tuile Apps : liste des applications");
	toucher(135, 38 + 2 * 40 + 20);
	verifier(g_lancements == 1 && g_derniere_appli == "Crypto" && app_ecran() == Ecran::APPLIS,
		 "toucher la 3e ligne : Crypto lancée, retour sur la liste");
	glisser(135, 60, 135, 200);
	attendre(600);
	glisser(135, 200, 135, 40);
	attendre(600);
	toucher(135, 38 + 3 * 40 + 20);
	verifier(g_lancements == 2 && g_derniere_appli == "Voice Bridge",
		 "défiler jusqu'en bas, toucher la dernière : Voice Bridge");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::REGLAGES, "chevron : retour aux Réglages");
	tuile(8, x, y);
	toucher(x, y);
	verifier(app_ecran() == Ecran::PLUS, "tuile Plus");
	toucher(135, 38 + 22);
	verifier(app_ecran() == Ecran::LANGUE, "ligne Langue");
	const int avant = g_enregistrements;
	toucher(135, 38 + 20);
	verifier(app_ecran() == Ecran::LANGUE && langue_actuelle() == Langue::EN && g_enregistrements == avant + 1,
		 "choisir English : appliqué et enregistré");
	glisser(135, 180, 135, 60);
	attendre(600); // fin de l'inertie et de l'aimantation
	lv_obj_t *liste = liste_langues();
	const int32_t defile = liste ? lv_obj_get_scroll_y(liste) : -1;
	verifier(app_ecran() == Ecran::LANGUE && langue_actuelle() == Langue::EN && defile > 0 && defile % 40 == 0,
		 "faire défiler : rien choisi, arrêt sur une ligne entière");
	// 4e ligne visible : celle d'indice défilement / 40 + 3 dans l'ordre affiché.
	const Langue ordre[NB_LANGUES] = { Langue::EN, Langue::FR, Langue::ES, Langue::PT, Langue::DE,
					   Langue::RU, Langue::UK, Langue::JA, Langue::ZH };
	const Langue attendue = ordre[LV_MIN(defile / 40 + 3, NB_LANGUES - 1)];
	toucher(135, 38 + 3 * 40 + 20);
	lv_obj_t *liste2 = liste_langues();
	int rang = 0;
	while (rang < NB_LANGUES && ordre[rang] != attendue)
		++rang;
	const int32_t y_ligne = rang * 40 - (liste2 ? lv_obj_get_scroll_y(liste2) : 0);
	verifier(langue_actuelle() == attendue && y_ligne >= 0 && y_ligne + 40 <= 160,
		 "toucher la 4e ligne : cette langue, coche visible");
	glisser(135, 60, 135, 200);
	attendre(600);
	toucher(135, 38 + 20);
	verifier(langue_actuelle() == Langue::EN, "remonter la liste, toucher English");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::PLUS, "chevron : retour à Plus");
	// Plus : Langue, Mises à jour, Interface Sipeed, Réinitialiser, À propos ;
	// cinq lignes de 40 px en paysage.
	toucher(135, 38 + 2 * 40 + 20);
	verifier(app_ecran() == Ecran::BASCULER, "ligne Interface Sipeed : confirmation");
	toucher(70, 192 + 20);
	verifier(app_ecran() == Ecran::PLUS && g_bascules == 0, "Annuler : retour, rien basculé");
	toucher(135, 38 + 2 * 40 + 20);
	toucher(200, 192 + 20);
	verifier(app_ecran() == Ecran::BASCULER && g_bascules == 1, "Basculer : demande transmise au boîtier");
	toucher(30, 18);
	toucher(135, 38 + 3 * 40 + 20);
	verifier(app_ecran() == Ecran::REINIT, "ligne Réinitialiser : confirmation");
	toucher(70, 192 + 20);
	verifier(app_ecran() == Ecran::PLUS && g_reinits == 0, "Annuler : retour, rien effacé");
	toucher(135, 38 + 3 * 40 + 20);
	toucher(200, 192 + 20);
	verifier(app_ecran() == Ecran::REINIT && g_reinits == 0, "Réinitialiser : un simple toucher ne lance rien (19/12)");
	maintenir(200, 192 + 20, 1200);
	verifier(g_reinits == 0, "Réinitialiser : 1,2 s de maintien ne suffisent pas");
	maintenir(200, 192 + 20, 2300);
	verifier(app_ecran() == Ecran::REINIT && g_reinits == 1, "Réinitialiser : 2 s de maintien lancent le script une fois");
	maintenir(200, 192 + 20, 2300);
	verifier(g_reinits == 1, "second maintien au même endroit : aucun second lancement");
	toucher(30, 18);
	glisser(60, 120, 220, 120);
	verifier(app_ecran() == Ecran::REGLAGES, "glisser à droite : retour aux Réglages");
	// Tuiles USB, SSH et Distance (01/12) : une page d'état chacune.
	const struct {
		int i;
		Ecran e;
		const char *quoi;
	} pages_etat[3] = { { 1, Ecran::USB, "tuile USB : page USB" },
			    { 2, Ecran::SSH, "tuile SSH : page SSH" },
			    { 6, Ecran::DISTANCE, "tuile Distance : page Tailscale" } };
	for (const auto &p : pages_etat) {
		tuile(p.i, x, y);
		toucher(x, y);
		verifier(app_ecran() == p.e, p.quoi);
		toucher(30, 18);
	}
	verifier(app_ecran() == Ecran::REGLAGES, "flèche : retour aux Réglages");
	tuile(5, x, y);
	toucher(x, y);
	verifier(app_ecran() == Ecran::ECRAN, "tuile Écran");
	// « 5 min » : 3 tuiles de 78 px, écart 6, y 134 à 186 ; centre de la 2e à 12 + 84 + 39.
	toucher(MARGE + 84 + 39, 160);
	verifier(app_ecran() == Ecran::ECRAN && reglages().veille == 1, "veille après 5 min : choisie");
	// Luminosité : 4 tuiles de 57 px, écart 6, à partir de x 12, y 54 à 106 ;
	// centre de la tuile i à 12 + 63 x i + 28, y 80.
	auto cran_x = [](int i) { return MARGE + 63 * i + 28; };
	toucher(cran_x(0), 80);
	verifier(app_ecran() == Ecran::ECRAN && reglages().luminosite == 25 && g_luminosite_appliquee == 25,
		 "cran 25 % : luminosité appliquée et enregistrée");
	toucher(cran_x(3), 80);
	verifier(app_ecran() == Ecran::ECRAN && reglages().luminosite == 100 && g_luminosite_appliquee == 100,
		 "cran 100 %");
	// Un texte de la page Écran, en faisant défiler par glissements de
	// 100 px jusqu'à le voir entre l'en-tête (32 px) et le bas de l'affichage
	// du test, qui garde 240 px de haut même en portrait.
	auto chercher = [&](const char *t, int32_t &x, int32_t &y) {
		for (int k = 0; k < 10; ++k) {
			const bool trouve = centre_texte(lv_screen_active(), t, x, y);
			if (trouve && y > 40 && y < 220)
				return true;
			// Au-dessus de la zone visible : on redescend la page ; sinon on la monte.
			if (trouve && y <= 40)
				glisser(135, 100, 135, 200);
			else
				glisser(135, 200, 135, 100);
		}
		return false;
	};
	// Économiseur et thème (01/12) : deux rangées de deux tuiles chacun.
	int32_t ox = 0, oy = 0;
	if (chercher(tr(T::ECO_HORLOGE), ox, oy))
		toucher(ox, oy);
	verifier(app_ecran() == Ecran::ECRAN && defilement_page() > 0 && reglages().economiseur == 1,
		 "accueil Horloge : choisi, la page reste au même endroit");
	if (chercher(tr(T::THEME_NEON), ox, oy))
		toucher(ox, oy);
	verifier(reglages().theme == 3 && theme::palette().accent == 0x00E5F0, "thème Néon : couleurs appliquées");
	if (chercher(tr(T::THEME_SOMBRE), ox, oy))
		toucher(ox, oy);
	verifier(reglages().theme == 0 && theme::palette().fond == 0x000000, "thème Sombre : retour au noir");
	if (chercher(tr(T::DISPO_COMPLET), ox, oy))
		toucher(ox, oy);
	verifier(reglages().economiseur == 0, "accueil Complet : retour");
	// Orientation : sous l'économiseur et le thème ; on touche 90°.
	const bool vu90 = chercher("90\xC2\xB0", ox, oy);
	if (vu90)
		toucher(ox, oy);
	verifier(vu90 && reglages().orientation == 1 && g_orientation_appliquee == 1 && theme::portrait() &&
			 app_ecran() == Ecran::ECRAN,
		 "tuile 90\xC2\xB0 : portrait appliqué et enregistré");
	// Retour à 0° depuis le portrait : la page reconstruite repart en haut.
	// L'affichage du test garde 240 px de haut : on fait défiler d'abord.
	const bool vu0 = chercher("0\xC2\xB0", ox, oy);
	if (vu0)
		toucher(ox, oy);
	verifier(vu0 && reglages().orientation == 0 && g_orientation_appliquee == 0 && !theme::portrait(),
		 "tuile 0\xC2\xB0 : retour au paysage");
	// Étalonnage : la ligne est sous l'orientation ; on fait défiler, on la
	// touche, puis neuf croix x 3 appuis à leur centre exact : écarts nuls.
	int32_t ex = 0, ey = 0;
	bool vue = chercher(tr(T::CALIB_TITRE), ex, ey);
	if (vue)
		toucher(ex, ey);
	verifier(vue && app_ecran() == Ecran::CALIB && g_corrections[0] == 1, "ligne Étalonner : correction suspendue");
	// Annuler pendant l'étalonnage : retour à Écran, correction enregistrée
	// rétablie (action 3), puis on recommence pour de bon.
	toucher(theme::W / 2, 220);
	verifier(app_ecran() == Ecran::ECRAN && g_corrections[3] == 1, "Annuler : retour, correction rétablie");
	vue = chercher(tr(T::CALIB_TITRE), ex, ey); // la page Écran reconstruite repart en haut
	if (vue)
		toucher(ex, ey);
	verifier(vue && app_ecran() == Ecran::CALIB && g_corrections[0] == 2, "rouvrir l'étalonnage");
	for (int k = 0; k < 9; ++k)
		for (int n = 0; n < 3; ++n)
			toucher(CALIB_X[k % 3], CALIB_Y[k / 3]);
	verifier(app_ecran() == Ecran::CALIB_VERIF && g_corrections[1] == 1 && g_corr_max >= 0 && g_corr_max < 0.5f,
		 "27 appuis au centre des croix : grille nulle essayée");
	toucher(150, 60);
	verifier(app_ecran() == Ecran::CALIB_VERIF, "vérification : un appui pose le point");
	toucher(theme::W - MARGE - 50, theme::H - 28);
	verifier(app_ecran() == Ecran::ECRAN && g_corrections[2] == 1, "Enregistrer : correction gardée, retour à Écran");
	toucher(30, 18);
	tuile(0, x, y);
	toucher(x, y);
	verifier(app_ecran() == Ecran::WIFI, "tuile Wi-Fi");
	// Wi-Fi choisi sur l'écran (23/12) : liste, mot de passe, connexion.
	toucher(theme::W / 2, 136 + 22);
	verifier(app_ecran() == Ecran::WIFI_RESEAUX && g_scans == 1, "ligne Choisir un réseau : recherche lancée");
	attendre(400);
	app_tic();
	attendre(400);
	app_tic();
	verifier(wifi_reseaux().size() == 3, "recherche finie : 3 réseaux");
	toucher(theme::W / 2, 38 + 20);
	verifier(app_ecran() == Ecran::WIFI_MDP, "premier réseau : page du mot de passe");
	{
		// Pavé : 4 colonnes depuis x 8, 6 px d'écart ; 4 rangées de y 62 à
		// 6 px du bas. Une touche ouvre ses signes en cases de 3 par rangée.
		const int32_t kw = (theme::W - 16 - 18) / 4, kh = (theme::H - 6 - 62 - 12) / 4;
		auto appuyer = [&](int32_t x, int32_t y) {
			g_doigt = { x, y, true };
			attendre(60);
			g_doigt.pose = false;
			attendre(60);
		};
		auto touche = [&](int rang) { appuyer(8 + (rang % 4) * (kw + 6) + kw / 2, 62 + (rang / 4) * (kh + 4) + kh / 2); };
		// Choisir le i-ème signe d'une touche qui en a n.
		auto signe = [&](int i, int n) {
			const int rangs = (n + 1 + 2) / 3;
			const int32_t cw = (theme::W - 16 - 12) / 3, ch = (theme::H - 6 - 62 - (rangs - 1) * 6) / rangs;
			appuyer(8 + (i % 3) * (cw + 6) + cw / 2, 62 + (i / 3) * (ch + 6) + ch / 2);
		};
		// « b » puis « a » : touche abc2, deuxième case puis première.
		touche(1);
		signe(1, 4);
		touche(1);
		signe(0, 4);
		verifier(app_ecran() == Ecran::WIFI_MDP && g_connexions == 0, "deux lettres choisies en grand");
		touche(PAVE_OK);
		verifier(g_connexions == 0, "2 caractères puis OK : refusé, trop court");
		// « 2 » directement (quatrième case), « C » en majuscule pour une
		// lettre, « 9 », « w », espace, puis « @ » sur la page des symboles.
		touche(1);
		signe(3, 4);
		touche(PAVE_MAJ);
		touche(1);
		signe(2, 4);
		touche(10);
		signe(4, 5);
		touche(10);
		signe(0, 5);
		touche(13);
		signe(0, 2);
		touche(PAVE_PAGE);
		touche(2);
		signe(0, 3);
		touche(PAVE_PAGE);
		// Ouvrir une touche puis la refermer n'écrit rien ; effacer retire le
		// dernier signe.
		touche(4);
		signe(4, 4);
		touche(5);
		signe(0, 4);
		touche(PAVE_EFFACER);
		touche(PAVE_OK);
		verifier(g_connexions == 1 && g_mdp_envoye == "ba2C9w @" && g_ssid_envoye == "Maison",
			 "OK : connexion avec le texte choisi (« ba2C9w @ »)");
		g_connexion_rc = 1;
		attendre(400);
		app_tic();
		attendre(400);
		app_tic();
		verifier(app_ecran() == Ecran::WIFI_MDP, "échec : la page reste, message affiché");
		g_connexion_rc = 0;
		touche(PAVE_OK);
		attendre(400);
		app_tic();
		attendre(400);
		app_tic();
		verifier(app_ecran() == Ecran::WIFI && g_connexions == 2, "connecté : retour à la page Wi-Fi");
	}
	// Réseau enregistré dans la liste : connexion sans mot de passe.
	toucher(theme::W / 2, 136 + 22);
	attendre(400);
	app_tic();
	attendre(400);
	app_tic();
	toucher(theme::W / 2, 38 + 2 * 40 + 20);
	verifier(g_connexions == 3 && g_ssid_envoye == "Bureau" && g_mdp_envoye.empty(),
		 "réseau enregistré : connexion directe, sans mot de passe");
	attendre(400);
	app_tic();
	attendre(400);
	app_tic();
	verifier(app_ecran() == Ecran::WIFI, "connecté au réseau enregistré : retour à la page Wi-Fi");
	// Réseaux enregistrés : corbeille, confirmation, oubli.
	toucher(theme::W / 2, 188 + 22);
	attendre(400);
	app_tic();
	attendre(400);
	app_tic();
	verifier(app_ecran() == Ecran::WIFI_ENREGISTRES && wifi_enregistres().size() == 2, "réseaux enregistrés : 2 lus");
	{
		const int32_t w = theme::W - 2 * theme::MARGE;
		toucher(theme::MARGE + w - 24, 38 + 44 + 22); // corbeille de « Bureau »
		verifier(g_oublie.empty(), "corbeille : rien oublié avant confirmation");
		toucher(theme::MARGE + 40, 38 + 44 + 22); // ailleurs sur la ligne : annule
		toucher(theme::MARGE + w - 24, 38 + 44 + 22);
		toucher(theme::MARGE + w - 8 - 38, 38 + 44 + 22); // bouton Oublier
		attendre(400);
		app_tic();
		attendre(400);
		app_tic();
		verifier(g_oublie == "Bureau" && wifi_enregistres().size() == 1, "Oublier : « Bureau » retiré, liste relue");
	}
	glisser(60, 120, 220, 120);
	glisser(60, 120, 220, 120);
	glisser(60, 120, 220, 120);
	verifier(app_ecran() == Ecran::ACCUEIL, "glisser à droite jusqu'à l'accueil");
	// Accueil -> Appareils (carte du bas, ou icône en haut à droite) -> Associer.
	// Ligne KVM Remote de l'accueil (26/12) : en paysage, carte des
	// informations à y 90, lignes de 32 px ; la deuxième va de 122 à 154.
	const int32_t y_carte_bas = 138, y_premiere_ligne = 34 + 4 + 22;
	auto vers_associer = [&]() {
		toucher(135, y_carte_bas);
		toucher(135, y_premiere_ligne + static_cast<int32_t>(appareils().size()) * 44);
	};
	toucher(135, 106);
	verifier(app_ecran() == Ecran::WIFI, "ligne Adresse de l'accueil : Wi-Fi");
	toucher(30, 18);
	toucher(135, 170);
	verifier(app_ecran() == Ecran::DISTANCE, "ligne Tailscale de l'accueil : accès à distance");
	toucher(30, 18);
	toucher(135, y_carte_bas);
	verifier(app_ecran() == Ecran::APPAREILS, "ligne KVM Remote de l'accueil : Appareils");
	toucher(135, y_premiere_ligne);
	verifier(app_ecran() == Ecran::ASSOCIER, "Appareils : « Associer un appareil »");
	glisser(60, 120, 220, 120);
	glisser(60, 120, 220, 120);
	verifier(app_ecran() == Ecran::ACCUEIL, "Associer : glisser à droite revient jusqu'à l'accueil");
	toucher(theme::W - MARGE - 7, 16);
	verifier(app_ecran() == Ecran::APPAREILS, "icône d'appareil en haut à droite : Appareils");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::ACCUEIL, "Appareils : la flèche revient à l'accueil");
	// Scan réussi pendant que le QR est affiché : la page se referme seule et
	// l'accueil annonce l'appareil. La liste est relue une fois par seconde
	// (horloge réelle), d'où l'attente de 1,1 s.
	{
		const std::vector<Appareil> avant = appareils();
		toucher(135, y_carte_bas);
		toucher(135, y_premiere_ligne);
		verifier(app_ecran() == Ecran::ASSOCIER, "Associer : QR affiché");
		std::vector<Appareil> apres = avant;
		apres.push_back(Appareil { "261966fc0575f42e", "iPhone", "iphone",
					   static_cast<long long>(std::time(nullptr)), static_cast<long long>(std::time(nullptr)),
					   true });
		appareils_choisir(apres, static_cast<long long>(std::time(nullptr)));
		std::this_thread::sleep_for(std::chrono::milliseconds(1100));
		app_tic();
		attendre(200);
		verifier(app_ecran() == Ecran::ACCUEIL, "appareil associé pendant le QR : retour seul à l'accueil");
		appareils_choisir(avant, MAINTENANT_DEMO);
		annonce_associe(""); // l'annonce de 5 s ne doit pas couvrir les étapes suivantes
	}
	// Mise à jour disponible : notification à la reconstruction de l'accueil,
	// puis la pastille de la barre d'état.
	maj_disponible("0.3.1");
	glisser(220, 120, 60, 120);
	glisser(60, 120, 220, 120);
	verifier(app_ecran() == Ecran::ACCUEIL, "mise à jour annoncée : retour à l'accueil");
	toucher(135, 60);
	verifier(app_ecran() == Ecran::MAJ, "notification « Mise à jour disponible » : Mises à jour");
	toucher(30, 18);
	verifier(app_ecran() == Ecran::ACCUEIL, "Mises à jour : la flèche revient à l'accueil");
	verifier(!maj_a_annoncer(), "la notification ne revient pas pour la même version");
	toucher(80, 16);
	verifier(app_ecran() == Ecran::MAJ, "pastille « Mise à jour » de la barre d'état : Mises à jour");
	toucher(135, 220);
	verifier(app_ecran() == Ecran::MAJ, "Installer : on reste sur Mises à jour");
	toucher(135, 220);
	verifier(app_ecran() == Ecran::MAJ, "pendant l'installation, le bouton ne relance rien");
	toucher(30, 18);
	maj_disponible("");
	maj_etat_choisir(MajEtat::AUCUN);
	vers_associer();
	toucher(30, 18);
	toucher(30, 18);
	// 3 : l'ouverture de l'étape « appareil associé pendant le QR » compte aussi.
	verifier(app_ecran() == Ecran::ACCUEIL && g_appair_ouverts == 3 && g_appair_fermes == 3,
		 "Associer : un code par ouverture, effacé en sortant");
	// Code expiré : la page en tire un autre d'elle même.
	g_appair_duree = 2;
	vers_associer();
	app_tic();
	attendre(50);
	verifier(app_ecran() == Ecran::ASSOCIER && g_appair_ouverts == 5 && g_appair_fermes == 3,
		 "Associer : code expiré remplacé sans quitter la page");
	g_appair_duree = 120;
	toucher(30, 18);
	toucher(30, 18);
	// Oublier un appareil : fiche du premier, bouton rouge, retour à la liste.
	appareils_choisir(appareils_demo(true), MAINTENANT_DEMO);
	toucher(135, y_carte_bas);
	toucher(135, y_premiere_ligne);
	verifier(app_ecran() == Ecran::APPAREIL, "Appareils : une ligne ouvre la fiche");
	toucher(theme::W - MARGE - 60, theme::H - 28);
	verifier(app_ecran() == Ecran::APPAREILS && appareils().size() == 2 && appareils()[0].id == "a2",
		 "fiche : Oublier efface l'appareil et revient à la liste");
	toucher(30, 18);
	appareils_choisir({}, MAINTENANT_DEMO);
	verifier(app_ecran() == Ecran::ACCUEIL, "retour à l'accueil");
	reglages_choisir(Reglages { reglages().luminosite, 0 });
	lv_tick_inc(61000);
	app_tic();
	attendre(100);
	verifier(app_ecran() == Ecran::ACCUEIL && g_luminosite_appliquee == 20,
		 "61 s sans toucher : veille à 20 %, l'accueil reste affiché");
	toucher(135, 120);
	verifier(app_ecran() == Ecran::ACCUEIL && g_luminosite_appliquee == reglages().luminosite,
		 "toucher : réveil sur l'accueil, luminosité rétablie");
	toucher(135, y_carte_bas);
	glisser(60, 120, 220, 120);
	verifier(app_ecran() == Ecran::ACCUEIL, "après la veille, Appareils puis retour : pile propre");
	// Code du boîtier (Q8) : Réglages demande le code ; un code faux reste
	// sur la page, le bon ouvre Réglages.
	g_pin_test = "1234";
	glisser(220, 120, 60, 120);
	verifier(app_ecran() == Ecran::PIN, "code réglé : glisser vers Réglages demande le code");
	{
		const int32_t w = theme::W - 2 * MARGE, wk = (w - 12) / 3, yk = theme::H - 8 - 146;
		auto touche = [&](int chiffre) {
			const int i = chiffre == 0 ? 10 : chiffre - 1;
			toucher(MARGE + (i % 3) * (wk + 6) + wk / 2, yk + (i / 3) * 38 + 16);
		};
		for (int c : { 1, 1, 1, 1 })
			touche(c);
		verifier(app_ecran() == Ecran::PIN, "code faux : on reste sur le code");
		for (int c : { 1, 2, 3, 4 })
			touche(c);
		verifier(app_ecran() == Ecran::REGLAGES, "bon code : Réglages s'ouvre");
	}
	test_mode_public();
	g_pin_test.clear();
	lv_indev_delete(in);
}

} // namespace

int main(int argc, char **argv)
{
	const std::string dossier = argc > 1 ? argv[1] : ".";
	lv_init();
	// Un affichage par format : en mode FULL, le tampon garde le pas de ligne
	// de sa création, et changer seulement la résolution bloque le rendu
	// (mesuré : lv_display_refr_timer ne rendait plus la main en portrait).
	static std::vector<uint8_t> tampon(theme::W * theme::H * 2);
	auto creer_affichage = [&]() {
		lv_display_t *d = lv_display_create(theme::W, theme::H);
		lv_display_set_color_format(d, LV_COLOR_FORMAT_RGB565);
		lv_display_set_buffers(d, tampon.data(), nullptr, tampon.size(), LV_DISPLAY_RENDER_MODE_FULL);
		lv_display_set_flush_cb(d, flush);
		lv_display_set_default(d);
		return d;
	};
	lv_display_t *disp = creer_affichage();

	// Instant figé pour des rendus reproductibles : samedi 28 novembre 2026, 10:42.
	std::tm m {};
	m.tm_year = 2026 - 1900;
	m.tm_mon = 10;
	m.tm_mday = 28;
	m.tm_hour = 10;
	m.tm_min = 42;
	m.tm_isdst = -1;
	horloge_fixer(std::mktime(&m));

	// Chaque page dans chaque langue, avec quatre jeux de données.
	const char *codes[NB_LANGUES] = { "en", "fr", "es", "zh", "pt", "de", "ru", "uk", "ja" };
	const Donnees normales = { "macOS 27", "MacBook Pro", "192.168.1.42", "brew upgrade --cask obs", "Maison-5G", nullptr };
	const Donnees longues = {
		"macOS 27.2.1 Tahoe (26B131)",
		"Mac Studio de la salle de montage",
		"192.168.100.254",
		"brew upgrade --cask obs visual-studio-code",
		"Livebox-Fibre-Maison-Etage2-5GHz",  // 32 octets, le maximum 802.11
		"iPhone 17 Pro Max de Emmanuel",
	};
	// Ce que montre le boîtier au premier démarrage : réseau connu, aucun
	// ordinateur ni appareil associé, fonctions non branchées masquées.
	const Donnees boitier = { "", "", "192.168.1.42", "", "Maison-5G", "", false };
	// Boîtier sans réseau : IP et Wi-Fi inconnus.
	const Donnees hors_reseau = { "", "", "", "", "", "", false };
	struct Jeu {
		const char *prefixe;
		const Donnees *d;
		bool longues;
	};
	const Jeu jeux[4] = { { "", &normales, false }, { "longues_", &longues, true },
			      { "boitier_", &boitier, false }, { "hors_reseau_", &hors_reseau, false } };
	// Paysage (284 x 240) puis portrait (240 x 284, dossiers « p_ »).
	for (int f = 0; f < 2; ++f) {
	theme::format_choisir(f == 1);
	if (f == 1) {
		lv_display_delete(disp);
		disp = creer_affichage();
	}
	const char *pf = f == 1 ? "p_" : "";
	for (const Jeu &j : jeux) {
		g_longues = j.longues;
		donnees_choisir(*j.d);
		for (int l = 0; l < NB_LANGUES; ++l) {
			langue_choisir(static_cast<Langue>(l));
			std::printf("%s%s, données %s\n", pf, codes[l], j.prefixe[0] ? j.prefixe : "normales");
			const std::string d = dossier + "/" + pf + j.prefixe + codes[l];
			mkdir(d.c_str(), 0755);
			rendre(page_demarrage_demo, d, "00_demarrage");
			rendre(page_accueil, d, "1_accueil");
			rendre(page_accueil_appareil_en_ligne, d, "1_accueil_en_ligne");
			rendre(page_accueil_appareils_hors_ligne, d, "1_accueil_hors_ligne");
			rendre(page_accueil_maj_notif, d, "1_accueil_maj_notif");
			rendre(page_accueil_associe, d, "1_accueil_associe");
			rendre(page_accueil_alerte, d, "1_accueil_alerte");
			rendre(page_accueil_alerte_revenu, d, "1_accueil_alerte_revenu");
			rendre(page_accueil_alerte_app, d, "1_accueil_alerte_app");
			rendre(page_accueil_ia, d, "1_accueil_ia");
			rendre(page_public, d, "27_public");
			rendre(page_public_seul, d, "27_public_seul");
			rendre(page_public_horloge, d, "27_public_horloge");
			rendre(page_public_maj, d, "27_public_maj");
			rendre(page_public_alerte, d, "27_public_alerte");
			rendre(page_public_accord, d, "27_public_accord");
			rendre(page_prive, d, "28_prive");
			rendre(page_prive_horloge, d, "28_prive_horloge");
			rendre(page_prive_tableau_maj, d, "28_prive_tableau_maj");
			rendre(page_pin_saisie, d, "24_pin");
			rendre(page_pin_faux, d, "24_pin_faux");
			rendre(page_pin_attente, d, "24_pin_attente");
			rendre(page_accueil_hdmi, d, "1_accueil_hdmi");
			rendre(page_accueil_maj_pastille, d, "1_accueil_maj_pastille");
			rendre(page_appareils_liste, d, "18_appareils");
			rendre(page_appareils_vide, d, "18_appareils_vide");
			rendre(page_appareil_fiche, d, "19_appareil");
			rendre(page_agent, d, "2_agent");
			rendre(page_agent_accord, d, "2_agent_accord");
			rendre(page_associer, d, "3_associer");
			rendre(page_reglages, d, "4_reglages");
			rendre(page_wifi, d, "5_wifi");
			rendre(page_wifi_ap, d, "5_wifi_ap");
			rendre(page_wifi_ap_etape2, d, "5_wifi_ap_etape2");
			rendre(page_wifi_reseaux, d, "5_wifi_reseaux");
			rendre(page_wifi_enregistres, d, "5_wifi_enregistres");
			rendre(page_wifi_mdp_c0, d, "5_wifi_mdp");
			rendre(page_wifi_mdp_c1, d, "5_wifi_mdp_maj");
			rendre(page_wifi_mdp_c2, d, "5_wifi_mdp_chiffres");
			rendre(page_wifi_mdp_c3, d, "5_wifi_mdp_symboles");
			rendre(page_wifi_mdp_cnx, d, "5_wifi_mdp_connexion");
			rendre(page_wifi_mdp_echec, d, "5_wifi_mdp_echec");
			rendre(page_wifi_anthracite, d, "5_wifi_anthracite");
			rendre(page_ia_demo, d, "25_ia");
			rendre(page_ia_coupe, d, "25_ia_coupe");
			rendre(page_memoire_demo, d, "26_memoire");
			rendre(page_accueil_horloge, d, "1_accueil_horloge");
			rendre(page_ordinateur_demo, d, "20_ordinateur");
			rendre(page_ordinateur, d, "20_ordinateur_vide");
			rendre(page_usb_demo, d, "21_usb");
			rendre(page_ssh_demo, d, "22_ssh");
			rendre(page_distance_demo, d, "23_distance");
			rendre(page_distance, d, "23_distance_vide");
			rendre(page_distance_deux, d, "23_distance_deux");
			rendre(page_distance_netbird, d, "23_distance_netbird");
			rendre(page_accueil_netbird, d, "1_accueil_netbird");
			rendre(page_accueil_tableau, d, "1_accueil_tableau");
			rendre(page_ecran_themes, d, "10_ecran_themes");
			rendre(page_accueil_clair, d, "1_accueil_clair");
			rendre(page_accueil_cyberpunk, d, "1_accueil_cyberpunk");
			rendre(page_accueil_neon, d, "1_accueil_neon");
			rendre(page_plus, d, "7_plus");
			rendre(page_langue, d, "8_langue");
			rendre(page_langue_milieu, d, "8_langue_milieu");
			rendre(page_langue_fin, d, "8_langue_fin");
			rendre(page_maj_dispo, d, "9_mises_a_jour");
			rendre(page_maj_a_jour, d, "9_mises_a_jour_a_jour");
			rendre(page_maj_hors_ligne, d, "9_mises_a_jour_hors_ligne");
			rendre(page_maj_en_cours, d, "9_mises_a_jour_en_cours");
			rendre(page_maj_echec, d, "9_mises_a_jour_echec");
			rendre(page_maj_sans_verif, d, "9_mises_a_jour_sans_verif");
			rendre(page_ecran, d, "10_ecran");
			rendre(page_a_propos_demo, d, "11_a_propos");
			rendre(page_basculer, d, "12_basculer");
			rendre(page_reinitialiser, d, "13_reinitialiser");
			rendre(page_reinit_en_cours, d, "13_reinit_en_cours");
			rendre(page_reinit_echec, d, "13_reinit_echec");
			rendre(page_applis_liste, d, "16_applis");
			rendre(page_applis_vide, d, "16_applis_vide");
			rendre(page_appli_quitter, d, "17_appli_quitter");
			rendre(page_ecran_fuseau, d, "05_ecran_fuseau");
			rendre(page_ecran_fuseau_manuel, d, "05_ecran_fuseau_manuel");
			// L'étalonnage se fait toujours en paysage d'usine.
			if (!theme::portrait()) {
				rendre(page_calib_milieu, d, "14_calibrer");
				rendre(page_calib_point, d, "15_calib_verif");
			}
		}
	}
	}
	theme::format_choisir(false);
	lv_display_delete(disp);
	disp = creer_affichage();
	std::printf("navigation (données du boîtier, français)\n");
	donnees_choisir(boitier);
	test_navigation(dossier);
	std::printf("%d défaut(s)\n", g_defauts);
	return g_defauts == 0 ? 0 : 1;
}
