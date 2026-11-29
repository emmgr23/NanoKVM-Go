#!/usr/bin/env bash
# Essai de Rigel sans rien installer : arrête un instant le service kvmcomm
# (écran ET capture vidéo), lance Rigel sur l'écran, puis remet tout comme
# avant quand on appuie sur Ctrl+C. Aucun fichier du système n'est modifié.
# Usage, dans le dossier décompressé, en root sur le boîtier : ./essai.sh
set -u
ICI="$(cd "$(dirname "$0")" && pwd)"
[ "$(id -u)" = 0 ] || { echo "Run as root."; exit 1; }
"$ICI/rigel_ui" --verifier || { echo "Hardware check failed: trial cancelled, nothing changed."; exit 1; }
echo
echo "Stopping kvmcomm (Sipeed's screen and the video stop during the trial)."
systemctl stop kvmcomm
remettre() {
	echo
	echo "End of trial: starting kvmcomm again (Sipeed's screen and video)."
	systemctl start kvmcomm
	exit 0
}
trap remettre INT TERM
echo "Rigel is running. Use the touchscreen. Press Ctrl+C to go back to Sipeed's interface."
# Réglages de l'essai dans /tmp : rien n'est écrit dans /var/lib.
"$ICI/rigel_ui" --reglages /tmp/rigel-essai.conf "$@"
remettre
