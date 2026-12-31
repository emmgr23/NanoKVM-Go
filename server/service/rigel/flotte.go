package rigel

// Flotte (04/12) : plusieurs KVM Rigel, chacun branché à un ordinateur
// différent, qui se parlent. Depuis la page d'un KVM on voit l'écran des
// autres, on tape du texte ou un raccourci chez eux, on lit le texte d'une
// zone de l'écran A et on le tape sur l'ordinateur B ; un guetteur peut
// jouer une macro sur un autre KVM ; l'IA du MCP reçoit les mêmes outils.
//
// Sécurité : une clé de flotte (32 octets) partagée par les KVM. Elle ne
// circule jamais : chaque requête porte une signature HMAC-SHA256 de la
// méthode, du chemin, de l'heure et du corps, valable 60 s et une seule
// fois. Le certificat HTTPS du pair est épinglé au premier contact (son
// empreinte SHA-256), comme une clé SSH.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var (
	FichierFlotte   = "/var/lib/rigel/flotte.json"
	FenetreFlotte   = 60 * time.Second // écart d'horloge admis entre deux KVM (NTP les tient à la seconde)
	DelaiPair       = 8 * time.Second  // une capture d'écran du pair prend moins de 1 s sur le réseau local
	MaxPairs        = 16
	PortHTTPSDefaut = 443
)

type Pair struct {
	ID        string `json:"id"`
	Nom       string `json:"name"`
	Adresse   string `json:"address"` // hôte[:port]
	Empreinte string `json:"fingerprint"`
	Ordi      string `json:"computer,omitempty"`
	Version   string `json:"version,omitempty"`
	VuA       int64  `json:"last_seen,omitempty"`
	EnLigne   bool   `json:"online"`
}

type reglagesFlotte struct {
	Cle   string `json:"key"` // hexadécimal, 64 caractères
	Nom   string `json:"name"`
	Pairs []Pair `json:"peers"`
}

type InfoPair struct {
	Nom     string `json:"name"`
	Version string `json:"version"`
	Ordi    string `json:"computer"`
	Signal  string `json:"signal"`
}

type Flotte struct {
	mu       sync.Mutex
	reglages reglagesFlotte
	vues     map[string]time.Time // signatures déjà vues (rejeu)
	Pont     *Pont
	// Infos locales branchées par le routeur.
	Version    func() string
	Ordi       func() string
	Signal     func() string
	JouerMacro func(ctx context.Context, id string) error
	// PortLocal : port HTTPS de ce KVM, donné au pair pour qu'il nous joigne
	// (443 sur le boîtier).
	PortLocal  int
	client     func(empreinte string) *http.Client
	maintenant func() time.Time
}

func NouvelleFlotte(p *Pont) *Flotte {
	f := &Flotte{Pont: p, vues: map[string]time.Time{}, maintenant: time.Now, PortLocal: PortHTTPSDefaut}
	f.client = clientEpingle
	if b, err := os.ReadFile(FichierFlotte); err == nil {
		_ = json.Unmarshal(b, &f.reglages)
	}
	if f.reglages.Nom == "" {
		h, _ := os.Hostname()
		f.reglages.Nom = h
	}
	return f
}

func (f *Flotte) sauver() {
	b, _ := json.MarshalIndent(f.reglages, "", "  ")
	_ = os.MkdirAll(filepath.Dir(FichierFlotte), 0o755)
	_ = ecrireAtomique(FichierFlotte, b)
}

func (f *Flotte) cle() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	k, err := hex.DecodeString(f.reglages.Cle)
	if err != nil || len(k) != 32 {
		return nil
	}
	return k
}

// Signer : signature d'une requête de pair.
func Signer(cle []byte, methode, chemin string, quand int64, corps []byte) string {
	h := sha256.Sum256(corps)
	m := hmac.New(sha256.New, cle)
	fmt.Fprintf(m, "%s\n%s\n%d\n%x", methode, chemin, quand, h)
	return hex.EncodeToString(m.Sum(nil))
}

