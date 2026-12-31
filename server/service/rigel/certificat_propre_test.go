package rigel

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

const ownName = "kvm.example.com"

// testCA stands for a public certificate authority with one intermediate.
type testCA struct {
	root, inter *x509.Certificate
	key         crypto.Signer
}

func newTestCA(t *testing.T) *testCA {
	t.Helper()
	create := func(name string, parent *x509.Certificate, parentKey crypto.Signer) (*x509.Certificate, crypto.Signer) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		model := &x509.Certificate{
			SerialNumber:          numeroSerie(),
			Subject:               pkix.Name{CommonName: name},
			NotBefore:             time.Now().Add(-10 * 365 * 24 * time.Hour),
			NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
			IsCA:                  true,
			BasicConstraintsValid: true,
			KeyUsage:              x509.KeyUsageCertSign,
		}
		if parent == nil {
			parent, parentKey = model, key
		}
		der, err := x509.CreateCertificate(rand.Reader, model, parent, key.Public(), parentKey)
		if err != nil {
			t.Fatal(err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		return cert, key
	}
	root, rootKey := create("Test Root", nil, nil)
	inter, interKey := create("Test Intermediate", root, rootKey)
	return &testCA{root: root, inter: inter, key: interKey}
}

func (ca *testCA) pool() *x509.CertPool {
	p := x509.NewCertPool()
	p.AddCert(ca.root)
	return p
}

type leafOptions struct {
	key        crypto.Signer
	names      []string
	from, to   time.Time
	usage      []x509.ExtKeyUsage
	noInter    bool
	commonName string
}

// issue returns the chain and the key as PEM.
func (ca *testCA) issue(t *testing.T, o leafOptions) (string, string) {
	t.Helper()
	if o.key == nil {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		o.key = key
	}
	if o.from.IsZero() {
		o.from = time.Now().Add(-time.Hour)
	}
	if o.to.IsZero() {
		o.to = time.Now().Add(90 * 24 * time.Hour)
	}
	if o.usage == nil {
		o.usage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: numeroSerie(),
		Subject:      pkix.Name{CommonName: o.commonName},
		NotBefore:    o.from,
		NotAfter:     o.to,
		DNSNames:     o.names,
		ExtKeyUsage:  o.usage,
	}, ca.inter, o.key.Public(), ca.key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(o.key)
	if err != nil {
		t.Fatal(err)
	}
	chain := string(pemBloc("CERTIFICATE", der))
	if !o.noInter {
		chain += string(pemBloc("CERTIFICATE", ca.inter.Raw))
	}
	return chain, string(pemBloc("PRIVATE KEY", keyDER))
}

func newOwnCertificate(t *testing.T, ca *testCA) *CertificatPropre {
	t.Helper()
	d := t.TempDir()
	return &CertificatPropre{
		Fichier:    filepath.Join(d, "rigel_own.crt"),
		Cle:        filepath.Join(d, "rigel_own.key"),
		Maintenant: time.Now,
		Racines:    ca.pool(),
		Journal:    filepath.Join(d, "journal"),
	}
}

func served(t *testing.T, address, name string) *x509.Certificate {
	t.Helper()
	conn, err := tls.Dial("tcp", address, &tls.Config{ServerName: name, InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	return conn.ConnectionState().PeerCertificates[0]
}

// The point of the whole file: the own certificate only for its names, Rigel's
// for everything else, over real connections.
func TestOwnCertificateOnlyForItsNames(t *testing.T) {
	ca := newTestCA(t)
	c, _ := certificatsDeTest(t, "192.168.8.114")
	c.Propre = newOwnCertificate(t, ca)
	if _, err := c.Preparer(); err != nil {
		t.Fatal(err)
	}
	listener, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{GetCertificate: c.Certificat})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				_ = conn.(*tls.Conn).Handshake()
				_ = conn.Close()
			}()
		}
	}()
	address := listener.Addr().String()
	rigel := feuille(t, c)
	if got := served(t, address, ownName); !got.Equal(rigel) {
		t.Fatal("without an own certificate, Rigel's must be served")
	}

	chain, key := ca.issue(t, leafOptions{names: []string{ownName, "*.kvm.example.com"}})
	if err := c.Propre.Installer([]byte(chain), []byte(key)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{ownName, "KVM.Example.com", "office.kvm.example.com"} {
		if got := served(t, address, name); got.Issuer.CommonName != "Test Intermediate" {
			t.Errorf("%s: served %q", name, got.Subject)
		}
	}
	// "192.168.8.114" as a server name sends no SNI, like a browser does.
	for _, name := range []string{"", "192.168.8.114", "kvm-8fbf.local", "example.com", "a.b.kvm.example.com"} {
		if got := served(t, address, name); !got.Equal(rigel) {
			t.Errorf("%q: served %q instead of Rigel's certificate", name, got.Subject)
		}
	}
	if !feuille(t, c).Equal(rigel) {
		t.Error("server.crt changed: the pairing QR code shows its fingerprint")
	}

	// Verified the way a browser does, with the chain the server sends.
	conn, err := tls.Dial("tcp", address, &tls.Config{ServerName: ownName, RootCAs: ca.pool()})
	if err != nil {
		t.Fatalf("verified connection: %v", err)
	}
	conn.Close()

	if err := c.Propre.Retirer(); err != nil {
		t.Fatal(err)
	}
	if got := served(t, address, ownName); !got.Equal(rigel) {
		t.Error("after removal, Rigel's certificate must be served")
	}
}

