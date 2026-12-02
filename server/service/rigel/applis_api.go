package rigel

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// API des applications Rigel pour la page web : liste avec types et
// permissions, services à activer, appel d'un outil depuis la page d'une
// application, réglage du lien SSH vers le Mac.

// contexteServeur : celui de DemarrerApplis (arrêt propre des services).
var contexteServeur = context.Background()

// DemarrerApplis : pont, lien Mac et superviseur des services, lancés pour
// la vie du serveur.
func DemarrerApplis(ctx context.Context, journal string) *ServiceApplis {
	contexteServeur = ctx
	mac := NouveauMac()
	pont := NouveauPont(journal)
	pont.Mac = mac
	pont.Accords = NouveauxAccords(journal)
	pont.Alertes = NouvellesAlertes(journal)
	sup := NouveauSuperviseur(journal, pont)
	s := &ServiceApplis{Racine: DossierApplis, Pont: pont, Superviseur: sup, Mac: mac, Journal: journal,
		IA: NouvelleIA(pont, journal)}
	go func() {
		pont.PreparerJetons()
		if err := pont.Ecouter(ctx); err != nil {
			NoterJournal(journal, "applis", "error", "app bridge: "+err.Error())
		}
	}()
	go sup.Boucle(ctx)
	s.Surveillance = NouvelleSurveillance(mac, pont, pont.Alertes, journal)
	go s.Surveillance.Boucle(ctx)
	s.Planif = NouveauPlanificateur(mac, pont, pont.Alertes, journal)
	s.Planif.AppelerOutil = func(ctx context.Context, nom string, args json.RawMessage) (string, error) {
		if len(args) == 0 {
			args = json.RawMessage("{}")
		}
		r, err := AppelerOutil(ctx, s.Racine, pont, nom, args)
		return string(r), err
	}
	go s.Planif.Boucle(ctx)
	return s
}

type ServiceApplis struct {
	Racine      string
	Pont        *Pont
	Superviseur *Superviseur
	Mac         *Mac
	Journal     string
	IA          *IA
	// Surveillance du Mac (surveillance.go) ; ses alertes sont Pont.Alertes.
	Surveillance *Surveillance
	// Tâches planifiées (taches.go).
	Planif *Planificateur
}

// Absence : GET /api/rigel/away -> {away} ; POST {away}.
func (s *ServiceApplis) Absence(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"away": AbsenceActive()})
}

func (s *ServiceApplis) RegleAbsence(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Absent bool `json:"away"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || ChoisirAbsence(req.Absent) != nil {
		rsp.ErrRsp(c, -1, "cannot save")
		return
	}
	etat := "off"
	if req.Absent {
		etat = "on"
	}
	NoterJournal(s.Journal, "surveillance", "info", "away mode "+etat)
	rsp.OkRsp(c)
}

var reCapture = regexp.MustCompile(`^[a-z]+-\d{8}-\d{6}\.jpg$`)

// Captures : GET /api/rigel/captures -> {captures: [nom…]} ; GET
// /api/rigel/captures/:nom -> l'image.
func (s *ServiceApplis) Captures(c *gin.Context) {
	var rsp proto.Response
	l, _ := filepath.Glob(filepath.Join(DossierCaptures, "*.jpg"))
	noms := []string{}
	for i := len(l) - 1; i >= 0; i-- {
		noms = append(noms, filepath.Base(l[i]))
	}
	rsp.OkRspWithData(c, gin.H{"captures": noms})
}

func (s *ServiceApplis) Capture(c *gin.Context) {
	nom := c.Param("nom")
	if !reCapture.MatchString(nom) {
		c.Status(404)
		return
	}
	c.File(filepath.Join(DossierCaptures, nom))
}

// Confiance : GET /api/rigel/trust -> {level, levels}.
func (s *ServiceApplis) Confiance(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, gin.H{"level": LireConfiance(), "levels": NiveauxConfiance})
}

// RegleConfiance : POST /api/rigel/trust {level}.
func (s *ServiceApplis) RegleConfiance(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Niveau string `json:"level"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || ChoisirConfiance(req.Niveau) != nil {
		rsp.ErrRsp(c, -1, "unknown trust level")
		return
	}
	NoterJournal(s.Journal, "ia", "info", "trust level set to "+req.Niveau+" from the web page")
	rsp.OkRsp(c)
}

