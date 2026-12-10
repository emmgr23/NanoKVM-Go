#!/bin/bash
# Rigel (10/12) : trace de chaque démarrage du boîtier, sur le disque.
#
# Demande d'Emm : le KVM reste parfois bloqué sur le logo au branchement, de
# plus en plus souvent, et le journal de Rigel n'en garde rien (le serveur
# ne démarre jamais dans ce cas). Ce script part très tôt (avant usbdev,
# kvmcomm et le serveur) et écrit toutes les 2 s ce qui avance et ce qui
# attend, avec sync après chaque ligne : le câble débranché sur un démarrage
# bloqué laisse donc sa trace. Au démarrage suivant, le serveur la lit
# (service/rigel/demarrages.go) et dit où le précédent s'est arrêté.

D=/var/lib/rigel/demarrages
mkdir -p "$D" || exit 0
n=$(( $(cat "$D/compteur" 2>/dev/null || echo 0) + 1 ))
echo "$n" > "$D/compteur"
F="$D/$n.log"
# 10 démarrages gardés : assez pour voir un blocage sur plusieurs jours
# (Emm débranche une à quelques fois par jour), quelques Ko chacun.
rm -f "$D/$((n - 10)).log"
: > "$F"

note() {
    echo "$(cut -d' ' -f1 /proc/uptime) $*" >> "$F"
    sync "$F" 2>/dev/null || sync
}

note "boot $n, kernel $(uname -r)"
dernier=""
vus=0
# 90 tours de 2 s : 180 s, bien au delà d'un démarrage normal (serveur prêt
# à 13 s d'allumage dans le journal du 10/12).
for i in $(seq 1 90); do
    attente=$(systemctl list-jobs --no-legend 2>/dev/null | awk '{print $2"("$4")"}' | tr '\n' ' ')
    echecs=$(systemctl --failed --no-legend 2>/dev/null | awk '{print $1}' | tr '\n' ' ')
    bloques=""
    for s in /proc/[0-9]*/status; do
        if grep -q '^State:[[:space:]]*D' "$s" 2>/dev/null; then
            bloques="$bloques$(sed -n 's/^Name:[[:space:]]*//p' "$s" 2>/dev/null) "
        fi
    done
    serveur=non; pgrep -f NanoKVM-Server >/dev/null 2>&1 && serveur=oui
    ecran=non; pgrep -f "kvm_ui|rigel_ui" >/dev/null 2>&1 && ecran=oui
    video=non; pgrep -f kvm_vin >/dev/null 2>&1 && video=oui
    udc=$(cat /sys/kernel/config/usb_gadget/g0/UDC 2>/dev/null)
    ligne="waiting: ${attente:-none} | failed: ${echecs:-none} | stuck (D): ${bloques:-none} | server: $serveur | screen app: $ecran | video in: $video | usb: ${udc:-not bound}"
    # Une ligne seulement quand l'état change : le fichier reste court.
    if [ "$ligne" != "$dernier" ]; then
        note "$ligne"
        dernier="$ligne"
    fi
    # Messages du noyau arrivés depuis le tour précédent.
    total=$(dmesg 2>/dev/null | wc -l)
    if [ "$total" -gt "$vus" ]; then
        # Premier tour : tout le démarrage du noyau, 400 lignes au plus (un
        # démarrage normal en compte quelques centaines, ~40 Ko) ; ensuite,
        # 40 lignes par tour de 2 s au plus.
        garde=40; [ "$vus" -eq 0 ] && garde=400
        dmesg 2>/dev/null | tail -n $((total - vus)) | tail -n "$garde" | sed 's/^/kernel: /' >> "$F"
        sync "$F" 2>/dev/null || sync
        vus=$total
    fi
    # Le serveur écrit « server up » dans ce fichier quand il démarre ; 20 s
    # de plus suffisent pour voir le reste se poser.
    if grep -q "server up" "$F" 2>/dev/null && [ "$i" -gt 10 ]; then
        note "end of trace (boot reached the server)"
        exit 0
    fi
    sleep 2
done
note "end of trace after 180 s (server never started)"
