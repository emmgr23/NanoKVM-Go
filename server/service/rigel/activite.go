package rigel

// Journal d'activité (03/12, Emm : « le log n'affiche jamais rien… il
// faudrait qu'on ait vraiment tout pour déboguer le moindre petit souci »).
//
// Le fichier du jour ne reçoit que les événements rares, et il est plafonné à
// 2 Mo par jour : on ne peut pas y écrire chaque requête. L'activité continue
// (requêtes HTTP, clavier et souris, état du boîtier toutes les 5 s) va donc
// dans une mémoire tournante de 4000 lignes, que le Live interroge chaque
// seconde. Les avertissements et les erreurs vont dans le fichier du jour à la
// place (le Live les reçoit par là, sans doublon), pour rester dans
// « Aujourd'hui ».

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

// EntreeActivite : une ligne, au format du journal (t, src, lvl, msg) avec un
// numéro croissant pour que le Live reparte d'où il s'était arrêté.
type EntreeActivite struct {
	Seq uint64 `json:"seq"`
	T   string `json:"t"`
	Src string `json:"src"`
	Lvl string `json:"lvl"`
	Msg string `json:"msg"`
}

const (
	// 4000 lignes : environ 5 minutes d'activité soutenue (une page web
	// ouverte fait 5 à 10 requêtes par seconde), moins de 1 Mo en mémoire.
	activiteCapacite = 4000
	// À l'ouverture du Live, les 200 dernières lignes : il n'est jamais vide.
	activiteAmorce = 200
	// Un même avertissement HTTP (chemin et code) va au fichier au plus une
	// fois par minute : une page déconnectée qui interroge chaque seconde en
	// 401 remplirait sinon les 2 Mo du jour en quelques heures.
	activiteRepetition = time.Minute
)

// Activite : la mémoire tournante et ce qu'il faut pour la remplir.
type Activite struct {
	Journal string // dossier du journal de Rigel, pour les avertissements

	mu         sync.Mutex
	lignes     []EntreeActivite
	debut      int
	seq        uint64
	vus        map[string]time.Time // dernier passage au fichier, par clé
	entrees    map[string]int       // entrées clavier/souris par genre, depuis le dernier bilan
	erreurE    int
	maintenant func() time.Time
}

// DefaultActivite : celle du serveur.
var DefaultActivite = NouvelleActivite(DefaultDir)

func NouvelleActivite(journal string) *Activite {
	return &Activite{Journal: journal, vus: map[string]time.Time{}, entrees: map[string]int{}, maintenant: time.Now}
}

// Noter ajoute une ligne. warn et error vont au fichier du jour (si cle n'est
// pas vide, au plus une fois par minute pour cette clé ; sinon en mémoire).
func (a *Activite) Noter(src, niveau, msg string) { a.noterCle("", src, niveau, msg) }

