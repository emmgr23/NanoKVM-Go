package rigel

// Journal d'activité (03/12, Emm : « le log n'affiche jamais rien… il
// faudrait qu'on ait vraiment tout pour déboguer le moindre petit souci »).
//
// Le fichier du jour ne reçoit que les événements rares, et il est plafonné à
// 2 Mo par jour : on ne peut pas y écrire chaque requête. L'activité continue
// (requêtes HTTP, clavier et souris, état du boîtier toutes les 6 s) va dans
// une mémoire tournante de 4000 lignes, que le Live interroge chaque seconde,
// et dans son propre fichier sur le boîtier (/var/lib/rigel/activite, un par
// jour, 20 Mo au plus, 3 jours gardés). Le fichier est la mémoire qui survit :
// le 03/12, débrancher le boîtier du Mac l'a éteint, et 26 minutes d'activité
// gardées seulement en mémoire ont disparu. Au démarrage, la mémoire repart
// des 200 dernières lignes du fichier. Les avertissements et les erreurs vont
// dans le fichier du journal à la place (le Live les reçoit par là, sans
// doublon), pour rester dans « Aujourd'hui ».

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	// Fichier d'activité : 20 Mo par jour. Une ligne fait environ 100 octets
	// et la page web ouverte en produit jusqu'à 5 par seconde, soit 1,8 Mo
	// par heure : 20 Mo couvrent 11 h de page ouverte. 3 jours gardés, 60 Mo
	// au plus sur la carte.
	activiteMaxJour   = 20 << 20
	activiteJoursGard = 3
)

// DossierActivite : où le serveur écrit l'activité sur le boîtier.
const DossierActivite = "/var/lib/rigel/activite"

// Activite : la mémoire tournante et ce qu'il faut pour la remplir.
type Activite struct {
	Journal string // dossier du journal de Rigel, pour les avertissements
	Dossier string // dossier des fichiers d'activité ("" : mémoire seule)

	mu         sync.Mutex
	lignes     []EntreeActivite
	debut      int
	seq        uint64
	vus        map[string]time.Time // dernier passage au fichier, par clé
	entrees    map[string]int       // entrées clavier/souris par genre, depuis le dernier bilan
	erreurE    int
	maintenant func() time.Time

	fichier       *os.File
	jourFichier   string
	tailleFichier int64
	plein         bool

	// Horloge pas encore réglée (04/12) : le boîtier n'a pas de pile, chaque
	// démarrage repart d'une heure enregistrée (09:48:07 pour les trois
	// démarrages du 04/12 au matin) puis saute d'environ une heure, mesuré à
	// 42 s d'allumage. Les lignes d'avant le saut vont dans attente.jsonl,
	// puis au fichier du jour remises à la bonne heure (HorlogeReglee).
	AttendreHorloge bool
	attente         bool
	seqDemarrage    uint64
	fichierAttente  *os.File

	// Interrogations répétées (GET réussis sur la même adresse) : la
	// première est notée, les suivantes comptées pendant 1 min.
	sondes map[string]*sondeHTTP
}

type sondeHTTP struct {
	vu time.Time
	n  int
}

// DefaultActivite : celle du serveur.
var DefaultActivite = func() *Activite {
	a := NouvelleActivite(DefaultDir)
	a.Dossier = DossierActivite
	a.AttendreHorloge = true
	return a
}()

func NouvelleActivite(journal string) *Activite {
	return &Activite{Journal: journal, vus: map[string]time.Time{}, entrees: map[string]int{}, sondes: map[string]*sondeHTTP{}, maintenant: time.Now}
}

// Noter ajoute une ligne. warn et error vont au fichier du jour (si cle n'est
// pas vide, au plus une fois par minute pour cette clé ; sinon en mémoire).
func (a *Activite) Noter(src, niveau, msg string) { a.noterCle("", src, niveau, msg) }