// Verifier : signature juste, heure dans la fenêtre, jamais vue.
func (f *Flotte) Verifier(methode, chemin, quandTexte, signature string, corps []byte) error {
	cle := f.cle()
	if cle == nil {
		return errors.New("no fleet key on this KVM")
	}
	quand, err := strconv.ParseInt(quandTexte, 10, 64)
	if err != nil {
		return errors.New("bad time")
	}
	now := f.maintenant()
	if d := now.Sub(time.Unix(quand, 0)); d > FenetreFlotte || d < -FenetreFlotte {
		return errors.New("clock too far apart (check the time on both KVMs)")
	}
	attendue := Signer(cle, methode, chemin, quand, corps)
	if subtle.ConstantTimeCompare([]byte(attendue), []byte(signature)) != 1 {
		return errors.New("bad signature (not the same fleet key)")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for s, t := range f.vues {
		if now.Sub(t) > 2*FenetreFlotte {
			delete(f.vues, s)
		}
	}
	if _, deja := f.vues[signature]; deja {
		return errors.New("replayed request")
	}
	f.vues[signature] = now
	return nil
}

// racinesPairs: the public authorities, nil for the system's.
var racinesPairs *x509.CertPool

// certifiePour: the certificate comes from a public authority and is valid for
// the name the peer was added with. An address has no such proof.
func certifiePour(etat tls.ConnectionState) bool {
	if etat.ServerName == "" {
		return false
	}
	intermediaires := x509.NewCertPool()
	for _, c := range etat.PeerCertificates[1:] {
		intermediaires.AddCert(c)
	}
	_, err := etat.PeerCertificates[0].Verify(x509.VerifyOptions{
		DNSName: etat.ServerName, Roots: racinesPairs, Intermediates: intermediaires,
	})
	return err == nil
}

// clientEpingle : HTTPS sans autorité (certificat du boîtier auto-signé),
// mais le certificat doit avoir l'empreinte notée au premier contact. A peer
// added by a name of its own renews its certificate every few weeks
// (certificat_propre.go): a public authority's word for that name counts too.
func clientEpingle(empreinte string) *http.Client {
	return &http.Client{
		Timeout: DelaiPair,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				VerifyConnection: func(etat tls.ConnectionState) error {
					if empreinte == "" {
						return nil // premier contact : l'empreinte est relevée par la réponse
					}
					if len(etat.PeerCertificates) == 0 {
						return errors.New("no certificate")
					}
					s := sha256.Sum256(etat.PeerCertificates[0].Raw)
					if hex.EncodeToString(s[:]) != empreinte && !certifiePour(etat) {
						return errors.New("peer certificate changed")
					}
					return nil
				},
			},
		},
	}
}

func urlPair(adresse, chemin string) string {
	if !strings.Contains(adresse, "://") {
		adresse = "https://" + adresse
	}
	return strings.TrimRight(adresse, "/") + chemin
}

// appeler : requête signée vers un pair ; renvoie le corps et l'empreinte
// du certificat vu.
func (f *Flotte) appeler(ctx context.Context, adresse, empreinte, methode, chemin string, corps []byte) ([]byte, string, error) {
	cle := f.cle()
	if cle == nil {
		return nil, "", errors.New("no fleet key on this KVM")
	}
	req, err := http.NewRequestWithContext(ctx, methode, urlPair(adresse, chemin), bytes.NewReader(corps))
	if err != nil {
		return nil, "", err
	}
	quand := f.maintenant().Unix()
	req.Header.Set("X-Rigel-Time", strconv.FormatInt(quand, 10))
	req.Header.Set("X-Rigel-Signature", Signer(cle, methode, chemin, quand, corps))
	req.Header.Set("Content-Type", "application/json")
	rep, err := f.client(empreinte).Do(req)
	if err != nil {
		return nil, "", err
	}
	defer rep.Body.Close()
	vue := ""
	if rep.TLS != nil && len(rep.TLS.PeerCertificates) > 0 {
		s := sha256.Sum256(rep.TLS.PeerCertificates[0].Raw)
		vue = hex.EncodeToString(s[:])
	}
	b, err := io.ReadAll(io.LimitReader(rep.Body, 8<<20)) // 8 Mo : une capture 4K en JPEG tient dedans
	if err != nil {
		return nil, vue, err
	}
	if rep.StatusCode != http.StatusOK {
		var e struct {
			Erreur string `json:"error"`
		}
		_ = json.Unmarshal(b, &e)
		if e.Erreur == "" {
			e.Erreur = rep.Status
		}
		return nil, vue, errors.New(e.Erreur)
	}
	return b, vue, nil
}

