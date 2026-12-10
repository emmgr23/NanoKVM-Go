package rigel

// Démarrages du boîtier (10/12, demande d'Emm : le KVM reste parfois bloqué
// sur le logo au branchement). /opt/scripts/rigel-demarrage.sh écrit chaque
// démarrage dans DossierDemarrages/<n>.log ; le serveur y ajoute « server up »
// quand il démarre, et regarde si le démarrage d'avant y était arrivé. Sinon,
// il recopie dans le journal les dernières lignes de ce démarrage : ce qui
// attendait, ce qui était bloqué, les derniers messages du noyau.

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var DossierDemarrages = "/var/lib/rigel/demarrages"

// 25 lignes recopiées : la dernière ligne d'état et une vingtaine de messages
// du noyau, de quoi voir l'endroit du blocage sans noyer le journal.
const lignesDuBlocage = 25

// RapportDemarrages : ajoute « server up » au démarrage en cours et rend les
// lignes à écrire au journal sur le démarrage précédent (vide s'il a abouti
// ou s'il n'y a rien à lire).
func RapportDemarrages(uptime string) []string {
	b, err := os.ReadFile(filepath.Join(DossierDemarrages, "compteur"))
	if err != nil {
		return nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || n < 1 {
		return nil
	}
	courant := filepath.Join(DossierDemarrages, strconv.Itoa(n)+".log")
	if f, err := os.OpenFile(courant, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644); err == nil {
		fmt.Fprintf(f, "%s server up\n", uptime)
		f.Sync()
		f.Close()
	}
	if n < 2 {
		return nil
	}
	avant, err := os.ReadFile(filepath.Join(DossierDemarrages, strconv.Itoa(n-1)+".log"))
	if err != nil {
		return nil
	}
	texte := strings.TrimRight(string(avant), "\n")
	if texte == "" || strings.Contains(texte, " server up") {
		return nil
	}
	lignes := strings.Split(texte, "\n")
	debut := 0
	if len(lignes) > lignesDuBlocage {
		debut = len(lignes) - lignesDuBlocage
	}
	out := []string{fmt.Sprintf("previous start (boot %d) never reached the server: it stopped there (seconds since power on, then what was going on):", n-1)}
	for _, l := range lignes[debut:] {
		out = append(out, "  "+l)
	}
	return out
}
