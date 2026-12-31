package rigel

// The owner's own HTTPS certificate, next to Rigel's (certificat.go).
//
// Rigel's authority may only certify .local names and private addresses. Under
// any other name (a DNS name, the KVM's name in a VPN) browsers warn and MCP
// clients refuse to connect. A certificate for that name, from a public or a
// private authority, can be installed in the web interface or copied to the
// KVM as two files.
//
// It is served only to clients that ask for a name it contains (SNI). An
// address and every other name keep Rigel's certificate, because the pairing
// QR code and the fleet recognise the KVM by the fingerprint of that one.
//
// The dates never decide what is served: without a clock battery the KVM may
// start in the past. They are shown, and alerts tell when to renew.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

const (
	// A chain with an RSA 4096 leaf takes about 8 KB.
	tailleMaxPEM = 64 << 10

	attenteEcheance = 10 * time.Minute // for the clock to be set after a start
	periodeEcheance = time.Hour
)

var (
	errCertificatConfig = errors.New("this certificate is set in server.yaml, change it there")
	errCertificatHTTPS  = errors.New("open the KVM over HTTPS: the private key would be sent unencrypted")
)

// CertificatPropre reads, checks and serves the owner's certificate.
type CertificatPropre struct {
	Fichier, Cle string         // chain (leaf first) and key, PEM
	ParConfig    bool           // files named in server.yaml: read, never written
	AC           string         // Rigel's own authority
	Racines      *x509.CertPool // nil: the system's
	Maintenant   func() time.Time
	Journal      string

	ecriture sync.Mutex // one change of the files at a time
	mu       sync.RWMutex
	lu       []byte // what the files held at the last check
	courant  *tls.Certificate
	reconnu  bool
	erreur   string
}

// EtatCertificatPropre is what the web interface shows. It never holds the key.
type EtatCertificatPropre struct {
	Actif     bool     `json:"active"`
	ParConfig bool     `json:"from_config"`
	Fichier   string   `json:"cert_file"`
	Cle       string   `json:"key_file"`
	Noms      []string `json:"names"`
	Emetteur  string   `json:"issuer"`
	Empreinte string   `json:"sha256"`
	Debut     int64    `json:"not_before"`
	Fin       int64    `json:"not_after"`
	Reconnu   bool     `json:"trusted"` // complete chain to a public authority
	Erreur    string   `json:"error"`   // why the files cannot be used
	HTTPS     bool     `json:"https"`   // this request came over HTTPS
}

// CertificatPropreParDefaut is shared by the HTTPS server and the API.
var CertificatPropreParDefaut = NouveauCertificatPropre()

func NouveauCertificatPropre() *CertificatPropre {
	return &CertificatPropre{
		Fichier:    "/etc/kvm/rigel_own.crt",
		Cle:        "/etc/kvm/rigel_own.key",
		AC:         "/etc/kvm/rigel_ca.crt",
		Maintenant: time.Now,
		Journal:    DefaultDir,
	}
}

// Configurer takes the cert paths of server.yaml. The default ones are those of
// Rigel's certificate; any others name a certificate of the owner's.
func (p *CertificatPropre) Configurer(fichier, cle string) {
	d := CertificatsParDefaut()
	if (fichier == "" || fichier == d.FichierServeur) && (cle == "" || cle == d.CleServe) {
		return
	}
	p.Fichier, p.Cle, p.ParConfig = fichier, cle, true
}