// NoterMemoire : la ligne va seulement en mémoire (vue Live), pas au
// fichier du jour. Pour les états répétés qui n'apprennent rien de plus
// toutes les 6 s.
func (a *Activite) NoterMemoire(src, niveau, msg string) {
	t := a.maintenant()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seq++
	a.ajouterMemoire(EntreeActivite{Seq: a.seq, T: t.Format(formatActivite), Src: src, Lvl: niveau, Msg: msg})
}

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
	e := EntreeActivite{Seq: a.seq, T: t.Format(formatActivite), Src: src, Lvl: niveau, Msg: msg}
	a.ecrireFichier(t, e)
	a.ajouterMemoire(e)
}

// ajouterMemoire : à appeler avec a.mu tenu.
func (a *Activite) ajouterMemoire(e EntreeActivite) {
	if len(a.lignes) < activiteCapacite {
		a.lignes = append(a.lignes, e)
		return
	}
	a.lignes[a.debut] = e
	a.debut = (a.debut + 1) % activiteCapacite
}

// ecrireFichier ajoute la ligne au fichier du jour (a.mu tenu). Écriture
// directe, sans tampon : une coupure de courant ne perd que la ligne en cours.
func (a *Activite) ecrireFichier(t time.Time, e EntreeActivite) {
	if a.Dossier == "" {
		return
	}
	if a.attente {
		a.ecrireAttente(e)
		return
	}
	jour := t.Format("2006-01-02")
	if jour != a.jourFichier || a.fichier == nil {
		if a.fichier != nil {
			a.fichier.Close()
			a.fichier = nil
		}
		a.jourFichier = jour
		a.plein = false
		if os.MkdirAll(a.Dossier, 0o755) != nil {
			return
		}
		f, err := os.OpenFile(filepath.Join(a.Dossier, jour+".jsonl"), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
		if err != nil {
			return
		}
		a.fichier = f
		a.tailleFichier = 0
		if info, err := f.Stat(); err == nil {
			a.tailleFichier = info.Size()
		}
		a.purger(t)
	}
	if a.plein {
		return
	}
	ligne, err := json.Marshal(struct {
		T   string `json:"t"`
		Src string `json:"src"`
		Lvl string `json:"lvl"`
		Msg string `json:"msg"`
	}{e.T, e.Src, e.Lvl, e.Msg})
	if err != nil {
		return
	}
	if a.tailleFichier+int64(len(ligne))+1 > activiteMaxJour {
		a.plein = true
		NoterJournal(a.Journal, "activite", "warn", "activity file full for today (20 MB): the rest stays in memory only")
		return
	}
	if n, err := a.fichier.Write(append(ligne, '\n')); err == nil {
		a.tailleFichier += int64(n)
	}
}

// purger efface les fichiers d'activité de plus de 3 jours.
func (a *Activite) purger(t time.Time) {
	limite := t.AddDate(0, 0, -activiteJoursGard).Format("2006-01-02")
	noms, _ := os.ReadDir(a.Dossier)
	for _, n := range noms {
		nom := strings.TrimSuffix(n.Name(), ".jsonl")
		if ValidDay(nom) && nom < limite {
			os.Remove(filepath.Join(a.Dossier, n.Name()))
		}
	}
}

// formatActivite : format de l'heure des lignes.
const formatActivite = "2006-01-02T15:04:05.000-07:00"

// Au plus 20 000 lignes relues de attente.jsonl (le fichier ne vit que le
// temps du réglage de l'horloge, 42 s mesurées, soit quelques centaines).
const attenteMax = 20000

func (a *Activite) cheminAttente() string { return filepath.Join(a.Dossier, "attente.jsonl") }

// ecrireAttente : a.mu tenu.
func (a *Activite) ecrireAttente(e EntreeActivite) {
	if a.fichierAttente == nil {
		if os.MkdirAll(a.Dossier, 0o755) != nil {
			return
		}
		f, err := os.OpenFile(a.cheminAttente(), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
		if err != nil {
			return
		}
		a.fichierAttente = f
	}
	ligne, err := json.Marshal(struct {
		T   string `json:"t"`
		Src string `json:"src"`
		Lvl string `json:"lvl"`
		Msg string `json:"msg"`
	}{e.T, e.Src, e.Lvl, e.Msg})
	if err == nil {
		_, _ = a.fichierAttente.Write(append(ligne, '\n'))
	}
}

// viderAttente verse attente.jsonl au fichier du jour, chaque ligne décalée
// de ecart ; rend le nombre de lignes versées. a.mu tenu.
func (a *Activite) viderAttente(ecart time.Duration) int {
	if a.fichierAttente != nil {
		a.fichierAttente.Close()
		a.fichierAttente = nil
	}
	lignes := lireActivite(a.cheminAttente(), attenteMax)
	if a.attente {
		// Le journal attend la même horloge (NoterJournal, 26/12).
		JournalHorlogeReglee(ecart)
	}
	a.attente = false
	for _, e := range lignes {
		t, err := time.Parse(formatActivite, e.T)
		if err != nil {
			continue
		}
		t = t.Add(ecart)
		e.T = t.Format(formatActivite)
		a.ecrireFichier(t, e)
	}
	os.Remove(a.cheminAttente())
	return len(lignes)
}

// HorlogeReglee : l'horloge vient de sauter de ecart (0 : elle est jugée
// juste sans saut). Les lignes de ce démarrage écrites avec l'ancienne heure
// sont remises à l'heure, en mémoire et au fichier ; rend leur nombre.
func (a *Activite) HorlogeReglee(ecart time.Duration) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.attente {
		return 0
	}
	maintenant := a.maintenant()
	for i := range a.lignes {
		e := &a.lignes[i]
		if e.Seq <= a.seqDemarrage {
			continue
		}
		t, err := time.Parse(formatActivite, e.T)
		if err != nil {
			continue
		}
		// Seulement les lignes d'avant le saut : elles sont à au moins
		// ecart/2 de l'heure nouvelle (celles notées entre le saut et sa
		// détection, 2 s au plus, sont déjà justes).
		d := maintenant.Sub(t)
		if (ecart > 0 && d > ecart/2) || (ecart < 0 && d < ecart/2) {
			e.T = t.Add(ecart).Format(formatActivite)
		}
	}
	return a.viderAttente(ecart)
}

// Charger remet en mémoire les 200 dernières lignes du fichier du jour, pour
// que le Live montre ce qui s'est passé avant un redémarrage.
func (a *Activite) Charger() {
	if a.Dossier == "" {
		return
	}
	a.mu.Lock()
	recuperees := 0
	if a.AttendreHorloge {
		// Démarrage précédent coupé avant le réglage de l'horloge (câble
		// débranché) : ses lignes sont gardées, avec l'heure enregistrée.
		if _, err := os.Stat(a.cheminAttente()); err == nil {
			recuperees = a.viderAttente(0)
		}
	}
	a.mu.Unlock()
	lignes := lireActivite(filepath.Join(a.Dossier, a.maintenant().Format("2006-01-02")+".jsonl"), activiteAmorce)
	a.mu.Lock()
	for _, e := range lignes {
		a.seq++
		e.Seq = a.seq
		a.ajouterMemoire(e)
	}
	a.seqDemarrage = a.seq
	a.attente = a.AttendreHorloge
	a.mu.Unlock()
	if recuperees > 0 {
		a.Noter("horloge", "info", fmt.Sprintf("previous start ended before the clock was set: %d lines kept with the saved time", recuperees))
	}
}

// lireActivite rend les max dernières lignes d'un fichier d'activité.
func lireActivite(chemin string, max int) []EntreeActivite {
	f, err := os.Open(chemin)
	if err != nil {
		return nil
	}
	defer f.Close()
	sortie := []EntreeActivite{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), maxLine)
	for sc.Scan() {
		var e EntreeActivite
		// Une coupure de courant laisse des octets nuls à la place des
		// dernières lignes (152 mesurés le 20/12) ; la ligne écrite au
		// démarrage suivant les suit sans retour à la ligne. On les retire
		// pour ne pas perdre cette ligne.
		ligne := bytes.TrimLeft(sc.Bytes(), "\x00")
		if json.Unmarshal(ligne, &e) != nil || e.T == "" {
			continue
		}
		sortie = append(sortie, e)
		if len(sortie) > 2*max {
			sortie = append([]EntreeActivite(nil), sortie[len(sortie)-max:]...)
		}
	}
	if len(sortie) > max {
		sortie = sortie[len(sortie)-max:]
	}
	return sortie
}

