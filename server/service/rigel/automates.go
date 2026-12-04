package rigel

// Macros, scénarios et guetteurs d'écran (F2, A1, A2, 04/12).
//
// - Macro : suite de raccourcis ou texte enregistré, rejoué par le clavier
//   virtuel du boîtier, donc aussi dans le BIOS, GRUB ou la saisie de
//   VeraCrypt avant démarrage (demande vue sur le forum de GL.iNet le
//   13/11/2026 ; JetKVM en a, jusqu'à 25 de 10 touches).
// - Scénario : étapes (touches, texte, clic, attente d'un changement, d'un
//   écran stable ou d'un texte) rejouées en regardant l'écran, sur n'importe
//   quel appareil branché.
// - Guetteur : zone surveillée en arrière-plan ; alerte quand elle change,
//   cesse de changer, affiche ou n'affiche plus un texte.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var (
	FichierMacros    = "/var/lib/rigel/macros.json"
	FichierScenarios = "/var/lib/rigel/scenarios.json"
	FichierGuetteurs = "/var/lib/rigel/guetteurs.json"
)

// Limites : 50 macros de 32 raccourcis de 8 touches (le rapport clavier USB
// porte 6 touches et 8 modificateurs), 4 000 caractères de texte ; 30
// scénarios de 100 étapes ; 20 guetteurs.
const (
	macrosMax      = 50
	combosMax      = 32
	touchesMax     = 8
	texteMax       = 4000
	scenariosMax   = 30
	etapesMax      = 100
	guetteursMax   = 20
	pauseDefautMs  = 80
	attenteMaxMs   = 10 * 60 * 1000 // 10 min au plus pour une attente
	periodeMinS    = 2              // capture d'une zone : au plus une toutes les 2 s
	periodeTexteS  = 10             // lecture du texte : au plus une toutes les 10 s (NPU partagé)
	reposDefautS   = 300            // 5 min entre deux alertes d'un même guetteur
	stableDefautS  = 10             // « a cessé de changer » : 10 s sans changement
	pasAttenteMs   = 500            // pas des attentes d'écran dans un scénario
	nomMax         = 60
	identifiantMax = 40
)

type Macro struct {
	ID     string     `json:"id"`
	Nom    string     `json:"name"`
	Combos [][]string `json:"keys,omitempty"` // raccourcis joués l'un après l'autre
	Texte  string     `json:"text,omitempty"`
	Pause  int        `json:"pause_ms,omitempty"`
}

type Etape struct {
	Type    string   `json:"type"` // keys, text, click, wait, wait_change, wait_stable, wait_text, wait_text_gone, macro, tap, hold, drive
	Touches []string `json:"keys,omitempty"`
	Texte   string   `json:"text,omitempty"`
	X       float64  `json:"x,omitempty"`
	Y       float64  `json:"y,omitempty"`
	Ms      int      `json:"ms,omitempty"`
	Zone    Zone     `json:"zone,omitempty"`
	Macro   string   `json:"macro,omitempty"`
	Lecteur int      `json:"drive,omitempty"` // drive : lecteur 1 à 3 (lecteurs.go)
}

type Scenario struct {
	ID     string  `json:"id"`
	Nom    string  `json:"name"`
	Etapes []Etape `json:"steps"`
}

type Guetteur struct {
	ID      string `json:"id"`
	Nom     string `json:"name"`
	Zone    Zone   `json:"zone"`
	Mode    string `json:"mode"` // change, stable, text, text_gone
	Texte   string `json:"text,omitempty"`
	Periode int    `json:"period_s,omitempty"`
	Repos   int    `json:"cooldown_s,omitempty"`
	Actif   bool   `json:"enabled"`
	// Action en plus de l'alerte (04/12) : jouer une macro, ici ou sur un
	// autre KVM de la flotte (Pair = identifiant du pair), ou lancer un
	// scénario de ce KVM.
	Macro    string `json:"macro,omitempty"`
	Pair     string `json:"peer,omitempty"`
	Scenario string `json:"scenario,omitempty"`
}

