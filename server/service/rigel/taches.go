package rigel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Tâches planifiées (V5) et « Essayer de réveiller » (Q9).
//
// Une tâche part à heure fixe, les jours choisis, à l'heure locale du
// boîtier : réveiller le Mac, lancer une commande sur le Mac (lien Mac),
// redémarrer le Mac, ou appeler l'outil d'une application. Chaque passage va
// au journal (source « taches ») avec son résultat ; un échec lève aussi une
// alerte.

var (
	FichierTaches     = "/etc/kvm/rigel_taches.json"
	FichierEtatTaches = "/var/lib/rigel/taches_etat.json"
	// Réveil USB : l'attribut srp du contrôleur appelle usb_gadget_wakeup()
	// (noyau Linux, udc core). La configuration de Sipeed annonce le réveil à
	// distance (usbdev.sh : bmAttributes 0xA0).
	MotifSrp = "/sys/class/udc/*/srp"
)

// 32 tâches au plus : bien plus que l'usage, et la liste reste lisible.
const tachesMax = 32

var (
	reHeure      = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
	actionsTache = map[string]bool{"wake": true, "mac_run": true, "mac_restart": true, "app_call": true}
)

type Tache struct {
	ID       string          `json:"id"`
	Nom      string          `json:"name"`
	Heure    string          `json:"time"` // « HH:MM », heure locale du boîtier
	Jours    []int           `json:"days"` // 0 dimanche à 6 samedi ; vide : tous les jours
	Action   string          `json:"action"`
	Commande string          `json:"command,omitempty"` // mac_run
	Outil    string          `json:"tool,omitempty"`    // app_call : app_<dossier>_<outil>
	Args     json.RawMessage `json:"args,omitempty"`    // app_call
	Active   bool            `json:"enabled"`
}

type EtatTache struct {
	Dernier  int64  `json:"last_run"`
	Resultat string `json:"last_result"`
	OK       bool   `json:"ok"`
}

func ValiderTache(t *Tache) error {
	t.Nom = strings.TrimSpace(t.Nom)
	if t.Nom == "" || len([]rune(t.Nom)) > 60 {
		return fmt.Errorf("name: 1 to 60 characters")
	}
	if !reHeure.MatchString(t.Heure) {
		return fmt.Errorf("time: HH:MM expected")
	}
	for _, j := range t.Jours {
		if j < 0 || j > 6 {
			return fmt.Errorf("days: 0 (Sunday) to 6 expected")
		}
	}
	if !actionsTache[t.Action] {
		return fmt.Errorf("action: wake, mac_run, mac_restart or app_call expected")
	}
	if t.Action == "mac_run" && strings.TrimSpace(t.Commande) == "" {
		return fmt.Errorf("command expected")
	}
	if t.Action == "app_call" && !strings.HasPrefix(t.Outil, "app_") {
		return fmt.Errorf("tool expected")
	}
	if t.ID == "" {
		b := make([]byte, 4)
		_, _ = rand.Read(b)
		t.ID = hex.EncodeToString(b)
	}
	return nil
}

func LireTaches() []Tache {
	var l []Tache
	if b, err := os.ReadFile(FichierTaches); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	if l == nil {
		l = []Tache{}
	}
	return l
}

func EcrireTaches(l []Tache) error {
	if len(l) > tachesMax {
		return fmt.Errorf("%d tasks at most", tachesMax)
	}
	for i := range l {
		if err := ValiderTache(&l[i]); err != nil {
			return fmt.Errorf("%s: %w", l[i].Nom, err)
		}
	}
	b, _ := json.MarshalIndent(l, "", " ")
	return ecrireAtomique(FichierTaches, b)
}

// Due : la tâche part-elle à cette minute ?
func (t Tache) Due(m time.Time) bool {
	if !t.Active || m.Format("15:04") != t.Heure {
		return false
	}
	if len(t.Jours) == 0 {
		return true
	}
	for _, j := range t.Jours {
		if int(m.Weekday()) == j {
			return true
		}
	}
	return false
}

// Planificateur : une vérification toutes les 20 s, chaque tâche au plus une
// fois par minute.
type Planificateur struct {
	Mac     *Mac
	Pont    *Pont
	Alertes *Alertes
	Journal string
	// Appel d'un outil d'application (outils.go), branché par DemarrerApplis.
	AppelerOutil func(ctx context.Context, nom string, args json.RawMessage) (string, error)
	mu           sync.Mutex
	faites       map[string]string // id -> minute déjà faite
	etat         map[string]EtatTache
	maintenant   func() time.Time
}

func NouveauPlanificateur(m *Mac, p *Pont, a *Alertes, journal string) *Planificateur {
	pl := &Planificateur{Mac: m, Pont: p, Alertes: a, Journal: journal, faites: map[string]string{}, maintenant: time.Now}
	pl.etat = map[string]EtatTache{}
	if b, err := os.ReadFile(FichierEtatTaches); err == nil {
		_ = json.Unmarshal(b, &pl.etat)
	}
	return pl
}

