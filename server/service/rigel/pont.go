package rigel

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Pont des applications : une petite API HTTP sur une socket Unix, réservée
// aux processus lancés par Rigel. Chaque application reçoit son jeton
// (RIGEL_JETON) ; le pont retrouve l'application par son jeton et ne rend
// les services sensibles (Mac par le câble, image, clavier) qu'à celles qui
// les déclarent dans leurs permissions.

var (
	FichierPont   = "/run/rigel/pont.sock"
	DossierJetons = "/run/rigel/jetons"
)

const (
	// 16 Ko de requête : une commande ou un texte à taper, jamais un fichier.
	tailleRequetePont = 16 << 10
	// 1 000 caractères tapés au plus (maxTypeTextRunes du MCP de Sipeed).
	texteMaxPont = 1000
	// Commande sur le Mac : 30 s par défaut, 300 s au plus (une mise à jour
	// de Homebrew dépasse la minute).
	delaiMacDefaut = 30 * time.Second
	delaiMacMax    = 300 * time.Second
)

type Pont struct {
	Chemin, Racine, Journal string
	// Branchés par le routeur (paquet ai) ; nil = service absent (503).
	Capture func(ctx context.Context) ([]byte, error)
	// Capture d'une zone (fractions) : JPEG et coin haut gauche en pixels de
	// l'écran entier (texte_ecran.go, guetteur.go).
	CaptureZone func(ctx context.Context, z Zone) (jpeg []byte, ox, oy int, err error)
	Taper       func(texte string) error
	Touches     func(touches []string) error
	// Maintenir : touches enfoncées pendant d (Option au démarrage d'un Mac).
	Maintenir func(touches []string, d time.Duration) error
	// Souris relative, en points (réveil, taches.go).
	Souris func(dx, dy int) error
	// Clic gauche absolu, position en fractions de l'écran (scénarios).
	Cliquer func(x, y float64) error
	// Joue une macro enregistrée (automates.go), pour l'app Macros de l'écran.
	JouerMacro func(ctx context.Context, id string) error
	Mac        *Mac
	// Accord sur l'écran du boîtier (accord.go) ; nil = pas d'écran.
	Accords  *Accords
	Alertes  *Alertes
	mu       sync.Mutex
	jetons   map[string]string // jeton -> dossier de l'application
	parAppli map[string]string
}

func NouveauPont(journal string) *Pont {
	return &Pont{Chemin: FichierPont, Racine: DossierApplis, Journal: journal,
		jetons: map[string]string{}, parAppli: map[string]string{}}
}

// Jeton : celui de l'application (créé au premier appel, gardé jusqu'au
// redémarrage du serveur), écrit aussi dans DossierJetons pour que l'écran
// le passe aux applications plein écran qu'il lance.
func (p *Pont) Jeton(id string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if j, ok := p.parAppli[id]; ok {
		return j
	}
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	j := hex.EncodeToString(b)
	p.parAppli[id] = j
	p.jetons[j] = id
	if reDossierAppli.MatchString(id) {
		_ = os.MkdirAll(DossierJetons, 0o700)
		_ = ecrireAtomique(filepath.Join(DossierJetons, id), []byte(j))
	}
	return j
}

// PreparerJetons : un jeton pour chaque application de type écran, avant
// que l'écran ne lance l'une d'elles.
func (p *Pont) PreparerJetons() {
	for _, a := range ListerApplis(p.Racine) {
		if a.Manif.Rigel != nil {
			p.Jeton(a.Dossier)
		}
	}
}

func (p *Pont) appliDuJeton(j string) (Appli, bool) {
	p.mu.Lock()
	var id string
	for k, v := range p.jetons {
		if subtle.ConstantTimeCompare([]byte(k), []byte(j)) == 1 {
			id = v
		}
	}
	p.mu.Unlock()
	if id == "" {
		return Appli{}, false
	}
	a, err := LireAppli(p.Racine, id)
	return a, err == nil
}

