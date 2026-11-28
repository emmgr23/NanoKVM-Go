"""Planche contact d'un dossier de rendus : une ligne par langue, une colonne par page.
Usage : python3 tools/planche.py <dossier_rendus> <sortie.png> [prefixe] [pages...]"""
import sys, os
from PIL import Image, ImageDraw
racine, sortie = sys.argv[1], sys.argv[2]
prefixe = sys.argv[3] if len(sys.argv) > 3 else ""
pages = sys.argv[4:] or ["1_accueil", "2_agent", "3_associer", "4_reglages", "5_wifi", "6_veille",
                         "7_plus", "8_langue", "8_langue_milieu", "8_langue_fin", "9_mises_a_jour"]
langues = ["en", "fr", "es", "pt", "de", "ru", "uk", "ja", "zh"]
W, H, G = 270, 240, 8  # taille de l'écran, 8 px entre les vignettes
img = Image.new("RGB", (40 + len(pages) * (W + G), len(langues) * (H + G)), (235, 235, 235))
d = ImageDraw.Draw(img)
for r, lg in enumerate(langues):
    d.text((8, r * (H + G) + H // 2), lg, fill=(0, 0, 0))
    for c, p in enumerate(pages):
        f = os.path.join(racine, prefixe + lg, p + ".png")
        if os.path.exists(f):
            img.paste(Image.open(f), (40 + c * (W + G), r * (H + G)))
img.save(sortie)
