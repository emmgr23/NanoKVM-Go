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
// Rayon des cartes : 16 px, proche de l'arrondi du boîtier sans l'imiter.
constexpr int32_t RAYON = 16;
// Rayon des tuiles et boutons : 12 px.
constexpr int32_t RAYON_PETIT = 12;

// Couleurs. Fond noir pur : l'écran LCD n'a pas de noir profond, mais un
// gris de fond dégrade le contraste des textes secondaires.
inline lv_color_t fond() { return lv_color_hex(0x000000); }
inline lv_color_t surface() { return lv_color_hex(0x121214); }
inline lv_color_t surface2() { return lv_color_hex(0x1C1C1F); }
inline lv_color_t filet() { return lv_color_hex(0x2A2A2E); }
inline lv_color_t texte() { return lv_color_hex(0xF4F4F6); }
inline lv_color_t texte2() { return lv_color_hex(0x9A9AA3); }
inline lv_color_t texte3() { return lv_color_hex(0x5E5E66); }
// Une seule couleur d'état par sens : vert prêt, ambre attente, rouge alerte.
inline lv_color_t vert() { return lv_color_hex(0x3DD68C); }
inline lv_color_t ambre() { return lv_color_hex(0xF2B544); }
inline lv_color_t rouge() { return lv_color_hex(0xF2555A); }
// Accent de sélection, utilisé avec parcimonie.
inline lv_color_t accent() { return lv_color_hex(0x7C8CFF); }

} // namespace theme
