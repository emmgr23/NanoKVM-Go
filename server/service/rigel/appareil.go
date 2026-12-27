package rigel

import (
	"errors"
	"strings"
	"unicode"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Présence de KVM Remote (30/11) : l'app se signale à la connexion puis
// toutes les 60 s, avec l'identifiant de sa fiche (registre.go). L'écran Rigel
// lit la liste et montre l'appareil en ligne tant que le signal a moins de 150 s.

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

type appareilReq struct {
	Name string `json:"name" form:"name"`
	Type string `json:"type" form:"type"`
	ID   string `json:"id" form:"id"`
}

// Appareil : POST /api/rigel/device {id} (avec jeton) : signal de présence.
// Rend {known} (la fiche existe encore : sinon l'app sait qu'elle a été oubliée)
// et l'adresse Tailscale du boîtier quand il est sur un réseau Tailscale, pour
// que l'app la range seule comme adresse à distance : {tailscale: {ip, host}}.
// A connected NetBird is reported the same way: {netbird: {ip, host}}.
func (s *Service) Appareil(c *gin.Context) {
	var req appareilReq
	var rsp proto.Response
	if err := c.ShouldBind(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	data := gin.H{"known": req.ID != "" && s.Registre.Signaler(req.ID)}
	if s.Tailscale != nil {
		if ip, hote := s.Tailscale(); ip != "" {
			data["tailscale"] = gin.H{"ip": ip, "host": hote}
		}
	}
	if s.NetBird != nil {
		if ip, name := s.NetBird(); ip != "" {
			data["netbird"] = gin.H{"ip": ip, "host": name}
		}
	}
	rsp.OkRspWithData(c, data)
}

// Associer : POST /api/rigel/devices/register {name, type} (avec jeton, juste
// après l'appairage) : crée la fiche et rend {id, key}. La clé n'est montrée
// qu'une fois ; le boîtier n'en garde que l'empreinte.
func (s *Service) Associer(c *gin.Context) {
	var req appareilReq
	var rsp proto.Response
	if err := c.ShouldBind(&req); err != nil || NomAppareilPropre(req.Name) == "" {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	id, cle, err := s.Registre.Ajouter(req.Name, req.Type)
	if errors.Is(err, ErrTropDAppareils) {
		rsp.ErrRsp(c, -3, "too many paired devices")
		return
	}
	if err != nil {
		rsp.ErrRsp(c, -2, "cannot record device")
		return
	}
	NoterJournal(s.Dir, "appareils", "info", "paired device "+id+" ("+NomAppareilPropre(req.Name)+")")
	rsp.OkRspWithData(c, gin.H{"id": id, "key": cle})
}

// Appareils : GET /api/rigel/devices -> {devices: [...]} (sans les clés).
func (s *Service) Appareils(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"devices": s.Registre.Lister()})
}

// OublierAppareil : POST /api/rigel/devices/forget {id}.
func (s *Service) OublierAppareil(c *gin.Context) {
	var req appareilReq
	var rsp proto.Response
	if err := c.ShouldBind(&req); err != nil || req.ID == "" {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	ok, err := s.Registre.Oublier(req.ID)
	if err != nil {
		rsp.ErrRsp(c, -2, "cannot forget device")
		return
	}
	if !ok {
		rsp.ErrRsp(c, -3, "unknown device")
		return
	}
	if s.ApresOubli != nil {
		s.ApresOubli(req.ID)
	}
	rsp.OkRspWithData(c, gin.H{})
}
