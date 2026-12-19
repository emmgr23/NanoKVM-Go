"""Logo Orion pour l'écran du boîtier : anneau de la ceinture et mot ORION.

Le mot est le dessin d'Emm (Sketch, 18/12, assets/orion_mot_emm.png), bleu
sur noir : l'opacité vient du canal bleu. L'anneau reprend la piste B du
canevas « Logo Orion » (cercle r 78, trait 9, trois étoiles r 9 sur 200).
Sortie : deux images LVGL A8, recolorées en bleu par le style.
"""
import io, cairosvg
from PIL import Image
import numpy as np

ICI = __file__.rsplit("/tools/", 1)[0]
# 64 px : l'anneau occupe un quart de la hauteur de l'écran (240 px).
ANNEAU = 64
# 150 px de large : le mot tient avec 67 px de marge de chaque côté (284 px).
MOT = 150

svg = """<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200">
<circle cx="100" cy="100" r="78" fill="none" stroke="#fff" stroke-width="10"/>
<path d="M44 128 L156 72" stroke="#fff" stroke-width="3" opacity="0.45" stroke-linecap="round"/>
<circle cx="70" cy="115" r="10" fill="#fff"/><circle cx="100" cy="100" r="10" fill="#fff"/>
<circle cx="130" cy="85" r="10" fill="#fff"/></svg>"""
anneau = Image.open(io.BytesIO(cairosvg.svg2png(bytestring=svg.encode(), output_width=ANNEAU, output_height=ANNEAU))).getchannel("A")

a = np.asarray(Image.open(f"{ICI}/assets/orion_mot_emm.png").convert("RGB")).astype(np.float32)
alpha = np.clip(a[..., 2] / 255.0, 0, 1)  # bleu #038AFF : canal bleu à 255
ys, xs = np.where(alpha > 0.05)
alpha = alpha[ys.min():ys.max() + 1, xs.min():xs.max() + 1]
img = Image.fromarray((alpha * 255).astype(np.uint8))
h = round(img.height * MOT / img.width)
mot = img.resize((MOT, h), Image.LANCZOS)

c = ['/* Logo Orion : anneau (canevas « Logo Orion », piste B) et mot ORION', ' * dessiné par Emm. Généré par tools/orion_logo.py. */', '#include "orion_logo.h"']
hh = ['#pragma once', '#include "lvgl.h"', '#ifdef __cplusplus', 'extern "C" {', '#endif']
for nom, im in (("orion_anneau", anneau), ("orion_mot", mot)):
    d = im.tobytes()
    c.append(f"static const uint8_t {nom}_map[] = {{{','.join(str(b) for b in d)}}};")
    c.append(f"const lv_image_dsc_t {nom} = {{ .header = {{ .magic = LV_IMAGE_HEADER_MAGIC, .cf = LV_COLOR_FORMAT_A8, .flags = 0, .w = {im.width}, .h = {im.height}, .stride = {im.width} }}, .data_size = {len(d)}, .data = {nom}_map }};")
    hh.append(f"extern const lv_image_dsc_t {nom};")
    print(nom, im.size)
hh += ['#ifdef __cplusplus', '}', '#endif']
open(f"{ICI}/icons/orion_logo.c", "w").write("\n".join(c) + "\n")
open(f"{ICI}/icons/orion_logo.h", "w").write("\n".join(hh) + "\n")

# Marque « KVM RIGEL » de la page web (web/src/components/kvm-wordmark.tsx,
# mêmes tracés), aux couleurs du thème cyberpunk qu'Emm utilise : face
# #f5ff3d, ombre #ff2a6d décalée de 3 et 2, rayures #02020a. Image ARGB8888
# (trois couleurs : elle ne peut pas être recolorée comme les A8).
LETTRES = ('M0 0H10V15L22 0H34L19 19L35 40H23L10 23V40H0Z'
           'M37 0H48L56 25L64 0H75L61 40H51Z'
           'M78 0H90L98 17L106 0H118V40H108V17L101 31H95L88 17V40H78Z')
RIGEL = ('M0 0H25L33 8V18L27 23L33 40H21L16 25H10V40H0Z M10 9V16H21L22 15V10L21 9Z'
         'M36 0H46V40H36Z'
         'M57 0H81V10H61L59 12V28L61 30H71V25H66V17H81V40H57L49 32V8Z'
         'M84 0H112V9H94V16H108V24H94V31H112V40H84Z'
         'M115 0H125V31H141V40H115Z')
def calque(c, ombre):
    t1 = ' transform="translate(3 2)"' if ombre else ''
    t2 = ' transform="translate(5 3.3)"' if ombre else ''
    return (f'<path d="{LETTRES}" fill="{c}"{t1}/>'
            f'<g transform="translate(128 16) scale(0.6)"><path d="{RIGEL}" fill-rule="evenodd" fill="{c}"{t2}/></g>')
rayures = ''.join(f'<rect x="-6" y="{y}" width="234" height="0.9" fill="#02020a" opacity="0.55"/>' for y in (6, 14, 22, 33))
svg_rigel = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="-4 0 224 44">'
             f'<defs><clipPath id="l"><path d="{LETTRES}"/><path d="{RIGEL}" clip-rule="evenodd" transform="translate(128 16) scale(0.6)"/></clipPath></defs>'
             f'<g transform="skewX(-12) translate(8 0)"><g opacity="0.85">{calque("#ff2a6d", True)}</g>{calque("#f5ff3d", False)}'
             f'<g clip-path="url(#l)">{rayures}</g></g></svg>')
# 176 px de large : 62 % de l'écran, à peu près la largeur du mot ORION (150)
# plus l'inclinaison.
RW = 176
im = Image.open(io.BytesIO(cairosvg.svg2png(bytestring=svg_rigel.encode(), output_width=RW))).convert("RGBA")
r, g, b, al = im.split()
d = Image.merge("RGBA", (b, g, r, al)).tobytes()  # ARGB8888 de LVGL : B, G, R, A en mémoire
c.append(f"static const uint8_t rigel_mot_map[] = {{{','.join(str(x) for x in d)}}};")
c.append(f"const lv_image_dsc_t rigel_mot = {{ .header = {{ .magic = LV_IMAGE_HEADER_MAGIC, .cf = LV_COLOR_FORMAT_ARGB8888, .flags = 0, .w = {im.width}, .h = {im.height}, .stride = {im.width * 4} }}, .data_size = {len(d)}, .data = rigel_mot_map }};")
hh.insert(-3, "extern const lv_image_dsc_t rigel_mot;")
print("rigel_mot", im.size)
open(f"{ICI}/icons/orion_logo.c", "w").write("\n".join(c) + "\n")
open(f"{ICI}/icons/orion_logo.h", "w").write("\n".join(hh) + "\n")