func valideID(id string) bool {
	if id == "" || len(id) > identifiantMax {
		return false
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func valideNom(n string) bool { n = strings.TrimSpace(n); return n != "" && len(n) <= nomMax }

func valideZone(z Zone) bool {
	return z.X >= 0 && z.Y >= 0 && z.L >= 0 && z.H >= 0 && z.X <= 1 && z.Y <= 1 && z.L <= 1 && z.H <= 1
}

func ValiderMacros(l []Macro) error {
	if len(l) > macrosMax {
		return fmt.Errorf("at most %d macros", macrosMax)
	}
	vus := map[string]bool{}
	for _, m := range l {
		if !valideID(m.ID) || vus[m.ID] {
			return fmt.Errorf("bad or duplicate macro id %q", m.ID)
		}
		vus[m.ID] = true
		if !valideNom(m.Nom) {
			return fmt.Errorf("macro %s: name of 1 to %d characters", m.ID, nomMax)
		}
		if (len(m.Combos) == 0) == (m.Texte == "") {
			return fmt.Errorf("macro %s: give keys or text, not both", m.ID)
		}
		if len(m.Combos) > combosMax || len(m.Texte) > texteMax {
			return fmt.Errorf("macro %s: at most %d shortcuts or %d characters", m.ID, combosMax, texteMax)
		}
		for _, c := range m.Combos {
			if len(c) == 0 || len(c) > touchesMax {
				return fmt.Errorf("macro %s: 1 to %d keys per shortcut", m.ID, touchesMax)
			}
		}
		if m.Pause < 0 || m.Pause > 5000 {
			return fmt.Errorf("macro %s: pause from 0 to 5000 ms", m.ID)
		}
	}
	return nil
}

var typesEtape = map[string]bool{"keys": true, "text": true, "click": true, "wait": true, "wait_change": true,
	"wait_stable": true, "wait_text": true, "wait_text_gone": true, "macro": true,
	// Pilote d'installation (A6, 04/12) : touche répétée au démarrage (menu de
	// démarrage F12, Échap, Suppr), touche maintenue (Option d'un Mac),
	// image mise dans un lecteur supplémentaire.
	"tap": true, "hold": true, "drive": true}

const maintienMaxMs = 30000 // Option d'un Mac : quelques secondes suffisent, 30 s couvre un démarrage lent

func ValiderScenarios(l []Scenario) error {
	if len(l) > scenariosMax {
		return fmt.Errorf("at most %d scenarios", scenariosMax)
	}
	vus := map[string]bool{}
	for _, s := range l {
		if !valideID(s.ID) || vus[s.ID] {
			return fmt.Errorf("bad or duplicate scenario id %q", s.ID)
		}
		vus[s.ID] = true
		if !valideNom(s.Nom) || len(s.Etapes) == 0 || len(s.Etapes) > etapesMax {
			return fmt.Errorf("scenario %s: a name and 1 to %d steps", s.ID, etapesMax)
		}
		for i, e := range s.Etapes {
			if !typesEtape[e.Type] {
				return fmt.Errorf("scenario %s step %d: unknown type %q", s.ID, i+1, e.Type)
			}
			if e.Ms < 0 || e.Ms > attenteMaxMs || !valideZone(e.Zone) || len(e.Texte) > texteMax || len(e.Touches) > touchesMax {
				return fmt.Errorf("scenario %s step %d: out of range", s.ID, i+1)
			}
			switch e.Type {
			case "keys":
				if len(e.Touches) == 0 {
					return fmt.Errorf("scenario %s step %d: keys missing", s.ID, i+1)
				}
			case "text", "wait_text", "wait_text_gone":
				if strings.TrimSpace(e.Texte) == "" {
					return fmt.Errorf("scenario %s step %d: text missing", s.ID, i+1)
				}
			case "click":
				if e.X < 0 || e.X > 1 || e.Y < 0 || e.Y > 1 {
					return fmt.Errorf("scenario %s step %d: click position from 0 to 1", s.ID, i+1)
				}
			case "macro":
				if !valideID(e.Macro) {
					return fmt.Errorf("scenario %s step %d: macro missing", s.ID, i+1)
				}
			case "tap", "hold":
				if len(e.Touches) == 0 || e.Ms <= 0 || (e.Type == "hold" && e.Ms > maintienMaxMs) {
					return fmt.Errorf("scenario %s step %d: %s key and duration (hold: 30000 ms at most)", s.ID, i+1, e.Type)
				}
			case "drive":
				if e.Lecteur < 1 || e.Lecteur > MaxLecteurs {
					return fmt.Errorf("scenario %s step %d: drive 1 to 3", s.ID, i+1)
				}
			}
		}
	}
	return nil
}

var modesGuetteur = map[string]bool{"change": true, "stable": true, "text": true, "text_gone": true}

func ValiderGuetteurs(l []Guetteur) error {
	if len(l) > guetteursMax {
		return fmt.Errorf("at most %d watchers", guetteursMax)
	}
	vus := map[string]bool{}
	for _, g := range l {
		if !valideID(g.ID) || vus[g.ID] {
			return fmt.Errorf("bad or duplicate watcher id %q", g.ID)
		}
		vus[g.ID] = true
		if !valideNom(g.Nom) || !modesGuetteur[g.Mode] || !valideZone(g.Zone) {
			return fmt.Errorf("watcher %s: name, mode (change, stable, text, text_gone) and zone needed", g.ID)
		}
		if (g.Mode == "text" || g.Mode == "text_gone") && strings.TrimSpace(g.Texte) == "" {
			return fmt.Errorf("watcher %s: text missing", g.ID)
		}
		if g.Periode < 0 || g.Periode > 3600 || g.Repos < 0 || g.Repos > 86400 {
			return fmt.Errorf("watcher %s: period up to 3600 s, cooldown up to 86400 s", g.ID)
		}
		for _, v := range []string{g.Macro, g.Pair, g.Scenario} {
			if v != "" && !valideID(v) {
				return fmt.Errorf("watcher %s: bad action", g.ID)
			}
		}
		if g.Pair != "" && g.Macro == "" {
			return fmt.Errorf("watcher %s: a peer needs a macro", g.ID)
		}
	}
	return nil
}

// periode : secondes entre deux sondes, bornée par le mode.
func (g Guetteur) periode() time.Duration {
	p := g.Periode
	min := periodeMinS
	if g.Mode == "text" || g.Mode == "text_gone" {
		min = periodeTexteS
	}
	if p < min {
		p = min
	}
	return time.Duration(p) * time.Second
}

func (g Guetteur) repos() time.Duration {
	if g.Repos <= 0 {
		return reposDefautS * time.Second
	}
	return time.Duration(g.Repos) * time.Second
}

func lireListe[T any](chemin string) []T {
	var l []T
	if b, err := os.ReadFile(chemin); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	if l == nil {
		l = []T{}
	}
	return l
}

func ecrireListe[T any](chemin string, l []T) error {
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return err
	}
	return ecrireAtomique(chemin, b)
}

// Automates : macros, scénarios et guetteurs du boîtier.
type Automates struct {
	Pont     *Pont
	Alertes  *Alertes
	Lecteurs *Lecteurs // étape drive ; nil : refusée
	Flotte   *Flotte   // macro d'un guetteur jouée sur un autre KVM
	// Tests : remplacent la lecture du texte et l'attente.
	lireTexte func(ctx context.Context, z Zone) (string, error)
	dormir    func(ctx context.Context, d time.Duration) error

	mu      sync.Mutex
	encours *execution
	etats   map[string]*etatGuetteur
}

type execution struct {
	ID      string    `json:"id"`
	Nom     string    `json:"name"`
	Etape   int       `json:"step"`
	Total   int       `json:"steps"`
	Debut   time.Time `json:"started"`
	Fin     time.Time `json:"ended,omitempty"`
	Erreur  string    `json:"error,omitempty"`
	annuler context.CancelFunc
}

type etatGuetteur struct {
	Derniere   time.Time `json:"last_check"`
	DerniereAl time.Time `json:"last_alert,omitempty"`
	Erreur     string    `json:"error,omitempty"`
	Vu         bool      `json:"text_seen"`
	ref        []float64
	changeA    time.Time
	bouge      bool
}

func NouveauxAutomates(p *Pont, a *Alertes) *Automates {
	au := &Automates{Pont: p, Alertes: a, etats: map[string]*etatGuetteur{}}
	if p != nil {
		p.JouerMacro = func(ctx context.Context, id string) error {
			m, ok := trouverMacro(id)
			if !ok {
				return fmt.Errorf("macro %s not found", id)
			}
			DefaultActivite.Noter("macro", "info", fmt.Sprintf("macro %q played from the KVM screen", m.Nom))
			return au.JouerMacro(ctx, m)
		}
	}
	return au
}

func (a *Automates) texte(ctx context.Context, z Zone) (string, error) {
	if a.lireTexte != nil {
		return a.lireTexte(ctx, z)
	}
	r, err := a.Pont.LireZone(ctx, z)
	return r.Texte, err
}

func (a *Automates) attendre(ctx context.Context, d time.Duration) error {
	if a.dormir != nil {
		return a.dormir(ctx, d)
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (a *Automates) empreinteZone(ctx context.Context, z Zone) ([]float64, error) {
	if a.Pont == nil || a.Pont.CaptureZone == nil {
		return nil, errors.New("screen capture unavailable")
	}
	img, _, _, err := a.Pont.CaptureZone(ctx, z.Bornee())
	if err != nil {
		return nil, err
	}
	return Empreinte(img)
}

// JouerMacro : raccourcis l'un après l'autre (pause entre deux, 80 ms par
// défaut), ou texte tapé.
func (a *Automates) JouerMacro(ctx context.Context, m Macro) error {
	if a.Pont == nil || a.Pont.Touches == nil || a.Pont.Taper == nil {
		return errors.New("keyboard unavailable")
	}
	if m.Texte != "" {
		return a.Pont.Taper(m.Texte)
	}
	pause := time.Duration(m.Pause) * time.Millisecond
	if m.Pause == 0 {
		pause = pauseDefautMs * time.Millisecond
	}
	for i, c := range m.Combos {
		if err := a.Pont.Touches(c); err != nil {
			return fmt.Errorf("shortcut %d: %w", i+1, err)
		}
		if i < len(m.Combos)-1 {
			if err := a.attendre(ctx, pause); err != nil {
				return err
			}
		}
	}
	return nil
}

func trouverMacro(id string) (Macro, bool) {
	for _, m := range lireListe[Macro](FichierMacros) {
		if m.ID == id {
			return m, true
		}
	}
	return Macro{}, false
}

// etapeAttenteMs : délai d'une attente d'écran, 30 s par défaut.
func etapeAttenteMs(e Etape) time.Duration {
	if e.Ms <= 0 {
		return 30 * time.Second
	}
	return time.Duration(e.Ms) * time.Millisecond
}

// jouerEtape : une étape d'un scénario.
func (a *Automates) jouerEtape(ctx context.Context, e Etape) error {
	switch e.Type {
	case "keys":
		return a.Pont.Touches(e.Touches)
	case "text":
		return a.Pont.Taper(e.Texte)
	case "click":
		if a.Pont.Cliquer == nil {
			return errors.New("mouse unavailable")
		}
		return a.Pont.Cliquer(e.X, e.Y)
	case "wait":
		return a.attendre(ctx, time.Duration(e.Ms)*time.Millisecond)
	case "tap":
		// Une frappe toutes les 200 ms : assez pour qu'un BIOS qui ne lit le
		// clavier qu'un instant la voie, sans remplir son tampon.
		fin := time.Now().Add(time.Duration(e.Ms) * time.Millisecond)
		for time.Now().Before(fin) {
			if err := a.Pont.Touches(e.Touches); err != nil {
				return err
			}
			if err := a.attendre(ctx, 200*time.Millisecond); err != nil {
				return err
			}
		}
		return nil
	case "hold":
		if a.Pont.Maintenir == nil {
			return errors.New("keyboard unavailable")
		}
		return a.Pont.Maintenir(e.Touches, time.Duration(e.Ms)*time.Millisecond)
	case "drive":
		if a.Lecteurs == nil {
			return errors.New("extra drives unavailable")
		}
		cdrom := strings.HasSuffix(strings.ToLower(e.Texte), ".iso")
		_, err := a.Lecteurs.Inserer(e.Lecteur, e.Texte, cdrom, cdrom)
		return err
	case "macro":
		m, ok := trouverMacro(e.Macro)
		if !ok {
			return fmt.Errorf("macro %s not found", e.Macro)
		}
		return a.JouerMacro(ctx, m)
	case "wait_change", "wait_stable":
		ref, err := a.empreinteZone(ctx, e.Zone)
		if err != nil {
			return err
		}
		fin := time.Now().Add(etapeAttenteMs(e))
		calme := time.Now()
		for time.Now().Before(fin) {
			if err := a.attendre(ctx, pasAttenteMs*time.Millisecond); err != nil {
				return err
			}
			cur, err := a.empreinteZone(ctx, e.Zone)
			if err != nil {
				return err
			}
			change := Ecart(ref, cur) > seuilChangement
			if e.Type == "wait_change" && change {
				return nil
			}
			if change {
				calme = time.Now()
				ref = cur
			} else if e.Type == "wait_stable" && time.Since(calme) >= 2*time.Second {
				// Stable : 2 s sans changement (4 captures à 500 ms).
				return nil
			}
		}
		return fmt.Errorf("screen did not %s in time", map[string]string{"wait_change": "change", "wait_stable": "settle"}[e.Type])
	case "wait_text", "wait_text_gone":
		fin := time.Now().Add(etapeAttenteMs(e))
		for {
			t, err := a.texte(ctx, e.Zone)
			if err != nil {
				return err
			}
			if ContientTexte(t, e.Texte) == (e.Type == "wait_text") {
				return nil
			}
			if !time.Now().Before(fin) {
				return fmt.Errorf("text %q %s in time", e.Texte, map[string]string{"wait_text": "did not appear", "wait_text_gone": "did not go away"}[e.Type])
			}
			// Une lecture par seconde au plus : chacune occupe le NPU.
			if err := a.attendre(ctx, time.Second); err != nil {
				return err
			}
		}
	}
	return fmt.Errorf("unknown step %q", e.Type)
}

var ErrOccupe = errors.New("a scenario is already running")

// Lancer : exécute un scénario en arrière-plan, un seul à la fois.
func (a *Automates) Lancer(s Scenario) error {
	a.mu.Lock()
	if a.encours != nil && a.encours.Fin.IsZero() {
		a.mu.Unlock()
		return ErrOccupe
	}
	ctx, annuler := context.WithTimeout(context.Background(), time.Hour)
	ex := &execution{ID: s.ID, Nom: s.Nom, Total: len(s.Etapes), Debut: time.Now(), annuler: annuler}
	a.encours = ex
	a.mu.Unlock()
	DefaultActivite.Noter("scenario", "info", fmt.Sprintf("scenario %q started, %d steps", s.Nom, len(s.Etapes)))
	go func() {
		defer annuler()
		var err error
		for i, e := range s.Etapes {
			a.mu.Lock()
			ex.Etape = i + 1
			a.mu.Unlock()
			if err = a.jouerEtape(ctx, e); err != nil {
				err = fmt.Errorf("step %d (%s): %w", i+1, e.Type, err)
				break
			}
		}
		a.mu.Lock()
		ex.Fin = time.Now()
		if err != nil {
			ex.Erreur = err.Error()
		}
		a.mu.Unlock()
		if err != nil {
			DefaultActivite.Noter("scenario", "warn", fmt.Sprintf("scenario %q stopped: %v", s.Nom, err))
			if a.Alertes != nil {
				a.Alertes.Lever("scenario", "warn", fmt.Sprintf("Scenario %s stopped: %v", s.Nom, err), "", "scenario")
			}
		} else {
			DefaultActivite.Noter("scenario", "info", fmt.Sprintf("scenario %q finished in %s", s.Nom, ex.Fin.Sub(ex.Debut).Round(time.Second)))
		}
	}()
	return nil
}

func (a *Automates) Arreter() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.encours != nil && a.encours.annuler != nil {
		a.encours.annuler()
	}
}

func (a *Automates) Etat() *execution {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.encours == nil {
		return nil
	}
	c := *a.encours
	return &c
}

// sonderGuetteur : une sonde ; rend le message d'alerte, vide sinon.
func (a *Automates) sonderGuetteur(ctx context.Context, g Guetteur, e *etatGuetteur, maintenant time.Time) (string, error) {
	switch g.Mode {
	case "change", "stable":
		cur, err := a.empreinteZone(ctx, g.Zone)
		if err != nil {
			return "", err
		}
		if e.ref == nil {
			e.ref, e.changeA = cur, maintenant
			return "", nil
		}
		change := Ecart(e.ref, cur) > seuilChangement
		e.ref = cur
		if change {
			e.changeA = maintenant
			e.bouge = true
			if g.Mode == "change" {
				return fmt.Sprintf("%s: the watched area changed", g.Nom), nil
			}
			return "", nil
		}
		if g.Mode == "stable" && e.bouge && maintenant.Sub(e.changeA) >= stableDefautS*time.Second {
			e.bouge = false
			return fmt.Sprintf("%s: the watched area stopped changing", g.Nom), nil
		}
		return "", nil
	case "text", "text_gone":
		t, err := a.texte(ctx, g.Zone)
		if err != nil {
			return "", err
		}
		vu := ContientTexte(t, g.Texte)
		avant := e.Vu
		e.Vu = vu
		if g.Mode == "text" && vu && !avant {
			return fmt.Sprintf("%s: %q appeared on the screen", g.Nom, g.Texte), nil
		}
		if g.Mode == "text_gone" && !vu && avant {
			return fmt.Sprintf("%s: %q went away", g.Nom, g.Texte), nil
		}
	}
	return "", nil
}

// TourGuetteurs : sonde les guetteurs actifs dont la période est écoulée.
func (a *Automates) TourGuetteurs(ctx context.Context, maintenant time.Time) {
	liste := lireListe[Guetteur](FichierGuetteurs)
	vus := map[string]bool{}
	for _, g := range liste {
		vus[g.ID] = true
		if !g.Actif {
			continue
		}
		a.mu.Lock()
		e := a.etats[g.ID]
		if e == nil {
			e = &etatGuetteur{}
			a.etats[g.ID] = e
		}
		du := maintenant.Sub(e.Derniere) >= g.periode()
		a.mu.Unlock()
		if !du {
			continue
		}
		msg, err := a.sonderGuetteur(ctx, g, e, maintenant)
		a.mu.Lock()
		e.Derniere = maintenant
		e.Erreur = ""
		if err != nil {
			e.Erreur = err.Error()
		}
		alerter := msg != "" && maintenant.Sub(e.DerniereAl) >= g.repos()
		if alerter {
			e.DerniereAl = maintenant
		}
		a.mu.Unlock()
		if alerter {
			DefaultActivite.Noter("guetteur", "info", msg)
			if a.Alertes != nil {
				a.Alertes.Lever("guetteur", "info", msg, "", "guetteur")
			}
			a.agir(ctx, g)
		}
	}
	a.mu.Lock()
	for id := range a.etats {
		if !vus[id] {
			delete(a.etats, id)
		}
	}
	a.mu.Unlock()
}

// agir : action du guetteur après son alerte ; une erreur est notée au
// journal, jamais bloquante pour les autres guetteurs.
func (a *Automates) agir(ctx context.Context, g Guetteur) {
	noter := func(err error) {
		if err != nil {
			DefaultActivite.Noter("guetteur", "warn", fmt.Sprintf("watcher %q action failed: %s", g.Nom, err))
		}
	}
	if g.Macro != "" {
		if g.Pair != "" {
			if a.Flotte == nil {
				noter(errors.New("fleet unavailable"))
			} else {
				noter(a.Flotte.JouerMacroPair(ctx, g.Pair, g.Macro))
			}
		} else if m, ok := trouverMacro(g.Macro); ok {
			go func() { noter(a.JouerMacro(context.Background(), m)) }()
		} else {
			noter(fmt.Errorf("macro %s not found", g.Macro))
		}
	}
	if g.Scenario != "" {
		for _, s := range lireListe[Scenario](FichierScenarios) {
			if s.ID == g.Scenario {
				noter(a.Lancer(s))
				return
			}
		}
		noter(fmt.Errorf("scenario %s not found", g.Scenario))
	}
}

// Boucle : une fois par seconde, sonde les guetteurs dus.
func (a *Automates) Boucle(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-t.C:
			a.TourGuetteurs(ctx, m)
		}
	}
}

