package rigel

// Certificat HTTPS du boîtier, sans avertissement du navigateur.
//
// Le script de Sipeed (nanokvm.sh) crée un certificat auto signé « CN=localhost »
// sans aucun nom ni adresse : aucun navigateur ne peut lui faire confiance, d'où
// l'avertissement à chaque connexion. Ici, le boîtier crée une fois pour toutes
// sa propre autorité (AC), que la personne installe une seule fois sur son Mac,
// puis signe avec elle un certificat qui porte son nom mDNS (kvm-xxxx.local) et
// ses adresses. Quand une adresse change, ou avant l'expiration, le certificat
// est refait et servi à chaud, sans redémarrer le serveur.
//
// L'AC est bridée par des contraintes de noms : elle ne vaut que pour les noms
// en .local et les adresses privées. Si quelqu'un volait sa clé sur le boîtier,
// il ne pourrait pas s'en servir pour se faire passer pour un vrai site.

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// L'AC vit 10 ans (3650 jours, comme le certificat de Sipeed) : on ne
	// l'installe qu'une fois sur le Mac.
	dureeAC = 3650 * 24 * time.Hour
	// Le certificat du serveur vit 397 jours : sous la limite de 398 jours
	// des navigateurs et des 825 jours d'Apple pour une AC ajoutée à la main.
	dureeServeur = 397 * 24 * time.Hour
	// Refait 30 jours avant la fin, pour ne jamais servir un certificat expiré.
	margeRenouvellement = 30 * 24 * time.Hour
	// Une minute entre deux vérifications des adresses : un changement de
	// Wi-Fi est pris en compte en moins d'une minute.
	periodeCertificat = time.Minute
	// 2048 bits : le script de Sipeed vérifie la clé avec « openssl rsa »,
	// elle doit rester RSA, et 2048 est la taille qu'il crée lui même.
	tailleRSA = 2048
)

// PlagesPermises : adresses que l'AC a le droit de certifier. Réseaux privés
// (RFC 1918), Tailscale et NetBird (100.64.0.0/10), liens locaux, boucle locale, et
// adresses IPv6 locales (fc00::/7, fe80::/10).
var PlagesPermises = mustPlages(
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "100.64.0.0/10",
	"169.254.0.0/16", "127.0.0.0/8", "fc00::/7", "fe80::/10",
)

func mustPlages(cidrs ...string) []*net.IPNet {
	var plages []*net.IPNet
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		plages = append(plages, n)
	}
	return plages
}

