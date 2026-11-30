package rigel

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Appareil connecté (30/11) : KVM Remote se signale à chaque connexion puis
// toutes les 60 s, avec son nom (« iPhone », « iPad », le nom du Mac).
// L'écran Rigel lit FichierAppareil et affiche l'appareil tant que le dernier
// signal a moins de 150 s (deux signaux manqués et demi).
var FichierAppareil = "/run/rigel/appareil"

// 40 caractères : la carte de l'accueil en montre au plus une trentaine.
const longueurNomAppareil = 40

// NomAppareilPropre garde lettres, chiffres, espaces et ponctuation simple ;
// pas de tabulation ni de saut de ligne (séparateurs du fichier).
func NomAppareilPropre(nom string) string {
	var b strings.Builder
	n := 0
	for _, r := range strings.TrimSpace(nom) {
		if n >= longueurNomAppareil {
			break
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || strings.ContainsRune("'’-_.()", r) {
			b.WriteRune(r)
			n++
		}
	}
	return strings.TrimSpace(b.String())
}

// EcrireAppareil : « secondes_unix<TAB>nom », écrit à côté puis renommé.
func EcrireAppareil(chemin, nom string, quand time.Time) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o700); err != nil {
		return err
	}
	tmp := chemin + ".tmp"
	ligne := fmt.Sprintf("%d\t%s\n", quand.Unix(), nom)
	if err := os.WriteFile(tmp, []byte(ligne), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, chemin)
}

// LireAppareil : nom et heure du dernier signal ; erreur si absent ou abîmé.
func LireAppareil(chemin string) (string, time.Time, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return "", time.Time{}, err
	}
	t, nom, ok := strings.Cut(strings.TrimRight(string(b), "\n"), "\t")
	sec, err := strconv.ParseInt(t, 10, 64)
	if !ok || err != nil {
		return "", time.Time{}, fmt.Errorf("fichier appareil abîmé")
	}
	return nom, time.Unix(sec, 0), nil
}

type appareilReq struct {
	Name string `json:"name" form:"name"`
}

// Appareil : POST /api/rigel/device {name} (avec jeton). Rend l'adresse
// Tailscale du boîtier quand il est sur un réseau Tailscale, pour que l'app la
// range seule comme adresse à distance : {tailscale: {ip, host}}.
func (s *Service) Appareil(c *gin.Context) {
	var req appareilReq
	var rsp proto.Response
	if err := c.ShouldBind(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	nom := NomAppareilPropre(req.Name)
	if nom == "" {
		rsp.ErrRsp(c, -1, "invalid name")
		return
	}
	if err := EcrireAppareil(FichierAppareil, nom, time.Now()); err != nil {
		rsp.ErrRsp(c, -2, "cannot record device")
		return
	}
	data := gin.H{}
	if s.Tailscale != nil {
		if ip, hote := s.Tailscale(); ip != "" {
			data["tailscale"] = gin.H{"ip": ip, "host": hote}
		}
	}
	rsp.OkRspWithData(c, data)
}
