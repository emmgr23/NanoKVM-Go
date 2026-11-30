package rigel

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Appareils associés par le QR code (30/11). Chaque appareil reçoit une clé à
// lui à l'association ; le boîtier n'en garde que l'empreinte SHA-256. À chaque
// connexion, l'app échange sa clé contre un jeton neuf : l'accès survit aux
// changements de la clé des jetons (déconnexion web, horloge corrigée), et
// oublier un appareil efface sa fiche sans toucher aux autres.

var (
	// Fiches persistantes (clé hachée, nom, dates).
	FichierRegistre = "/etc/kvm/rigel_appareils.json"
	// Liste pour l'écran Rigel : « id<TAB>type<TAB>associé<TAB>vu<TAB>nom ».
	FichierListeEcran = "/run/rigel/appareils"
	// Demandes d'oubli faites depuis l'écran : un fichier vide par id.
	DossierOublis = "/run/rigel/oublier"
)

// 32 octets de clé (256 bits) ; 8 octets d'identifiant (16 chiffres hexa).
const (
	octetsCle = 32
	octetsID  = 8
	// Au plus 20 appareils : la page de l'écran reste une courte liste.
	maxAppareils = 20
)

var ErrTropDAppareils = errors.New("too many paired devices")

type FicheAppareil struct {
	ID        string `json:"id"`
	Nom       string `json:"name"`
	Type      string `json:"type"`
	Empreinte string `json:"keyHash"`
	Associe   int64  `json:"paired"`
	Vu        int64  `json:"seen"`
}

// FichePublique : ce qu'on montre (page web, app), sans l'empreinte.
type FichePublique struct {
	ID      string `json:"id"`
	Nom     string `json:"name"`
	Type    string `json:"type"`
	Associe int64  `json:"paired"`
	Vu      int64  `json:"seen"`
	EnLigne bool   `json:"online"`
}

type Registre struct {
	Fichier, Liste, Oublis string
	mu                     sync.Mutex
	// Derniers signaux, en mémoire seulement : écrire /etc chaque minute
	// userait la mémoire flash pour rien.
	recents    map[string]int64
	maintenant func() time.Time
}

func NouveauRegistre() *Registre {
	return &Registre{Fichier: FichierRegistre, Liste: FichierListeEcran, Oublis: DossierOublis,
		recents: map[string]int64{}, maintenant: time.Now}
}

// RegistreParDefaut : partagé par les routes /api/rigel et /api/auth/device.
var RegistreParDefaut = NouveauRegistre()

func TypeAppareilPropre(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "ipad":
		return "ipad"
	case "mac":
		return "mac"
	default:
		return "iphone"
	}
}

func empreinteCle(cle string) string {
	s := sha256.Sum256([]byte(cle))
	return hex.EncodeToString(s[:])
}

func aleatoire(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	return b, err
}

func (r *Registre) lire() ([]FicheAppareil, error) {
	b, err := os.ReadFile(r.Fichier)
	if errors.Is(err, os.ErrNotExist) {
		return []FicheAppareil{}, nil
	}
	if err != nil {
		return nil, err
	}
	var l []FicheAppareil
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("registre abîmé : %w", err)
	}
	return l, nil
}

func ecrireAtomique(chemin string, donnees []byte) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o700); err != nil {
		return err
	}
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, donnees, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, chemin)
}

func (r *Registre) ecrire(l []FicheAppareil) error {
	b, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		return err
	}
	if err := ecrireAtomique(r.Fichier, b); err != nil {
		return err
	}
	return r.ecrireListe(l)
}

func (r *Registre) vu(f FicheAppareil) int64 {
	if v := r.recents[f.ID]; v > f.Vu {
		return v
	}
	return f.Vu
}

// ecrireListe : la liste lue par l'écran, une ligne par appareil.
func (r *Registre) ecrireListe(l []FicheAppareil) error {
	var b strings.Builder
	for _, f := range l {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%d\t%s\n", f.ID, f.Type, f.Associe, r.vu(f), f.Nom)
	}
	return ecrireAtomique(r.Liste, []byte(b.String()))
}

