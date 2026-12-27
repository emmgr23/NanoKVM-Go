package rigel

// Suivi des versions de Sipeed (04/12) : Rigel est compilé dans le même
// programme que le firmware de Sipeed, donc installer le paquet de Sipeed
// enlève Rigel. Le boîtier regarde le canal de Sipeed (lu le 04/12 :
// version 0.2.7, comme notre base) et prévient quand une version plus
// récente sort, pour attendre la Rigel qui la reprend.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

// VersionBaseSipeed : version de Sipeed sur laquelle cette Rigel est
// construite ; à changer à chaque fusion d'une nouvelle version de Sipeed.
const VersionBaseSipeed = "0.2.7"

var (
	AdresseAmont = "https://cdn.sipeed.com/nanokvm-go/v2/latest.json"
	FichierAmont = "/var/lib/rigel/amont.json"
)

// Toutes les 12 h : une nouvelle version se voit dans la journée, pour une
// requête de 200 octets.
const periodeAmont = 12 * time.Hour

// With automatic checks off, how often the loop looks at the switch again.
const regardAmont = time.Minute

type EtatAmont struct {
	Base     string `json:"base"`
	Derniere string `json:"latest"`
	Plus     bool   `json:"newer"`
	Vue      int64  `json:"checked_at"`
	Prevenu  string `json:"notified,omitempty"`
	Erreur   string `json:"error,omitempty"`
}

type Amont struct {
	Alertes *Alertes
	Client  *http.Client
	// Automatique : false while automatic update checks are switched off (nil: on).
	Automatique func() bool
	mu          sync.Mutex
	etat        EtatAmont
}

func (m *Amont) automatique() bool { return m.Automatique == nil || m.Automatique() }

// tour : one scheduled turn; returns the delay before the next one.
func (m *Amont) tour(ctx context.Context) time.Duration {
	if !m.automatique() {
		return regardAmont
	}
	m.Verifier(ctx)
	return periodeAmont
}

func NouvelAmont(a *Alertes) *Amont {
	m := &Amont{Alertes: a, Client: &http.Client{Timeout: 15 * time.Second}}
	m.etat.Base = VersionBaseSipeed
	if b, err := os.ReadFile(FichierAmont); err == nil {
		var e EtatAmont
		if json.Unmarshal(b, &e) == nil {
			m.etat.Prevenu = e.Prevenu
			m.etat.Derniere = e.Derniere
			m.etat.Vue = e.Vue
		}
	}
	m.etat.Plus = PlusRecente(VersionBaseSipeed, m.etat.Derniere)
	return m
}

// Verifier : lit le canal de Sipeed et prévient une fois par nouvelle version.
func (m *Amont) Verifier(ctx context.Context) EtatAmont {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, AdresseAmont, nil)
	var derniere string
	var errMsg string
	rep, err := m.Client.Do(req)
	if err != nil {
		errMsg = err.Error()
	} else {
		corps, _ := io.ReadAll(io.LimitReader(rep.Body, 64<<10))
		rep.Body.Close()
		var l struct {
			Version string `json:"version"`
		}
		if rep.StatusCode != http.StatusOK {
			errMsg = fmt.Sprintf("HTTP %d", rep.StatusCode)
		} else if json.Unmarshal(corps, &l) != nil || l.Version == "" {
			errMsg = "no version in latest.json"
		} else {
			derniere = l.Version
		}
	}
	m.mu.Lock()
	m.etat.Vue = time.Now().Unix()
	m.etat.Erreur = errMsg
	prevenir := false
	if derniere != "" {
		m.etat.Derniere = derniere
		m.etat.Plus = PlusRecente(VersionBaseSipeed, derniere)
		if m.etat.Plus && m.etat.Prevenu != derniere {
			m.etat.Prevenu = derniere
			prevenir = true
		}
	}
	e := m.etat
	m.mu.Unlock()
	if b, err := json.Marshal(e); err == nil {
		_ = os.MkdirAll(filepath.Dir(FichierAmont), 0o755)
		_ = ecrireAtomique(FichierAmont, b)
	}
	if prevenir {
		msg := fmt.Sprintf("Sipeed published version %s. Installing Sipeed's package removes Rigel: wait for the Rigel built on %s.", derniere, derniere)
		DefaultActivite.Noter("amont", "info", msg)
		if m.Alertes != nil {
			m.Alertes.Lever("amont", "info", msg, "", "rigel")
		}
	}
	return e
}

func (m *Amont) Etat() EtatAmont {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.etat
}

// Boucle : première vérification 2 min après le démarrage (laisser le Wi-Fi
// se connecter), puis toutes les 12 h.
func (m *Amont) Boucle(ctx context.Context) {
	attente := 2 * time.Minute
	for {
		t := time.NewTimer(attente)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		attente = m.tour(ctx)
	}
}

// Handler : GET /api/rigel/upstream. With automatic checks off, ?fresh=1 (a
// check started by hand) is the only way this state gets refreshed.
func (m *Amont) Handler(c *gin.Context) {
	var rsp proto.Response
	if c.Query("fresh") == "1" && !m.automatique() {
		m.Verifier(context.Background())
	}
	rsp.OkRspWithData(c, m.Etat())
}