func (f *Flotte) pair(id string) (Pair, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.reglages.Pairs {
		if p.ID == id {
			return p, true
		}
	}
	return Pair{}, false
}

func (f *Flotte) appelerPair(ctx context.Context, id, methode, chemin string, v any) ([]byte, error) {
	p, ok := f.pair(id)
	if !ok {
		return nil, errors.New("unknown KVM")
	}
	var corps []byte
	if v != nil {
		corps, _ = json.Marshal(v)
	}
	b, _, err := f.appeler(ctx, p.Adresse, p.Empreinte, methode, chemin, corps)
	f.mu.Lock()
	for i := range f.reglages.Pairs {
		if f.reglages.Pairs[i].ID == id {
			f.reglages.Pairs[i].EnLigne = err == nil
			if err == nil {
				f.reglages.Pairs[i].VuA = f.maintenant().UnixMilli()
			}
		}
	}
	f.mu.Unlock()
	return b, err
}

func idAleatoire(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// NouvelleCle : crée la clé de flotte de ce KVM (à recopier sur les autres).
func (f *Flotte) NouvelleCle() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reglages.Cle = idAleatoire(32)
	f.sauver()
	return f.reglages.Cle
}

func (f *Flotte) RegleCle(cle string) error {
	cle = strings.ToLower(strings.TrimSpace(cle))
	if b, err := hex.DecodeString(cle); err != nil || len(b) != 32 {
		return errors.New("a fleet key is 64 hexadecimal characters")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reglages.Cle = cle
	f.sauver()
	return nil
}

func (f *Flotte) RegleNom(nom string) {
	nom = strings.TrimSpace(nom)
	if nom == "" || len(nom) > 40 {
		return
	}
	f.mu.Lock()
	f.reglages.Nom = nom
	f.sauver()
	f.mu.Unlock()
}

func normaliserAdresse(a string) (string, error) {
	a = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(a, "https://"), "http://"))
	a = strings.TrimRight(a, "/")
	if a == "" || strings.ContainsAny(a, " /?#@") {
		return "", errors.New("bad address")
	}
	if _, _, err := net.SplitHostPort(a); err != nil {
		// JoinHostPort puts the brackets around an IPv6 address itself.
		if strings.HasPrefix(a, "[") && strings.HasSuffix(a, "]") {
			a = a[1 : len(a)-1]
		}
		a = net.JoinHostPort(a, strconv.Itoa(PortHTTPSDefaut))
	}
	return a, nil
}

// Ajouter : contacte le pair (même clé), note son empreinte et ses infos,
// puis lui demande de nous ajouter à son tour (port 443 de notre côté).
func (f *Flotte) Ajouter(ctx context.Context, adresse string) (Pair, error) {
	a, err := normaliserAdresse(adresse)
	if err != nil {
		return Pair{}, err
	}
	b, empreinte, err := f.appeler(ctx, a, "", "GET", "/api/rigel-fleet/info", nil)
	if err != nil {
		return Pair{}, fmt.Errorf("cannot reach %s: %w", a, err)
	}
	var info InfoPair
	if err := json.Unmarshal(b, &info); err != nil {
		return Pair{}, errors.New("not a Rigel KVM")
	}
	f.mu.Lock()
	if len(f.reglages.Pairs) >= MaxPairs {
		f.mu.Unlock()
		return Pair{}, fmt.Errorf("at most %d KVMs", MaxPairs)
	}
	p := Pair{ID: idAleatoire(6), Nom: info.Nom, Adresse: a, Empreinte: empreinte, Ordi: info.Ordi, Version: info.Version, VuA: f.maintenant().UnixMilli(), EnLigne: true}
	connu := false
	for i, q := range f.reglages.Pairs {
		if q.Adresse == a {
			p.ID, connu = q.ID, true
			f.reglages.Pairs = append(f.reglages.Pairs[:i], f.reglages.Pairs[i+1:]...)
			break
		}
	}
	f.reglages.Pairs = append(f.reglages.Pairs, p)
	f.sauver()
	nom := f.reglages.Nom
	f.mu.Unlock()
	if connu {
		return p, nil // déjà dans les deux sens : pas de nouvel aller-retour (sinon A et B s'ajouteraient sans fin)
	}
	corps, _ := json.Marshal(map[string]any{"name": nom, "port": f.PortLocal})
	_, _, _ = f.appeler(ctx, a, empreinte, "POST", "/api/rigel-fleet/join", corps)
	return p, nil
}

