package rigel

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// certificatsDeTest : un dossier temporaire avec le certificat que crée le
// script de Sipeed (auto signé, CN=localhost, RSA 2048, sans nom ni adresse).
func certificatsDeTest(t *testing.T, ips ...string) (*Certificats, *time.Time) {
	t.Helper()
	dossier := t.TempDir()
	cle, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	modele := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(3650 * 24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, modele, modele, &cle.PublicKey, cle)
	if err != nil {
		t.Fatal(err)
	}
	c := &Certificats{
		FichierAC:      filepath.Join(dossier, "rigel_ca.crt"),
		CleAC:          filepath.Join(dossier, "rigel_ca.key"),
		FichierServeur: filepath.Join(dossier, "server.crt"),
		CleServe:       filepath.Join(dossier, "server.key"),
		Hote:           func() string { return "kvm-8fbf" },
		Journal:        filepath.Join(dossier, "journal"),
	}
	_ = os.WriteFile(c.FichierServeur, pemBloc("CERTIFICATE", der), 0o644)
	_ = os.WriteFile(c.CleServe, pemBloc("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(cle)), 0o600)
	maintenant := time.Now()
	c.Maintenant = func() time.Time { return maintenant }
	adresses := ips
	c.Adresses = func() []net.IP {
		var r []net.IP
		for _, a := range adresses {
			r = append(r, net.ParseIP(a))
		}
		return r
	}
	return c, &maintenant
}

func reserve(t *testing.T, c *Certificats) *x509.CertPool {
	t.Helper()
	b, _, err := c.AutoritePEM()
	if err != nil {
		t.Fatal(err)
	}
	p := x509.NewCertPool()
	if !p.AppendCertsFromPEM(b) {
		t.Fatal("CA not parsed")
	}
	return p
}

func feuille(t *testing.T, c *Certificats) *x509.Certificate {
	t.Helper()
	b, err := os.ReadFile(c.FichierServeur)
	if err != nil {
		t.Fatal(err)
	}
	bloc, _ := pem.Decode(b)
	cert, err := x509.ParseCertificate(bloc.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func TestCertificatRemplaceCeluiDeSipeedEtGardeLaCle(t *testing.T) {
	c, _ := certificatsDeTest(t, "192.168.8.114", "127.0.0.1", "100.101.102.103", "8.8.8.8", "fe80::1")
	avant, _ := os.ReadFile(c.CleServe)
	change, err := c.Preparer()
	if err != nil || !change {
		t.Fatalf("Preparer = %v, %v", change, err)
	}
	apres, _ := os.ReadFile(c.CleServe)
	if string(avant) != string(apres) {
		t.Fatal("la clé RSA de Sipeed doit être gardée")
	}
	cert := feuille(t, c)
	pool := reserve(t, c)
	for _, nom := range []string{"kvm-8fbf.local", "192.168.8.114", "127.0.0.1", "100.101.102.103", "fe80::1"} {
		if _, err := cert.Verify(x509.VerifyOptions{DNSName: nom, Roots: pool}); err != nil {
			t.Errorf("%s refusé : %v", nom, err)
		}
	}
	// Adresse publique : jamais dans le certificat (l'AC n'a pas le droit).
	if cert.VerifyHostname("8.8.8.8") == nil {
		t.Error("8.8.8.8 ne doit pas être dans le certificat")
	}
	if d := cert.NotAfter.Sub(cert.NotBefore); d > 398*24*time.Hour {
		t.Errorf("durée %v au delà de 398 jours", d)
	}
	// Le serveur TLS charge la paire.
	if _, err := c.Certificat(&tls.ClientHelloInfo{}); err != nil {
		t.Fatal(err)
	}
	// Le script de Sipeed garde une clé RSA (« openssl rsa -check »).
	if k, _ := chargerCle(c.CleServe); k == nil {
		t.Fatal("clé illisible")
	} else if _, ok := k.(*rsa.PrivateKey); !ok {
		t.Fatal("la clé doit rester RSA")
	}
}

func TestCertificatStableTantQueRienNeChange(t *testing.T) {
	c, _ := certificatsDeTest(t, "192.168.8.114")
	if _, err := c.Preparer(); err != nil {
		t.Fatal(err)
	}
	premier, _ := os.ReadFile(c.FichierServeur)
	appels := 0
	c.ApresChangement = func() { appels++ }
	change, err := c.Preparer()
	if err != nil || change || appels != 0 {
		t.Fatalf("second Preparer = %v, %v, %d appels", change, err, appels)
	}
	second, _ := os.ReadFile(c.FichierServeur)
	if string(premier) != string(second) {
		t.Fatal("le certificat ne doit pas changer")
	}
	// Une AC créée une seule fois.
	ac1, _ := os.ReadFile(c.FichierAC)
	c.Preparer()
	ac2, _ := os.ReadFile(c.FichierAC)
	if string(ac1) != string(ac2) {
		t.Fatal("l'AC ne doit pas être recréée")
	}
}

func TestCertificatRefaitQuandLAdresseChange(t *testing.T) {
	c, _ := certificatsDeTest(t, "192.168.8.114")
	c.Preparer()
	c.Adresses = func() []net.IP { return []net.IP{net.ParseIP("10.0.0.7")} }
	appels := 0
	c.ApresChangement = func() { appels++ }
	change, err := c.Preparer()
	if err != nil || !change || appels != 1 {
		t.Fatalf("Preparer = %v, %v, %d appels", change, err, appels)
	}
	if _, err := feuille(t, c).Verify(x509.VerifyOptions{DNSName: "10.0.0.7", Roots: reserve(t, c)}); err != nil {
		t.Fatal(err)
	}
	served, _ := c.Certificat(nil)
	sert, _ := x509.ParseCertificate(served.Certificate[0])
	if sert.VerifyHostname("10.0.0.7") != nil {
		t.Fatal("le serveur doit servir le nouveau certificat sans redémarrer")
	}
	// L'adresse disparaît : on garde le certificat (moins de changements
	// d'empreinte pour KVM Remote).
	c.Adresses = func() []net.IP { return nil }
	if change, _ := c.Preparer(); change {
		t.Fatal("une adresse disparue ne doit pas refaire le certificat")
	}
}

func TestCertificatRenouveleAvantLaFin(t *testing.T) {
	c, maintenant := certificatsDeTest(t, "192.168.8.114")
	c.Preparer()
	// 368 jours plus tard : il reste 29 jours sur 397, moins que 30.
	*maintenant = maintenant.Add(368 * 24 * time.Hour)
	if change, err := c.Preparer(); err != nil || !change {
		t.Fatalf("Preparer = %v, %v", change, err)
	}
}

// L'AC ne vaut que pour .local et les adresses privées : un certificat pour
// un vrai site qu'elle signerait est refusé par le vérificateur.
func TestAutoriteBrideeAuxNomsLocaux(t *testing.T) {
	c, _ := certificatsDeTest(t, "192.168.8.114")
	c.Preparer()
	ac, cleAC, err := chargerPaire(c.FichierAC, c.CleAC)
	if err != nil {
		t.Fatal(err)
	}
	cle, _ := rsa.GenerateKey(rand.Reader, 2048)
	for _, cas := range []struct {
		dns []string
		ips []net.IP
	}{
		{dns: []string{"www.apple.com"}},
		{dns: []string{"kvm-8fbf.local", "github.com"}},
		{ips: []net.IP{net.ParseIP("17.253.144.10")}},
	} {
		modele := &x509.Certificate{
			SerialNumber: big.NewInt(2),
			NotBefore:    time.Now().Add(-time.Hour),
			NotAfter:     time.Now().Add(24 * time.Hour),
			ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
			DNSNames:     cas.dns,
			IPAddresses:  cas.ips,
		}
		der, err := x509.CreateCertificate(rand.Reader, modele, ac, &cle.PublicKey, cleAC)
		if err != nil {
			t.Fatal(err)
		}
		faux, _ := x509.ParseCertificate(der)
		nom := "17.253.144.10"
		if len(cas.dns) > 0 {
			nom = cas.dns[len(cas.dns)-1]
		}
		if _, err := faux.Verify(x509.VerifyOptions{DNSName: nom, Roots: reserve(t, c)}); err == nil {
			t.Errorf("%v %v accepté alors que l'AC est bridée", cas.dns, cas.ips)
		}
	}
	if !ac.PermittedDNSDomainsCritical {
		t.Error("contraintes de noms non critiques")
	}
}
