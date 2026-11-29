#!/usr/bin/env bash
# Test du garde-fou sur PC : compile rigel_garde avec des chemins de test,
# un faux Rigel et une fausse interface Sipeed, puis vérifie chaque cas.
# Usage : bash tests/test_garde.sh
set -u
ICI="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"
CHEMIN="$T/runtime/kvm_ui"   # le chemin que kvmcomm surveille
mkdir -p "$T/runtime" "$T/lib"
echoue=0

# Fausse interface Sipeed : affiche son PID et sa ligne de commande, puis attend.
cat > "$T/sipeed.c" <<'C'
#include <stdio.h>
#include <unistd.h>
int main(int c, char **v) { (void)c; printf("SIPEED pid=%d argv0=%s\n", getpid(), v[0]); fflush(stdout); sleep(3); return 0; }
C
cc -o "$T/kvm_ui.sipeed" "$T/sipeed.c"
# DEMARRAGE_S=2 : le test du « long fonctionnement » dure 3 s au lieu d'une minute.
cc -O2 -Wall -Wextra -o "$T/garde" "$ICI/src/appareil/rigel_garde.c" \
	-DRIGEL="\"$T/lib/rigel_ui\"" -DSIPEED="\"$T/kvm_ui.sipeed\"" \
	-DDESACTIVE="\"$T/lib/desactive\"" -DREPLI="\"$T/repli\"" -DDEMANDE="\"$T/demande\"" -DJOURNAL="\"$T/journal\"" -DECRAN="\"$T/fb0\"" -DDEMARRAGE_S=2 || exit 1
ln -f "$T/garde" "$CHEMIN"    # lien dur, comme kvmcomm_pre.sh

verifier() { if [ "$1" = 0 ]; then echo "ok    $2"; else echo "ÉCHEC $2"; echoue=1; fi; }

# A. Rigel plante tout de suite : même PID, même argv[0], repli noté, et
#    pgrep -f "^chemin$" (le test de kvmcomm.sh) trouve toujours le processus.
printf '#!/bin/sh\nexit 3\n' > "$T/lib/rigel_ui"; chmod +x "$T/lib/rigel_ui"
rm -f "$T/repli"
# Faux écran : 136 320 octets (240 x 284 x 2) à 0xFF, l'image laissée par Rigel.
head -c 136320 /dev/zero | tr '\0' '\377' > "$T/fb0"
"$CHEMIN" > "$T/a.out" 2> "$T/a.err" & pid=$!
sleep 1
trouve=$(pgrep -f "^$CHEMIN$")
wait $pid
grep -q "SIPEED pid=$pid argv0=$CHEMIN" "$T/a.out"; verifier $? "A. plantage immédiat : Sipeed prend le même PID ($pid) et le même argv[0]"
[ "$trouve" = "$pid" ]; verifier $? "A. pgrep -f \"^chemin\$\" trouve ce PID pendant le repli (kvmcomm ne voit rien)"
[ -f "$T/repli" ]; verifier $? "A. repli noté pour le reste du démarrage"
[ "$(wc -c < "$T/fb0")" = 136320 ] && ! tr -d '\0' < "$T/fb0" | grep -q .; verifier $? "A. écran mis au noir avant Sipeed (136 320 octets à zéro, bande gauche comprise)"

# B. Repli déjà noté : Sipeed directement, Rigel n'est pas lancé.
printf '#!/bin/sh\necho RIGEL-LANCE\nexit 3\n' > "$T/lib/rigel_ui"
"$CHEMIN" > "$T/b.out" 2>&1
grep -q SIPEED "$T/b.out" && ! grep -q RIGEL-LANCE "$T/b.out"; verifier $? "B. repli noté : Sipeed sans relancer Rigel"
rm -f "$T/repli"

# C. Désactivé par fichier.
touch "$T/lib/desactive"
"$CHEMIN" > "$T/c.out" 2>&1
grep -q SIPEED "$T/c.out" && ! grep -q RIGEL-LANCE "$T/c.out"; verifier $? "C. fichier desactive : Sipeed"
rm -f "$T/lib/desactive" "$T/repli"