func (f *Flotte) Retirer(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, p := range f.reglages.Pairs {
		if p.ID == id {
			f.reglages.Pairs = append(f.reglages.Pairs[:i], f.reglages.Pairs[i+1:]...)
			f.sauver()
			return
		}
	}
}

type EtatFlotte struct {
	Cle   bool   `json:"key_set"`
	Nom   string `json:"name"`
	Pairs []Pair `json:"peers"`
}

func (f *Flotte) Etat() EtatFlotte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return EtatFlotte{Cle: f.reglages.Cle != "", Nom: f.reglages.Nom, Pairs: append([]Pair{}, f.reglages.Pairs...)}
}

// Rafraichir : demande ses infos à chaque pair (en parallèle).
func (f *Flotte) Rafraichir(ctx context.Context) EtatFlotte {
	e := f.Etat()
	var wg sync.WaitGroup
	for _, p := range e.Pairs {
		wg.Add(1)
		go func(p Pair) {
			defer wg.Done()
			b, err := f.appelerPair(ctx, p.ID, "GET", "/api/rigel-fleet/info", nil)
			if err != nil {
				return
			}
			var info InfoPair
			if json.Unmarshal(b, &info) == nil {
				f.mu.Lock()
				for i := range f.reglages.Pairs {
					if f.reglages.Pairs[i].ID == p.ID {
						f.reglages.Pairs[i].Nom, f.reglages.Pairs[i].Ordi, f.reglages.Pairs[i].Version = info.Nom, info.Ordi, info.Version
					}
				}
				f.mu.Unlock()
			}
		}(p)
	}
	wg.Wait()
	f.mu.Lock()
	f.sauver()
	f.mu.Unlock()
	return f.Etat()
}

// Opérations sur un pair, utilisées par la page, les guetteurs et l'IA.

func (f *Flotte) EcranPair(ctx context.Context, id string) ([]byte, error) {
	return f.appelerPair(ctx, id, "GET", "/api/rigel-fleet/screen", nil)
}

func (f *Flotte) TaperPair(ctx context.Context, id, texte string) error {
	_, err := f.appelerPair(ctx, id, "POST", "/api/rigel-fleet/type", map[string]string{"text": texte})
	return err
}

func (f *Flotte) TouchesPair(ctx context.Context, id string, touches []string) error {
	_, err := f.appelerPair(ctx, id, "POST", "/api/rigel-fleet/keys", map[string][]string{"keys": touches})
	return err
}

func (f *Flotte) JouerMacroPair(ctx context.Context, id, macro string) error {
	_, err := f.appelerPair(ctx, id, "POST", "/api/rigel-fleet/macro", map[string]string{"id": macro})
	return err
}

func (f *Flotte) LirePair(ctx context.Context, id string, z Zone) (string, error) {
	b, err := f.appelerPair(ctx, id, "POST", "/api/rigel-fleet/read", z)
	if err != nil {
		return "", err
	}
	var r struct {
		Texte string `json:"text"`
	}
	return r.Texte, json.Unmarshal(b, &r)
}

