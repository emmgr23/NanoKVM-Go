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
	"sort"
	"strconv"
	"strings"
)

var DossierDemarrages = "/var/lib/rigel/demarrages"

// 25 lignes recopiées : la dernière ligne d'état et une vingtaine de messages
// du noyau, de quoi voir l'endroit du blocage sans noyer le journal.
const lignesDuBlocage = 25

// marqueSignale : ajoutée à la trace d'un démarrage bloqué une fois recopiée
// au journal, pour ne la dire qu'une fois.
const marqueSignale = "reported to the journal"

func numerosDemarrages() []int {
	entrees, err := os.ReadDir(DossierDemarrages)
	if err != nil {
		return nil
	}
	var ns []int
	for _, e := range entrees {
		if n, err := strconv.Atoi(strings.TrimSuffix(e.Name(), ".log")); err == nil && strings.HasSuffix(e.Name(), ".log") {
			ns = append(ns, n)
		}
	}
	sort.Ints(ns)
	return ns
}

func ajouterLigne(chemin, ligne string) {
	if f, err := os.OpenFile(chemin, os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintln(f, ligne)
		f.Sync()
		f.Close()
	}
}

// RapportDemarrages : ajoute « server up » à la trace du démarrage en cours
// et rend les lignes à écrire au journal. Il y a toujours une ligne d'état
// (11/12, demande d'Emm : voir à chaque démarrage que la trace marche), puis
// les dernières lignes de chaque démarrage gardé qui n'a jamais atteint le
// serveur et n'a pas encore été signalé. Le booléen dit s'il y a un problème.
func RapportDemarrages(uptime string) ([]string, bool) {
	ns := numerosDemarrages()
	if len(ns) == 0 {
		return []string{"boot trace: no trace on disk, the rigel-demarrage service did not run at this start"}, true
	}
	n := ns[len(ns)-1]
	courant := filepath.Join(DossierDemarrages, strconv.Itoa(n)+".log")
	texte, _ := os.ReadFile(courant)
	// La trace du démarrage en cours commence dans les premières secondes :
	// plus de 120 s entre son départ et le serveur, ce serait une trace
	// d'un démarrage plus ancien (serveur relancé seul, boîtier jamais éteint).
	premier := strings.SplitN(string(texte), " ", 2)[0]
	debut, errDebut := strconv.ParseFloat(premier, 64)
	maintenant, errMaint := strconv.ParseFloat(uptime, 64)
	ajouterLigne(courant, uptime+" server up")
	out := []string{}
	probleme := false
	switch {
	case errDebut != nil || errMaint != nil:
		out = append(out, fmt.Sprintf("boot trace: start %d, trace unreadable", n))
		probleme = true
	case maintenant-debut > 120 || maintenant < debut:
		out = append(out, fmt.Sprintf("boot trace: no trace for this start (last trace is start %d), the rigel-demarrage service did not run", n))
		probleme = true
	default:
		out = append(out, fmt.Sprintf("boot trace: start %d traced from %.0f s after power on, server up at %.0f s, %d starts kept", n, debut, maintenant, len(ns)))
	}
	for _, m := range ns[:len(ns)-1] {
		chemin := filepath.Join(DossierDemarrages, strconv.Itoa(m)+".log")
		b, err := os.ReadFile(chemin)
		t := strings.TrimRight(string(b), "\n")
		if err != nil || t == "" || strings.Contains(t, " server up") || strings.Contains(t, marqueSignale) {
			continue
		}
		probleme = true
		lignes := strings.Split(t, "\n")
		d := 0
		if len(lignes) > lignesDuBlocage {
			d = len(lignes) - lignesDuBlocage
		}
		out = append(out, fmt.Sprintf("start %d never reached the server: it stopped there (seconds since power on, then what was going on):", m))
		for _, l := range lignes[d:] {
			out = append(out, "  "+l)
		}
		ajouterLigne(chemin, marqueSignale)
	}
	return out, probleme
}

// TexteDemarrages : toutes les traces gardées, la plus récente à la fin,
// pour les télécharger (GET /api/rigel/boot-traces).
func TexteDemarrages() string {
	var b strings.Builder
	for _, m := range numerosDemarrages() {
		t, err := os.ReadFile(filepath.Join(DossierDemarrages, strconv.Itoa(m)+".log"))
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "===== start %d =====\n%s\n", m, strings.TrimRight(string(t), "\n"))
	}
	if b.Len() == 0 {
		return "no boot trace on this KVM\n"
	}
	return b.String()
}
