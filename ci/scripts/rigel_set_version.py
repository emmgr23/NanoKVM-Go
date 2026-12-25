#!/usr/bin/env python3
"""Rigel : donne au paquet la version de la release publiée (01/12).

Ajoute en tête des deux changelogs Debian (nanokvm-go et kvmcomm) une entrée
« X.Y.Z » : build.py et validate_version.py lisent la version là. Ne sert que
dans l'espace de travail de la CI, rien n'est commité.
Usage : python3 ci/scripts/rigel_set_version.py X.Y.Z
"""
from __future__ import annotations

import time
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
CHANGELOGS = {
    "nanokvm-go": ROOT / "debhelper/packages/nanokvm-go/debian/changelog",
    "kvmcomm": ROOT / "debhelper/packages/kvmcomm/debian/changelog",
}
# Les trois endroits qui affichent la version de Rigel (page web, écran,
# serveur) : réglés eux aussi, sinon la release 0.3.1 se dirait 0.3.0.
CONSTANTES = {
    ROOT / "web/src/lib/rigel-version.ts": re.compile(r"(RIGEL_VERSION = ')[0-9.]+(')"),
    ROOT / "rigel/src/pages.hpp": re.compile(r'(VERSION_RIGEL = ")[0-9.]+(")'),
    ROOT / "server/service/rigel/maj.go": re.compile(r'(const VersionRigel = ")[0-9.]+(")'),
}
VERSION = re.compile(r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")


def main() -> int:
    if len(sys.argv) != 2 or not VERSION.match(sys.argv[1]):
        print("usage: rigel_set_version.py X.Y.Z (sans « v », sans zéro en tête)", file=sys.stderr)
        return 2
    version = sys.argv[1]
    # Format Debian : RFC 2822 avec fuseau numérique (« +0000 »).
    date = time.strftime("%a, %d %b %Y %H:%M:%S +0000", time.gmtime())
    for package, path in CHANGELOGS.items():
        ancien = path.read_text(encoding="utf-8")
        entree = (
            f"{package} ({version}) unstable; urgency=medium\n\n"
            f"  * Rigel {version}.\n\n"
            f" -- emmgr23 <emmgr23@users.noreply.github.com>  {date}\n\n"
        )
        path.write_text(entree + ancien, encoding="utf-8")
        print(f"{path.relative_to(ROOT)} : {version}")
    for path, motif in CONSTANTES.items():
        texte = path.read_text(encoding="utf-8")
        neuf, n = motif.subn(lambda m: m.group(1) + version + m.group(2), texte)
        if n != 1:
            print(f"{path.relative_to(ROOT)} : constante introuvable", file=sys.stderr)
            return 1
        path.write_text(neuf, encoding="utf-8")
        print(f"{path.relative_to(ROOT)} : {version}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
