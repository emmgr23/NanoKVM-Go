// theme.hpp
// Système visuel de la nouvelle interface tactile du NanoKVM Go+.
//
// Écran : ST7789P3, 270 x 240 points visibles (284 x 240 physiques, 14 colonnes
// mortes à gauche, README de kvm_ui), environ 203 ppi pour 1,83 pouce.
// À cette densité, 11 px est le plus petit texte lisible à bout de bras ;
// tout le reste est calé sur une grille de 4 px.
#pragma once
#include "lvgl.h"
#include "i18n.hpp"

extern "C" {
LV_FONT_DECLARE(inter_500_11)
LV_FONT_DECLARE(inter_ja_500_11)
LV_FONT_DECLARE(inter_500_12)
LV_FONT_DECLARE(inter_ja_500_12)
LV_FONT_DECLARE(inter_500_13)
LV_FONT_DECLARE(inter_ja_500_13)
LV_FONT_DECLARE(inter_600_13)
LV_FONT_DECLARE(inter_ja_600_13)
LV_FONT_DECLARE(inter_600_15)
LV_FONT_DECLARE(inter_ja_600_15)
LV_FONT_DECLARE(inter_600_18)
LV_FONT_DECLARE(inter_ja_600_18)
LV_FONT_DECLARE(inter_700_22)
LV_FONT_DECLARE(inter_ja_700_22)
LV_FONT_DECLARE(inter_600_44)
LV_FONT_DECLARE(mono_500_12)
}