func (a *Activite) noterCle(cle, src, niveau, msg string) {
	t := a.maintenant()
	if niveau == "warn" || niveau == "error" {
		a.mu.Lock()
		dernier, vu := a.vus[cle]
		auFichier := cle == "" || !vu || t.Sub(dernier) >= activiteRepetition
		if auFichier && cle != "" {
			a.vus[cle] = t
			// La table reste petite : on l'oublie au-delà de 500 clés.
			if len(a.vus) > 500 {
				a.vus = map[string]time.Time{cle: t}
			}
		}
		a.mu.Unlock()
		if auFichier && a.Journal != "" {
			NoterJournal(a.Journal, src, niveau, msg)
			return
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seq++
	e := EntreeActivite{Seq: a.seq, T: t.Format("2006-01-02T15:04:05.000-07:00"), Src: src, Lvl: niveau, Msg: msg}
	if len(a.lignes) < activiteCapacite {
		a.lignes = append(a.lignes, e)
		return
	}
	a.lignes[a.debut] = e
	a.debut = (a.debut + 1) % activiteCapacite
}

// Depuis rend les lignes après le numéro depuis (0 : les 200 dernières) et le
// numéro à redonner la fois suivante.
func (a *Activite) Depuis(depuis uint64, limite int) ([]EntreeActivite, uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if limite <= 0 || limite > activiteCapacite {
		limite = activiteCapacite
	}
	n := len(a.lignes)
	ordre := make([]EntreeActivite, 0, n)
	for i := 0; i < n; i++ {
		ordre = append(ordre, a.lignes[(a.debut+i)%n])
	}
	if depuis == 0 {
		if len(ordre) > activiteAmorce {
			ordre = ordre[len(ordre)-activiteAmorce:]
		}
		return ordre, a.seq
	}
	sortie := []EntreeActivite{}
	for _, e := range ordre {
		if e.Seq > depuis {
			sortie = append(sortie, e)
		}
	}
	if len(sortie) > limite {
		sortie = sortie[len(sortie)-limite:]
	}
	return sortie, a.seq
}

// cheminsMuets : les requêtes du journal lui-même, sinon le Live se
// remplirait de ses propres interrogations (une par seconde).
func cheminMuet(chemin string) bool {
	return strings.HasPrefix(chemin, "/api/rigel/journal") || strings.HasPrefix(chemin, "/api/rigel/activity")
}

// MiddlewareHTTP note chaque requête : méthode, chemin (jamais la chaîne de
// requête, qui peut porter un jeton), code, durée et adresse du client. Les
// fichiers de la page sont en debug, l'API en info, 4xx en warn, 5xx en error.
// Une connexion longue (WebSocket, flux vidéo) est notée à l'ouverture et à la
// fermeture.
func (a *Activite) MiddlewareHTTP() gin.HandlerFunc {
	return func(c *gin.Context) {
		chemin := c.Request.URL.Path
		if cheminMuet(chemin) {
			c.Next()
			return
		}
		debut := time.Now()
		longue := strings.EqualFold(c.GetHeader("Upgrade"), "websocket") || strings.Contains(chemin, "/stream")
		client := c.ClientIP()
		if longue {
			a.Noter("http", "info", fmt.Sprintf("%s %s opened by %s", c.Request.Method, chemin, client))
		}
		c.Next()
		a.noterRequete(c.Request.Method, chemin, client, longue, c.Writer.Status(), c.Writer.Size(), time.Since(debut))
	}
}

// noterRequete : la ligne d'une requête finie (séparée pour être testée sans
// serveur HTTP).
func (a *Activite) noterRequete(methode, chemin, client string, longue bool, code, taille int, duree time.Duration) {
	niveau := "info"
	switch {
	case code >= 500:
		niveau = "error"
	case code >= 400:
		niveau = "warn"
	case !strings.HasPrefix(chemin, "/api") && !strings.HasPrefix(chemin, "/rigel-apps"):
		niveau = "debug"
	}
	var msg string
	if longue {
		msg = fmt.Sprintf("%s %s closed after %s (%d) %s", methode, chemin, duree.Round(time.Second), code, client)
	} else {
		msg = fmt.Sprintf("%s %s %d %d ms %d B %s", methode, chemin, code, duree.Milliseconds(), taille, client)
	}
	a.noterCle("http "+chemin+" "+strconv.Itoa(code), "http", niveau, msg)
}

// CompterEntree : appelé pour chaque entrée clavier, souris ou tactile (via
// l'observateur du routeur d'entrées). Ne garde que le genre : jamais les
// touches tapées, qui peuvent être un mot de passe.
func (a *Activite) CompterEntree(genre, erreur string) {
	if genre == "" {
		genre = "other"
	}
	a.mu.Lock()
	a.entrees[genre]++
	signaler := false
	if erreur != "" {
		a.erreurE++
		// Une erreur d'entrée sur 50 au fichier : assez pour la voir, sans
		// noyer le journal si le câble USB est débranché pendant un glisser.
		signaler = a.erreurE%50 == 1
	}
	a.mu.Unlock()
	if signaler {
		a.Noter("entrees", "warn", genre+": "+erreur)
	}
}

// bilanEntrees : une ligne toutes les 2 s quand il y a eu des entrées, par
// exemple « relative-pointer 84, keyboard-state 6 ».
func (a *Activite) bilanEntrees() {
	a.mu.Lock()
	if len(a.entrees) == 0 {
		a.mu.Unlock()
		return
	}
	parts := make([]string, 0, len(a.entrees))
	for g, n := range a.entrees {
		parts = append(parts, fmt.Sprintf("%s %d", g, n))
	}
	a.entrees = map[string]int{}
	a.mu.Unlock()
	trierChaines(parts)
	a.Noter("entrees", "info", "last 2 s: "+strings.Join(parts, ", ")+" (keys not recorded)")
}

func trierChaines(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// EtatVideo : largeur, hauteur et images par seconde mesurées.
type EtatVideo func() (largeur, hauteur, ips int)

// Boucle : bilan des entrées toutes les 2 s, état du boîtier toutes les 5 s.
// Un changement de signal vidéo va au fichier du jour.
func (a *Activite) Boucle(video EtatVideo, arret <-chan struct{}) {
	t2 := time.NewTicker(2 * time.Second)
	defer t2.Stop()
	tours := 0
	ancien := ""
	for {
		select {
		case <-arret:
			return
		case <-t2.C:
		}
		a.bilanEntrees()
		tours++
		if tours%3 != 0 { // toutes les 6 s environ (3 tours de 2 s)
			continue
		}
		parts := []string{}
		if video != nil {
			l, h, ips := video()
			signal := "no video signal"
			if l > 0 && h > 0 {
				signal = fmt.Sprintf("%dx%d", l, h)
			}
			if signal != ancien {
				niveau := "info"
				if l == 0 || h == 0 {
					niveau = "warn"
				}
				if ancien != "" || niveau == "warn" {
					NoterJournal(a.Journal, "video", niveau, "video: "+signal)
				}
				ancien = signal
			}
			parts = append(parts, fmt.Sprintf("video %s %d fps", signal, ips))
		}
		parts = append(parts, etatSysteme()...)
		a.Noter("etat", "debug", strings.Join(parts, " · "))
	}
}

// etatSysteme : charge, mémoire, température et Wi-Fi, lus dans /proc et /sys.
// Ce qui manque est simplement omis.
func etatSysteme() []string {
	parts := []string{}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			parts = append(parts, "load "+f[0])
		}
	}
	if total, dispo := lireMemoire(); total > 0 {
		parts = append(parts, fmt.Sprintf("RAM %d %% used", 100-100*dispo/total))
	}
	if b, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		if v, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
			parts = append(parts, fmt.Sprintf("%.1f °C", float64(v)/1000))
		}
	}
	if f, err := os.Open("/proc/net/wireless"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			champs := strings.Fields(sc.Text())
			// « wlan0: 0000 54. -56. -256 … » : le 4e champ est le niveau.
			if len(champs) >= 4 && strings.HasSuffix(champs[0], ":") {
				parts = append(parts, "Wi-Fi "+strings.TrimSuffix(champs[3], ".")+" dBm")
				break
			}
		}
		f.Close()
	}
	return parts
}

func lireMemoire() (total, dispo int) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		champs := strings.Fields(sc.Text())
		if len(champs) < 2 {
			continue
		}
		v, _ := strconv.Atoi(champs[1])
		switch champs[0] {
		case "MemTotal:":
			total = v
		case "MemAvailable:":
			dispo = v
		}
	}
	return total, dispo
}

// HandlerActivite : GET /api/rigel/activity?since=N&limit=M.
func (a *Activite) HandlerActivite(c *gin.Context) {
	depuis, _ := strconv.ParseUint(c.Query("since"), 10, 64)
	limite, _ := strconv.Atoi(c.Query("limit"))
	lignes, suivant := a.Depuis(depuis, limite)
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"entries": lignes, "next": suivant})
}