// lireOu, taperOu : "" ou "local" = ce KVM.
func (f *Flotte) lireOu(ctx context.Context, ou string, z Zone) (string, error) {
	if ou == "" || ou == "local" {
		r, err := f.Pont.LireZone(ctx, z)
		return r.Texte, err
	}
	return f.LirePair(ctx, ou, z)
}

func (f *Flotte) taperOu(ctx context.Context, ou, texte string) error {
	if ou == "" || ou == "local" {
		if f.Pont.Taper == nil {
			return errors.New("keyboard unavailable")
		}
		return f.Pont.Taper(texte)
	}
	return f.TaperPair(ctx, ou, texte)
}

// Transferer : lit le texte d'une zone sur un KVM et le tape sur un autre.
func (f *Flotte) Transferer(ctx context.Context, de string, z Zone, vers string) (string, error) {
	t, err := f.lireOu(ctx, de, z)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(t) == "" {
		return "", errors.New("no text found in that area")
	}
	return t, f.taperOu(ctx, vers, t)
}

// --- Côté pair : requêtes signées venues d'un autre KVM ---
//
// En net/http pur (le routeur le monte avec gin.WrapH sous
// /api/rigel-fleet/), pour que les tests fassent tourner deux KVM réels.

func erreurFlotte(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	_, _ = w.Write(b)
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	b, _ := json.Marshal(v)
	_, _ = w.Write(b)
}

// ipClient : adresse d'où vient la requête (sans port).
func ipClient(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// ServeHTTP : /api/rigel-fleet/{info,screen,type,keys,macro,read,join},
// toutes signées.
func (f *Flotte) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	corps, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		erreurFlotte(w, 400, err)
		return
	}
	if err := f.Verifier(r.Method, r.URL.Path, r.Header.Get("X-Rigel-Time"), r.Header.Get("X-Rigel-Signature"), corps); err != nil {
		erreurFlotte(w, 401, err)
		return
	}
	ctx := r.Context()
	switch r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/rigel-fleet") {
	case "GET /info":
		info := InfoPair{Nom: f.Etat().Nom}
		if f.Version != nil {
			info.Version = f.Version()
		}
		if f.Ordi != nil {
			info.Ordi = f.Ordi()
		}
		if f.Signal != nil {
			info.Signal = f.Signal()
		}
		jsonOK(w, info)
	case "GET /screen":
		if f.Pont.Capture == nil {
			erreurFlotte(w, 503, errors.New("no capture"))
			return
		}
		j, err := f.Pont.Capture(ctx)
		if err != nil {
			erreurFlotte(w, 503, err)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(j)
	case "POST /type":
		var q struct {
			Texte string `json:"text"`
		}
		if json.Unmarshal(corps, &q) != nil || q.Texte == "" || len(q.Texte) > 4000 {
			erreurFlotte(w, 400, errors.New("text from 1 to 4000 bytes"))
			return
		}
		if err := f.taperOu(ctx, "local", q.Texte); err != nil {
			erreurFlotte(w, 503, err)
			return
		}
		jsonOK(w, map[string]bool{"typed": true})
	case "POST /keys":
		var q struct {
			Touches []string `json:"keys"`
		}
		if json.Unmarshal(corps, &q) != nil || len(q.Touches) == 0 || len(q.Touches) > 8 || f.Pont.Touches == nil {
			erreurFlotte(w, 400, errors.New("1 to 8 keys"))
			return
		}
		if err := f.Pont.Touches(q.Touches); err != nil {
			erreurFlotte(w, 503, err)
			return
		}
		jsonOK(w, map[string]bool{"pressed": true})
	case "POST /macro":
		var q struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(corps, &q) != nil || f.JouerMacro == nil {
			erreurFlotte(w, 400, errors.New("macro id"))
			return
		}
		if err := f.JouerMacro(ctx, q.ID); err != nil {
			erreurFlotte(w, 404, err)
			return
		}
		jsonOK(w, map[string]bool{"played": true})
	case "POST /read":
		var z Zone
		if json.Unmarshal(corps, &z) != nil {
			erreurFlotte(w, 400, errors.New("zone"))
			return
		}
		res, err := f.Pont.LireZone(ctx, z)
		if err != nil {
			erreurFlotte(w, 503, err)
			return
		}
		jsonOK(w, map[string]string{"text": res.Texte})
	case "POST /join":
		// Le KVM qui vient de nous ajouter demande à être ajouté à son tour ;
		// son adresse est celle d'où vient la requête.
		var q struct {
			Nom  string `json:"name"`
			Port int    `json:"port"`
		}
		if json.Unmarshal(corps, &q) != nil || q.Port <= 0 || q.Port > 65535 {
			erreurFlotte(w, 400, errors.New("name and port"))
			return
		}
		a := net.JoinHostPort(ipClient(r), strconv.Itoa(q.Port))
		go func() {
			c, annuler := context.WithTimeout(context.Background(), 2*DelaiPair)
			defer annuler()
			_, _ = f.Ajouter(c, a)
		}()
		jsonOK(w, map[string]bool{"joined": true})
	default:
		erreurFlotte(w, 404, errors.New("unknown fleet request"))
	}
}

