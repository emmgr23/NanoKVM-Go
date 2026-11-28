#!/usr/bin/env bash
# Installe Rigel sur le NanoKVM Go+.
#  - Vérifie le matériel (rigel_ui --verifier) ; s'il y a un écart, rien ne change.
#  - Garde l'interface de Sipeed sous /kvmcomm/ui/kvm_ui.sipeed.
#  - Met le garde-fou à la place de /kvmcomm/ui/kvm_ui : il lance Rigel et
#    revient tout seul à l'interface de Sipeed si Rigel plante au démarrage.
#  - Redémarre kvmcomm (l'écran et la vidéo se coupent environ 5 secondes).
# Retour arrière : ./desinstaller.sh
# Usage, dans le dossier décompressé, en root sur le boîtier : ./installer.sh
set -eu
ICI="$(cd "$(dirname "$0")" && pwd)"
# RIGEL_RACINE : préfixe des chemins, seulement pour le test sur PC (tests/test_installeur.sh).
R="${RIGEL_RACINE:-}"
UI="$R/kvmcomm/ui"
LIB="$R/var/lib/rigel"
JOURNAL="$R/var/log/kvmcomm/kvm_ui.log"
MARQUEUR=RIGEL_GARDE_MARQUEUR_1

[ "$(id -u)" = 0 ] || { echo "Run as root."; exit 1; }
[ -f "$UI/kvm_ui" ] || { echo "$UI/kvm_ui not found: this is not a NanoKVM Go+ running Sipeed's software."; exit 1; }
( cd "$ICI" && sha256sum -c SHA256SUMS >/dev/null ) || { echo "Damaged files (SHA256SUMS mismatch): download again."; exit 1; }
"$ICI/rigel_ui" --verifier || { echo "Hardware check failed: nothing was changed."; exit 1; }
touch "$UI/.rigel_ecriture" 2>/dev/null && rm -f "$UI/.rigel_ecriture" || { echo "$UI is not writable: nothing was changed."; exit 1; }

# Sauvegarde de l'interface de Sipeed. Si kvm_ui actuel n'est pas notre garde,
# c'est l'interface de Sipeed du moment (peut-être plus récente qu'une
# ancienne sauvegarde, après une mise à jour de Sipeed) : on la sauvegarde.
if grep -aq "$MARQUEUR" "$UI/kvm_ui"; then
	echo "Rigel is already installed: updating Rigel's files."
	[ -f "$UI/kvm_ui.sipeed" ] || { echo "Backup of Sipeed's interface is missing: stopping to be safe."; exit 1; }
else
	cp -a "$UI/kvm_ui" "$UI/kvm_ui.sipeed.nouveau"
	mv -f "$UI/kvm_ui.sipeed.nouveau" "$UI/kvm_ui.sipeed"
	echo "Sipeed's interface backed up: $UI/kvm_ui.sipeed"
fi

mkdir -p "$LIB"
install -m 755 "$ICI/rigel_ui" "$LIB/rigel_ui.nouveau"
mv -f "$LIB/rigel_ui.nouveau" "$LIB/rigel_ui"
install -m 755 "$ICI/rigel_garde" "$UI/kvm_ui.nouveau"
# Renommage : nouveau fichier, l'ancien reste intact tant que kvmcomm tourne.
mv -f "$UI/kvm_ui.nouveau" "$UI/kvm_ui"
rm -f "$LIB/desactive" "$R/run/rigel-repli"
echo "Restarting kvmcomm (screen and video off for a few seconds)."
# Seules les lignes écrites après le redémarrage comptent.
avant=$(wc -l < "$JOURNAL" 2>/dev/null || echo 0)
systemctl restart kvmcomm
sleep "${RIGEL_ATTENTE:-4}"
if tail -n +"$((avant + 1))" "$JOURNAL" 2>/dev/null | grep -q "rigel .* started"; then
	echo "Rigel is installed and running."
else
	echo "Installed. If the screen shows Sipeed's interface, Rigel crashed at startup;"
	echo "please report the end of the log: tail -n 40 $JOURNAL"
fi