# D. Rigel tourne ; kvmcomm envoie SIGTERM : les deux s'arrêtent, pas de Sipeed.
printf '#!/bin/sh\necho RIGEL-LANCE\nexec sleep 30\n' > "$T/lib/rigel_ui"
"$CHEMIN" > "$T/d.out" 2>&1 & pid=$!
sleep 1
[ "$(pgrep -f "^$CHEMIN$")" = "$pid" ]; verifier $? "D. Rigel en marche : pgrep -f \"^chemin\$\" trouve le garde (kvmcomm le voit vivant)"
kill -TERM $pid
wait $pid; code=$?
sleep 0.3
! grep -q SIPEED "$T/d.out" && [ "$code" = 0 ] && ! pgrep -f "sleep 30" >/dev/null; verifier $? "D. SIGTERM : Rigel et le garde s'arrêtent proprement (code $code), pas de repli"

# E. Rigel absent : Sipeed.
rm -f "$T/lib/rigel_ui" "$T/repli"
"$CHEMIN" > "$T/e.out" 2>&1
grep -q SIPEED "$T/e.out"; verifier $? "E. Rigel absent : Sipeed"

# F. Rigel tourne plus que DEMARRAGE_S puis s'arrête, 3 fois : relancé 2 fois, puis Sipeed.
printf '#!/bin/sh\necho RIGEL-LANCE\nsleep 3\nexit 1\n' > "$T/lib/rigel_ui"; chmod +x "$T/lib/rigel_ui"
rm -f "$T/repli"
"$CHEMIN" > "$T/f.out" 2>&1
n=$(grep -c RIGEL-LANCE "$T/f.out")
[ "$n" = 3 ] && grep -q SIPEED "$T/f.out"; verifier $? "F. arrêts après un long fonctionnement : $n lancements, puis Sipeed"

# G. Le bouton « Interface Sipeed » : Rigel pose la marque et sort ; Sipeed
#    prend le même PID, sans noter de plantage.
printf '#!/bin/sh\necho RIGEL-LANCE\ntouch "%s"\nexit 0\n' "$T/demande" > "$T/lib/rigel_ui"; chmod +x "$T/lib/rigel_ui"
rm -f "$T/repli" "$T/demande"
"$CHEMIN" > "$T/g.out" 2>&1 & pid=$!
wait $pid
grep -q "SIPEED pid=$pid argv0=$CHEMIN" "$T/g.out" && [ ! -e "$T/repli" ]; verifier $? "G. bouton : Sipeed au même PID, pas de plantage noté"

# H. Marque déjà posée au démarrage : Sipeed sans lancer Rigel.
"$CHEMIN" > "$T/h.out" 2>&1
grep -q SIPEED "$T/h.out" && ! grep -q RIGEL-LANCE "$T/h.out"; verifier $? "H. bascule notée : Sipeed directement"
rm -f "$T/demande"

# I. Arrêt du service (SIGTERM au garde) avec une marque posée : le garde
#    s'arrête, il ne lance pas Sipeed (sinon l'extinction attendrait).
printf '#!/bin/sh\necho RIGEL-LANCE\nexec sleep 30\n' > "$T/lib/rigel_ui"
"$CHEMIN" > "$T/i.out" 2>&1 & pid=$!
sleep 1
touch "$T/demande"
kill -TERM $pid
wait $pid; code=$?
! grep -q SIPEED "$T/i.out" && [ "$code" = 0 ]; verifier $? "I. SIGTERM avec bascule notée : arrêt propre, pas de Sipeed"
rm -f "$T/demande"

# J. Choix permanent posé pendant que Rigel tourne, puis Rigel arrêté : Sipeed.
printf '#!/bin/sh\necho RIGEL-LANCE\nsleep 3\nexit 0\n' > "$T/lib/rigel_ui"
"$CHEMIN" > "$T/j.out" 2>&1 & pid=$!
sleep 1
touch "$T/lib/desactive"
wait $pid
grep -q "SIPEED pid=$pid" "$T/j.out"; verifier $? "J. desactive posé en marche : Sipeed au même PID à l'arrêt de Rigel"
rm -f "$T/lib/desactive"

grep -q RIGEL_GARDE_MARQUEUR_1 "$T/garde"; verifier $? "marqueur présent dans le binaire (reconnu par l'installeur)"
# Journal : les événements du garde sont dans le fichier du jour, en JSON valide.
f="$T/journal/$(date +%Y-%m-%d).jsonl"
[ -s "$f" ] && python3 -c "
import json,sys
l=[json.loads(x) for x in open(sys.argv[1])]
assert all(e['src']=='garde' and e['t'] and e['msg'] for e in l) and any('Sipeed' in e['msg'] for e in l)
" "$f"; verifier $? "journal : lignes JSON du garde dans le fichier du jour"
rm -rf "$T"
exit $echoue