func TestOwnCertificateKeyTypes(t *testing.T) {
	ca := newTestCA(t)
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	_, edKey, _ := ed25519.GenerateKey(rand.Reader)
	for name, key := range map[string]crypto.Signer{"RSA": rsaKey, "ECDSA": ecKey, "Ed25519": edKey} {
		chain, pkcs8 := ca.issue(t, leafOptions{names: []string{ownName}, key: key})
		forms := []string{pkcs8}
		switch k := key.(type) {
		case *rsa.PrivateKey:
			forms = append(forms, string(pemBloc("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(k))))
		case *ecdsa.PrivateKey:
			der, _ := x509.MarshalECPrivateKey(k)
			// openssl ecparam writes the parameters before the key.
			forms = append(forms, string(pemBloc("EC PARAMETERS", []byte{5, 0}))+string(pemBloc("EC PRIVATE KEY", der)))
		}
		for i, form := range forms {
			p := newOwnCertificate(t, ca)
			if err := p.Installer([]byte(chain), []byte(form)); err != nil {
				t.Errorf("%s, form %d: %v", name, i, err)
				continue
			}
			// What was written must load again after a restart.
			again := &CertificatPropre{Fichier: p.Fichier, Cle: p.Cle, Maintenant: time.Now, Racines: ca.pool(), Journal: p.Journal}
			again.Relire()
			if again.Pour(ownName) == nil {
				t.Errorf("%s, form %d: not served after a restart: %s", name, i, again.Etat().Erreur)
			}
		}
	}
}

func TestOwnCertificateFileModes(t *testing.T) {
	ca := newTestCA(t)
	p := newOwnCertificate(t, ca)
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	if err := p.Installer([]byte(chain), []byte(key)); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(p.Cle)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("key file: %v, %v", info.Mode(), err)
	}
	if b, _ := os.ReadFile(p.Fichier); strings.Contains(string(b), "PRIVATE") {
		t.Error("a key was written to the certificate file, which everyone may read")
	}
}

// One file with everything in it (as some tools write it) may be chosen twice.
func TestOwnCertificateCombinedFile(t *testing.T) {
	ca := newTestCA(t)
	p := newOwnCertificate(t, ca)
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	all := []byte("some text\n" + key + chain)
	if err := p.Installer(all, all); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p.Fichier); strings.Contains(string(b), "PRIVATE") {
		t.Error("the key ended up in the certificate file")
	}
}

func TestOwnCertificateRefused(t *testing.T) {
	ca := newTestCA(t)
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	_, otherKey := ca.issue(t, leafOptions{names: []string{ownName}})
	noName, noNameKey := ca.issue(t, leafOptions{commonName: ownName})
	expired, expiredKey := ca.issue(t, leafOptions{names: []string{ownName}, from: time.Now().Add(-48 * time.Hour), to: time.Now().Add(-time.Hour)})
	client, clientKey := ca.issue(t, leafOptions{names: []string{ownName}, usage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}})
	encrypted := string(pemBloc("ENCRYPTED PRIVATE KEY", []byte("x")))
	legacy := "-----BEGIN RSA PRIVATE KEY-----\nProc-Type: 4,ENCRYPTED\nDEK-Info: AES-128-CBC,00\n\nAAAA\n-----END RSA PRIVATE KEY-----\n"

	for name, cas := range map[string]struct{ chain, key, want string }{
		"nothing":           {"", "", "no certificate"},
		"text":              {"hello", key, "no certificate"},
		"no key":            {chain, "hello", "no private key"},
		"another key":       {chain, otherKey, "does not match"},
		"passphrase":        {chain, encrypted, "passphrase"},
		"legacy passphrase": {chain, legacy, "passphrase"},
		"no DNS name":       {noName, noNameKey, "no DNS name"},
		"expired":           {expired, expiredKey, "expired"},
		"client only":       {client, clientKey, "server"},
		"too large":         {strings.Repeat("x", tailleMaxPEM+1), key, "too large"},
	} {
		p := newOwnCertificate(t, ca)
		if err := p.Installer([]byte(chain), []byte(key)); err != nil {
			t.Fatal(err)
		}
		before := p.Pour(ownName)
		err := p.Installer([]byte(cas.chain), []byte(cas.key))
		if err == nil || !strings.Contains(err.Error(), cas.want) {
			t.Errorf("%s: got %v, want %q", name, err, cas.want)
		}
		p.Relire()
		if p.Pour(ownName) != before || p.Etat().Erreur != "" {
			t.Errorf("%s: the certificate in place was touched", name)
		}
	}
}