// Routes : pour la page web (jeton de session).
func (f *Flotte) Routes(api gin.IRoutes) {
	ok := func(c *gin.Context, v any) {
		var rsp proto.Response
		rsp.OkRspWithData(c, v)
	}
	ko := func(c *gin.Context, err error) {
		var rsp proto.Response
		rsp.ErrRsp(c, -2, err.Error())
	}
	api.GET("/fleet", func(c *gin.Context) {
		if c.Query("refresh") == "1" {
			ok(c, f.Rafraichir(c.Request.Context()))
			return
		}
		ok(c, f.Etat())
	})
	api.GET("/fleet/key", func(c *gin.Context) {
		// Montrée seulement à la demande, pour la recopier sur un autre KVM.
		f.mu.Lock()
		k := f.reglages.Cle
		f.mu.Unlock()
		ok(c, map[string]string{"key": k})
	})
	api.POST("/fleet/key", func(c *gin.Context) {
		var r struct {
			Generer bool   `json:"generate"`
			Cle     string `json:"key"`
			Nom     string `json:"name"`
		}
		if c.ShouldBindJSON(&r) != nil {
			ko(c, errors.New("invalid arguments"))
			return
		}
		if r.Nom != "" {
			f.RegleNom(r.Nom)
		}
		if r.Generer {
			f.NouvelleCle()
		} else if r.Cle != "" {
			if err := f.RegleCle(r.Cle); err != nil {
				ko(c, err)
				return
			}
		}
		ok(c, f.Etat())
	})
	api.POST("/fleet/peers", func(c *gin.Context) {
		var r struct {
			Adresse string `json:"address"`
		}
		if c.ShouldBindJSON(&r) != nil {
			ko(c, errors.New("invalid arguments"))
			return
		}
		if _, err := f.Ajouter(c.Request.Context(), r.Adresse); err != nil {
			ko(c, err)
			return
		}
		ok(c, f.Etat())
	})
	api.DELETE("/fleet/peers/:id", func(c *gin.Context) {
		f.Retirer(c.Param("id"))
		ok(c, f.Etat())
	})
	api.GET("/fleet/peers/:id/screen", func(c *gin.Context) {
		j, err := f.EcranPair(c.Request.Context(), c.Param("id"))
		if err != nil {
			ko(c, err)
			return
		}
		c.Data(200, "image/jpeg", j)
	})
	api.POST("/fleet/peers/:id/type", func(c *gin.Context) {
		var r struct {
			Texte string `json:"text"`
		}
		if c.ShouldBindJSON(&r) != nil {
			ko(c, errors.New("invalid arguments"))
			return
		}
		if err := f.TaperPair(c.Request.Context(), c.Param("id"), r.Texte); err != nil {
			ko(c, err)
			return
		}
		ok(c, map[string]bool{"typed": true})
	})
	api.POST("/fleet/peers/:id/keys", func(c *gin.Context) {
		var r struct {
			Touches []string `json:"keys"`
		}
		if c.ShouldBindJSON(&r) != nil {
			ko(c, errors.New("invalid arguments"))
			return
		}
		if err := f.TouchesPair(c.Request.Context(), c.Param("id"), r.Touches); err != nil {
			ko(c, err)
			return
		}
		ok(c, map[string]bool{"pressed": true})
	})
	api.POST("/fleet/transfer", func(c *gin.Context) {
		var r struct {
			De   string `json:"from"`
			Zone Zone   `json:"zone"`
			Vers string `json:"to"`
		}
		if c.ShouldBindJSON(&r) != nil {
			ko(c, errors.New("invalid arguments"))
			return
		}
		t, err := f.Transferer(c.Request.Context(), r.De, r.Zone, r.Vers)
		if err != nil {
			ko(c, err)
			return
		}
		ok(c, map[string]string{"text": t})
	})
}

