#!/bin/sh
# Tests du journal de Rigel (src/journal.cpp), compilé pour la machine hôte.
ICI=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
echoue=0
verifier() { if [ "$1" = 0 ]; then echo "ok    $2"; else echo "ÉCHEC $2"; echoue=1; fi; }
cat > "$T/t.cpp" <<'C'
#include "journal.hpp"
#include <cstdio>
#include <cstring>
#include <string>
int main(int, char **v)
{
	const std::string d = v[1];
	// 8 vieux jours : il doit en rester 5 + aujourd'hui.
	for (int j = 1; j <= 8; ++j) {
		char n[64];
		std::snprintf(n, sizeof n, "%s/2026-10-%02d.jsonl", d.c_str(), j);
		std::FILE *f = std::fopen(n, "w");
		std::fputs("{}\n", f);
		std::fclose(f);
	}
	journal_ouvrir(d.c_str());
	journal(Niveau::INFO, "ecran", "page %s", "accueil");
	journal(Niveau::AVERT, "test", "guillemets \" barre \\ retour\nà la ligne, tab\tfin");
	// Plafond : 2 Mo atteints, une ligne « log full » puis plus rien.
	std::string gros(400, 'x');
	for (int i = 0; i < 7000; ++i)
		journal(Niveau::DEBUG, "toucher", "%s %d", gros.c_str(), i);
	return 0;
}
C
c++ -std=c++17 -O2 -I"$ICI/src" -o "$T/t" "$T/t.cpp" "$ICI/src/journal.cpp" || exit 1
mkdir "$T/j"
"$T/t" "$T/j" 2>/dev/null
f="$T/j/$(date +%Y-%m-%d).jsonl"
n=$(ls "$T/j" | wc -l)
[ "$n" = 6 ]; verifier $? "6 fichiers gardés (aujourd'hui + 5 jours), les 3 plus vieux effacés ($n)"
[ ! -e "$T/j/2026-10-01.jsonl" ] && [ -e "$T/j/2026-10-04.jsonl" ]; verifier $? "les plus anciens partent en premier"
python3 - "$f" <<'P'
import json,sys
l=[json.loads(x) for x in open(sys.argv[1], encoding='utf-8')]
assert l[0]['src']=='ecran' and l[0]['lvl']=='info' and l[0]['msg']=='page accueil'
assert l[1]['msg']=='guillemets " barre \\ retour\nà la ligne, tab\tfin', l[1]['msg']
import re
assert re.match(r'^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}[+-]\d\d:\d\d$', l[0]['t']), l[0]['t']
assert l[-1]['src']=='journal' and 'full' in l[-1]['msg']
P
verifier $? "lignes JSON valides : échappement, heure ISO 8601 avec fuseau, ligne « log full » à la fin"
taille=$(wc -c < "$f")
[ "$taille" -le 2100000 ]; verifier $? "fichier du jour plafonné (2 Mo, mesuré $taille octets)"
rm -rf "$T"
exit $echoue
