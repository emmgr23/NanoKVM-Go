#!/bin/bash
# Rigel (04/12) : mise à jour à l'essai. Après l'installation d'une nouvelle
# version, le serveur Rigel écrit cette version dans
# /var/lib/rigel/version-confirmee quand il tourne bien depuis 90 s. Si ce
# n'est pas fait 300 s après le démarrage (serveur qui plante en boucle, par
# exemple), ce script réinstalle la version confirmée d'avant, gardée par
# Sipeed dans /root/.kvmcache, puis redémarre le boîtier. Sans paquet
# d'avant en cache, il ne touche à rien et le note.

etat=${RIGEL_ETAT:-/var/lib/rigel}
confirmee_fichier="$etat/version-confirmee"
cache=${RIGEL_CACHE:-/root/.kvmcache}
delai=${RIGEL_DELAI:-300}

installee=$(dpkg-query -W -f='${Version}' nanokvm-go 2>/dev/null) || exit 0
installee=${installee#v}
[ -s "$confirmee_fichier" ] || exit 0
confirmee=$(cat "$confirmee_fichier")
confirmee=${confirmee#v}
[ "$installee" = "$confirmee" ] && exit 0

echo "trial: version $installee, last confirmed $confirmee"
echo "$installee" > "$etat/essai-en-cours"
for _ in $(seq 1 $((delai / 5))); do
    sleep 5
    actuelle=$(cat "$confirmee_fichier" 2>/dev/null)
    if [ "${actuelle#v}" = "$installee" ]; then
        rm -f "$etat/essai-en-cours"
        echo "trial: $installee confirmed"
        exit 0
    fi
done

dossier="$cache/nanokvm-go_$confirmee"
kvmcomm=$(ls "$dossier"/kvmcomm_"$confirmee"_*.deb 2>/dev/null | head -n 1)
appli=$(ls "$dossier"/nanokvm-go_"$confirmee"_*.deb 2>/dev/null | head -n 1)
if [ -f "$kvmcomm" ] && [ -f "$appli" ]; then
    echo "$(date +%s) $installee $confirmee" > "$etat/retour-arriere"
    rm -f "$etat/essai-en-cours"
    echo "trial: $installee not confirmed in ${delai}s, going back to $confirmee"
    if /usr/bin/dpkg --force-confnew --force-confmiss --force-downgrade -i "$kvmcomm" "$appli"; then
        sync
        systemctl reboot
    fi
else
    echo "$(date +%s) $installee $confirmee" > "$etat/retour-impossible"
    rm -f "$etat/essai-en-cours"
    echo "trial: $installee not confirmed, but no cached package for $confirmee"
fi