// --- API ---

func listeHandlers[T any](chemin string, valider func([]T) error) (gin.HandlerFunc, gin.HandlerFunc) {
	lire := func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, lireListe[T](chemin))
	}
	ecrire := func(c *gin.Context) {
		var rsp proto.Response
		var l []T
		if err := c.ShouldBindJSON(&l); err != nil {
			rsp.ErrRsp(c, -1, "invalid list")
			return
		}
		if err := valider(l); err != nil {
			rsp.ErrRsp(c, -1, err.Error())
			return
		}
		if err := ecrireListe(chemin, l); err != nil {
			rsp.ErrRsp(c, -1, err.Error())
			return
		}
		rsp.OkRsp(c)
	}
	return lire, ecrire
}

// Routes : GET et PUT pour chaque liste, lancement et état.
func (a *Automates) Routes(api gin.IRoutes) {
	lm, em := listeHandlers[Macro](FichierMacros, ValiderMacros)
	api.GET("/macros", lm)
	api.PUT("/macros", em)
	api.POST("/macros/:id/run", func(c *gin.Context) {
		var rsp proto.Response
		m, ok := trouverMacro(c.Param("id"))
		if !ok {
			rsp.ErrRsp(c, -1, "macro not found")
			return
		}
		if err := a.JouerMacro(c.Request.Context(), m); err != nil {
			rsp.ErrRsp(c, -1, err.Error())
			return
		}
		DefaultActivite.Noter("macro", "info", fmt.Sprintf("macro %q played", m.Nom))
		rsp.OkRsp(c)
	})
	ls, es := listeHandlers[Scenario](FichierScenarios, ValiderScenarios)
	api.GET("/scenarios", ls)
	api.PUT("/scenarios", es)
	api.POST("/scenarios/:id/run", func(c *gin.Context) {
		var rsp proto.Response
		for _, s := range lireListe[Scenario](FichierScenarios) {
			if s.ID == c.Param("id") {
				if err := a.Lancer(s); err != nil {
					rsp.ErrRsp(c, -1, err.Error())
					return
				}
				rsp.OkRsp(c)
				return
			}
		}
		rsp.ErrRsp(c, -1, "scenario not found")
	})
	api.POST("/scenarios/stop", func(c *gin.Context) {
		var rsp proto.Response
		a.Arreter()
		rsp.OkRsp(c)
	})
	api.GET("/scenarios/status", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, a.Etat())
	})
	lg, eg := listeHandlers[Guetteur](FichierGuetteurs, ValiderGuetteurs)
	api.GET("/watchers", lg)
	api.PUT("/watchers", eg)
	api.GET("/watchers/status", func(c *gin.Context) {
		var rsp proto.Response
		a.mu.Lock()
		out := map[string]etatGuetteur{}
		for id, e := range a.etats {
			out[id] = *e
		}
		a.mu.Unlock()
		rsp.OkRspWithData(c, out)
	})
}

