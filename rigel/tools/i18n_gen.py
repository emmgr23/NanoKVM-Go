"""Génère src/i18n_table.inc depuis i18n/strings.json.

strings.json est le seul endroit où l'on écrit les traductions : lisible, en
UTF-8, une entrée par texte et une valeur par langue. Ce script vérifie que
chaque clé de l'énumération T (src/i18n.hpp) a une valeur non vide dans chaque
langue, dans l'ordre de l'énumération, puis écrit la table en octets échappés
(\\xNN) pour que le source C++ ne dépende pas de l'encodage de l'éditeur.

Usage : python3 tools/i18n_gen.py
"""
import json, os, re, sys

ICI = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
data = json.load(open(os.path.join(ICI, "i18n", "strings.json"), encoding="utf-8"))
langues = data["langues"]
textes = data["textes"]

entete = open(os.path.join(ICI, "src", "i18n.hpp"), encoding="utf-8").read()
bloc = re.search(r"enum class T \{(.*?)NB_TEXTES", entete, re.S).group(1)
cles = [k.strip() for k in re.sub(r"//[^\n]*", "", bloc).split(",") if k.strip()]
ordre_langues = re.search(r"enum class Langue \{(.*?)\}", entete, re.S).group(1)
ordre_langues = [x.strip().lower() for x in ordre_langues.split(",") if x.strip()]

erreurs = []
if ordre_langues != langues:
    erreurs.append(f"ordre des langues : hpp {ordre_langues} contre json {langues}")
for k in cles:
    if k not in textes:
        erreurs.append(f"clé absente du json : {k}")
        continue
    for lg in langues:
        if not textes[k].get(lg, "").strip():
            erreurs.append(f"vide : {k} / {lg}")
for k in textes:
    if k not in cles:
        erreurs.append(f"clé du json inconnue du code : {k}")
if erreurs:
    sys.exit("\n".join(erreurs))


def c_echappe(s):
    sortie = ""
    for octet in s.encode("utf-8"):
        if octet == 0x0A:
            sortie += "\\n"
        elif octet in (0x22, 0x5C):
            sortie += "\\" + chr(octet)
        elif 0x20 <= octet < 0x7F:
            sortie += chr(octet)
        else:
            sortie += f"\\x{octet:02X}"
    # Un \xNN suivi d'un chiffre hexadécimal serait lu comme un seul nombre :
    # on coupe la chaîne à cet endroit (« \xC3" "a » est concaténé par le compilateur).
    return re.sub(r'(\\x[0-9A-F]{2})(?=[0-9A-Fa-f])', r'\1" "', sortie)


lignes = ["// Généré par tools/i18n_gen.py depuis i18n/strings.json. Ne pas modifier à la main.",
          f"// Colonnes : {', '.join(langues)}."]
for k in cles:
    vals = ", ".join(f'"{c_echappe(textes[k][lg])}"' for lg in langues)
    lignes.append(f"\t{{ {{ {vals} }} }}, // {k}")
open(os.path.join(ICI, "src", "i18n_table.inc"), "w", encoding="utf-8").write("\n".join(lignes) + "\n")
print(f"{len(cles)} textes x {len(langues)} langues")
