#!/usr/bin/env bash
# Bascule entre l'interface de Rigel et celle de Sipeed, en SSH ou depuis le
# Terminal de la page web. Sans redémarrer kvmcomm : seul le programme de
# l'écran est relancé, la vidéo continue.
#   ./basculer.sh sipeed               Sipeed jusqu'au prochain redémarrage
#   ./basculer.sh sipeed --permanent   Sipeed aussi après les redémarrages
#   ./basculer.sh rigel                retour à Rigel (efface les deux choix)
#   ./basculer.sh                      affiche l'état
set -u
# RIGEL_RACINE : préfixe des chemins, seulement pour le test sur PC.
R="${RIGEL_RACINE:-}"
UI="$R/kvmcomm/ui"
DEMANDE="$R/run/rigel-sipeed"
DESACTIVE="$R/var/lib/rigel/desactive"
# Le processus que kvmcomm.sh surveille (son test pgrep, mot pour mot).
CIBLE="^$R/var/lib/nanokvm-runtime/kvmcomm/ui/kvm_ui$"

[ "$(id -u)" = 0 ] || [ -n "$R" ] || { echo "Run as root."; exit 1; }
grep -aq RIGEL_GARDE_MARQUEUR_1 "$UI/kvm_ui" 2>/dev/null || { echo "Rigel is not installed (run ./installer.sh)."; exit 1; }

# Vers Sipeed : on arrête seulement rigel_ui. Le garde le voit s'arrêter, lit
# la marque et devient l'interface de Sipeed (même PID) : kvmcomm ne voit rien.
# (Le garde lui-même n'est jamais visé : un signal sur le garde veut dire
# « arrêt du service », il s'arrête alors sans basculer.)
vers_sipeed() { pkill -TERM -x rigel_ui || true; }
# Vers Rigel : si l'interface de Sipeed tourne (pas de rigel_ui), on arrête ce
# processus ; kvmcomm.sh relance le garde en 2 s au plus, et remet son
# compteur à zéro dès qu'il le voit vivant (une seule relance).
vers_rigel() { pgrep -x rigel_ui >/dev/null || pkill -TERM -f "$CIBLE" || true; }

case "${1:-}" in
sipeed)
	if [ "${2:-}" = "--permanent" ]; then
		mkdir -p "$(dirname "$DESACTIVE")" && touch "$DESACTIVE"
		echo "Sipeed's interface, also after restarts. Back to Rigel: ./basculer.sh rigel"
	else
		touch "$DEMANDE"
		echo "Sipeed's interface until the device restarts. Back to Rigel now: ./basculer.sh rigel"
	fi
	vers_sipeed
	;;
rigel)
	rm -f "$DEMANDE" "$DESACTIVE" "$R/run/rigel-repli"
	echo "Back to Rigel."
	vers_rigel
	;;
"")
	if [ -e "$DESACTIVE" ]; then echo "Sipeed's interface (permanent)."
	elif [ -e "$DEMANDE" ]; then echo "Sipeed's interface until the next restart."
	elif [ -e "$R/run/rigel-repli" ]; then echo "Sipeed's interface: Rigel crashed since boot ($(cat "$R/run/rigel-repli"))."
	else echo "Rigel."; fi
	;;
*)
	echo "Usage: ./basculer.sh [sipeed [--permanent] | rigel]"; exit 1 ;;
esac
