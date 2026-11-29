"""Captures de la documentation, à partir d'un dossier de rendus de ui2_rendu.

Produit dans <sortie> :
  guide/<page>.png          une page en anglais, x2 (ce que montre le boîtier, puis les pages de démo)
  navigation.png            le parcours du test de navigation, une vignette légendée par geste
  home-9-languages.png      l'accueil dans les neuf langues
  <langue>.png              les neuf pages principales dans chaque langue (planche 3 x 3)
  long-data.png             trois pages avec les données les plus longues
  language-list.png         la liste des langues en haut, au milieu, en bas
Usage : python3 tools/captures.py <rendus> <sortie> <police TTF pour les légendes>
"""
import glob, os, sys
from PIL import Image, ImageDraw, ImageFont

R, O, POLICE = sys.argv[1], sys.argv[2], sys.argv[3]
os.makedirs(f"{O}/guide", exist_ok=True)
FOND, G = (58, 58, 58), 9  # gris des planches, 9 px entre les vignettes


def grille(fichiers, cols, sortie):
    ims = [Image.open(f) for f in fichiers]
    w, h = ims[0].size
    rows = (len(ims) + cols - 1) // cols
    p = Image.new("RGB", (cols * w + (cols + 1) * G, rows * h + (rows + 1) * G), FOND)
    for k, im in enumerate(ims):
        p.paste(im, (G + (k % cols) * (w + G), G + (k // cols) * (h + G)))
    p.save(sortie)


BOITIER = {"home": "1_accueil", "pair": "3_associer", "settings": "4_reglages", "wifi": "5_wifi",
           "standby": "6_veille", "more": "7_plus", "language": "8_langue", "display": "10_ecran",
           "about": "11_a_propos", "switch": "12_basculer",
           "reset": "13_reinitialiser", "resetting": "13_reinit_en_cours",
           "calibrate": "14_calibrer", "calibrate-check": "15_calib_verif"}
DEMO = {"home-connected": "1_accueil", "ai-approval": "2_agent", "updates": "9_mises_a_jour",
        "standby-connected": "6_veille", "wifi-design": "5_wifi", "more-design": "7_plus",
        "settings-design": "4_reglages"}
for nom, p in BOITIER.items():
    Image.open(f"{R}/boitier_en/{p}@2x.png").save(f"{O}/guide/{nom}.png")
for nom, p in DEMO.items():
    Image.open(f"{R}/en/{p}@2x.png").save(f"{O}/guide/{nom}.png")
Image.open(f"{R}/hors_reseau_en/1_accueil@2x.png").save(f"{O}/guide/home-offline.png")
# Portrait (240 x 284) : quelques pages du boîtier.
for nom, p in {"settings-portrait": "4_reglages", "display-portrait": "10_ecran", "pair-portrait": "3_associer"}.items():
    Image.open(f"{R}/p_boitier_en/{p}@2x.png").save(f"{O}/guide/{nom}.png")

# Une légende par étape du test de navigation de main.cpp (37 étapes).
LEGENDES = {1: "Start: Home", 2: "Swipe left: Pair", 3: "Swipe left: Settings", 4: "At the edge: stays",
            5: "Tap More", 6: "Tap Language", 7: "Tap English", 8: "Scroll: stops on a row",
            9: "Tap a row: check visible", 10: "Scroll up, tap English", 11: "Tap back",
            12: "Tap Sipeed interface", 13: "Tap Cancel", 14: "Tap Switch", 15: "Back, tap Reset",
            16: "Tap Cancel", 17: "Tap Reset (red)", 18: "Tap again: once only", 19: "Back, swipe right",
            20: "Tap Display", 21: "Tap 5 min", 22: "Tap 25 %", 23: "Tap 100 %", 24: "Scroll up",
            25: "Tap 90°: portrait", 26: "Tap 0°: landscape", 27: "Tap Calibrate touch", 28: "Tap Cancel",
            29: "Open it again", 30: "27 taps on the crosses", 31: "Check: red dot", 32: "Tap Save",
            33: "Tap Wi-Fi", 34: "Swipe right to Home", 35: "Tap the card: Pair", 36: "1 min idle: standby",
            37: "Tap: wake up"}
f_leg = ImageFont.truetype(POLICE, 18)
etapes = sorted(glob.glob(f"{R}/navigation/*@2x.png"))
cols, w, h, lh = 6, 270, 240, 34  # vignettes à la taille réelle, 34 px de légende
rows = (len(etapes) + cols - 1) // cols
im = Image.new("RGB", (cols * w + (cols + 1) * G, rows * (h + lh) + (rows + 1) * G), FOND)
d = ImageDraw.Draw(im)
for k, f in enumerate(etapes):
    n = int(os.path.basename(f)[:2])
    x, y = G + (k % cols) * (w + G), G + (k // cols) * (h + lh + G)
    im.paste(Image.open(f).resize((w, h), Image.LANCZOS), (x, y))
    d.text((x + 4, y + h + 7), f"{n}. {LEGENDES.get(n, '')}", font=f_leg, fill=(235, 235, 235))
im.save(f"{O}/navigation.png")

LANGUES = ["en", "fr", "es", "pt", "de", "ru", "uk", "ja", "zh"]
grille([f"{R}/boitier_{l}/1_accueil@2x.png" for l in LANGUES], 3, f"{O}/home-9-languages.png")
PAGES = ["1_accueil", "2_agent", "3_associer", "4_reglages", "5_wifi", "6_veille", "7_plus", "8_langue",
         "9_mises_a_jour"]
for l in LANGUES:
    grille([f"{R}/{l}/{p}@2x.png" for p in PAGES], 3, f"{O}/{l}.png")
grille([f"{R}/longues_{l}/{p}@2x.png" for l, p in [("en", "1_accueil"), ("ru", "2_agent"), ("de", "5_wifi")]], 3,
       f"{O}/long-data.png")
grille([f"{R}/en/{p}@2x.png" for p in ["8_langue", "8_langue_milieu", "8_langue_fin"]], 3, f"{O}/language-list.png")
print("captures dans", O)
