package rigel

// Testeur d'apps (A3, 04/12) : l'IA branchée au MCP du boîtier (Claude par
// KVM Remote ou Claude Desktop) pilote l'iPhone, l'iPad ou l'ordinateur, et
// tient un rapport : une capture de l'écran à chaque étape, ce qu'elle a
// fait, ce qu'elle attendait, ce qu'elle a vu, et un verdict à la fin. Les
// rapports se relisent dans la page web (Réglages, Rapports de test) et se
// téléchargent en une page HTML autonome (captures incluses).

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var (
	DossierRapports = "/var/lib/rigel/rapports"
	MaxRapports     = 10 // les plus anciens partent : 10 x 40 captures x ~150 Ko = 60 Mo au plus
	MaxEtapes       = 40
	reIDRapport     = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}$`)
)

type EtapeRapport struct {
	N        int    `json:"n"`
	Quand    int64  `json:"at"` // ms Unix
	Action   string `json:"action"`
	Attendu  string `json:"expected,omitempty"`
	Constat  string `json:"observed,omitempty"`
	Resultat string `json:"result"` // pass, fail, info
	Capture  bool   `json:"screenshot"`
}

type Rapport struct {
	ID       string         `json:"id"`
	Titre    string         `json:"title"`
	Cible    string         `json:"target,omitempty"` // appareil, app, version
	Objectif string         `json:"goal,omitempty"`
	Debut    int64          `json:"started"`
	Fin      int64          `json:"ended,omitempty"`
	Verdict  string         `json:"verdict,omitempty"` // pass, fail, blocked
	Resume   string         `json:"summary,omitempty"`
	Etapes   []EtapeRapport `json:"steps"`
}

type Rapports struct {
	mu         sync.Mutex
	courant    string
	Capture    func(context.Context) ([]byte, error)
	maintenant func() time.Time
}

func NouveauxRapports(capture func(context.Context) ([]byte, error)) *Rapports {
	return &Rapports{Capture: capture, maintenant: time.Now}
}

func cheminRapport(id string) string { return filepath.Join(DossierRapports, id, "rapport.json") }

func lireRapport(id string) (Rapport, error) {
	if !reIDRapport.MatchString(id) {
		return Rapport{}, errors.New("bad report id")
	}
	var r Rapport
	b, err := os.ReadFile(cheminRapport(id))
	if err != nil {
		return r, err
	}
	return r, json.Unmarshal(b, &r)
}

func ecrireRapport(r Rapport) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(cheminRapport(r.ID)), 0o755); err != nil {
		return err
	}
	return ecrireAtomique(cheminRapport(r.ID), b)
}

func ListeRapports() []Rapport {
	entrees, _ := os.ReadDir(DossierRapports)
	var out []Rapport
	for _, e := range entrees {
		if r, err := lireRapport(e.Name()); err == nil {
			r.Etapes = nil // la liste n'a besoin que des en-têtes
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out
}

func elaguer() {
	entrees, _ := os.ReadDir(DossierRapports)
	var ids []string
	for _, e := range entrees {
		if reIDRapport.MatchString(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	for len(ids) > MaxRapports {
		_ = os.RemoveAll(filepath.Join(DossierRapports, ids[0]))
		ids = ids[1:]
	}
}

func (rs *Rapports) Commencer(titre, cible, objectif string) (Rapport, error) {
	titre = strings.TrimSpace(titre)
	if titre == "" {
		return Rapport{}, errors.New("title required")
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	t := rs.maintenant()
	id := t.Format("20060102-150405")
	for {
		if _, err := os.Stat(filepath.Join(DossierRapports, id)); err != nil {
			break
		}
		t = t.Add(time.Second)
		id = t.Format("20060102-150405")
	}
	r := Rapport{ID: id, Titre: tronquer(titre, 120), Cible: tronquer(cible, 200), Objectif: tronquer(objectif, 2000), Debut: t.UnixMilli(), Etapes: []EtapeRapport{}}
	if err := ecrireRapport(r); err != nil {
		return r, err
	}
	rs.courant = id
	elaguer()
	return r, nil
}

func (rs *Rapports) Etape(ctx context.Context, action, attendu, constat, resultat string, capture bool) (EtapeRapport, error) {
	rs.mu.Lock()
	id := rs.courant
	rs.mu.Unlock()
	if id == "" {
		return EtapeRapport{}, errors.New("no test running: call test_start first")
	}
	switch resultat {
	case "pass", "fail", "info":
	case "":
		resultat = "info"
	default:
		return EtapeRapport{}, errors.New("result must be pass, fail or info")
	}
	var jpeg []byte
	if capture && rs.Capture != nil {
		j, err := rs.Capture(ctx)
		if err == nil {
			jpeg = j
		}
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	r, err := lireRapport(id)
	if err != nil {
		return EtapeRapport{}, err
	}
	if len(r.Etapes) >= MaxEtapes {
		return EtapeRapport{}, fmt.Errorf("report is full (%d steps): call test_end", MaxEtapes)
	}
	e := EtapeRapport{N: len(r.Etapes) + 1, Quand: rs.maintenant().UnixMilli(), Action: tronquer(action, 500), Attendu: tronquer(attendu, 500), Constat: tronquer(constat, 1000), Resultat: resultat}
	if len(jpeg) > 0 {
		if err := os.WriteFile(filepath.Join(DossierRapports, id, fmt.Sprintf("%02d.jpg", e.N)), jpeg, 0o644); err == nil {
			e.Capture = true
		}
	}
	r.Etapes = append(r.Etapes, e)
	return e, ecrireRapport(r)
}

func (rs *Rapports) Terminer(verdict, resume string) (Rapport, error) {
	switch verdict {
	case "pass", "fail", "blocked":
	default:
		return Rapport{}, errors.New("verdict must be pass, fail or blocked")
	}
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.courant == "" {
		return Rapport{}, errors.New("no test running")
	}
	r, err := lireRapport(rs.courant)
	if err != nil {
		return r, err
	}
	r.Verdict, r.Resume, r.Fin = verdict, tronquer(resume, 4000), rs.maintenant().UnixMilli()
	rs.courant = ""
	return r, ecrireRapport(r)
}

// PageHTML : rapport autonome, captures en base64, lisible hors ligne.
func PageHTML(r Rapport) string {
	var b strings.Builder
	e := html.EscapeString
	couleur := map[string]string{"pass": "#15803d", "fail": "#b91c1c", "blocked": "#b45309", "info": "#525252"}
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` + e(r.Titre) + `</title>`)
	b.WriteString(`<style>body{font:15px/1.5 -apple-system,system-ui,sans-serif;max-width:860px;margin:40px auto;padding:0 20px;color:#171717}h1{font-size:22px;margin:0 0 4px}.m{color:#737373;font-size:13px}.v{display:inline-block;padding:2px 10px;border-radius:999px;color:#fff;font-size:13px;font-weight:600}section{border-top:1px solid #e5e5e5;padding:20px 0}img{max-width:100%;border:1px solid #e5e5e5;border-radius:8px;margin-top:10px}dt{font-size:12px;color:#737373;margin-top:8px}dd{margin:0}</style></head><body>`)
	b.WriteString(`<h1>` + e(r.Titre) + `</h1><div class="m">` + e(time.UnixMilli(r.Debut).Format("2006-01-02 15:04")))
	if r.Cible != "" {
		b.WriteString(" · " + e(r.Cible))
	}
	b.WriteString(`</div>`)
	if r.Verdict != "" {
		b.WriteString(`<p><span class="v" style="background:` + couleur[r.Verdict] + `">` + e(strings.ToUpper(r.Verdict)) + `</span></p>`)
	}
	if r.Objectif != "" {
		b.WriteString(`<p>` + e(r.Objectif) + `</p>`)
	}
	if r.Resume != "" {
		b.WriteString(`<p><strong>` + e(r.Resume) + `</strong></p>`)
	}
	for _, s := range r.Etapes {
		b.WriteString(`<section><div><span class="v" style="background:` + couleur[s.Resultat] + `">` + strconv.Itoa(s.N) + `</span> ` + e(s.Action) + `</div><dl>`)
		if s.Attendu != "" {
			b.WriteString(`<dt>Expected</dt><dd>` + e(s.Attendu) + `</dd>`)
		}
		if s.Constat != "" {
			b.WriteString(`<dt>Observed</dt><dd>` + e(s.Constat) + `</dd>`)
		}
		b.WriteString(`</dl>`)
		if s.Capture {
			if j, err := os.ReadFile(filepath.Join(DossierRapports, r.ID, fmt.Sprintf("%02d.jpg", s.N))); err == nil {
				b.WriteString(`<img alt="" src="data:image/jpeg;base64,` + base64.StdEncoding.EncodeToString(j) + `">`)
			}
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`</body></html>`)
	return b.String()
}