// A push job, scp or acme.sh replaces the files; nothing is restarted.
func TestOwnCertificateFilesReplaced(t *testing.T) {
	ca := newTestCA(t)
	p := newOwnCertificate(t, ca)
	p.Relire()
	if p.Pour(ownName) != nil || p.Etat().Erreur != "" {
		t.Fatal("no files: no certificate and no error")
	}
	write := func(path, content string) {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		p.Relire()
	}
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	write(p.Fichier, chain)
	if p.Pour(ownName) != nil || p.Etat().Erreur == "" {
		t.Fatal("a certificate without a key must be reported")
	}
	write(p.Cle, key)
	first := p.Pour(ownName)
	if first == nil || p.Etat().Erreur != "" {
		t.Fatalf("not served: %s", p.Etat().Erreur)
	}
	p.Relire()
	if p.Pour(ownName) != first {
		t.Error("unchanged files were loaded again")
	}

	// In the middle of a copy the old pair stays in use.
	newChain, newKey := ca.issue(t, leafOptions{names: []string{ownName}})
	write(p.Fichier, newChain[:200])
	if p.Pour(ownName) != first || p.Etat().Erreur == "" {
		t.Error("half a file must not end the service")
	}
	write(p.Fichier, newChain)
	if p.Pour(ownName) != first {
		t.Error("new certificate with the old key must not be served")
	}
	write(p.Cle, newKey)
	second := p.Pour(ownName)
	if second == nil || second == first || p.Etat().Erreur != "" {
		t.Fatalf("the new pair is not served: %s", p.Etat().Erreur)
	}

	os.Remove(p.Fichier)
	os.Remove(p.Cle)
	p.Relire()
	if p.Pour(ownName) != nil || p.Etat().Actif || p.Etat().Erreur != "" {
		t.Error("files gone: back to Rigel's certificate, without an error")
	}
}