namespace theme {

// Polices selon la langue : en japonais, la famille dont le repli est Noto Sans JP
// (un kanji ne se dessine pas toujours comme le caractère chinois) ; sinon le repli
// chinois Noto Sans SC.
inline const lv_font_t *F_500_11() { return langue_actuelle() == Langue::JA ? &inter_ja_500_11 : &inter_500_11; }
inline const lv_font_t *F_500_12() { return langue_actuelle() == Langue::JA ? &inter_ja_500_12 : &inter_500_12; }
inline const lv_font_t *F_500_13() { return langue_actuelle() == Langue::JA ? &inter_ja_500_13 : &inter_500_13; }
inline const lv_font_t *F_600_13() { return langue_actuelle() == Langue::JA ? &inter_ja_600_13 : &inter_600_13; }
inline const lv_font_t *F_600_15() { return langue_actuelle() == Langue::JA ? &inter_ja_600_15 : &inter_600_15; }
inline const lv_font_t *F_600_18() { return langue_actuelle() == Langue::JA ? &inter_ja_600_18 : &inter_600_18; }
inline const lv_font_t *F_700_22() { return langue_actuelle() == Langue::JA ? &inter_ja_700_22 : &inter_700_22; }


// Taille logique de l'écran : toute la dalle, 284 x 240 en paysage et
// 240 x 284 en portrait. Sipeed n'utilise que 270 x 240 (« the left 14
// physical pixels are a dead area », README de kvm_ui) ; la mire du 29/11 sur
// le Go+ d'Emm montre les 284 lignes allumées et visibles. Variables : la
// page Écran change l'orientation à chaud.
inline int32_t W = 284;
inline int32_t H = 240;
inline bool portrait() { return W < H; }
inline void format_choisir(bool en_portrait)
{
	W = en_portrait ? 240 : 284;
	H = en_portrait ? 284 : 240;
}

// Marge extérieure : 12 px, trois pas de grille, assez pour que le
// bord arrondi de la vitre ne mange pas les contenus.
constexpr int32_t MARGE = 12;
// Coins du haut (photo d'Emm du 03/12) : la vitre est un rectangle aux coins
// très arrondis, qui rentre d'environ 20 px à la hauteur de l'heure (y 13) et
// encore de 16 px à y 16 (mesure sur la photo, 1 px d'écran pour 3,8 px de
// photo). Avec 12 px, l'heure et l'icône de droite tombaient sur la courbe.
// La barre d'état se décale de 10 px vers l'intérieur et de 3 px vers le bas :
// 14 px d'écart à la courbe à gauche, 11 px à droite.
constexpr int32_t MARGE_ETAT = MARGE + 10;
constexpr int32_t Y_ETAT = 3;
// Bouton retour des sous-pages : 6 px de plus vers l'intérieur pour que son
// rond de 30 px ne touche plus la courbe du coin (même mesure).
constexpr int32_t X_RETOUR = MARGE + 2;
// Rayon des cartes : 16 px, proche de l'arrondi du boîtier sans l'imiter.
constexpr int32_t RAYON = 16;
// Rayon des tuiles et boutons : 12 px.
constexpr int32_t RAYON_PETIT = 12;

// Couleurs : quatre thèmes, les mêmes que la page web du boîtier (demande
// d'Emm le 01/12). Sombre : fond noir pur, l'écran LCD n'a pas de noir
// profond, mais un gris de fond dégrade le contraste des textes secondaires.
// Cyberpunk et Néon gardent les couleurs de la page web (themes.css) :
// jaune #F5FF3D et rose #FF2A6D, cyan #00E5F0 et jaune #F2E600.
struct Palette {
	uint32_t fond, surface, surface2, filet, texte, texte2, texte3, vert, ambre, rouge, accent, sur_accent;
	// Titres (heure de la veille, nom de l'ordinateur, en-têtes) et choix
	// sélectionné : la couleur qui reconnaît le thème d'un coup d'œil.
	uint32_t titre, choisi, sur_choisi;
};
enum class Theme { SOMBRE, ANTHRACITE, CYBERPUNK, NEON };
constexpr int NB_THEMES = 4;
inline constexpr Palette PALETTES[NB_THEMES] = {
	// Sombre
	{ 0x000000, 0x121214, 0x1C1C1F, 0x2A2A2E, 0xF4F4F6, 0x9A9AA3, 0x5E5E66, 0x3DD68C, 0xF2B544, 0xF2555A, 0x7C8CFF,
	  0xFFFFFF, 0xF4F4F6, 0xF4F4F6, 0x000000 },
	// Anthracite (03/12, à la place du thème clair : Emm trouvait le fond
	// blanc bizarre sur l'écran posé à côté de soi). Fond #26282D, gris
	// anthracite plus clair que le noir du thème Sombre ; cartes #32353B.
	// Contrastes mesurés (WCAG AA à 4,5) : texte #F2F2F4 sur le fond 13,2:1,
	// texte secondaire #B4B7BF sur les cartes 6,1:1, accent #8C9BFF sur le
	// fond 5,8:1 et texte #15161A sur l'accent 7,1:1.
	{ 0x26282D, 0x32353B, 0x3C3F46, 0x4A4E56, 0xF2F2F4, 0xB4B7BF, 0x8A8E97, 0x3DD68C, 0xF2B544, 0xF2555A, 0x8C9BFF,
	  0x15161A, 0xF2F2F4, 0xF2F2F4, 0x26282D },
	// Cyberpunk : accent jaune, texte noir dessus (le blanc sur jaune ne se lit pas).
	{ 0x07070A, 0x13131A, 0x1D1D27, 0x2D2D3B, 0xF4F4F6, 0xA6A6B8, 0x62627A, 0x3DD68C, 0xF5FF3D, 0xFF2A6D, 0xF5FF3D,
	  0x07070A, 0xF5FF3D, 0xF5FF3D, 0x07070A },
	// Néon : accent cyan, texte noir dessus.
	{ 0x04090C, 0x0D161B, 0x162228, 0x22323A, 0xEAFBFC, 0x8FB3BA, 0x4F6E75, 0x3DD68C, 0xF2E600, 0xFF4D6D, 0x00E5F0,
	  0x04090C, 0x00E5F0, 0x00E5F0, 0x04090C },
};
// Cyberpunk par défaut, demande d'Emm le 02/12 (Reglages::theme = 2).
inline Theme g_theme = Theme::CYBERPUNK;
inline void theme_choisir(int t) { g_theme = static_cast<Theme>(t >= 0 && t < NB_THEMES ? t : 0); }
inline const Palette &palette() { return PALETTES[static_cast<int>(g_theme)]; }

inline lv_color_t fond() { return lv_color_hex(palette().fond); }
inline lv_color_t surface() { return lv_color_hex(palette().surface); }
inline lv_color_t surface2() { return lv_color_hex(palette().surface2); }
inline lv_color_t filet() { return lv_color_hex(palette().filet); }
inline lv_color_t texte() { return lv_color_hex(palette().texte); }
inline lv_color_t texte2() { return lv_color_hex(palette().texte2); }
inline lv_color_t texte3() { return lv_color_hex(palette().texte3); }
// Une seule couleur d'état par sens : vert prêt, ambre attente, rouge alerte.
inline lv_color_t vert() { return lv_color_hex(palette().vert); }
inline lv_color_t ambre() { return lv_color_hex(palette().ambre); }
inline lv_color_t rouge() { return lv_color_hex(palette().rouge); }
// Accent de sélection, utilisé avec parcimonie ; sur_accent : texte posé dessus.
inline lv_color_t accent() { return lv_color_hex(palette().accent); }
inline lv_color_t sur_accent() { return lv_color_hex(palette().sur_accent); }
inline lv_color_t titre() { return lv_color_hex(palette().titre); }
inline lv_color_t choisi() { return lv_color_hex(palette().choisi); }
inline lv_color_t sur_choisi() { return lv_color_hex(palette().sur_choisi); }

} // namespace theme
