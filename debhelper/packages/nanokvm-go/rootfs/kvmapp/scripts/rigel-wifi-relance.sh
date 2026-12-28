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
	essai=1
	while [ "$essai" -le 3 ]; do
		if wifi_ok; then
			[ "$essai" -gt 1 ] && echo "rigel-wifi: Wi-Fi connected after $((essai - 1)) retry"
			exit 0
		fi
		# Point d'accès ouvert depuis l'écran : ne pas y toucher.
		pgrep -x hostapd >/dev/null 2>&1 && exit 0
		echo "rigel-wifi: Wi-Fi enabled but wlan0 has no address, retry $essai of 3"
		DEBUG=true "$WIFI" on 2>&1 | grep -viE 'psk=|passphrase|password'
		essai=$((essai + 1))
		sleep 10
	done
	wifi_ok ||
		echo "rigel-wifi: Wi-Fi still not connected after 3 retries"
) &
exit 0
