#!/bin/sh
# Relance du Wi-Fi au démarrage (Rigel, 28/12).
# Lancé après « wifi.sh start » : si le Wi-Fi est activé dans
# /etc/kvm/wifi_state.conf mais que wlan0 n'a pas d'adresse IPv4, on relance
# « wifi.sh on » (4 s mesurées le 28/12), au plus 3 fois, à 10 s d'écart,
# en arrière plan pour ne pas retarder la fin du démarrage.
# Testé sur le Go+ le 28/12 : Wi-Fi connecté, rien ne se passe ; Wi-Fi coupé
# (wlan0 DOWN), reconnecté au premier essai.
ETAT=/etc/kvm/wifi_state.conf
WIFI=/opt/scripts/wifi.sh
# Connecté = wlan0 levé avec une adresse ET wpa_supplicant associé. L'adresse
# seule ne suffit pas : mesuré le 28/12, wlan0 éteint (DOWN, wpa INACTIVE)
# gardait encore 192.168.8.114.
wifi_ok() {
	ip -4 addr show dev wlan0 up 2>/dev/null | grep -q 'inet ' &&
		wpa_cli -i wlan0 status 2>/dev/null | grep -qx 'wpa_state=COMPLETED'
}
grep -qx 'WIFI_ENABLED=1' "$ETAT" 2>/dev/null || exit 0
(
	# wifi.service est de type simple : systemd lance ce script dès le début
	# de « wifi.sh start », pas à sa fin. En 0.3.8 il regardait donc le
	# Wi-Fi 0,4 s après le départ de wifi.sh (mesuré au redémarrage du
	# 28/12, 9,34 s puis 9,71 s) et le trouvait toujours non connecté. On
	# attend que wifi.sh start ait fini, 60 s au plus (il dure 7 s mesurées,
	# jusqu'à 45 s s'il attend le DHCP).
	# Pendant ce script, l'état est start-post, puis running tant que
	# wifi.sh tourne, puis exited.
	attente=0
	while [ "$attente" -lt 60 ]; do
		case "$(systemctl show wifi.service -p SubState --value 2>/dev/null)" in
		start | start-pre | start-post | running) ;;
		*) break ;;
		esac
		sleep 1
		attente=$((attente + 1))
	done
	echo "rigel-wifi: wifi.sh start finished after ${attente} s of waiting"
	essai=1
	while [ "$essai" -le 3 ]; do
		if wifi_ok; then
			[ "$essai" -gt 1 ] && echo "rigel-wifi: Wi-Fi connected after $((essai - 1)) retry"
			exit 0
		fi
		# Point d'accès ouvert depuis l'écran : ne pas y toucher.
		pgrep -x hostapd >/dev/null 2>&1 && exit 0
		echo "rigel-wifi: Wi-Fi enabled but wlan0 has no address, retry $essai of 3"
		"$WIFI" on -d 2>&1 | grep -viE 'psk=|passphrase|password'
		essai=$((essai + 1))
		sleep 10
	done
	wifi_ok ||
		echo "rigel-wifi: Wi-Fi still not connected after 3 retries"
) &
exit 0