// Ajouter crée la fiche et rend la clé, montrée une seule fois.
func (r *Registre) Ajouter(nom, typ string) (string, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, err := r.lire()
	if err != nil {
		return "", "", err
	}
	if len(l) >= maxAppareils {
		return "", "", ErrTropDAppareils
	}
	bid, err := aleatoire(octetsID)
	if err != nil {
		return "", "", err
	}
	bcle, err := aleatoire(octetsCle)
	if err != nil {
		return "", "", err
	}
	id := hex.EncodeToString(bid)
	cle := base64.RawURLEncoding.EncodeToString(bcle)
	t := r.maintenant().Unix()
	l = append(l, FicheAppareil{ID: id, Nom: NomAppareilPropre(nom), Type: TypeAppareilPropre(typ),
		Empreinte: empreinteCle(cle), Associe: t, Vu: t})
	if err := r.ecrire(l); err != nil {
		return "", "", err
	}
	return id, cle, nil
}

// Verifier : la clé correspond-elle à la fiche ? Comparaison à temps
// constant ; la date de connexion est gardée.
func (r *Registre) Verifier(id, cle string) (FicheAppareil, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, err := r.lire()
	if err != nil || id == "" || cle == "" {
		return FicheAppareil{}, false
	}
	e := empreinteCle(cle)
	for i, f := range l {
		if f.ID == id && subtle.ConstantTimeCompare([]byte(e), []byte(f.Empreinte)) == 1 {
			l[i].Vu = r.maintenant().Unix()
			_ = r.ecrire(l)
			return l[i], true
		}
	}
	return FicheAppareil{}, false
}

// Signaler : l'appareil est en ligne (mémoire et liste de l'écran).
func (r *Registre) Signaler(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, err := r.lire()
	if err != nil {
		return false
	}
	for _, f := range l {
		if f.ID == id {
			r.recents[id] = r.maintenant().Unix()
			_ = r.ecrireListe(l)
			return true
		}
	}
	return false
}

// Oublier efface la fiche ; faux si elle n'existait pas.
func (r *Registre) Oublier(id string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, err := r.lire()
	if err != nil {
		return false, err
	}
	garde := l[:0]
	trouve := false
	for _, f := range l {
		if f.ID == id {
			trouve = true
			continue
		}
		garde = append(garde, f)
	}
	if !trouve {
		return false, nil
	}
	delete(r.recents, id)
	return true, r.ecrire(garde)
}

// Lister, du plus récemment vu au plus ancien ; en ligne : signal de moins de
// 150 s (l'app se signale toutes les 60 s).
func (r *Registre) Lister() []FichePublique {
	r.mu.Lock()
	defer r.mu.Unlock()
	l, _ := r.lire()
	maintenant := r.maintenant().Unix()
	out := make([]FichePublique, 0, len(l))
	for _, f := range l {
		v := r.vu(f)
		out = append(out, FichePublique{ID: f.ID, Nom: f.Nom, Type: f.Type, Associe: f.Associe, Vu: v,
			EnLigne: maintenant-v <= 150})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Vu > out[j].Vu })
	return out
}

// Rafraichir réécrit la liste de l'écran (au démarrage du serveur).
func (r *Registre) Rafraichir() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if l, err := r.lire(); err == nil {
		_ = r.ecrireListe(l)
	}
}

// Surveiller traite les oublis demandés depuis l'écran (un fichier par id
// dans Oublis), chaque seconde ; apres() est appelée après chaque oubli
// (le routeur y fait invalider les jetons en cours).
func (r *Registre) Surveiller(ctx context.Context, apres func(id string)) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.TraiterOublis(apres)
		}
	}
}

func (r *Registre) TraiterOublis(apres func(id string)) {
	entrees, err := os.ReadDir(r.Oublis)
	if err != nil {
		return
	}
	for _, e := range entrees {
		id := e.Name()
		_ = os.Remove(filepath.Join(r.Oublis, id))
		if ok, _ := r.Oublier(id); ok && apres != nil {
			apres(id)
		}
	}
}
