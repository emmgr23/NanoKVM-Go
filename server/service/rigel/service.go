package rigel

import (
	"strconv"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Service répond aux requêtes /api/rigel/journal.
type Service struct {
	Dir    string
	Fuseau *Fuseau
	// Adresse Tailscale du boîtier (IPv4, nom) ; nil ou vide hors Tailscale.
	Tailscale func() (string, string)
	// NetBird address of the KVM (IPv4, FQDN); nil or empty while not connected.
	NetBird func() (string, string)
	// Appareils associés (registre.go) et ce qu'il faut faire après un oubli
	// (le routeur y invalide les jetons en cours).
	Registre   *Registre
	ApresOubli func(id string)
}

func NewService() *Service {
	return &Service{Dir: DefaultDir, Fuseau: NouveauFuseau(DefaultDir), Registre: RegistreParDefaut}
}

// TimezoneMode : GET /api/rigel/timezone -> {"mode": "auto"|"manual", "zone": "Europe/Lisbon"}.
func (s *Service) TimezoneMode(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"mode": s.Fuseau.Mode(), "zone": s.Fuseau.Actuel()})
}

// SetTimezoneMode : POST /api/rigel/timezone {"mode": "auto"|"manual"}. Le
// retour en automatique est pris en compte en 30 s au plus (Fuseau.Lancer).
func (s *Service) SetTimezoneMode(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Mode string `json:"mode"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}
	if err := s.Fuseau.ChoisirMode(req.Mode); err != nil {
		rsp.ErrRsp(c, -2, "invalid mode")
		return
	}
	NoterJournal(s.Dir, "fuseau", "info", "time zone mode "+req.Mode)
	rsp.OkRsp(c)
}

// Days : GET /api/rigel/journal/days -> {"days": ["2026-11-29", ...]}, du plus récent au plus ancien.
func (s *Service) Days(c *gin.Context) {
	var rsp proto.Response
	days, err := ListDays(s.Dir)
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot list journal days")
		return
	}
	rsp.OkRspWithData(c, gin.H{"days": days})
}

// Journal : GET /api/rigel/journal?day=AAAA-MM-JJ&offset=N&limit=L -> Page.
func (s *Service) Journal(c *gin.Context) {
	var rsp proto.Response
	day := c.Query("day")
	if !ValidDay(day) {
		rsp.ErrRsp(c, -2, "invalid day")
		return
	}
	offset, _ := strconv.ParseInt(c.DefaultQuery("offset", "0"), 10, 64)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "0"))
	page, err := ReadDay(s.Dir, day, offset, limit)
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot read journal")
		return
	}
	rsp.OkRspWithData(c, page)
}

// System : GET /api/rigel/journal/system?day=AAAA-MM-JJ&cursor=C&limit=L
// -> {"entries": [...]} pour les services de Sipeed (kvmcomm, nanokvm-go).
func (s *Service) System(c *gin.Context) {
	var rsp proto.Response
	day := c.Query("day")
	if !ValidDay(day) {
		rsp.ErrRsp(c, -2, "invalid day")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "0"))
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	curseur := c.Query("cursor")
	jcur, octet := LireCurseurSysteme(curseur)
	ctx := c.Request.Context()
	var entries []SystemEntry
	var errJ error
	if curseur != "" && jcur == "" {
		// Live sans curseur journald (le jour n'avait encore aucune entrée) :
		// relire le jour en entier redonnerait les mêmes lignes à chaque passage.
		jcur = DernierCurseurJournald(ctx)
	}
	if curseur == "" || jcur != "" {
		entries, errJ = ReadSystem(ctx, day, jcur, limit)
	}
	if entries == nil {
		entries = []SystemEntry{}
	}
	// Fichier du serveur de Sipeed : le jour entier, ou la suite pour le Live.
	var serveur []SystemEntry
	var fin int64
	var errS error
	switch {
	case curseur == "":
		serveur, fin, errS = LireServeurJour(FichierServeur, day, time.Local)
	case octet < 0:
		// Ancien curseur sans position : on part de la fin, rien de vieux.
		fin, errS = TailleServeur(FichierServeur)
	default:
		serveur, fin, errS = LireServeur(FichierServeur, "", octet, time.Local)
	}
	if errJ != nil && errS != nil {
		rsp.ErrRsp(c, -1, "cannot read system journal")
		return
	}
	jnext := jcur
	if len(entries) > 0 {
		jnext = entries[len(entries)-1].Cursor
	} else if jnext == "" {
		jnext = DernierCurseurJournald(ctx)
	}
	entries = append(entries, serveur...)
	TrierEntrees(entries)
	if len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}
	// Chaque entrée porte le curseur combiné de la suite : la page reprend
	// celui de la dernière ligne reçue, ou « next » quand il n'y en a aucune.
	next := CurseurSysteme(jnext, fin)
	for i := range entries {
		entries[i].Cursor = next
	}
	rsp.OkRspWithData(c, gin.H{"entries": entries, "next": next})
}