// NoterDemarrage : une ligne au journal (donc dans « Aujourd'hui ») quand le
// serveur démarre, avec le temps depuis l'allumage du boîtier. Moins de 3 min :
// le boîtier vient de s'allumer (câble rebranché, coupure de courant).
func (a *Activite) NoterDemarrage() {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return
	}
	champs := strings.Fields(string(b))
	if len(champs) == 0 {
		return
	}
	sec, err := strconv.ParseFloat(champs[0], 64)
	if err != nil {
		return
	}
	duree := time.Duration(sec) * time.Second
	// 10/12 : démarrage d'avant resté bloqué (logo), voir demarrages.go.
	lignes, probleme := RapportDemarrages(champs[0])
	niveau := "info"
	if probleme {
		niveau = "warn"
	}
	// Rapport de démarrage dans l'activité seulement (11/12) : le serveur
	// part 14 s après l'allumage, avant que l'horloge sans pile soit à
	// l'heure. Le journal l'aurait rangé au jour et à l'heure fausse (le
	// 10/12 à 21:26 pour un démarrage du 11/12) ; l'activité remet ces
	// lignes à l'heure dès que l'horloge se règle (HorlogeReglee). La vue
	// Aujourd'hui et le Live montrent les deux.
	for _, l := range lignes {
		a.noterActivite("demarrage", niveau, l)
	}
	// Une ligne de démarrage dans l'activité aussi, pour séparer les
	// démarrages quand leurs heures se chevauchent (horloge sans pile).
	a.Noter("demarrage", "info", fmt.Sprintf("--- server started, box up for %s ---", duree.Round(time.Second)))
	if duree < 3*time.Minute {
		NoterJournal(a.Journal, "demarrage", "warn", fmt.Sprintf("box powered on %s ago (power cut or cable plugged back): server started", duree))
	} else {
		NoterJournal(a.Journal, "demarrage", "info", fmt.Sprintf("server started, box up for %s", duree.Round(time.Minute)))
	}
	// La trace du démarrage en cours finit au plus tard 180 s après son
	// départ (rigel-demarrage.sh) : on la relit à 200 s d'allumage.
	if attente := 200*time.Second - duree; attente > 0 {
		time.AfterFunc(attente, a.controlerDemarrage)
	} else {
		go a.controlerDemarrage()
	}
}