func repondre(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func erreurPont(w http.ResponseWriter, code int, msg string) {
	repondre(w, code, map[string]string{"error": msg})
}

// Handler : routes du pont. Jeton en « Authorization: Bearer ».
func (p *Pont) Handler() http.Handler {
	mux := http.NewServeMux()
	avec := func(perm string, f func(http.ResponseWriter, *http.Request, Appli)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			j := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			a, ok := p.appliDuJeton(j)
			if !ok {
				erreurPont(w, http.StatusUnauthorized, "unknown app token")
				return
			}
			if perm != "" && !a.Permet(perm) {
				erreurPont(w, http.StatusForbidden, "permission "+perm+" not declared in app.json")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, tailleRequetePont)
			f(w, r, a)
		}
	}
	mux.HandleFunc("GET /v1/moi", avec("", func(w http.ResponseWriter, _ *http.Request, a Appli) {
		perms := []string{}
		if a.Manif.Rigel != nil {
			perms = a.Manif.Rigel.Permissions
		}
		repondre(w, 200, map[string]any{"id": a.Dossier, "app_id": a.Manif.AppID, "permissions": perms})
	}))
	mux.HandleFunc("GET /v1/hote", avec("", func(w http.ResponseWriter, _ *http.Request, _ Appli) {
		b, _ := os.ReadFile(FichierHote)
		repondre(w, 200, hotePublic(b))
	}))
	mux.HandleFunc("POST /v1/journal", avec("", func(w http.ResponseWriter, r *http.Request, a Appli) {
		var req struct {
			Niveau  string `json:"level"`
			Message string `json:"message"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || strings.TrimSpace(req.Message) == "" {
			erreurPont(w, 400, "level and message expected")
			return
		}
		niv := req.Niveau
		if niv != "warn" && niv != "error" && niv != "debug" {
			niv = "info"
		}
		msg := imprimable(req.Message)
		if len(msg) > longueurLigneService {
			msg = msg[:longueurLigneService]
		}
		NoterJournal(p.Journal, "app:"+a.Dossier, niv, msg)
		repondre(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("POST /v1/mac/exec", avec("mac_ssh", func(w http.ResponseWriter, r *http.Request, a Appli) {
		var req struct {
			Commande string `json:"command"`
			DelaiS   int    `json:"timeout"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || strings.TrimSpace(req.Commande) == "" {
			erreurPont(w, 400, "command expected")
			return
		}
		if p.Mac == nil {
			erreurPont(w, 503, "Mac link not available")
			return
		}
		delai := delaiMacDefaut
		if req.DelaiS > 0 {
			delai = time.Duration(req.DelaiS) * time.Second
		}
		if delai > delaiMacMax {
			delai = delaiMacMax
		}
		NoterJournal(p.Journal, "app:"+a.Dossier, "info", "mac command: "+tronquer(req.Commande, 120))
		res, err := p.Mac.Executer(r.Context(), req.Commande, delai)
		if err != nil {
			erreurPont(w, 502, err.Error())
			return
		}
		repondre(w, 200, res)
	}))
	mux.HandleFunc("GET /v1/ecran/capture", avec("ecran_mac", func(w http.ResponseWriter, r *http.Request, _ Appli) {
		if p.Capture == nil {
			erreurPont(w, 503, "capture not available")
			return
		}
		jpeg, err := p.Capture(r.Context())
		if err != nil {
			erreurPont(w, 502, err.Error())
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(jpeg)
	}))
	// Vignette RGB565 (vignette.go) : ?w=&h= ; en-têtes X-Width et X-Height.
	mux.HandleFunc("GET /v1/ecran/vignette", avec("ecran_mac", func(w http.ResponseWriter, r *http.Request, _ Appli) {
		if p.Capture == nil {
			erreurPont(w, 503, "capture not available")
			return
		}
		l, _ := strconv.Atoi(r.URL.Query().Get("w"))
		h, _ := strconv.Atoi(r.URL.Query().Get("h"))
		jpg, err := p.Capture(r.Context())
		if err != nil {
			erreurPont(w, 502, err.Error())
			return
		}
		px, err := Vignette(jpg, l, h)
		if err != nil {
			erreurPont(w, 400, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Width", strconv.Itoa(l))
		w.Header().Set("X-Height", strconv.Itoa(h))
		_, _ = w.Write(px)
	}))
	mux.HandleFunc("POST /v1/clavier/taper", avec("clavier_souris", func(w http.ResponseWriter, r *http.Request, _ Appli) {
		var req struct {
			Texte string `json:"text"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || req.Texte == "" || len([]rune(req.Texte)) > texteMaxPont {
			erreurPont(w, 400, "text of 1 to 1000 characters expected")
			return
		}
		if p.Taper == nil {
			erreurPont(w, 503, "keyboard not available")
			return
		}
		if err := p.Taper(req.Texte); err != nil {
			erreurPont(w, 502, err.Error())
			return
		}
		repondre(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("POST /v1/clavier/touches", avec("clavier_souris", func(w http.ResponseWriter, r *http.Request, _ Appli) {
		var req struct {
			Touches []string `json:"keys"`
		}
		// 8 touches au plus : un raccourci, pas une suite de frappes.
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Touches) == 0 || len(req.Touches) > 8 {
			erreurPont(w, 400, "1 to 8 keys expected")
			return
		}
		if p.Touches == nil {
			erreurPont(w, 503, "keyboard not available")
			return
		}
		if err := p.Touches(req.Touches); err != nil {
			erreurPont(w, 502, err.Error())
			return
		}
		repondre(w, 200, map[string]bool{"ok": true})
	}))
	// Macros de l'utilisateur (04/12) : liste et lecture, pour l'app Macros
	// de l'écran du boîtier.
	mux.HandleFunc("GET /v1/macros", avec("clavier_souris", func(w http.ResponseWriter, _ *http.Request, _ Appli) {
		type court struct {
			ID  string `json:"id"`
			Nom string `json:"name"`
		}
		out := []court{}
		for _, m := range lireListe[Macro](FichierMacros) {
			out = append(out, court{m.ID, m.Nom})
		}
		repondre(w, 200, map[string]any{"macros": out})
	}))
	mux.HandleFunc("POST /v1/macros/run", avec("clavier_souris", func(w http.ResponseWriter, r *http.Request, a Appli) {
		var req struct {
			ID string `json:"id"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || !valideID(req.ID) {
			erreurPont(w, 400, "macro id expected")
			return
		}
		if p.JouerMacro == nil {
			erreurPont(w, 503, "keyboard not available")
			return
		}
		if err := p.JouerMacro(r.Context(), req.ID); err != nil {
			erreurPont(w, 502, err.Error())
			return
		}
		repondre(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("POST /v1/accord", avec("", func(w http.ResponseWriter, r *http.Request, a Appli) {
		var req struct {
			Question string `json:"question"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			erreurPont(w, 400, "question expected")
			return
		}
		if p.Accords == nil {
			erreurPont(w, 503, "no screen to ask on")
			return
		}
		nom := a.Manif.Name
		if nom == "" {
			nom = a.Dossier
		}
		oui, err := p.Accords.Demander(r.Context(), nom, req.Question)
		if err != nil {
			erreurPont(w, 400, err.Error())
			return
		}
		repondre(w, 200, map[string]bool{"granted": oui})
	}))
	mux.HandleFunc("POST /v1/alerte", avec("", func(w http.ResponseWriter, r *http.Request, a Appli) {
		var req struct {
			Niveau  string `json:"level"`
			Message string `json:"message"`
			Detail  string `json:"detail"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil || strings.TrimSpace(req.Message) == "" {
			erreurPont(w, 400, "message expected")
			return
		}
		if p.Alertes == nil {
			erreurPont(w, 503, "alerts not available")
			return
		}
		nom := a.Manif.Name
		if nom == "" {
			nom = a.Dossier
		}
		al := p.Alertes.Lever("app", req.Niveau, nom+": "+req.Message, req.Detail, "app:"+a.Dossier)
		repondre(w, 200, map[string]string{"id": al.ID})
	}))
	mux.HandleFunc("POST /v1/ecran/ouvrir", avec("", func(w http.ResponseWriter, _ *http.Request, a Appli) {
		if !a.A("ecran") {
			erreurPont(w, 403, "this app has no screen")
			return
		}
		if err := DemanderOuverture(a.Dossier); err != nil {
			erreurPont(w, 500, err.Error())
			return
		}
		NoterJournal(p.Journal, "app:"+a.Dossier, "info", "asked to open on the screen")
		repondre(w, 200, map[string]bool{"ok": true})
	}))
	return mux
}

func tronquer(s string, n int) string {
	s = imprimable(s)
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

// Ecouter : sert le pont jusqu'à l'annulation de ctx. Socket en 0600 :
// seuls les processus root (ceux de Rigel et des applications) y accèdent.
func (p *Pont) Ecouter(ctx context.Context) error {
	if err := os.MkdirAll(filepath.Dir(p.Chemin), 0o755); err != nil {
		return err
	}
	_ = os.Remove(p.Chemin)
	l, err := net.Listen("unix", p.Chemin)
	if err != nil {
		return err
	}
	_ = os.Chmod(p.Chemin, 0o600)
	srv := &http.Server{Handler: p.Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
