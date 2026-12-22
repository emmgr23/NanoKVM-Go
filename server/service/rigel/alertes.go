package rigel

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Alertes (V1, V2, V6 de 16_FONCTIONNALITES.md) : ce que le boîtier a
// remarqué et qui mérite d'être vu. Chaque alerte va :
//   - au journal (source « alerte ») ;
//   - dans FichierAlertes, lu par la page web et par KVM Remote (/api/rigel/alerts) ;
//   - à l'écran du boîtier (FichierAlerteEcran), qui l'affiche 8 s et se réveille.
// Les applications en lèvent aussi par le pont (/v1/alerte).

var (
	FichierAlertes     = "/var/lib/rigel/alertes.json"
	FichierAlerteEcran = "/run/rigel/alerte"
)

// 100 alertes gardées : un mois d'incidents ordinaires, quelques Ko.
const alertesMax = 100

// Types connus de l'écran (textes traduits) ; « app » pour une application.
var TypesAlerte = map[string]bool{
	"mac_injoignable": true, "mac_redemarre": true, "batterie": true, "disque": true,
	"ecran_fige": true, "intrusion": true, "app": true,
	// 04/12 : guetteurs d'écran, scénarios arrêtés, nouvelle version de Sipeed.
	"guetteur": true, "scenario": true, "amont": true,
	// 17/12 : intégrité du stockage du boîtier (integrite.go).
	"stockage": true,
	// 17/12 : le KVM a redémarré seul (chien de garde) ou un plantage du
	// noyau a été gardé (orion_diag.go).
	"redemarrage": true,
	// 22/12 : aucun réseau Wi-Fi 2 min après le lancement (orion.go).
	"reseau": true,
}

type Alerte struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Niveau  string `json:"level"` // « info », « warn », « error »
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"` // court, pour l'écran
	Source  string `json:"source"`
	T       int64  `json:"t"`
	Lue     bool   `json:"read"`
}

type Alertes struct {
	Fichier, FichierEcran, Journal string
	mu                             sync.Mutex
	maintenant                     func() time.Time
}

func NouvellesAlertes(journal string) *Alertes {
	return &Alertes{Fichier: FichierAlertes, FichierEcran: FichierAlerteEcran, Journal: journal, maintenant: time.Now}
}

func (a *Alertes) lire() []Alerte {
	var l []Alerte
	if b, err := os.ReadFile(a.Fichier); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	return l
}

func (a *Alertes) ecrire(l []Alerte) {
	if len(l) > alertesMax {
		l = l[len(l)-alertesMax:]
	}
	b, _ := json.MarshalIndent(l, "", " ")
	_ = os.MkdirAll(filepath.Dir(a.Fichier), 0o755)
	_ = ecrireAtomique(a.Fichier, b)
}

// Lever : ajoute une alerte, l'écrit au journal et la montre à l'écran.
func (a *Alertes) Lever(typ, niveau, message, detail, source string) Alerte {
	if !TypesAlerte[typ] {
		typ = "app"
	}
	if niveau != "info" && niveau != "error" {
		niveau = "warn"
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	al := Alerte{ID: hex.EncodeToString(b), Type: typ, Niveau: niveau, Message: tronquer(message, 200),
		Detail: tronquer(detail, 40), Source: source, T: a.maintenant().Unix()}
	a.mu.Lock()
	l := append(a.lire(), al)
	a.ecrire(l)
	a.mu.Unlock()
	NoterJournal(a.Journal, "alerte", niveau, typ+": "+al.Message)
	// Aussi dans l'activité (15/12) : le Live n'en montrait rien, l'alerte
	// « disque presque plein » était introuvable dans le journal copié.
	if DefaultActivite != nil {
		DefaultActivite.noterActivite("alerte", niveau, typ+": "+al.Message)
	}
	if a.FichierEcran != "" {
		_ = os.MkdirAll(filepath.Dir(a.FichierEcran), 0o755)
		_ = ecrireAtomique(a.FichierEcran, []byte(al.ID+"\t"+al.Type+"\t"+al.Detail+"\n"))
	}
	return al
}

func (a *Alertes) Lister() []Alerte {
	a.mu.Lock()
	defer a.mu.Unlock()
	l := a.lire()
	// Plus récente d'abord.
	for i, j := 0, len(l)-1; i < j; i, j = i+1, j-1 {
		l[i], l[j] = l[j], l[i]
	}
	if l == nil {
		l = []Alerte{}
	}
	return l
}

// MarquerLues : toutes si id est vide.
func (a *Alertes) MarquerLues(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l := a.lire()
	for i := range l {
		if id == "" || l[i].ID == id {
			l[i].Lue = true
		}
	}
	a.ecrire(l)
}

func (a *Alertes) NonLues() int {
	n := 0
	for _, al := range a.Lister() {
		if !al.Lue {
			n++
		}
	}
	return n
}

// API : GET /api/rigel/alerts -> {alerts, unread} ; POST /api/rigel/alerts/read {id?}.
func (a *Alertes) Liste(c *gin.Context) {
	var rsp proto.Response
	l := a.Lister()
	n := 0
	for _, al := range l {
		if !al.Lue {
			n++
		}
	}
	rsp.OkRspWithData(c, gin.H{"alerts": l, "unread": n})
}

func (a *Alertes) Lues(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		ID string `json:"id"`
	}
	_ = c.ShouldBindJSON(&req)
	a.MarquerLues(req.ID)
	rsp.OkRsp(c)
}