func (a *Activite) controlerDemarrage() {
	for _, l := range ControleDemarrageCourant() {
		a.noterActivite("demarrage", "warn", l)
	}
}

// noterActivite : une ligne dans l'activité quel que soit son niveau (Noter
// envoie les avertissements au journal à la place).
func (a *Activite) noterActivite(src, niveau, msg string) {
	t := a.maintenant()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seq++
	e := EntreeActivite{Seq: a.seq, T: t.Format(formatActivite), Src: src, Lvl: niveau, Msg: msg}
	a.ecrireFichier(t, e)
	a.ajouterMemoire(e)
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
		// Flux d'évènements (SSE) aussi (13/12) : /api/ai/services/events
		// sortait comme une requête de 126 s dans le journal d'Emm.
		longue := strings.EqualFold(c.GetHeader("Upgrade"), "websocket") || strings.Contains(chemin, "/stream") ||
			strings.Contains(c.GetHeader("Accept"), "text/event-stream") || strings.HasSuffix(chemin, "/events")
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
	// Interrogation répétée (04/12 : pointer-mode toutes les 3 s, retention
	// toutes les 6 s, la moitié des lignes du Live d'Emm) : comptée, puis
	// résumée chaque minute par bilanSondes. Une requête lente (500 ms ou
	// plus) est toujours notée.
	if methode == "GET" && !longue && code < 400 && niveau == "info" && duree < 500*time.Millisecond {
		t := a.maintenant()
		a.mu.Lock()
		if s := a.sondes[chemin]; s != nil && t.Sub(s.vu) < time.Minute {
			s.n++
			a.mu.Unlock()
			return
		}
		a.sondes[chemin] = &sondeHTTP{vu: t}
		if len(a.sondes) > 200 {
			a.sondes = map[string]*sondeHTTP{chemin: {vu: t}}
		}
		a.mu.Unlock()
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

// bilanSondes : une ligne par minute pour les interrogations comptées, par
// exemple « repeated GET in the last minute: /api/hid/pointer-mode 19 ».
func (a *Activite) bilanSondes() {
	t := a.maintenant()
	a.mu.Lock()
	parts := []string{}
	for chemin, s := range a.sondes {
		if s.n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", chemin, s.n))
			s.n = 0
			s.vu = t
		} else if t.Sub(s.vu) >= time.Minute {
			delete(a.sondes, chemin)
		}
	}
	a.mu.Unlock()
	if len(parts) == 0 {
		return
	}
	trierChaines(parts)
	a.Noter("http", "info", "repeated GET in the last minute (200, not listed one by one): "+strings.Join(parts, ", "))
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
	// Saut d'horloge (03/12) : le boîtier n'a pas de pile, son horloge repart
	// d'une heure enregistrée à chaque démarrage puis se remet à l'heure. Les
	// lignes de plusieurs démarrages se retrouvaient mêlées aux mêmes minutes
	// dans le journal d'Emm. On compare l'heure murale au temps monotone : un
	// écart de plus de 60 s entre deux tours de 2 s est un réglage d'horloge.
	reference := time.Now()
	depart := reference
	usb := map[string]string{}
	alim := map[string]string{}
	for {
		select {
		case <-arret:
			return
		case <-t2.C:
		}
		maintenant := time.Now()
		if msg, ecart := sautHorloge(maintenant.Sub(reference), time.Duration(maintenant.UnixNano()-reference.UnixNano())); msg != "" {
			if n := a.HorlogeReglee(ecart) + JournalHorlogeReglee(ecart); n > 0 {
				msg += fmt.Sprintf(", %d lines of this start moved to the right time", n)
			}
			a.Noter("horloge", "info", msg)
		}
		reference = maintenant
		// Pas de saut 150 s après le départ du serveur : l'horloge est jugée
		// juste (saut mesuré 30 s après le départ le 04/12, 5 fois de marge).
		if maintenant.Sub(depart) >= 150*time.Second {
			a.HorlogeReglee(0)
			JournalHorlogeReglee(0)
		}
		a.bilanEntrees()
		if tours%30 == 29 { // une fois par minute (30 tours de 2 s)
			a.bilanSondes()
		}
		a.suivreUSB(usb)
		a.suivreAlimentation(alim)
		tours++
		if tours%3 != 0 { // toutes les 6 s environ (3 tours de 2 s)
			continue
		}
		parts := []string{}
		calme := false
		if video != nil {
			l, h, ips := video()
			// Personne ne regarde (0 image/s) : une ligne par minute au lieu
			// d'une toutes les 6 s. Le journal d'Emm du 10/12 en avait 6 000
			// pour 10 h de boîtier au repos (11/12).
			calme = ips == 0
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
		if calme && tours%30 != 0 { // 30 tours de 2 s : une minute
			continue
		}
		parts = append(parts, etatSysteme()...)
		// Au fichier une fois par minute, en mémoire (vue Live) toutes les
		// 6 s. Mesuré le 19/12, vidéo ouverte : 244 Ko écrits par minute sur
		// la mémoire du boîtier pour 1,7 Ko de lignes (chaque ligne de 170
		// octets déclenche son propre commit ext4 de 5 s), soit 350 Mo par
		// jour d'usure pour une ligne d'état.
		if tours%30 == 0 { // 30 tours de 2 s : une minute
			a.Noter("etat", "debug", strings.Join(parts, " · "))
		} else {
			a.NoterMemoire("etat", "debug", strings.Join(parts, " · "))
		}
	}
}

// sautHorloge : message si l'heure murale a avancé ou reculé de plus de 60 s
// de plus que le temps monotone (Sub sur deux time.Now est monotone,
// UnixNano est l'heure murale) ; vide sinon.
func sautHorloge(monotone, murale time.Duration) (string, time.Duration) {
	ecart := murale - monotone
	if ecart > time.Minute || ecart < -time.Minute {
		return fmt.Sprintf("clock changed by %+d s", int64(ecart/time.Second)), ecart
	}
	return "", 0
}

// MotifUDC : état du lien USB avec l'ordinateur, côté gadget (noyau Linux :
// « configured » branché et reconnu, « not attached » débranché,
// « suspended » ordinateur en veille).
var MotifUDC = "/sys/class/udc/*/state"

// suivreUSB note chaque changement d'état du lien USB dans le journal (il reste
// dans « Aujourd'hui ») : débrancher le Mac, brancher un iPhone, la veille.
func (a *Activite) suivreUSB(avant map[string]string) {
	chemins, _ := filepath.Glob(MotifUDC)
	for _, c := range chemins {
		b, err := os.ReadFile(c)
		if err != nil {
			continue
		}
		etat := strings.TrimSpace(string(b))
		ancien, vu := avant[c]
		avant[c] = etat
		if vu && ancien == etat {
			continue
		}
		niveau := "info"
		if etat == "not attached" {
			niveau = "warn"
		}
		nom := filepath.Base(filepath.Dir(c))
		if vu {
			NoterJournal(a.Journal, "usb", niveau, fmt.Sprintf("USB link to the computer (%s): %s -> %s", nom, ancien, etat))
		} else {
			NoterJournal(a.Journal, "usb", "info", fmt.Sprintf("USB link to the computer (%s): %s", nom, etat))
		}
	}
}

// MotifAlimentation : sources d'alimentation vues par le noyau (batterie,
// secteur, USB), si le boîtier en déclare.
var MotifAlimentation = "/sys/class/power_supply/*"

// suivreAlimentation note les changements de branchement et d'état de charge,
// et la batterie par paliers de 10 %.
func (a *Activite) suivreAlimentation(avant map[string]string) {
	dossiers, _ := filepath.Glob(MotifAlimentation)
	for _, d := range dossiers {
		lire := func(n string) string {
			b, err := os.ReadFile(filepath.Join(d, n))
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(b))
		}
		parts := []string{}
		if v := lire("online"); v != "" {
			parts = append(parts, "online "+v)
		}
		if v := lire("status"); v != "" {
			parts = append(parts, v)
		}
		if v := lire("capacity"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				parts = append(parts, fmt.Sprintf("battery about %d %%", n/10*10))
			}
		}
		if len(parts) == 0 {
			continue
		}
		etat := strings.Join(parts, ", ")
		ancien, vu := avant[d]
		avant[d] = etat
		if vu && ancien == etat {
			continue
		}
		NoterJournal(a.Journal, "alimentation", "info", fmt.Sprintf("power %s: %s", filepath.Base(d), etat))
	}
}