// Pour returns the certificate if it is valid for the name a client asks for,
// nil otherwise.
func (p *CertificatPropre) Pour(nom string) *tls.Certificate {
	if nom == "" || net.ParseIP(nom) != nil {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.courant == nil || p.courant.Leaf.VerifyHostname(nom) != nil {
		return nil
	}
	return p.courant
}

// Relire loads the files again if they changed. A pair that cannot be used, for
// example in the middle of a copy, leaves the one being served in place.
func (p *CertificatPropre) Relire() {
	p.ecriture.Lock()
	defer p.ecriture.Unlock()
	p.relire()
}

// relire: p.ecriture held.
func (p *CertificatPropre) relire() {
	chaine, errChaine := lirePEM(p.Fichier)
	cle, errCle := lirePEM(p.Cle)
	absents := errors.Is(errChaine, os.ErrNotExist) && errors.Is(errCle, os.ErrNotExist)
	if absents && !p.ParConfig {
		p.mu.Lock()
		p.lu, p.courant, p.reconnu, p.erreur = nil, nil, false, ""
		p.mu.Unlock()
		return
	}

	err := errors.Join(errChaine, errCle)
	lu := slices.Concat(chaine, []byte{0}, cle)
	if err == nil && p.lu != nil && bytes.Equal(lu, p.lu) {
		return
	}
	var paire *tls.Certificate
	if err == nil {
		paire, err = lirePaire(chaine, cle)
	}
	if err == nil && p.deRigel(paire.Leaf) {
		err = errors.New("this is Rigel's own certificate, written there by an earlier version")
	}
	if err != nil {
		texte := err.Error()
		p.mu.Lock()
		nouveau := p.erreur != texte
		p.lu, p.erreur = nil, texte
		p.mu.Unlock()
		if nouveau {
			NoterJournal(p.Journal, "certificat", "warn", "own certificate not usable: "+texte)
		}
		return
	}

	reconnu := p.verifier(paire, paire.Leaf.DNSNames[0]) == nil
	p.mu.Lock()
	p.lu, p.courant, p.reconnu, p.erreur = lu, paire, reconnu, ""
	p.mu.Unlock()
	NoterJournal(p.Journal, "certificat", "info", fmt.Sprintf("own certificate for %s, valid until %s",
		strings.Join(paire.Leaf.DNSNames, ", "), paire.Leaf.NotAfter.UTC().Format(time.DateOnly)))
}

// Installer checks an uploaded certificate, stores it and serves it at once.
func (p *CertificatPropre) Installer(chaine, cle []byte) error {
	p.ecriture.Lock()
	defer p.ecriture.Unlock()
	if p.ParConfig {
		return errCertificatConfig
	}
	paire, err := p.accepter(chaine, cle)
	if err != nil {
		return err
	}
	der, err := x509.MarshalPKCS8PrivateKey(paire.PrivateKey)
	if err != nil {
		return err
	}
	// Only what was checked is written: the certificate file may be read by
	// everyone, so a key in the uploaded file must not end up in it.
	var propre []byte
	for _, c := range paire.Certificate {
		propre = append(propre, pemBloc("CERTIFICATE", c)...)
	}
	if err := ecrireCertificat(p.Cle, pemBloc("PRIVATE KEY", der), 0o600); err != nil {
		return err
	}
	if err := ecrireCertificat(p.Fichier, propre, 0o644); err != nil {
		return err
	}
	p.relire()
	return nil
}

// accepter checks a certificate before it is installed.
func (p *CertificatPropre) accepter(chaine, cle []byte) (*tls.Certificate, error) {
	paire, err := lirePaire(chaine, cle)
	if err != nil {
		return nil, err
	}
	if p.deRigel(paire.Leaf) {
		return nil, errors.New("this is Rigel's own certificate")
	}
	if fin := paire.Leaf.NotAfter; p.Maintenant().After(fin) {
		return nil, fmt.Errorf("the certificate expired on %s", fin.UTC().Format(time.DateOnly))
	}
	return paire, nil
}

// Retirer deletes the certificate; Rigel's is served again.
func (p *CertificatPropre) Retirer() error {
	p.ecriture.Lock()
	defer p.ecriture.Unlock()
	if p.ParConfig {
		return errCertificatConfig
	}
	// The key first: it is the part that must not stay behind.
	for _, f := range []string{p.Cle, p.Fichier} {
		if err := os.Remove(f); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	p.relire()
	NoterJournal(p.Journal, "certificat", "info", "own certificate removed")
	return nil
}

func (p *CertificatPropre) Etat() EtatCertificatPropre {
	p.mu.RLock()
	defer p.mu.RUnlock()
	e := EtatCertificatPropre{ParConfig: p.ParConfig, Fichier: p.Fichier, Cle: p.Cle, Noms: []string{}, Erreur: p.erreur}
	if p.courant == nil {
		return e
	}
	feuille := p.courant.Leaf
	somme := sha256.Sum256(feuille.Raw)
	e.Actif, e.Reconnu = true, p.reconnu
	e.Noms = append(e.Noms, feuille.DNSNames...)
	e.Emetteur = nomAutorite(feuille)
	e.Empreinte = hex.EncodeToString(somme[:])
	e.Debut, e.Fin = feuille.NotBefore.Unix(), feuille.NotAfter.Unix()
	return e
}

func nomAutorite(c *x509.Certificate) string {
	return strings.TrimSpace(strings.Join(append(slices.Clone(c.Issuer.Organization), c.Issuer.CommonName), " "))
}

// lirePEM reads a file, but never more than a certificate can take.
func lirePEM(chemin string) ([]byte, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, tailleMaxPEM+1))
}

