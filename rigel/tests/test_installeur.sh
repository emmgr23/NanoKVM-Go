#!/usr/bin/env bash
# Test des scripts d'installation sur une fausse arborescence du boîtier :
# faux kvm_ui de Sipeed, faux systemctl qui note ses appels, faux rigel_ui.
# Usage : bash tests/test_installeur.sh
set -u
ICI="$(cd "$(dirname "$0")/.." && pwd)"
T="$(mktemp -d)"
export RIGEL_RACINE="$T/racine" RIGEL_ATTENTE=0
UI="$RIGEL_RACINE/kvmcomm/ui"
mkdir -p "$UI" "$RIGEL_RACINE/var/log/kvmcomm" "$RIGEL_RACINE/run" "$T/bin" "$T/paquet"
echoue=0
verifier() { if [ "$1" = 0 ]; then echo "ok    $2"; else echo "ÉCHEC $2"; echoue=1; fi; }

# Faux systemctl : note l'appel ; un « restart » simule le démarrage de Rigel
# si kvm_ui est le garde (ligne de journal écrite par rigel_ui).
cat > "$T/bin/systemctl" <<S
#!/bin/sh
echo "\$*" >> "$T/systemctl.log"
if grep -aq RIGEL_GARDE_MARQUEUR_1 "$UI/kvm_ui"; then echo "rigel 0.2.0 started (language 0)" >> "$RIGEL_RACINE/var/log/kvmcomm/kvm_ui.log"; fi
S
chmod +x "$T/bin/systemctl"
export PATH="$T/bin:$PATH"

# Paquet : vrais scripts, faux binaires (le vrai rigel_ui est pour ARM).
cp "$ICI/boitier/"*.sh "$T/paquet/"
printf '#!/bin/sh\n[ "$1" = --verifier ] && exit "${VERIF:-0}"\nexit 0\n' > "$T/paquet/rigel_ui"
printf 'garde RIGEL_GARDE_MARQUEUR_1\n' > "$T/paquet/rigel_garde"
chmod +x "$T/paquet/rigel_ui" "$T/paquet/rigel_garde"
( cd "$T/paquet" && sha256sum rigel_ui rigel_garde > SHA256SUMS )

echo "SIPEED v1" > "$UI/kvm_ui"
"$T/paquet/installer.sh" > "$T/1.out" 2>&1; c=$?
[ $c = 0 ] && grep -aq RIGEL_GARDE_MARQUEUR_1 "$UI/kvm_ui" && [ "$(cat "$UI/kvm_ui.sipeed")" = "SIPEED v1" ] \
	&& [ -x "$RIGEL_RACINE/var/lib/rigel/rigel_ui" ] && grep -q "installed and running" "$T/1.out"
verifier $? "installation : garde en place, Sipeed sauvegardé, Rigel copié, démarrage constaté"

"$T/paquet/installer.sh" > "$T/2.out" 2>&1
[ "$(cat "$UI/kvm_ui.sipeed")" = "SIPEED v1" ]; verifier $? "réinstallation : la sauvegarde de Sipeed n'est pas écrasée par le garde"

echo "SIPEED v2" > "$UI/kvm_ui"   # une mise à jour de Sipeed remplace kvm_ui
"$T/paquet/installer.sh" > "$T/3.out" 2>&1
[ "$(cat "$UI/kvm_ui.sipeed")" = "SIPEED v2" ]; verifier $? "après une mise à jour de Sipeed : la sauvegarde suit la nouvelle version"

"$T/paquet/desinstaller.sh" > "$T/4.out" 2>&1
[ "$(cat "$UI/kvm_ui")" = "SIPEED v2" ] && [ ! -e "$UI/kvm_ui.sipeed" ]; verifier $? "désinstallation : interface de Sipeed rétablie à l'identique"

"$T/paquet/desinstaller.sh" > "$T/5.out" 2>&1; c=$?
[ $c = 0 ] && grep -q "nothing to do" "$T/5.out"; verifier $? "désinstaller deux fois : rien à faire, sans erreur"

: > "$T/systemctl.log"
VERIF=1 "$T/paquet/installer.sh" > "$T/6.out" 2>&1; c=$?
[ $c != 0 ] && [ "$(cat "$UI/kvm_ui")" = "SIPEED v2" ] && [ ! -s "$T/systemctl.log" ]
verifier $? "vérification du matériel en échec : rien modifié, service non touché"

echo "abîmé" >> "$T/paquet/rigel_ui"
"$T/paquet/installer.sh" > "$T/7.out" 2>&1; c=$?
[ $c != 0 ] && [ "$(cat "$UI/kvm_ui")" = "SIPEED v2" ] && grep -q SHA256SUMS "$T/7.out"
verifier $? "fichier abîmé : refusé avant toute modification"
rm -rf "$T"
exit $echoue
