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
# Numéro du démarrage (11/12) : le plus grand entre le compteur et les
# fichiers déjà là, plus 1. Le compteur n'était pas forcé sur le disque :
# après une coupure, il pouvait revenir en arrière et le démarrage suivant
# aurait vidé la trace du démarrage bloqué en reprenant son numéro.
n=$(cat "$D/compteur" 2>/dev/null || echo 0)
case "$n" in ''|*[!0-9]*) n=0 ;; esac
for f in "$D"/*.log; do
    [ -e "$f" ] || continue
    m=$(basename "$f" .log)
    case "$m" in ''|*[!0-9]*) continue ;; esac
    [ "$m" -gt "$n" ] && n=$m
done
n=$((n + 1))
echo "$n" > "$D/compteur"
F="$D/$n.log"
# 10 démarrages gardés : assez pour voir un blocage sur plusieurs jours
# (Emm débranche une à quelques fois par jour), quelques Ko chacun.
rm -f "$D/$((n - 10)).log"
: > "$F"
# Tout sur le disque tout de suite (compteur, fichier, dossier) : sync sans
# argument, une seule fois ici.
sync

note() {
    echo "$(cut -d' ' -f1 /proc/uptime) $*" >> "$F"
    sync "$F" 2>/dev/null || sync
}

note "boot $n, kernel $(uname -r)"

# Journaux de Sipeed sur le disque (11/12) : kvmcomm.sh y écrit chaque
# lancement de l'écran (kvm_ui) et de la vidéo (kvm_vin), et les deux
# programmes y écrivent leurs erreurs. Ils s'allongent d'un démarrage à
# l'autre : on note leur taille maintenant et on recopie seulement la suite.
JOURNAUX="/var/log/kvmcomm/kvmcommd.log /var/log/kvmcomm/kvm_ui.log /var/log/kvmcomm/kvm_vin.log"
declare -A TAILLE
for j in $JOURNAUX; do
    TAILLE[$j]=$(stat -c %s "$j" 2>/dev/null || echo 0)
done

recopier_journaux() {
    for j in $JOURNAUX; do
        t=$(stat -c %s "$j" 2>/dev/null || echo 0)
        a=${TAILLE[$j]}
        # Journal remis à zéro (rotation) : on repart du début.
        [ "$t" -lt "$a" ] && a=0
        if [ "$t" -gt "$a" ]; then
            # 4 Ko par journal et par tour au plus : un programme qui boucle
            # sur une erreur ne remplit pas la trace (10 démarrages gardés).
            tail -c +$((a + 1)) "$j" 2>/dev/null | head -c 4096 | tail -n 40 \
                | sed "s|^|$(basename "$j" .log): |" >> "$F"
            sync "$F" 2>/dev/null || sync
            TAILLE[$j]=$t
        fi
    done
}

dernier=""
vus=0
pret=0
# Jusqu'à 180 s après l'allumage (horloge du noyau, pas un nombre de tours :
# chaque tour prend 2 s plus le temps des commandes), bien au delà d'un
# démarrage normal (serveur prêt à 13 s d'allumage dans le journal du 10/12).
# Le serveur relit la trace à 200 s (activite.go).
while :; do
    up=$(cut -d. -f1 /proc/uptime)
    [ "${up:-0}" -ge 180 ] && break
    attente=$(systemctl list-jobs --no-legend 2>/dev/null | awk '{print $2"("$4")"}' | tr '\n' ' ')
    echecs=$(systemctl --failed --no-legend 2>/dev/null | awk '{print $1}' | tr '\n' ' ')
    # Processus bloqués dans le noyau (état D), en un seul awk au lieu d'un
    # grep par processus (une centaine de processus toutes les 2 s).
    # cat d'abord : un processus qui se termine entre-temps fait seulement
    # sauter son fichier (mawk, l'awk de Debian, s'arrêterait au premier
    # fichier disparu).
    bloques=$(cat /proc/[0-9]*/status 2>/dev/null | awk '/^Name:/{n=$2} /^State:/{if ($2 == "D") printf "%s ", n}')
    kvmcomm=$(systemctl is-active kvmcomm.service 2>/dev/null)
    serveur=non; pgrep -f NanoKVM-Server >/dev/null 2>&1 && serveur=oui
    ecran=non; pgrep -f "kvm_ui|rigel_ui" >/dev/null 2>&1 && ecran=oui
    video=non; pgrep -f kvm_vin >/dev/null 2>&1 && video=oui
    udc=$(cat /sys/kernel/config/usb_gadget/g0/UDC 2>/dev/null)
    ligne="waiting: ${attente:-none} | failed: ${echecs:-none} | stuck (D): ${bloques:-none} | kvmcomm: ${kvmcomm:-unknown} | server: $serveur | screen app: $ecran | video in: $video | usb: ${udc:-not bound}"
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
        # Sans les lignes « key: » (13/12) : le pilote Wi-Fi aic8800 écrit au
        # noyau les clés de chiffrement de la connexion en cours (vu dans la
        # trace du 12/12) ; elles ne doivent pas rester sur le disque.
        dmesg 2>/dev/null | tail -n $((total - vus)) | tail -n "$garde" | grep -v '\] key: ' | sed 's/^/kernel: /' >> "$F"
        sync "$F" 2>/dev/null || sync
        vus=$total
    fi
    recopier_journaux
    # Fin de la trace (11/12) : seulement quand le serveur, l'écran et la
    # vidéo tournent tous les trois depuis 10 tours (20 s). Avant, la trace
    # s'arrêtait dès « server up », et un boîtier resté sur le logo avec le
    # serveur lancé passait pour un démarrage réussi.
    if [ "$serveur" = oui ] && [ "$ecran" = oui ] && [ "$video" = oui ]; then
        pret=$((pret + 1))
    else
        pret=0
    fi
    if [ "$pret" -ge 10 ]; then
        note "end of trace: server, screen app and video running"
        exit 0
    fi
    sleep 2
done
manque=""
[ "$serveur" = oui ] || manque="$manque server"
[ "$ecran" = oui ] || manque="$manque screen-app"
[ "$video" = oui ] || manque="$manque video-in"
# Ce texte exact est lu par le serveur (service/rigel/demarrages.go).
note "end of trace after 180 s, not running:${manque:- none, but not stable for 20 s}"