// lirePaire parses a chain and its key and checks everything that does not
// depend on the time.
func lirePaire(chaine, cle []byte) (*tls.Certificate, error) {
	if len(chaine) > tailleMaxPEM || len(cle) > tailleMaxPEM {
		return nil, errors.New("the file is too large for a certificate")
	}
	if !contientBloc(chaine, func(b *pem.Block) bool { return b.Type == "CERTIFICATE" }) {
		return nil, errors.New("no certificate in PEM format found")
	}
	if !contientBloc(cle, blocCle) {
		return nil, errors.New("no private key in PEM format found")
	}
	if contientBloc(cle, func(b *pem.Block) bool {
		return b.Type == "ENCRYPTED PRIVATE KEY" || strings.Contains(b.Headers["Proc-Type"], "ENCRYPTED")
	}) {
		return nil, errors.New("the private key is protected by a passphrase, remove it first")
	}
	paire, err := tls.X509KeyPair(chaine, cle)
	if err != nil {
		if strings.Contains(err.Error(), "does not match") {
			return nil, errors.New("the private key does not match the first certificate in the file")
		}
		return nil, err
	}
	feuille := paire.Leaf
	if len(feuille.DNSNames) == 0 {
		return nil, errors.New("the certificate contains no DNS name")
	}
	if len(feuille.ExtKeyUsage) > 0 &&
		!slices.Contains(feuille.ExtKeyUsage, x509.ExtKeyUsageServerAuth) &&
		!slices.Contains(feuille.ExtKeyUsage, x509.ExtKeyUsageAny) {
		return nil, errors.New("the certificate is not meant for a server")
	}
	return &paire, nil
}

func blocCle(b *pem.Block) bool {
	return b.Type == "PRIVATE KEY" || strings.HasSuffix(b.Type, " PRIVATE KEY")
}

func contientBloc(contenu []byte, voulu func(*pem.Block) bool) bool {
	for {
		var bloc *pem.Block
		if bloc, contenu = pem.Decode(contenu); bloc == nil {
			return false
		}
		if voulu(bloc) {
			return true
		}
	}
}

// deRigel: signed by the authority of this KVM.
func (p *CertificatPropre) deRigel(feuille *x509.Certificate) bool {
	b, err := os.ReadFile(p.AC)
	if err != nil {
		return false
	}
	bloc, _ := pem.Decode(b)
	if bloc == nil {
		return false
	}
	ac, err := x509.ParseCertificate(bloc.Bytes)
	return err == nil && feuille.CheckSignatureFrom(ac) == nil
}

// verifier checks the chain up to a public authority, at a time within the
// certificate's dates: the clock may not be set yet.
func (p *CertificatPropre) verifier(paire *tls.Certificate, nom string) error {
	quand := p.Maintenant()
	if quand.Before(paire.Leaf.NotBefore) {
		quand = paire.Leaf.NotBefore
	}
	if quand.After(paire.Leaf.NotAfter) {
		quand = paire.Leaf.NotAfter
	}
	intermediaires := x509.NewCertPool()
	for _, der := range paire.Certificate[1:] {
		if c, err := x509.ParseCertificate(der); err == nil {
			intermediaires.AddCert(c)
		}
	}
	_, err := paire.Leaf.Verify(x509.VerifyOptions{
		DNSName: strings.Replace(nom, "*", "x", 1), Roots: p.Racines, Intermediates: intermediaires, CurrentTime: quand,
	})
	return err
}