// Without a clock battery the KVM may start in the past: the dates must not
// decide what is served.
func TestOwnCertificateServedWhateverTheClockSays(t *testing.T) {
	ca := newTestCA(t)
	p := newOwnCertificate(t, ca)
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	if err := p.Installer([]byte(chain), []byte(key)); err != nil {
		t.Fatal(err)
	}
	for _, now := range []time.Time{time.Unix(0, 0), time.Now().Add(400 * 24 * time.Hour)} {
		q := &CertificatPropre{Fichier: p.Fichier, Cle: p.Cle, Racines: ca.pool(), Journal: p.Journal,
			Maintenant: func() time.Time { return now }}
		q.Relire()
		if q.Pour(ownName) == nil {
			t.Errorf("%s: not served", now)
		}
		if !q.Etat().Reconnu {
			t.Errorf("%s: a complete public chain was not recognised", now)
		}
	}
	// A wrong clock must not refuse a certificate that is not valid yet either.
	early := newOwnCertificate(t, ca)
	early.Maintenant = func() time.Time { return time.Unix(0, 0) }
	if err := early.Installer([]byte(chain), []byte(key)); err != nil {
		t.Errorf("upload before the clock is set: %v", err)
	}
}

func TestOwnCertificateMissingIntermediateIsReported(t *testing.T) {
	ca := newTestCA(t)
	p := newOwnCertificate(t, ca)
	for _, incomplete := range []bool{false, true} {
		chain, key := ca.issue(t, leafOptions{names: []string{ownName}, noInter: incomplete})
		if err := p.Installer([]byte(chain), []byte(key)); err != nil {
			t.Fatal(err)
		}
		if p.Etat().Reconnu == incomplete {
			t.Errorf("incomplete=%v: trusted=%v", incomplete, p.Etat().Reconnu)
		}
	}
}

// Paths set in server.yaml belong to whoever set them.
func TestOwnCertificateFromConfigIsNeverWritten(t *testing.T) {
	ca := newTestCA(t)
	c, _ := certificatsDeTest(t, "192.168.8.114")
	d := t.TempDir()
	crt, cle := filepath.Join(d, "fullchain.pem"), filepath.Join(d, "privkey.pem")
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	os.WriteFile(crt, []byte(chain), 0o644)
	os.WriteFile(cle, []byte(key), 0o600)

	c.Propre = newOwnCertificate(t, ca)
	c.Propre.Configurer(crt, cle)
	c.Propre.Relire()
	if _, err := c.Preparer(); err != nil {
		t.Fatal(err)
	}
	if c.Propre.Pour(ownName) == nil || !c.Propre.Etat().ParConfig {
		t.Fatalf("not served: %+v", c.Propre.Etat())
	}
	if err := c.Propre.Installer([]byte(chain), []byte(key)); !errors.Is(err, errCertificatConfig) {
		t.Errorf("install: %v", err)
	}
	if err := c.Propre.Retirer(); !errors.Is(err, errCertificatConfig) {
		t.Errorf("remove: %v", err)
	}
	if b, _ := os.ReadFile(crt); string(b) != chain {
		t.Error("the certificate named in server.yaml was changed")
	}
	if b, _ := os.ReadFile(cle); string(b) != key {
		t.Error("the key named in server.yaml was changed")
	}
}

func TestOwnCertificateDefaultPathsAreRigels(t *testing.T) {
	for _, paths := range [][2]string{{"/etc/kvm/server.crt", "/etc/kvm/server.key"}, {"", ""}} {
		p := NouveauCertificatPropre()
		p.Configurer(paths[0], paths[1])
		if p.ParConfig || p.Fichier != "/etc/kvm/rigel_own.crt" || p.Cle != "/etc/kvm/rigel_own.key" {
			t.Errorf("%v: %+v", paths, p.Etat())
		}
	}
}

