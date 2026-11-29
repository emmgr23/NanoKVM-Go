package rigel

import (
	"strconv"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Service répond aux requêtes /api/rigel/journal.
type Service struct {
	Dir    string
	Fuseau *Fuseau
}

func NewService() *Service {
	return &Service{Dir: DefaultDir, Fuseau: NouveauFuseau(DefaultDir)}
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
	entries, err := ReadSystem(c.Request.Context(), day, c.Query("cursor"), limit)
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot read system journal")
		return
	}
	rsp.OkRspWithData(c, gin.H{"entries": entries})
}