// VerifierEcheance raises an alert before the certificate ends: 14 days and 3
// days, or a quarter and a twelfth of a shorter life, and once it has ended.
func (p *CertificatPropre) VerifierEcheance(alertes *Alertes) {
	p.mu.RLock()
	courant := p.courant
	p.mu.RUnlock()
	if courant == nil {
		return
	}
	feuille := courant.Leaf
	const jour = 24 * time.Hour
	// Before the clock is set, the time left is far too long: no alert.
	duree, reste := feuille.NotAfter.Sub(feuille.NotBefore), feuille.NotAfter.Sub(p.Maintenant())
	fin := feuille.NotAfter.UTC().Format(time.DateOnly)
	quoi := "HTTPS certificate for " + tronquer(feuille.DNSNames[0], 80)
	niveau, message := "warn", ""
	switch {
	case reste <= 0:
		niveau, message = "error", quoi+" expired on "+fin
	case reste < min(3*jour, duree/12):
		message = quoi + " expires very soon, on " + fin
	case reste < min(14*jour, duree/4):
		message = quoi + " expires on " + fin
	default:
		return
	}
	// The list survives a restart, so it also tells what was said already.
	for _, a := range alertes.Lister() {
		if a.Message == message {
			return
		}
	}
	alertes.Lever("app", niveau, message, "HTTPS certificate: "+fin, "certificat")
}

// SurveillerEcheance checks the end of the certificate every hour.
func (p *CertificatPropre) SurveillerEcheance(ctx context.Context, alertes *Alertes) {
	t := time.NewTimer(attenteEcheance)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.VerifierEcheance(alertes)
			t.Reset(periodeEcheance)
		}
	}
}

// RoutesCertificatPropre: state, installation and removal. autoriser checks the
// password or two-factor confirmation of a change; without it all are refused.
func RoutesCertificatPropre(api gin.IRoutes, p *CertificatPropre, autoriser func(c *gin.Context, challenge string) error) {
	repondre := func(c *gin.Context) {
		var rsp proto.Response
		e := p.Etat()
		e.HTTPS = c.Request.TLS != nil
		rsp.OkRspWithData(c, e)
	}
	// changer decodes a request, checks it, asks for the confirmation and only
	// then changes something.
	changer := func(verifier func(demandeCertificat) error, faire func(demandeCertificat) error) gin.HandlerFunc {
		return func(c *gin.Context) {
			var rsp proto.Response
			var d demandeCertificat
			corps := http.MaxBytesReader(c.Writer, c.Request.Body, 3*tailleMaxPEM)
			err := json.NewDecoder(corps).Decode(&d)
			switch {
			case c.Request.TLS == nil:
				err = errCertificatHTTPS
			case p.ParConfig:
				err = errCertificatConfig
			case err != nil:
				err = errors.New("invalid request")
			default:
				err = verifier(d)
			}
			if err != nil {
				rsp.ErrRsp(c, -1, err.Error())
				return
			}
			// Only a request that would be accepted uses up the confirmation.
			if autoriser == nil || autoriser(c, d.Challenge) != nil {
				rsp.ErrRsp(c, -3, "sensitive action verification required")
				return
			}
			if err := faire(d); err != nil {
				NoterJournal(p.Journal, "certificat", "error", "own certificate: "+err.Error())
				rsp.ErrRsp(c, -2, err.Error())
				return
			}
			repondre(c)
		}
	}

	api.GET("/certificate/own", repondre)
	api.POST("/certificate/own", changer(
		func(d demandeCertificat) error {
			_, err := p.accepter([]byte(d.Certificat), []byte(d.Cle))
			return err
		},
		func(d demandeCertificat) error { return p.Installer([]byte(d.Certificat), []byte(d.Cle)) },
	))
	api.POST("/certificate/own/remove", changer(
		func(demandeCertificat) error { return nil },
		func(demandeCertificat) error { return p.Retirer() },
	))
}

type demandeCertificat struct {
	Certificat string `json:"certificate"`
	Cle        string `json:"key"`
	Challenge  string `json:"challenge"`
}
