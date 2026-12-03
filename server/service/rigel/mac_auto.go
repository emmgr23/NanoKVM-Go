package rigel

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Réglage automatique du lien Mac (C2) : le boîtier ouvre le Terminal par
// Spotlight et y tape la commande qui ajoute sa clé, comme le ferait une
// personne au clavier. La Session à distance (Remote Login) reste à activer
// à la main : macOS demande un mot de passe administrateur, que le boîtier
// ne tape jamais.

// Délais mesurés à l'œil sur macOS 26, avec une marge : Spotlight s'ouvre en
// moins de 300 ms, le Terminal en moins de 1,5 s la première fois.
const (
	attenteSpotlight = 700 * time.Millisecond
	attenteListe     = 500 * time.Millisecond
	attenteTerminal  = 2500 * time.Millisecond
	attenteCommande  = 3 * time.Second
)

// EtapesAutoMac : ce que le boîtier tape, dans l'ordre (rendu pour le test).
type etapeMac struct {
	touches []string
	texte   string
	attente time.Duration
}

func etapesAutoMac(commande string) []etapeMac {
	return []etapeMac{
		{touches: []string{"MetaLeft", "Space"}, attente: attenteSpotlight},
		{texte: "Terminal", attente: attenteListe},
		{touches: []string{"Enter"}, attente: attenteTerminal},
		// « clear » d'abord : la ligne tapée reste seule à l'écran.
		{texte: "clear; " + commande + " && echo 'KVM Rigel: key added'", attente: 200 * time.Millisecond},
		{touches: []string{"Enter"}, attente: attenteCommande},
	}
}

func jouerEtapes(ctx context.Context, p *Pont, etapes []etapeMac) error {
	if p == nil || p.Taper == nil || p.Touches == nil {
		return fmt.Errorf("keyboard not available")
	}
	for _, e := range etapes {
		if len(e.touches) > 0 {
			if err := p.Touches(e.touches); err != nil {
				return err
			}
		}
		if e.texte != "" {
			if err := p.Taper(e.texte); err != nil {
				return err
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(e.attente):
		}
	}
	return nil
}

// AutoMac : POST /api/rigel/mac/auto-setup -> {typed, test: {output, code,
// ms} | error}. Le nom d'utilisateur doit être réglé avant : le boîtier ne
// peut pas le lire sur le Mac.
// Frappe dans le Mac (03/12) : le test du clavier a tourné en boucle 20 fois
// de suite chez Emm. La page était ouverte sur le Mac piloté, le bouton
// gardait le focus, et l'espace de la ligne tapée le recliquait. Une seule
// frappe à la fois, et 10 s de repos après chacune : une boucle de ce genre
// relance en 3,7 s (mesuré dans son journal), elle est donc coupée net.
var (
	frappeMu      sync.Mutex
	frappeEnCours bool
	frappeFin     time.Time
)

const frappeRepos = 10 * time.Second

// PrendreFrappe réserve le clavier du Mac ; rend la fonction à appeler à la
// fin, ou une erreur si une frappe tourne ou vient de finir.
func PrendreFrappe() (func(), error) {
	frappeMu.Lock()
	defer frappeMu.Unlock()
	if frappeEnCours {
		return nil, errors.New("the KVM is already typing on the Mac")
	}
	if attente := frappeRepos - time.Since(frappeFin); attente > 0 {
		return nil, fmt.Errorf("typing finished just now, try again in %d s", int(attente.Seconds())+1)
	}
	frappeEnCours = true
	return func() {
		frappeMu.Lock()
		frappeEnCours = false
		frappeFin = time.Now()
		frappeMu.Unlock()
	}, nil
}

func (s *ServiceApplis) AutoMac(c *gin.Context) {
	var rsp proto.Response
	fin, err := PrendreFrappe()
	if err != nil {
		NoterJournal(s.Journal, "mac", "warn", "automatic Mac link setup refused: "+err.Error())
		rsp.ErrRsp(c, -3, err.Error())
		return
	}
	defer fin()
	if s.Mac.Config().Utilisateur == "" {
		rsp.ErrRsp(c, -2, "enter your macOS short user name first")
		return
	}
	cle, err := s.Mac.Cle()
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot create the device key")
		return
	}
	ligne := LigneAuthorizedKeys(cle.Public().(ed25519.PublicKey), "kvm-rigel")
	NoterJournal(s.Journal, "mac", "info", "automatic Mac link setup: typing in Terminal")
	if err := jouerEtapes(c.Request.Context(), s.Pont, etapesAutoMac(CommandeInstallation(ligne))); err != nil {
		NoterJournal(s.Journal, "mac", "error", "automatic Mac link setup: "+err.Error())
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	res, err := s.Mac.Executer(c.Request.Context(), "sw_vers -productName; sw_vers -productVersion; hostname", delaiMacDefaut)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "connection refused") {
			msg += " (turn on Remote Login on the Mac)"
		}
		NoterJournal(s.Journal, "mac", "warn", "automatic Mac link setup typed, test failed: "+msg)
		rsp.OkRspWithData(c, gin.H{"typed": true, "error": msg})
		return
	}
	NoterJournal(s.Journal, "mac", "info", "automatic Mac link setup done")
	rsp.OkRspWithData(c, gin.H{"typed": true, "test": res})
}