// AppliPublique : ce que montre la page Applications.
type AppliPublique struct {
	ID          string       `json:"id"`
	AppID       string       `json:"app_id"`
	Nom         string       `json:"name"`
	Version     string       `json:"version"`
	Desc        string       `json:"desc,omitempty"`
	Rigel       bool         `json:"rigel"`
	Types       []string     `json:"types"`
	Permissions []string     `json:"permissions"`
	Appliquees  []string     `json:"enforced"`
	Erreur      string       `json:"error,omitempty"`
	Service     *EtatService `json:"service,omitempty"`
	Active      bool         `json:"enabled"`
	Outils      []string     `json:"tools"`
	Web         string       `json:"web,omitempty"`
}

func (s *ServiceApplis) publique(a Appli, actifs map[string]bool) AppliPublique {
	p := AppliPublique{ID: a.Dossier, AppID: a.Manif.AppID, Nom: a.Manif.Name, Version: a.Manif.Version,
		Desc: a.Manif.Desc, Rigel: a.Manif.Rigel != nil, Types: []string{}, Permissions: []string{},
		Appliquees: []string{}, Erreur: a.Erreur, Outils: []string{}}
	if a.Manif.Rigel != nil {
		p.Types = append(p.Types, a.Manif.Rigel.Types...)
		p.Permissions = append(p.Permissions, a.Manif.Rigel.Permissions...)
		for _, x := range a.Manif.Rigel.Permissions {
			if PermissionsAppliquees[x] {
				p.Appliquees = append(p.Appliquees, x)
			}
		}
	}
	if a.A("service") {
		e := EtatService{Etat: "off"}
		if s.Superviseur != nil {
			e = s.Superviseur.Etat(a.Dossier)
		}
		p.Service = &e
		p.Active = actifs[a.Dossier]
	}
	if l, err := LireOutils(a); err == nil {
		for _, o := range l {
			p.Outils = append(p.Outils, o.Nom)
		}
	} else if a.A("outils_ia") && p.Erreur == "" {
		p.Erreur = err.Error()
	}
	if a.A("web") {
		p.Web = "/rigel-apps/" + a.Dossier + "/"
	}
	return p
}

// Liste : GET /api/rigel/apps -> {apps: [...]}.
func (s *ServiceApplis) Liste(c *gin.Context) {
	var rsp proto.Response
	actifs := LireServicesActifs(FichierServicesActifs)
	out := []AppliPublique{}
	for _, a := range ListerApplis(s.Racine) {
		out = append(out, s.publique(a, actifs))
	}
	rsp.OkRspWithData(c, gin.H{"apps": out})
}

// ActiverService : POST /api/rigel/apps/service {id, enabled}.
func (s *ServiceApplis) ActiverService(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		ID     string `json:"id"`
		Active bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	a, err := LireAppli(s.Racine, req.ID)
	if err != nil || !reDossierAppli.MatchString(req.ID) {
		rsp.ErrRsp(c, -2, "unknown app")
		return
	}
	if !a.A("service") {
		rsp.ErrRsp(c, -3, "this app has no service")
		return
	}
	if err := EcrireServiceActif(FichierServicesActifs, req.ID, req.Active); err != nil {
		rsp.ErrRsp(c, -4, "cannot save")
		return
	}
	etat := "disabled"
	if req.Active {
		etat = "enabled"
	}
	NoterJournal(s.Journal, "applis", "info", "service of "+req.ID+" "+etat+" from the web page")
	if s.Superviseur != nil {
		go s.Superviseur.Reconcilier(contexteServeur)
	}
	rsp.OkRsp(c)
}