func permise(ip net.IP) bool {
	for _, p := range PlagesPermises {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// Certificats prépare et sert le certificat HTTPS.
type Certificats struct {
	FichierAC, CleAC         string          // /etc/kvm/rigel_ca.crt et .key
	FichierServeur, CleServe string          // /etc/kvm/server.crt et .key (ceux de Sipeed)
	Hote                     func() string   // nom mDNS sans « .local »
	Adresses                 func() []net.IP // adresses des interfaces
	Maintenant               func() time.Time
	Journal                  string // dossier du journal de Rigel
	// Appelé après chaque nouveau certificat du serveur (empreinte du QR).
	ApresChangement func()
	// The owner's own certificate, for its names only (certificat_propre.go).
	Propre *CertificatPropre

	mu      sync.RWMutex
	courant *tls.Certificate
}

// CertificatsParDefaut : chemins du boîtier.
func CertificatsParDefaut() *Certificats {
	return &Certificats{
		FichierAC:      "/etc/kvm/rigel_ca.crt",
		CleAC:          "/etc/kvm/rigel_ca.key",
		FichierServeur: "/etc/kvm/server.crt",
		CleServe:       "/etc/kvm/server.key",
		Hote:           hoteSysteme,
		Adresses:       adressesSysteme,
		Maintenant:     time.Now,
		Journal:        DefaultDir,
	}
}

func hoteSysteme() string {
	b, err := os.ReadFile("/etc/hostname")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func adressesSysteme() []net.IP {
	var ips []net.IP
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok {
			ips = append(ips, n.IP)
		}
	}
	return ips
}

// Certificat : pour tls.Config.GetCertificate.
func (c *Certificats) Certificat(client *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if c.Propre != nil && client != nil {
		if propre := c.Propre.Pour(client.ServerName); propre != nil {
			return propre, nil
		}
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.courant == nil {
		return nil, errors.New("no certificate")
	}
	return c.courant, nil
}

// Surveiller : vérifie les adresses et l'expiration chaque minute.
func (c *Certificats) Surveiller(ctx context.Context) {
	t := time.NewTicker(periodeCertificat)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if c.Propre != nil {
				c.Propre.Relire()
			}
			if _, err := c.Preparer(); err != nil {
				NoterJournal(c.Journal, "certificat", "error", err.Error())
			}
		}
	}
}

// Preparer crée l'AC si besoin, refait le certificat du serveur s'il ne
// convient plus, et le charge. Renvoie vrai quand le certificat a changé.
func (c *Certificats) Preparer() (bool, error) {
	ac, cleAC, err := c.autorite()
	if err != nil {
		return false, fmt.Errorf("certificate authority: %w", err)
	}
	noms, ips := c.voulus()
	change := false
	if !c.serveurConvient(ac, noms, ips) {
		if err := c.refaireServeur(ac, cleAC, noms, ips); err != nil {
			return false, fmt.Errorf("server certificate: %w", err)
		}
		change = true
		NoterJournal(c.Journal, "certificat", "info",
			fmt.Sprintf("new server certificate for %s %v", strings.Join(noms, ","), ips))
	}
	c.mu.RLock()
	charge := c.courant != nil
	c.mu.RUnlock()
	if change || !charge {
		paire, err := tls.LoadX509KeyPair(c.FichierServeur, c.CleServe)
		if err != nil {
			return change, err
		}
		c.mu.Lock()
		c.courant = &paire
		c.mu.Unlock()
	}
	if change && c.ApresChangement != nil {
		c.ApresChangement()
	}
	return change, nil
}

// voulus : noms et adresses que le certificat doit porter, triés. Seulement
// ce que l'AC a le droit de certifier, sinon le navigateur refuserait tout.
func (c *Certificats) voulus() ([]string, []net.IP) {
	var noms []string
	if h := strings.ToLower(strings.TrimSpace(c.Hote())); h != "" && !strings.ContainsAny(h, " /") {
		noms = append(noms, h+".local")
	}
	var ips []net.IP
	vus := map[string]bool{}
	for _, ip := range c.Adresses() {
		if ip4 := ip.To4(); ip4 != nil {
			ip = ip4
		}
		if !permise(ip) || vus[ip.String()] {
			continue
		}
		vus[ip.String()] = true
		ips = append(ips, ip)
	}
	sort.Slice(ips, func(i, j int) bool { return bytes.Compare(ips[i], ips[j]) < 0 })
	return noms, ips
}

// autorite charge l'AC, ou la crée au premier démarrage.
func (c *Certificats) autorite() (*x509.Certificate, crypto.Signer, error) {
	if ac, cle, err := chargerPaire(c.FichierAC, c.CleAC); err == nil && ac.IsCA {
		return ac, cle, nil
	}
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	maintenant := c.Maintenant()
	nom := "KVM Rigel"
	if h := c.Hote(); h != "" {
		nom += " " + h
	}
	modele := &x509.Certificate{
		SerialNumber:                numeroSerie(),
		Subject:                     pkix.Name{CommonName: nom, Organization: []string{"KVM Rigel"}},
		NotBefore:                   maintenant.Add(-time.Hour),
		NotAfter:                    maintenant.Add(dureeAC),
		IsCA:                        true,
		BasicConstraintsValid:       true,
		MaxPathLenZero:              true,
		KeyUsage:                    x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		PermittedDNSDomainsCritical: true,
		PermittedDNSDomains:         []string{"local"},
		PermittedIPRanges:           PlagesPermises,
	}
	der, err := x509.CreateCertificate(rand.Reader, modele, modele, &cle.PublicKey, cle)
	if err != nil {
		return nil, nil, err
	}
	derCle, err := x509.MarshalPKCS8PrivateKey(cle)
	if err != nil {
		return nil, nil, err
	}
	if err := ecrireCertificat(c.CleAC, pemBloc("PRIVATE KEY", derCle), 0o600); err != nil {
		return nil, nil, err
	}
	if err := ecrireCertificat(c.FichierAC, pemBloc("CERTIFICATE", der), 0o644); err != nil {
		return nil, nil, err
	}
	ac, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, err
	}
	NoterJournal(c.Journal, "certificat", "info", "created certificate authority "+nom)
	return ac, cle, nil
}

// serveurConvient : signé par notre AC, clé assortie, tous les noms et
// adresses voulus présents, et plus de 30 jours avant la fin. Une adresse
// disparue ne force pas un nouveau certificat (KVM Remote le retient).
func (c *Certificats) serveurConvient(ac *x509.Certificate, noms []string, ips []net.IP) bool {
	cert, cle, err := chargerPaire(c.FichierServeur, c.CleServe)
	if err != nil {
		return false
	}
	if cert.CheckSignatureFrom(ac) != nil {
		return false
	}
	if !memeCle(cert.PublicKey, cle.Public()) {
		return false
	}
	if c.Maintenant().Add(margeRenouvellement).After(cert.NotAfter) {
		return false
	}
	for _, n := range noms {
		if cert.VerifyHostname(n) != nil {
			return false
		}
	}
	for _, ip := range ips {
		if cert.VerifyHostname(ip.String()) != nil {
			return false
		}
	}
	return true
}

