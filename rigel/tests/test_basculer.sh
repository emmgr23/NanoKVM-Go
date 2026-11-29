#!/usr/bin/env bash
# Test de basculer.sh avec le vrai garde-fou, un faux Rigel et une fausse
# interface Sipeed compilés (leur nom de processus compte : pkill -x rigel_ui).
# kvmcomm est simulé : on relance le garde à la main là où kvmcomm le ferait.
# Usage : bash tests/test_basculer.sh
set -u
ICI="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"
export RIGEL_RACINE="$T/r"
R="$RIGEL_RACINE"
RUNTIME="$R/var/lib/nanokvm-runtime/kvmcomm/ui/kvm_ui"
mkdir -p "$R/kvmcomm/ui" "$R/var/lib/nanokvm-runtime/kvmcomm/ui" "$R/var/lib/rigel" "$R/run"
echoue=0
verifier() { if [ "$1" = 0 ]; then echo "ok    $2"; else echo "ÉCHEC $2"; echoue=1; fi; }

cat > "$T/faux.c" <<'C'
#include <stdio.h>
#include <unistd.h>
int main(int c, char **v) { (void)c; printf("%s pid=%d\n", NOM, getpid()); fflush(stdout); sleep(30); return 0; }
C
cc -DNOM='"RIGEL"' -o "$R/var/lib/rigel/rigel_ui" "$T/faux.c"
cc -DNOM='"SIPEED"' -o "$R/kvmcomm/ui/kvm_ui.sipeed" "$T/faux.c"
cc -O2 -o "$R/kvmcomm/ui/kvm_ui" "$ICI/src/appareil/rigel_garde.c" \
	-DRIGEL="\"$R/var/lib/rigel/rigel_ui\"" -DSIPEED="\"$R/kvmcomm/ui/kvm_ui.sipeed\"" \
	-DDESACTIVE="\"$R/var/lib/rigel/desactive\"" -DREPLI="\"$R/run/rigel-repli\"" \
	-DDEMANDE="\"$R/run/rigel-sipeed\"" -DJOURNAL="\"$R/journal\"" -DDEMARRAGE_S=60 || exit 1
ln -f "$R/kvmcomm/ui/kvm_ui" "$RUNTIME"
B="$ICI/boitier/basculer.sh"

# Démarrage comme kvmcomm : Rigel tourne.
"$RUNTIME" > "$T/1.out" 2>&1 & pid=$!
sleep 0.5
grep -q RIGEL "$T/1.out" && "$B" | grep -q "^Rigel.$"; verifier $? "démarrage : Rigel, état « Rigel. »"

"$B" sipeed > /dev/null
sleep 0.5
grep -q "SIPEED pid=$pid" "$T/1.out" && kill -0 $pid 2>/dev/null && ! pgrep -x rigel_ui >/dev/null
verifier $? "basculer.sh sipeed : Sipeed au même PID ($pid), Rigel arrêté, kvmcomm ne voit rien"
"$B" | grep -q "until the next restart"; verifier $? "état : Sipeed jusqu'au redémarrage"

"$B" rigel > /dev/null
sleep 0.5
! kill -0 $pid 2>/dev/null && [ ! -e "$R/run/rigel-sipeed" ]; verifier $? "basculer.sh rigel : marque effacée, Sipeed arrêté pour que kvmcomm relance"
"$RUNTIME" > "$T/2.out" 2>&1 & pid=$!   # kvmcomm relance le garde
sleep 0.5
grep -q RIGEL "$T/2.out"; verifier $? "relancé par kvmcomm : Rigel"

"$B" rigel > /dev/null
sleep 0.5
kill -0 $pid 2>/dev/null && pgrep -x rigel_ui >/dev/null; verifier $? "basculer.sh rigel quand Rigel tourne déjà : rien n'est arrêté"

"$B" sipeed --permanent > /dev/null
sleep 0.5
grep -q "SIPEED pid=$pid" "$T/2.out" && [ -e "$R/var/lib/rigel/desactive" ]; verifier $? "sipeed --permanent : Sipeed au même PID, choix gardé"
kill $pid 2>/dev/null; wait $pid 2>/dev/null
"$RUNTIME" > "$T/3.out" 2>&1 & pid=$!   # redémarrage du boîtier : /run vidé, desactive reste
sleep 0.5
grep -q SIPEED "$T/3.out" && ! grep -q RIGEL "$T/3.out"; verifier $? "après un redémarrage : toujours Sipeed (permanent)"
"$B" rigel > /dev/null
sleep 0.3
[ ! -e "$R/var/lib/rigel/desactive" ]; verifier $? "basculer.sh rigel : choix permanent effacé"
kill $pid 2>/dev/null; pkill -x rigel_ui 2>/dev/null
rm -rf "$T"
exit $echoue
