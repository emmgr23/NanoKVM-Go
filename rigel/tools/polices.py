"""Fabrique les polices LVGL de l'interface.

- Inter (OFL) : latin (ASCII, Latin-1, ponctuation générale dont l'apostrophe
  typographique ’ de l'ukrainien, tiret long — des valeurs inconnues) et
  cyrillique (russe, ukrainien).
- Repli chinois : Noto Sans SC (OFL), seulement les caractères de la colonne
  « zh » de i18n/strings.json, plus le nom « 日本語 » affiché par la page Langue.
- Repli japonais : Noto Sans JP (OFL), seulement les caractères de la colonne
  « ja », plus « 中文 ». Le japonais a sa propre police : un même kanji ne se
  dessine pas toujours comme le caractère chinois correspondant.

Deux familles sont produites : inter_<graisse>_<taille> (repli chinois) et
inter_ja_<graisse>_<taille> (repli japonais) ; theme.hpp choisit selon la langue.

Dépendances : lv_font_conv (npm), fonttools (pip), paquets npm @fontsource/inter,
@fontsource/noto-sans-sc et @fontsource/noto-sans-jp dépaquetés dans ASSETS
(dossiers inter/, sc/ et jp/).
Usage : python3 tools/polices.py <ASSETS>
        python3 tools/polices.py <ASSETS> --nettoyer   (nettoie seulement les fichiers existants)
"""
import collections, glob, json, os, subprocess, sys
from fontTools.ttLib import TTFont

ASSETS = sys.argv[1] if len(sys.argv) > 1 else "/home/claude/assets"
ICI = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SORTIE = os.path.join(ICI, "fonts")
LATIN = "0x20-0x7E,0xA0-0xFF,0x2014,0x2019,0x2026,0x2022,0x00B7"
CYRILLIQUE = "0x400-0x4FF"

# (graisse, taille, a besoin des replis CJK). 44 px ne sert qu'aux chiffres de l'heure.
POLICES = [(500, 11, True), (500, 12, True), (500, 13, True), (600, 13, True),
           (600, 15, True), (600, 18, True), (700, 22, True), (600, 44, False)]

textes = json.load(open(os.path.join(ICI, "i18n", "strings.json"), encoding="utf-8"))["textes"]


def cjk(colonne, en_plus=""):
    """Caractères hors latin et cyrillique d'une colonne de la table."""
    tout = "".join(v[colonne] for v in textes.values()) + en_plus
    return "".join(sorted({c for c in tout if ord(c) > 0x2FFF}))


ZH = cjk("zh", textes["NOM_DE_LA_LANGUE"]["ja"])
JA = cjk("ja", textes["NOM_DE_LA_LANGUE"]["zh"])


def morceaux(famille, poids, chars):
    """TTF des morceaux WOFF de @fontsource/<famille> qui contiennent `chars`.
    lv_font_conv ne lit pas ces WOFF (« Data error ») ; converti en TTF, il passe."""
    d = os.path.join(ASSETS, famille, "files")
    t = os.path.join(ASSETS, famille + "_ttf")
    os.makedirs(t, exist_ok=True)
    reste, par_fichier = set(chars), collections.OrderedDict()
    for f in sorted(glob.glob(f"{d}/noto-sans-{famille}-*-{poids}-normal.woff")):
        police = TTFont(f)
        cmap = police.getBestCmap()
        pris = "".join(c for c in sorted(reste) if ord(c) in cmap)
        if pris:
            reste -= set(pris)
            ttf = os.path.join(t, os.path.basename(f).replace(".woff", ".ttf"))
            if not os.path.exists(ttf):
                police.flavor = None
                police.save(ttf)
            par_fichier[ttf] = pris
    if reste:
        sys.exit(f"{famille} {poids} : caractères introuvables : {''.join(reste)}")
    return par_fichier


def conv(args):
    r = subprocess.run(["lv_font_conv", "--no-compress", "--bpp", "4", "--format", "lvgl",
                        "--lv-include", "lvgl.h"] + args, capture_output=True, text=True)
    if r.returncode:
        sys.exit(r.stderr)
    propre(args[args.index("-o") + 1])


def propre(chemin):
    """lv_font_conv finit ses fichiers par une ligne vide et laisse parfois des
    espaces en fin de ligne ; la CI de Sipeed (git diff-tree --check) les refuse.
    On garde exactement un retour à la ligne final."""
    lignes = [l.rstrip() for l in open(chemin, encoding="utf-8").read().splitlines()]
    while lignes and not lignes[-1]:
        lignes.pop()
    open(chemin, "w", encoding="utf-8").write("\n".join(lignes) + "\n")


def inter_args(poids, taille, nom):
    return ["--size", str(taille), "-o", f"{SORTIE}/{nom}.c", "--lv-font-name", nom,
            "--font", f"{ASSETS}/inter/files/inter-latin-{poids}-normal.woff", "-r", LATIN,
            "--font", f"{ASSETS}/inter/files/inter-cyrillic-{poids}-normal.woff", "-r", CYRILLIQUE]


print(len(ZH), "caractères chinois,", len(JA), "caractères japonais")
if len(sys.argv) > 2 and sys.argv[2] == "--nettoyer":
    # Nettoie les fichiers déjà générés, sans relancer lv_font_conv.
    for f in sorted(glob.glob(f"{SORTIE}/*.c")):
        propre(f)
    sys.exit(0)

for poids, taille, avec_cjk in POLICES:
    if not avec_cjk:
        conv(inter_args(poids, taille, f"inter_{poids}_{taille}"))
        continue
    for famille, chars, prefixe_repli, nom in (("sc", ZH, "cjk", f"inter_{poids}_{taille}"),
                                               ("jp", JA, "jp", f"inter_ja_{poids}_{taille}")):
        repli = f"{prefixe_repli}_{poids}_{taille}"
        cargs = ["--size", str(taille), "-o", f"{SORTIE}/{repli}.c", "--lv-font-name", repli]
        for f, s in morceaux(famille, poids, chars).items():
            cargs += ["--font", f, "--symbols", s]
        conv(cargs)
        conv(inter_args(poids, taille, nom) + ["--lv-fallback", repli])
        print(nom, "ok")