// Up to 0.3.11 Rigel wrote its own certificate to the paths of server.yaml. It
// would no longer be renewed there, so it does not count as the owner's.
func TestOwnCertificateIsNotRigels(t *testing.T) {
	c, _ := certificatsDeTest(t, "192.168.8.114")
	if _, err := c.Preparer(); err != nil {
		t.Fatal(err)
	}
	p := newOwnCertificate(t, newTestCA(t))
	p.AC = c.FichierAC
	p.Configurer(c.FichierServeur, c.CleServe)
	p.Relire()
	if p.Pour("kvm-8fbf.local") != nil || !strings.Contains(p.Etat().Erreur, "Rigel") {
		t.Errorf("%+v", p.Etat())
	}
}

func TestOwnCertificateAlerts(t *testing.T) {
	ca := newTestCA(t)
	start := time.Now().Truncate(time.Second)
	day := 24 * time.Hour
	for _, cas := range []struct {
		life time.Duration
		at   []time.Duration // time left
		want []int           // alerts after each check
	}{
		{90 * day, []time.Duration{15 * day, 14*day - time.Hour, 10 * day, 3*day - time.Hour, day, -time.Hour, -day}, []int{0, 1, 1, 2, 2, 3, 3}},
		// A six day certificate is renewed every few days: no alert at once.
		{6 * day, []time.Duration{5 * day, day, 6 * time.Hour, -time.Hour}, []int{0, 1, 2, 3}},
	} {
		p := newOwnCertificate(t, ca)
		chain, key := ca.issue(t, leafOptions{names: []string{ownName}, from: start, to: start.Add(cas.life)})
		if err := p.Installer([]byte(chain), []byte(key)); err != nil {
			t.Fatal(err)
		}
		d := t.TempDir()
		alerts := &Alertes{Fichier: filepath.Join(d, "alertes.json"), Journal: d, maintenant: time.Now}
		for i, left := range cas.at {
			p.Maintenant = func() time.Time { return start.Add(cas.life - left) }
			p.VerifierEcheance(alerts)
			// A restart of the server must not repeat an alert.
			p.VerifierEcheance(&Alertes{Fichier: alerts.Fichier, Journal: d, maintenant: time.Now})
			if got := len(alerts.Lister()); got != cas.want[i] {
				t.Errorf("life %s, %s left: %d alerts, want %d", cas.life, left, got, cas.want[i])
			}
		}
		if last := alerts.Lister()[0]; last.Niveau != "error" || !strings.Contains(last.Message, ownName) {
			t.Errorf("last alert: %+v", last)
		}
		// Clock not set yet.
		p.Maintenant = func() time.Time { return time.Unix(0, 0) }
		n := len(alerts.Lister())
		p.VerifierEcheance(alerts)
		if len(alerts.Lister()) != n {
			t.Error("alert before the clock is set")
		}
	}
	p := newOwnCertificate(t, ca)
	p.VerifierEcheance(&Alertes{Fichier: filepath.Join(t.TempDir(), "a"), maintenant: time.Now})
}

func TestOwnCertificateAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ca := newTestCA(t)
	p := newOwnCertificate(t, ca)
	r := gin.New()
	confirmed := 0
	RoutesCertificatPropre(r.Group("/api/rigel"), p, func(_ *gin.Context, challenge string) error {
		if challenge != "ok" {
			return errors.New("no")
		}
		confirmed++
		return nil
	})
	call := func(method, path string, secure bool, body any) (int, string) {
		t.Helper()
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, "/api/rigel/certificate/own"+path, strings.NewReader(string(b)))
		req.TLS = nil
		if secure {
			req.TLS = &tls.ConnectionState{}
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var rsp struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &rsp); err != nil {
			t.Fatalf("%s %s: %v: %s", method, path, err, w.Body)
		}
		if strings.Contains(w.Body.String(), "PRIVATE") {
			t.Fatalf("%s %s: the answer holds a key", method, path)
		}
		return rsp.Code, w.Body.String()
	}
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	body := map[string]string{"certificate": chain, "key": key, "challenge": "ok"}

	if code, _ := call(http.MethodPost, "", false, body); code == 0 {
		t.Error("a key sent over plain HTTP was accepted")
	}
	if code, _ := call(http.MethodPost, "", true, map[string]string{"certificate": chain, "key": key}); code != -3 {
		t.Errorf("without confirmation: %d", code)
	}
	if code, _ := call(http.MethodPost, "", true, map[string]string{"certificate": chain, "key": "x", "challenge": "ok"}); code != -1 || confirmed != 0 {
		t.Errorf("bad key: code %d, %d confirmations used", code, confirmed)
	}
	if p.Pour(ownName) != nil {
		t.Fatal("a refused request installed the certificate")
	}
	if code, answer := call(http.MethodPost, "", true, body); code != 0 || !strings.Contains(answer, ownName) {
		t.Fatalf("install: %s", answer)
	}
	if p.Pour(ownName) == nil {
		t.Fatal("not served")
	}
	_, answer := call(http.MethodGet, "", false, nil)
	var state struct {
		Data EtatCertificatPropre `json:"data"`
	}
	_ = json.Unmarshal([]byte(answer), &state)
	if s := state.Data; !s.Actif || !s.Reconnu || s.ParConfig || s.HTTPS || len(s.Noms) != 1 || len(s.Empreinte) != 64 || s.Fin <= s.Debut {
		t.Errorf("state: %+v", s)
	}
	if code, _ := call(http.MethodPost, "/remove", true, map[string]string{}); code != -3 || p.Pour(ownName) == nil {
		t.Errorf("remove without confirmation: %d", code)
	}
	if code, _ := call(http.MethodPost, "/remove", true, map[string]string{"challenge": "ok"}); code != 0 || p.Pour(ownName) != nil {
		t.Errorf("remove: %d", code)
	}
	if _, err := os.Stat(p.Cle); !errors.Is(err, os.ErrNotExist) {
		t.Error("the key is still on the KVM after removal")
	}
}

// The settings backup is a file people pass around.
func TestOwnCertificateNotInBackup(t *testing.T) {
	s := newDeviceSandbox(t)
	ca := newTestCA(t)
	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	os.WriteFile(filepath.Join(s.etc, "kvm", "rigel_own.crt"), []byte(chain), 0o644)
	os.WriteFile(filepath.Join(s.etc, "kvm", "rigel_own.key"), []byte(key), 0o600)
	b, err := json.Marshal(Exporter())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "PRIVATE KEY") || strings.Contains(string(b), "CERTIFICATE") {
		t.Error("the backup holds the own certificate")
	}
}

// A fleet peer added by its name renews its certificate every few weeks.
func TestFleetAcceptsRenewedPublicCertificate(t *testing.T) {
	ca := newTestCA(t)
	old := racinesPairs
	racinesPairs = ca.pool()
	t.Cleanup(func() { racinesPairs = old })

	chain, key := ca.issue(t, leafOptions{names: []string{ownName}})
	pair, err := tls.X509KeyPair([]byte(chain), []byte(key))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
	srv.StartTLS()
	defer srv.Close()
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())

	get := func(pin, host string) error {
		client := clientEpingle(pin)
		client.Transport.(*http.Transport).DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		}
		rsp, err := client.Get("https://" + net.JoinHostPort(host, port))
		if err == nil {
			rsp.Body.Close()
		}
		return err
	}
	pin := empreinteCle(string(pair.Certificate[0])) // SHA-256 in hexadecimal
	other := hex.EncodeToString(make([]byte, 32))
	if err := get("", ownName); err != nil {
		t.Errorf("first contact: %v", err)
	}
	if err := get(pin, "127.0.0.1"); err != nil {
		t.Errorf("pinned certificate: %v", err)
	}
	if err := get(other, ownName); err != nil {
		t.Errorf("renewed certificate of the same name: %v", err)
	}
	if err := get(other, "other.example.com"); err == nil {
		t.Error("a certificate for another name was accepted")
	}
	if err := get(other, "127.0.0.1"); err == nil {
		t.Error("an address is only as good as its pin")
	}
	racinesPairs = newTestCA(t).pool()
	if err := get(other, ownName); err == nil {
		t.Error("a certificate of an unknown authority was accepted")
	}
}