func (c *Certificats) refaireServeur(ac *x509.Certificate, cleAC crypto.Signer, noms []string, ips []net.IP) error {
	// La clé RSA de Sipeed est gardée si elle est valable : la créer prend
	// plusieurs secondes sur ce processeur.
	var cle *rsa.PrivateKey
	if k, err := chargerCle(c.CleServe); err == nil {
		if r, ok := k.(*rsa.PrivateKey); ok && r.N.BitLen() >= tailleRSA {
			cle = r
		}
	}
	if cle == nil {
		r, err := rsa.GenerateKey(rand.Reader, tailleRSA)
		if err != nil {
			return err
		}
		cle = r
		der, err := x509.MarshalPKCS8PrivateKey(cle)
		if err != nil {
			return err
		}
		if err := ecrireCertificat(c.CleServe, pemBloc("PRIVATE KEY", der), 0o600); err != nil {
			return err
		}
	}
	nom := "KVM Rigel"
	if len(noms) > 0 {
		nom = noms[0]
	} else if len(ips) > 0 {
		nom = ips[0].String()
	}
	maintenant := c.Maintenant()
	modele := &x509.Certificate{
		SerialNumber:          numeroSerie(),
		Subject:               pkix.Name{CommonName: nom},
		NotBefore:             maintenant.Add(-time.Hour),
		NotAfter:              maintenant.Add(dureeServeur),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              noms,
		IPAddresses:           ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, modele, ac, &cle.PublicKey, cleAC)
	if err != nil {
		return err
	}
	// Le serveur d'abord (le QR et le script de Sipeed lisent le premier
	// bloc), puis l'AC pour la chaîne.
	chaine := append(pemBloc("CERTIFICATE", der), pemBloc("CERTIFICATE", ac.Raw)...)
	return ecrireCertificat(c.FichierServeur, chaine, 0o644)
}

// AutoritePEM : le certificat de l'AC à installer sur le Mac, et son
// empreinte SHA-256 en hexadécimal (à comparer avec celle de l'écran).
func (c *Certificats) AutoritePEM() ([]byte, string, error) {
	b, err := os.ReadFile(c.FichierAC)
	if err != nil {
		return nil, "", err
	}
	bloc, _ := pem.Decode(b)
	if bloc == nil || bloc.Type != "CERTIFICATE" {
		return nil, "", errors.New("no certificate in " + c.FichierAC)
	}
	somme := sha256.Sum256(bloc.Bytes)
	return pem.EncodeToMemory(bloc), hex.EncodeToString(somme[:]), nil
}

func chargerPaire(fichierCert, fichierCle string) (*x509.Certificate, crypto.Signer, error) {
	b, err := os.ReadFile(fichierCert)
	if err != nil {
		return nil, nil, err
	}
	bloc, _ := pem.Decode(b)
	if bloc == nil || bloc.Type != "CERTIFICATE" {
		return nil, nil, errors.New("no certificate")
	}
	cert, err := x509.ParseCertificate(bloc.Bytes)
	if err != nil {
		return nil, nil, err
	}
	k, err := chargerCle(fichierCle)
	if err != nil {
		return nil, nil, err
	}
	s, ok := k.(crypto.Signer)
	if !ok {
		return nil, nil, errors.New("key cannot sign")
	}
	if !memeCle(cert.PublicKey, s.Public()) {
		return nil, nil, errors.New("certificate and key do not match")
	}
	return cert, s, nil
}

// chargerCle lit une clé PKCS#8, PKCS#1 (RSA) ou SEC 1 (EC).
func chargerCle(fichier string) (crypto.PrivateKey, error) {
	b, err := os.ReadFile(fichier)
	if err != nil {
		return nil, err
	}
	bloc, _ := pem.Decode(b)
	if bloc == nil {
		return nil, errors.New("no key")
	}
	if k, err := x509.ParsePKCS8PrivateKey(bloc.Bytes); err == nil {
		return k, nil
	}
	if k, err := x509.ParsePKCS1PrivateKey(bloc.Bytes); err == nil {
		return k, nil
	}
	return x509.ParseECPrivateKey(bloc.Bytes)
}

func memeCle(a, b crypto.PublicKey) bool {
	type egal interface{ Equal(crypto.PublicKey) bool }
	e, ok := a.(egal)
	return ok && e.Equal(b)
}

// numeroSerie : 128 bits aléatoires, comme le demandent les navigateurs.
func numeroSerie() *big.Int {
	n, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return big.NewInt(time.Now().UnixNano())
	}
	return n.Add(n, big.NewInt(1))
}

func pemBloc(typ string, der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der})
}

// ecrireCertificat : fichier temporaire puis renommage, pour qu'une coupure de
// courant ne laisse jamais un certificat à moitié écrit.
func ecrireCertificat(chemin string, contenu []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return err
	}
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, contenu, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return err
	}
	return os.Rename(tmp, chemin)
}