func (pl *Planificateur) Boucle(ctx context.Context) {
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for {
		pl.Tour(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (pl *Planificateur) Tour(ctx context.Context) {
	m := pl.maintenant()
	minute := m.Format("2006-01-02 15:04")
	for _, t := range LireTaches() {
		if !t.Due(m) {
			continue
		}
		pl.mu.Lock()
		deja := pl.faites[t.ID] == minute
		pl.faites[t.ID] = minute
		pl.mu.Unlock()
		if !deja {
			go pl.Lancer(ctx, t)
		}
	}
}

// Lancer : exécute la tâche maintenant (heure prévue ou bouton « Lancer »).
func (pl *Planificateur) Lancer(ctx context.Context, t Tache) EtatTache {
	ctx, annuler := context.WithTimeout(ctx, 2*time.Minute)
	defer annuler()
	var res string
	var err error
	switch t.Action {
	case "wake":
		res = strings.Join(Reveiller(pl.Pont), "; ")
	case "mac_run", "mac_restart":
		cmd := t.Commande
		if t.Action == "mac_restart" {
			// Redémarrage demandé à la session ouverte, sans mot de passe
			// administrateur ; macOS peut demander de confirmer une
			// application qui refuse de quitter.
			cmd = `osascript -e 'tell application "System Events" to restart'`
		}
		var r ResultatMac
		r, err = pl.Mac.Executer(ctx, cmd, 90*time.Second)
		if err == nil {
			res = fmt.Sprintf("exit %d: %s", r.Code, tronquer(strings.TrimSpace(r.Sortie), 200))
			if r.Code != 0 {
				err = fmt.Errorf("exit %d", r.Code)
			}
		}
	case "app_call":
		if pl.AppelerOutil == nil {
			err = fmt.Errorf("apps not available")
		} else {
			res, err = pl.AppelerOutil(ctx, t.Outil, t.Args)
			res = tronquer(res, 200)
		}
	}
	e := EtatTache{Dernier: pl.maintenant().Unix(), Resultat: res, OK: err == nil}
	if err != nil {
		e.Resultat = strings.TrimSpace(err.Error() + " " + res)
		NoterJournal(pl.Journal, "taches", "error", t.Nom+": "+e.Resultat)
		if pl.Alertes != nil {
			pl.Alertes.Lever("app", "warn", "Scheduled task failed: "+t.Nom, "", "taches")
		}
	} else {
		NoterJournal(pl.Journal, "taches", "info", t.Nom+": "+res)
	}
	pl.mu.Lock()
	pl.etat[t.ID] = e
	b, _ := json.MarshalIndent(pl.etat, "", " ")
	pl.mu.Unlock()
	_ = os.MkdirAll(filepath.Dir(FichierEtatTaches), 0o755)
	_ = ecrireAtomique(FichierEtatTaches, b)
	return e
}

// Reveiller (Q9) : réveil USB, puis Maj seule et un mouvement de souris d'un
// point aller-retour ; ce qui a été fait est rendu pour le journal.
func Reveiller(p *Pont) []string {
	var fait []string
	if l, _ := filepath.Glob(MotifSrp); len(l) > 0 {
		if err := os.WriteFile(l[0], []byte("1"), 0o200); err == nil {
			fait = append(fait, "usb remote wakeup sent")
		} else {
			fait = append(fait, "usb remote wakeup refused: "+err.Error())
		}
	} else {
		fait = append(fait, "usb remote wakeup: no controller")
	}
	if p != nil && p.Touches != nil {
		if err := p.Touches([]string{"ShiftLeft"}); err == nil {
			fait = append(fait, "shift pressed")
		} else {
			fait = append(fait, "shift: "+err.Error())
		}
	}
	if p != nil && p.Souris != nil {
		err := p.Souris(1, 0)
		if err == nil {
			err = p.Souris(-1, 0)
		}
		if err == nil {
			fait = append(fait, "mouse moved")
		} else {
			fait = append(fait, "mouse: "+err.Error())
		}
	}
	return fait
}

// API : GET /api/rigel/tasks -> {tasks, state} ; POST {tasks} (liste
// entière) ; POST /api/rigel/tasks/run {id} ; POST /api/rigel/wake.
func (s *ServiceApplis) Taches(c *gin.Context) {
	var rsp proto.Response
	s.Planif.mu.Lock()
	etat := map[string]EtatTache{}
	for k, v := range s.Planif.etat {
		etat[k] = v
	}
	s.Planif.mu.Unlock()
	rsp.OkRspWithData(c, gin.H{"tasks": LireTaches(), "state": etat, "now": time.Now().Format("15:04")})
}

func (s *ServiceApplis) RegleTaches(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Taches []Tache `json:"tasks"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid tasks")
		return
	}
	if err := EcrireTaches(req.Taches); err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	NoterJournal(s.Journal, "taches", "info", fmt.Sprintf("%d scheduled tasks saved", len(req.Taches)))
	rsp.OkRspWithData(c, gin.H{"tasks": LireTaches()})
}

func (s *ServiceApplis) LancerTache(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		ID string `json:"id"`
	}
	_ = c.ShouldBindJSON(&req)
	for _, t := range LireTaches() {
		if t.ID == req.ID {
			e := s.Planif.Lancer(c.Request.Context(), t)
			rsp.OkRspWithData(c, gin.H{"state": e})
			return
		}
	}
	rsp.ErrRsp(c, -1, "unknown task")
}

func (s *ServiceApplis) Reveil(c *gin.Context) {
	var rsp proto.Response
	fait := Reveiller(s.Pont)
	NoterJournal(s.Journal, "reveil", "info", strings.Join(fait, "; "))
	rsp.OkRspWithData(c, gin.H{"done": fait})
}