// etatSysteme : charge, mémoire, température et Wi-Fi, lus dans /proc et /sys.
// Ce qui manque est simplement omis.
func etatSysteme() []string {
	parts := []string{}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			if v, err := strconv.ParseFloat(f[0], 64); err == nil {
				parts = append(parts, "up "+(time.Duration(v)*time.Second).String())
			}
		}
	}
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
// Avec day=AAAA-MM-JJ : tout le fichier d'activité de ce jour (20 000 lignes
// au plus, les dernières), pour les vues Aujourd'hui et les jours d'avant.
func (a *Activite) HandlerActivite(c *gin.Context) {
	if jour := c.Query("day"); jour != "" {
		var rsp proto.Response
		if !ValidDay(jour) || a.Dossier == "" {
			rsp.OkRspWithData(c, gin.H{"entries": []EntreeActivite{}, "next": 0})
			return
		}
		rsp.OkRspWithData(c, gin.H{"entries": lireActivite(filepath.Join(a.Dossier, jour+".jsonl"), 20000), "next": 0})
		return
	}
	depuis, _ := strconv.ParseUint(c.Query("since"), 10, 64)
	limite, _ := strconv.Atoi(c.Query("limit"))
	lignes, suivant := a.Depuis(depuis, limite)
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"entries": lignes, "next": suivant})
}
