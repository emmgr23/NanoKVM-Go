package rigel

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Lien SSH vers le Mac par le câble USB (B5, C1 et C2 de 16_FONCTIONNALITES.md).
// Le boîtier a sa propre clé Ed25519 ; l'utilisateur l'ajoute une fois aux
// clés autorisées du Mac (la page web donne la commande à coller dans le
// Terminal) et active Session à distance. L'empreinte du Mac est retenue à la
// première connexion ; une empreinte différente ensuite est refusée.
// L'adresse du Mac vient de la sonde (hote.go) : le lien ne sort jamais du
// câble.

var (
	FichierCleMac    = "/etc/kvm/rigel_mac_key"  // graine Ed25519, 32 octets
	FichierConfigMac = "/etc/kvm/rigel_mac.json" // {"user": "...", "host_key": "SHA256:..."}
)

// Nom d'utilisateur macOS : lettres, chiffres, point, tiret, souligné ; 64
// caractères au plus (nom court d'un compte macOS).
var reUtilisateurMac = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// 1 Mo de sortie au plus par commande : le reste est coupé.
const sortieMacMax = 1 << 20

type ConfigMac struct {
	Utilisateur  string `json:"user"`
	EmpreinteMac string `json:"host_key,omitempty"`
}

type ResultatMac struct {
	Sortie  string `json:"output"`
	Code    int    `json:"code"`
	Coupee  bool   `json:"truncated,omitempty"`
	DureeMs int64  `json:"ms"`
}

type Mac struct {
	FichierCle, FichierConfig string
	// AdresseMac : l'adresse du Mac sur le câble (la sonde) ; vide si absent.
	AdresseMac func() string
	mu         sync.Mutex
	// executer : connexion réelle (mac_ssh.go, golang.org/x/crypto/ssh) ;
	// remplacée dans les tests.
	executer func(ctx context.Context, adresse, utilisateur string, cle ed25519.PrivateKey,
		empreinteConnue string, commande string, delai time.Duration) (sortie []byte, code int, empreinte string, err error)
}

func NouveauMac() *Mac {
	return &Mac{FichierCle: FichierCleMac, FichierConfig: FichierConfigMac, AdresseMac: adresseMacSonde,
		executer: executerSSH}
}

// adresseMacSonde : 1er champ de /run/rigel/hote.
func adresseMacSonde() string {
	b, _ := os.ReadFile(FichierHote)
	return strings.TrimSpace(strings.SplitN(string(b), "\t", 2)[0])
}

// Cle : la clé du boîtier, créée au premier appel.
func (m *Mac) Cle() (ed25519.PrivateKey, error) {
	if b, err := os.ReadFile(m.FichierCle); err == nil && len(b) == ed25519.SeedSize {
		return ed25519.NewKeyFromSeed(b), nil
	}
	_, prive, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(m.FichierCle), 0o700); err != nil {
		return nil, err
	}
	if err := ecrireAtomique(m.FichierCle, prive.Seed()); err != nil {
		return nil, err
	}
	return prive, nil
}

// LigneAuthorizedKeys : « ssh-ed25519 AAAA… commentaire », format de
// ~/.ssh/authorized_keys (RFC 8709 : chaîne « ssh-ed25519 » puis la clé
// publique de 32 octets, chacune précédée de sa longueur sur 4 octets).
func LigneAuthorizedKeys(pub ed25519.PublicKey, commentaire string) string {
	var b []byte
	for _, part := range [][]byte{[]byte("ssh-ed25519"), pub} {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(part)))
		b = append(b, n[:]...)
		b = append(b, part...)
	}
	return "ssh-ed25519 " + base64.StdEncoding.EncodeToString(b) + " " + commentaire
}

func (m *Mac) Config() ConfigMac {
	var c ConfigMac
	if b, err := os.ReadFile(m.FichierConfig); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return c
}

func (m *Mac) ecrireConfig(c ConfigMac) error {
	b, _ := json.MarshalIndent(c, "", " ")
	if err := os.MkdirAll(filepath.Dir(m.FichierConfig), 0o700); err != nil {
		return err
	}
	return ecrireAtomique(m.FichierConfig, b)
}

// RegleUtilisateur : un autre compte oublie aussi l'empreinte retenue.
func (m *Mac) RegleUtilisateur(u string) error {
	if !reUtilisateurMac.MatchString(u) {
		return errors.New("invalid macOS user name")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.Config()
	if c.Utilisateur != u {
		c.EmpreinteMac = ""
	}
	c.Utilisateur = u
	return m.ecrireConfig(c)
}

func (m *Mac) OublierEmpreinte() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.Config()
	c.EmpreinteMac = ""
	return m.ecrireConfig(c)
}

// CommandeInstallation : à coller une fois dans le Terminal du Mac. Ajoute
// la clé si elle n'y est pas déjà, avec les droits qu'exige sshd.
func CommandeInstallation(ligne string) string {
	return fmt.Sprintf("mkdir -p ~/.ssh && chmod 700 ~/.ssh && touch ~/.ssh/authorized_keys && "+
		"chmod 600 ~/.ssh/authorized_keys && (grep -qxF '%[1]s' ~/.ssh/authorized_keys || "+
		"echo '%[1]s' >> ~/.ssh/authorized_keys)", ligne)
}

// Executer : une commande sur le Mac, par le câble.
func (m *Mac) Executer(ctx context.Context, commande string, delai time.Duration) (ResultatMac, error) {
	c := m.Config()
	if c.Utilisateur == "" {
		return ResultatMac{}, errors.New("Mac link not set up: no macOS user name")
	}
	adresse := ""
	if m.AdresseMac != nil {
		adresse = m.AdresseMac()
	}
	if adresse == "" {
		// Sans carte réseau virtuelle, le lien est en place mais ne porte pas
		// de réseau : le dire, au lieu de « aucun ordinateur sur le câble »
		// (26/12 : alerte levée avec le câble branché et reconnu).
		if !ReseauUSBActif() {
			return ResultatMac{}, errors.New(MessageReseauUSBCoupe)
		}
		return ResultatMac{}, errors.New("no computer seen on the USB cable")
	}
	cle, err := m.Cle()
	if err != nil {
		return ResultatMac{}, err
	}
	debut := time.Now()
	sortie, code, empreinte, err := m.executer(ctx, adresse, c.Utilisateur, cle, c.EmpreinteMac, commande, delai)
	if err != nil {
		// 26/12 : le Mac répondait mais refusait la clé du boîtier, recréée
		// le 24/12 après la remise à zéro ; l'alerte ne disait que « Mac
		// unreachable ». On dit quoi faire.
		if strings.Contains(err.Error(), "unable to authenticate") {
			return ResultatMac{}, fmt.Errorf("the Mac refuses the KVM key (user %q): set up the Mac link again in Settings, Mac", c.Utilisateur)
		}
		return ResultatMac{}, err
	}
	if c.EmpreinteMac == "" && empreinte != "" {
		m.mu.Lock()
		cc := m.Config()
		if cc.EmpreinteMac == "" && cc.Utilisateur == c.Utilisateur {
			cc.EmpreinteMac = empreinte
			_ = m.ecrireConfig(cc)
		}
		m.mu.Unlock()
	}
	r := ResultatMac{Code: code, DureeMs: time.Since(debut).Milliseconds()}
	if len(sortie) > sortieMacMax {
		sortie, r.Coupee = sortie[:sortieMacMax], true
	}
	r.Sortie = string(sortie)
	return r, nil
}