// Appeler : POST /api/rigel/apps/call {id, tool, arguments} -> {result}.
// La page web d'une application passe par ses propres outils.
func (s *ServiceApplis) Appeler(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		ID        string          `json:"id"`
		Outil     string          `json:"tool"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	res, err := AppelerOutilAppli(c.Request.Context(), s.Racine, s.Pont, req.ID, req.Outil, req.Arguments)
	if err != nil {
		rsp.ErrRsp(c, -2, err.Error())
		return
	}
	rsp.OkRspWithData(c, gin.H{"result": res})
}

// FichierWeb : chemin sur disque d'un fichier de la page d'une application ;
// vide si la demande sort du dossier web de l'application.
func FichierWeb(racine, dossier, chemin string) string {
	if !reDossierAppli.MatchString(dossier) {
		return ""
	}
	a, err := LireAppli(racine, dossier)
	if err != nil || !a.A("web") {
		return ""
	}
	chemin = strings.TrimPrefix(chemin, "/")
	if chemin == "" || strings.HasSuffix(chemin, "/") {
		chemin += "index.html"
	}
	if cheminPropre(chemin) != nil {
		return ""
	}
	base := filepath.Join(a.Chemin, a.Manif.Rigel.Web)
	f := filepath.Join(base, chemin)
	// Liens symboliques résolus : le fichier doit rester sous le dossier web.
	reelBase, err1 := filepath.EvalSymlinks(base)
	reel, err2 := filepath.EvalSymlinks(f)
	if err1 != nil || err2 != nil || !strings.HasPrefix(reel, reelBase+string(os.PathSeparator)) {
		return ""
	}
	if st, err := os.Stat(reel); err != nil || st.IsDir() {
		return ""
	}
	return reel
}

// Web : GET /rigel-apps/:id/*chemin, derrière la connexion.
func (s *ServiceApplis) Web(c *gin.Context) {
	f := FichierWeb(s.Racine, c.Param("id"), c.Param("chemin"))
	if f == "" {
		c.Status(404)
		return
	}
	c.File(f)
}

// EtatMac : GET /api/rigel/mac -> {user, key, install, host_key, ip}.
func (s *ServiceApplis) EtatMac(c *gin.Context) {
	var rsp proto.Response
	cle, err := s.Mac.Cle()
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot create the device key")
		return
	}
	ligne := LigneAuthorizedKeys(cle.Public().(ed25519.PublicKey), "kvm-rigel")
	cfg := s.Mac.Config()
	rsp.OkRspWithData(c, gin.H{"user": cfg.Utilisateur, "key": ligne, "install": CommandeInstallation(ligne),
		"host_key": cfg.EmpreinteMac, "ip": s.Mac.AdresseMac()})
}

// RegleMac : POST /api/rigel/mac {user}.
func (s *ServiceApplis) RegleMac(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Utilisateur string `json:"user"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	if err := s.Mac.RegleUtilisateur(strings.TrimSpace(req.Utilisateur)); err != nil {
		rsp.ErrRsp(c, -2, err.Error())
		return
	}
	rsp.OkRsp(c)
}

// TesterMac : POST /api/rigel/mac/test -> {output, code, ms} de « sw_vers ».
func (s *ServiceApplis) TesterMac(c *gin.Context) {
	var rsp proto.Response
	res, err := s.Mac.Executer(c.Request.Context(), "sw_vers -productName; sw_vers -productVersion; hostname", delaiMacDefaut)
	if err != nil {
		NoterJournal(s.Journal, "mac", "warn", "Mac link test failed: "+err.Error())
		rsp.ErrRsp(c, -2, err.Error())
		return
	}
	NoterJournal(s.Journal, "mac", "info", "Mac link test ok in "+jsonNombre(res.DureeMs)+" ms: "+tronquer(strings.ReplaceAll(res.Sortie, "\n", " "), 120))
	rsp.OkRspWithData(c, res)
}

// OublierMac : POST /api/rigel/mac/forget-host (le Mac a été réinstallé).
func (s *ServiceApplis) OublierMac(c *gin.Context) {
	var rsp proto.Response
	if err := s.Mac.OublierEmpreinte(); err != nil {
		rsp.ErrRsp(c, -1, "cannot save")
		return
	}
	rsp.OkRsp(c)
}

func jsonNombre(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
