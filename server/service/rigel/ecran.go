package rigel

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Réglages de l'écran du boîtier depuis la page web (W1). L'écran (ui2) les
// garde dans rigel.conf et relit ce fichier dès qu'il change (toutes les
// 300 ms) ; le serveur n'écrit que les clés qu'il connaît et garde les autres.
//
// Code du boîtier (Q8) : 4 à 8 chiffres dans FichierPin, lisible par root
// seulement ; l'écran le demande avant toute page autre que l'accueil.

var (
	FichierReglagesEcran = "/var/lib/rigel/rigel.conf"
	FichierPin           = "/etc/kvm/rigel_pin"
	// Bascule vers l'interface de Sipeed : même marque que le bouton de
	// l'écran (main_appareil.cpp, DEMANDE_SIPEED).
	FichierBasculeSipeed = "/run/rigel-sipeed"
)

// Bornes de l'écran (materiel.cpp, reglages_lire) : luminosité 20 à 100,
// veille 0 à 2, orientation 0 à 3, thème 0 à 3, accueil 0 à 3.
type ReglagesEcran struct {
	Langue      string `json:"language"`
	Luminosite  int    `json:"brightness"`
	Veille      int    `json:"standby"`
	Orientation int    `json:"orientation"`
	Theme       int    `json:"theme"`
	Accueil     int    `json:"home"`
	// Public mode: while the screen is locked it shows no name or address.
	// Has no effect without a screen code.
	Publique bool `json:"public_mode"`
}

// Valeurs par défaut de l'écran (pages.hpp, struct Reglages).
func reglagesDefaut() ReglagesEcran {
	return ReglagesEcran{Langue: "en", Luminosite: 75, Veille: 0, Orientation: 0, Theme: 2, Accueil: 0}
}

var languesEcran = map[string]bool{"en": true, "fr": true, "es": true, "zh": true, "pt": true, "de": true, "ru": true, "uk": true, "ja": true}

func borner(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func LireReglagesEcran() ReglagesEcran {
	r := reglagesDefaut()
	b, err := os.ReadFile(FichierReglagesEcran)
	if err != nil {
		return r
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		cle, val, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
		if !ok {
			continue
		}
		n, _ := strconv.Atoi(val)
		switch cle {
		case "langue":
			if languesEcran[val] {
				r.Langue = val
			}
		case "luminosite":
			r.Luminosite = borner(n, 20, 100)
		case "veille":
			r.Veille = borner(n, 0, 2)
		case "orientation":
			r.Orientation = borner(n, 0, 3)
		case "theme":
			r.Theme = borner(n, 0, 3)
		case "economiseur":
			r.Accueil = borner(n, 0, 3)
		case "publique":
			r.Publique = n == 1
		}
	}
	return r
}

// EcrireReglagesEcran : clés connues réécrites, lignes inconnues gardées.
func EcrireReglagesEcran(r ReglagesEcran) error {
	if !languesEcran[r.Langue] {
		r.Langue = "en"
	}
	publique := "0"
	if r.Publique {
		publique = "1"
	}
	vals := map[string]string{
		"langue": r.Langue, "luminosite": strconv.Itoa(borner(r.Luminosite, 20, 100)),
		"veille": strconv.Itoa(borner(r.Veille, 0, 2)), "orientation": strconv.Itoa(borner(r.Orientation, 0, 3)),
		"theme": strconv.Itoa(borner(r.Theme, 0, 3)), "economiseur": strconv.Itoa(borner(r.Accueil, 0, 3)),
		"publique": publique,
	}
	ordre := []string{"langue", "luminosite", "veille", "orientation", "theme", "economiseur", "publique"}
	var out strings.Builder
	for _, k := range ordre {
		out.WriteString(k + "=" + vals[k] + "\n")
	}
	if b, err := os.ReadFile(FichierReglagesEcran); err == nil {
		sc := bufio.NewScanner(bytes.NewReader(b))
		for sc.Scan() {
			cle, _, ok := strings.Cut(strings.TrimSpace(sc.Text()), "=")
			if ok && vals[cle] == "" {
				out.WriteString(sc.Text() + "\n")
			}
		}
	}
	_ = os.MkdirAll(filepath.Dir(FichierReglagesEcran), 0o755)
	return ecrireAtomique(FichierReglagesEcran, []byte(out.String()))
}

func PinDefini() bool {
	b, err := os.ReadFile(FichierPin)
	return err == nil && PinValide(strings.TrimSpace(string(b)))
}

func PinValide(p string) bool {
	if len(p) < 4 || len(p) > 8 {
		return false
	}
	for _, c := range p {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ChoisirPin : vide pour retirer le code.
func ChoisirPin(p string) error {
	if p == "" {
		if err := os.Remove(FichierPin); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := ecrireAtomique(FichierPin, []byte(p+"\n")); err != nil {
		return err
	}
	return os.Chmod(FichierPin, 0o600)
}

// API : GET /api/rigel/screen -> réglages + pin_set ; POST réglages ;
// POST /api/rigel/screen/pin {pin} (vide : retiré) ; POST
// /api/rigel/screen/sipeed : bascule vers l'interface de Sipeed.
func (s *ServiceApplis) Ecran(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"settings": LireReglagesEcran(), "pin_set": PinDefini()})
}

func (s *ServiceApplis) RegleEcran(c *gin.Context) {
	var rsp proto.Response
	r := LireReglagesEcran()
	if err := c.ShouldBindJSON(&r); err != nil {
		rsp.ErrRsp(c, -1, "invalid settings")
		return
	}
	if err := EcrireReglagesEcran(r); err != nil {
		rsp.ErrRsp(c, -1, "cannot save")
		return
	}
	NoterJournal(s.Journal, "ecran", "info", "screen settings changed from the web page")
	rsp.OkRspWithData(c, gin.H{"settings": LireReglagesEcran()})
}

func (s *ServiceApplis) ReglePin(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Pin string `json:"pin"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || (req.Pin != "" && !PinValide(req.Pin)) {
		rsp.ErrRsp(c, -1, "4 to 8 digits expected")
		return
	}
	if err := ChoisirPin(req.Pin); err != nil {
		rsp.ErrRsp(c, -1, "cannot save")
		return
	}
	etat := "set"
	if req.Pin == "" {
		etat = "removed"
	}
	NoterJournal(s.Journal, "ecran", "info", "screen code "+etat)
	rsp.OkRsp(c)
}

func (s *ServiceApplis) BasculeSipeed(c *gin.Context) {
	var rsp proto.Response
	if err := os.WriteFile(FichierBasculeSipeed, []byte("1\n"), 0o644); err != nil {
		rsp.ErrRsp(c, -1, "cannot switch")
		return
	}
	NoterJournal(s.Journal, "ecran", "info", "switch to Sipeed's interface asked from the web page")
	rsp.OkRsp(c)
}
