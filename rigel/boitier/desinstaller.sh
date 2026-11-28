#!/usr/bin/env bash
# Remet l'interface de Sipeed exactement comme avant l'installation de Rigel.
# Usage, en root sur le boîtier : ./desinstaller.sh
set -eu
# RIGEL_RACINE : préfixe des chemins, seulement pour le test sur PC (tests/test_installeur.sh).
R="${RIGEL_RACINE:-}"
UI="$R/kvmcomm/ui"
MARQUEUR=RIGEL_GARDE_MARQUEUR_1
[ "$(id -u)" = 0 ] || { echo "Run as root."; exit 1; }
if ! grep -aq "$MARQUEUR" "$UI/kvm_ui"; then
	echo "$UI/kvm_ui is already Sipeed's interface: nothing to do."
	exit 0
fi
[ -f "$UI/kvm_ui.sipeed" ] || { echo "Backup $UI/kvm_ui.sipeed is missing: reinstall Sipeed's kvmcomm package (update from the web page)."; exit 1; }
mv -f "$UI/kvm_ui.sipeed" "$UI/kvm_ui"
systemctl restart kvmcomm
echo "Sipeed's interface restored. Rigel's files remain in $R/var/lib/rigel (remove with: rm -r $R/var/lib/rigel)."