func (rs *Rapports) OutilsIA() []OutilNatif {
	return []OutilNatif{
		{
			Nom: "test_start",
			Description: "Start a test report for the app or device you are about to test through this KVM (iPhone, iPad or computer). " +
				"Then, after each meaningful action, call test_step; finish with test_end. The user reads the report on the KVM web page.",
			Schema: json.RawMessage(`{"type":"object","properties":{"title":{"type":"string","maxLength":120},"target":{"type":"string","description":"device, app and version"},"goal":{"type":"string"}},"required":["title"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct{ Title, Target, Goal string }
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				r, err := rs.Commencer(p.Title, p.Target, p.Goal)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]string{"report": r.ID})
			},
		},
		{
			Nom:         "test_step",
			Description: "Add a step to the running test report: what you did, what you expected, what you saw, and pass, fail or info. A screenshot of the remote screen is attached unless screenshot is false.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"action":{"type":"string"},"expected":{"type":"string"},"observed":{"type":"string"},"result":{"type":"string","enum":["pass","fail","info"]},"screenshot":{"type":"boolean"}},"required":["action"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct {
					Action, Expected, Observed, Result string
					Screenshot                         *bool
				}
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				capture := p.Screenshot == nil || *p.Screenshot
				e, err := rs.Etape(ctx, p.Action, p.Expected, p.Observed, p.Result, capture)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]any{"step": e.N, "screenshot": e.Capture})
			},
		},
		{
			Nom:         "test_end",
			Description: "Finish the running test report with a verdict (pass, fail or blocked) and a short summary of what works and what does not.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"verdict":{"type":"string","enum":["pass","fail","blocked"]},"summary":{"type":"string"}},"required":["verdict"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct{ Verdict, Summary string }
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				r, err := rs.Terminer(p.Verdict, p.Summary)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]any{"report": r.ID, "steps": len(r.Etapes)})
			},
		},
	}
}

// Routes : GET /reports ; GET /reports/:id (JSON) ; GET /reports/:id/:n.jpg ;
// GET /reports/:id/html (page autonome à télécharger) ; DELETE /reports/:id.
func (rs *Rapports) Routes(api gin.IRoutes) {
	api.GET("/reports", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, gin.H{"reports": ListeRapports()})
	})
	api.GET("/reports/:id", func(c *gin.Context) {
		var rsp proto.Response
		r, err := lireRapport(c.Param("id"))
		if err != nil {
			rsp.ErrRsp(c, -1, "report not found")
			return
		}
		rsp.OkRspWithData(c, r)
	})
	api.GET("/reports/:id/:fichier", func(c *gin.Context) {
		id, f := c.Param("id"), c.Param("fichier")
		if !reIDRapport.MatchString(id) {
			c.Status(404)
			return
		}
		if f == "html" {
			r, err := lireRapport(id)
			if err != nil {
				c.Status(404)
				return
			}
			c.Header("Content-Disposition", `attachment; filename="rigel-test-`+id+`.html"`)
			c.Data(200, "text/html; charset=utf-8", []byte(PageHTML(r)))
			return
		}
		if !regexp.MustCompile(`^[0-9]{2}\.jpg$`).MatchString(f) {
			c.Status(404)
			return
		}
		c.File(filepath.Join(DossierRapports, id, f))
	})
	api.DELETE("/reports/:id", func(c *gin.Context) {
		var rsp proto.Response
		id := c.Param("id")
		if !reIDRapport.MatchString(id) {
			rsp.ErrRsp(c, -1, "bad report id")
			return
		}
		rs.mu.Lock()
		if rs.courant == id {
			rs.courant = ""
		}
		rs.mu.Unlock()
		_ = os.RemoveAll(filepath.Join(DossierRapports, id))
		rsp.OkRsp(c)
	})
}
