"""Convertit des icônes Lucide (SVG, ISC) en images LVGL 9 au format A8.

A8 : un octet d'opacité par pixel ; la couleur vient du style (recolor),
donc une seule image sert pour toutes les teintes de l'interface.
"""
import io, re, sys, cairosvg
from PIL import Image

SRC = "/home/claude/assets/lucide/icons"
# (nom Lucide, nom C, taille en px, épaisseur du trait sur la grille 24)
# Trait 2.0 à 22 px donne ~1,8 px à l'écran : lisible à 203 ppi sans paraître gras.
ICONES = [
    ("wifi", "wifi", 22, 2.0), ("usb", "usb", 22, 2.0), ("square-terminal", "terminal", 22, 2.0),
    ("sparkles", "sparkles", 22, 2.0), ("history", "history", 22, 2.0), ("sun", "sun", 22, 2.0),
    ("globe", "globe", 22, 2.0), ("layout-grid", "grid", 22, 2.0), ("ellipsis", "more", 22, 2.0),
    ("chevron-left", "back", 18, 2.25), ("chevron-right", "next", 16, 2.25),
    ("wifi", "wifi_s", 14, 2.25), ("cable", "cable_s", 14, 2.25), ("smartphone", "phone_s", 14, 2.25),
    ("lock", "lock_s", 14, 2.25), ("monitor", "monitor", 18, 2.0), ("sparkles", "sparkles_s", 16, 2.0),
    ("shield-check", "shield_s", 14, 2.25), ("qr-code", "qr", 22, 2.0), ("keyboard", "keyboard_s", 14, 2.25),
    ("mouse-pointer-2", "mouse_s", 14, 2.25), ("check", "check", 18, 2.5), ("x", "x", 18, 2.5),
    ("power", "power", 22, 2.0), ("hand", "hand", 22, 2.0), ("signal", "signal_s", 14, 2.25),
    ("download", "download", 18, 2.25), ("download", "download_s", 12, 2.5), ("globe", "globe_s", 16, 2.0), ("monitor", "monitor_s", 16, 2.0), ("languages", "languages_s", 16, 2.0), ("info", "info_s", 16, 2.0),
    ("refresh-cw", "refresh_s", 16, 2.0), ("rotate-ccw", "reset_s", 16, 2.0), ("crosshair", "cible_s", 16, 2.0), ("layout-grid", "grid_s", 16, 2.0),
    # Page Appareils (30/11) : type d'appareil, ajout, oubli.
    ("smartphone", "phone_m", 16, 2.0), ("tablet", "tablet_s", 16, 2.0), ("laptop", "laptop_s", 16, 2.0),
    ("plus", "plus_s", 16, 2.25), ("trash-2", "trash_s", 16, 2.0),
    # Alertes du boîtier (02/12) : même taille que la coche de l'annonce.
    ("triangle-alert", "alerte", 18, 2.5),
    # Effacement d'un chiffre du code du boîtier (Q8).
    ("delete", "effacer", 18, 2.25),
]

def rendu(nom, taille, trait):
    svg = open(f"{SRC}/{nom}.svg").read()
    svg = re.sub(r'stroke-width="[^"]*"', f'stroke-width="{trait}"', svg)
    svg = svg.replace('stroke="currentColor"', 'stroke="#ffffff"')
    png = cairosvg.svg2png(bytestring=svg.encode(), output_width=taille, output_height=taille)
    return Image.open(io.BytesIO(png)).convert("RGBA").getchannel("A")

h = ['#pragma once', '#include "lvgl.h"', '#ifdef __cplusplus', 'extern "C" {', '#endif']
c = ['/* Icônes Lucide (ISC, https://lucide.dev), converties par tools/icons.py. */', '#include "icons.h"']
for nom, cnom, t, tr in ICONES:
    a = rendu(nom, t, tr)
    data = a.tobytes()
    octets = ",".join(str(b) for b in data)
    c.append(f"static const uint8_t ic_{cnom}_map[] = {{{octets}}};")
    c.append(f"const lv_image_dsc_t ic_{cnom} = {{ .header = {{ .magic = LV_IMAGE_HEADER_MAGIC, .cf = LV_COLOR_FORMAT_A8, .flags = 0, .w = {t}, .h = {t}, .stride = {t} }}, .data_size = {len(data)}, .data = ic_{cnom}_map }};")
    h.append(f"extern const lv_image_dsc_t ic_{cnom};")
h += ['#ifdef __cplusplus', '}', '#endif']
open("/home/claude/ui2/icons/icons.c", "w").write("\n".join(c) + "\n")
open("/home/claude/ui2/icons/icons.h", "w").write("\n".join(h) + "\n")
print(len(ICONES), "icônes")