func (f *Flotte) OutilsIA() []OutilNatif {
	sansArgs := json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)
	return []OutilNatif{
		{
			Nom:         "fleet_list",
			Description: "List the other Rigel KVMs of this fleet: id, name, the computer each one is plugged into, and whether it answers. Use the id with the other fleet_ tools.",
			Schema:      sansArgs,
			Appel: func(ctx context.Context, _ json.RawMessage) (json.RawMessage, error) {
				return json.Marshal(f.Rafraichir(ctx))
			},
		},
		{
			Nom:         "fleet_screenshot",
			Description: "Screenshot of the computer plugged into another KVM of the fleet, as a base64 JPEG.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"peer":{"type":"string"}},"required":["peer"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct{ Peer string }
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				j, err := f.EcranPair(ctx, p.Peer)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]string{"mime": "image/jpeg", "data": base64.StdEncoding.EncodeToString(j)})
			},
		},
		{
			Nom:         "fleet_type",
			Description: "Type text, or press a keyboard shortcut (keys), on the computer plugged into another KVM of the fleet.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"peer":{"type":"string"},"text":{"type":"string","maxLength":4000},"keys":{"type":"array","items":{"type":"string"},"maxItems":8}},"required":["peer"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct {
					Peer, Text string
					Keys       []string
				}
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				if len(p.Keys) > 0 {
					if err := f.TouchesPair(ctx, p.Peer, p.Keys); err != nil {
						return nil, err
					}
				}
				if p.Text != "" {
					if err := f.TaperPair(ctx, p.Peer, p.Text); err != nil {
						return nil, err
					}
				}
				return json.Marshal(map[string]bool{"done": true})
			},
		},
		{
			Nom:         "fleet_read_text",
			Description: "Read the text in an area (fractions 0 to 1) of the screen of another KVM of the fleet, or of this one with peer \"local\".",
			Schema:      json.RawMessage(`{"type":"object","properties":{"peer":{"type":"string"},"x":{"type":"number"},"y":{"type":"number"},"w":{"type":"number"},"h":{"type":"number"}},"required":["peer"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct {
					Peer       string
					X, Y, W, H float64
				}
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				z := Zone{X: p.X, Y: p.Y, L: p.W, H: p.H}
				if z.Vide() {
					z = Zone{L: 1, H: 1}
				}
				t, err := f.lireOu(ctx, p.Peer, z)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]string{"text": t})
			},
		},
		{
			Nom:         "fleet_run_macro",
			Description: "Play a saved macro of another KVM of the fleet on its computer.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"peer":{"type":"string"},"id":{"type":"string"}},"required":["peer","id"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var p struct{ Peer, ID string }
				if err := json.Unmarshal(args, &p); err != nil {
					return nil, err
				}
				if err := f.JouerMacroPair(ctx, p.Peer, p.ID); err != nil {
					return nil, err
				}
				return json.Marshal(map[string]bool{"played": true})
			},
		},
	}
}

// NomOrdinateur : ordinateur branché en USB, comme la ligne du diagnostic ;
// vide quand aucun n'est vu.
func NomOrdinateur() string {
	v := verifOrdinateur()
	if !v.OK {
		return ""
	}
	return v.Detail
}
