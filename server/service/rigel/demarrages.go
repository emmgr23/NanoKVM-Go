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

// 40 lignes recopiées : la dernière ligne d'état, les derniers messages du
// noyau et des journaux de l'écran et de la vidéo, de quoi voir l'endroit du
// blocage sans noyer le journal. Tout le reste : GET /api/rigel/boot-traces.
const lignesDuBlocage = 40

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
		// Juste après l'installation, le boîtier n'a pas encore été rallumé
		// (le service de trace n'est pas lancé à l'installation) : pas une
		// alerte. 120 s : un serveur qui part au démarrage est là vers 14 s.
		if up, err := strconv.ParseFloat(uptime, 64); err == nil && up > 120 {
			return []string{"boot trace: none yet, the first one is made at the next power on"}, false
		}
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
	case maintenant-debut > 120 && strings.Contains(string(texte), " server up"):
		// Le serveur a déjà démarré sur ce démarrage du boîtier : il vient
		// d'être relancé seul (mise à jour, plantage), sans rallumage.
		out = append(out, fmt.Sprintf("boot trace: server restarted on start %d, box up for %.0f s", n, maintenant))
	case maintenant-debut > 120 || maintenant < debut:
		out = append(out, fmt.Sprintf("boot trace: no trace for this start (last trace is start %d), the rigel-demarrage service did not run", n))
		probleme = true
	default:
		out = append(out, fmt.Sprintf("boot trace: start %d traced from %.0f s after power on, server up at %.0f s, %d starts kept", n, debut, maintenant, len(ns)))
	}
	for _, m := range ns[:len(ns)-1] {
		if l := signalerDemarrage(m); l != nil {
			probleme = true
			out = append(out, l...)
		}
	}
	return out, probleme
}

// finIncomplete : la dernière ligne écrite par rigel-demarrage.sh quand le
// serveur, l'écran ou la vidéo ne tournaient toujours pas après 180 s.
const finIncomplete = "end of trace after 180 s, not running:"

// signalerDemarrage : les lignes à mettre au journal pour la trace m si ce
// démarrage a mal fini et n'a pas encore été signalé (nil sinon), puis la
// marque comme signalée. Mal fini : jamais arrivé au serveur (câble
// débranché sur un logo figé), ou arrivé au serveur mais avec l'écran ou la
// vidéo qui ne tournaient pas encore 180 s après l'allumage (11/12 : le
// logo figé avec le serveur lancé passait pour un démarrage réussi).
func signalerDemarrage(m int) []string {
	chemin := filepath.Join(DossierDemarrages, strconv.Itoa(m)+".log")
	b, err := os.ReadFile(chemin)
	t := strings.TrimRight(string(b), "\n")
	if err != nil || t == "" || strings.Contains(t, marqueSignale) {
		return nil
	}
	var titre string
	switch {
	case !strings.Contains(t, " server up"):
		titre = fmt.Sprintf("start %d never reached the server: it stopped there (seconds since power on, then what was going on):", m)
	case strings.Contains(t, finIncomplete):
		titre = fmt.Sprintf("start %d reached the server, but the screen or video was still not running after 180 s (seconds since power on, then what was going on):", m)
	default:
		return nil
	}
	lignes := strings.Split(sansCles(t), "\n")
	d := 0
	if len(lignes) > lignesDuBlocage {
		d = len(lignes) - lignesDuBlocage
	}
	out := []string{titre}
	for _, l := range lignes[d:] {
		out = append(out, "  "+l)
	}
	ajouterLigne(chemin, marqueSignale)
	return out
}

// ControleDemarrageCourant : à appeler quand la trace du démarrage en cours
// est finie (185 s après l'allumage au plus). Rend ses lignes si l'écran ou
// la vidéo ne tournaient pas : le journal le dit tout de suite, sans
// attendre le démarrage suivant.
func ControleDemarrageCourant() []string {
	ns := numerosDemarrages()
	if len(ns) == 0 {
		return nil
	}
	return signalerDemarrage(ns[len(ns)-1])
}

// sansCles : retire les lignes « key: » que le pilote Wi-Fi aic8800 écrit au
// noyau (clés de la connexion Wi-Fi en cours, vues dans la trace du 12/12),
// pour les traces écrites avant que le script ne les filtre lui même.
func sansCles(t string) string {
	lignes := strings.Split(t, "\n")
	garde := lignes[:0]
	for _, l := range lignes {
		if !strings.Contains(l, "] key: ") {
			garde = append(garde, l)
		}
	}
	return strings.Join(garde, "\n")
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
		fmt.Fprintf(&b, "===== start %d =====\n%s\n", m, sansCles(strings.TrimRight(string(t), "\n")))
	}
	if b.Len() == 0 {
		return "no boot trace on this KVM\n"
	}
	return b.String()
}