// OutilsIA : macros et scénarios pour l'IA.
func (a *Automates) OutilsIA() []OutilNatif {
	return []OutilNatif{
		{
			Nom:         "list_automations",
			Description: "List the keyboard macros and screen scenarios saved on this KVM (id, name, steps). Run them with run_macro or run_scenario.",
			Schema:      json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
			Appel: func(context.Context, json.RawMessage) (json.RawMessage, error) {
				return json.Marshal(map[string]any{"macros": lireListe[Macro](FichierMacros), "scenarios": lireListe[Scenario](FichierScenarios)})
			},
		},
		{
			Nom:         "run_macro",
			Description: "Play a saved keyboard macro on the remote computer (works in BIOS and boot screens too).",
			Schema:      json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				m, ok := trouverMacro(p.ID)
				if !ok {
					return nil, fmt.Errorf("macro %s not found", p.ID)
				}
				if err := a.JouerMacro(ctx, m); err != nil {
					return nil, err
				}
				return json.Marshal(map[string]bool{"played": true})
			},
		},
		{
			Nom:         "run_scenario",
			Description: "Start a saved screen scenario in the background; poll scenario_status for progress.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct {
					ID string `json:"id"`
				}
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				for _, s := range lireListe[Scenario](FichierScenarios) {
					if s.ID == p.ID {
						if err := a.Lancer(s); err != nil {
							return nil, err
						}
						return json.Marshal(map[string]bool{"started": true})
					}
				}
				return nil, fmt.Errorf("scenario %s not found", p.ID)
			},
		},
		{
			Nom:         "scenario_status",
			Description: "Progress of the last scenario: current step, total, error if it stopped.",
			Schema:      json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
			Appel: func(context.Context, json.RawMessage) (json.RawMessage, error) {
				return json.Marshal(a.Etat())
			},
		},
	}
}

// JouerMacroID : macro enregistrée jouée par son identifiant (flotte).
func (a *Automates) JouerMacroID(ctx context.Context, id string) error {
	m, ok := trouverMacro(id)
	if !ok {
		return fmt.Errorf("macro %s not found", id)
	}
	return a.JouerMacro(ctx, m)
}
