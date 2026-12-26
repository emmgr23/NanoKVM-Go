package rigel

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Sortie de la sonde, au format des commandes de macOS 26.
const sortieSondeMac = `{ sec = 1796200000, usec = 123 } Mon Nov 30 08:00:00 2026
 -InternalBattery-0 (id=1234)	12%; discharging; 1:02 remaining present: true
/dev/disk3s5  971350180 900000000  40000000    96%  1200000 400000000    0%   /System/Volumes/Data
idle 2500000000
`

func TestLireReleve(t *testing.T) {
	r := LireReleve(sortieSondeMac)
	if r.Boot != 1796200000 || r.Batterie != 12 || r.Secteur || r.LibrePct != 4 || r.LibreGo != 40 || !r.InactifOK || r.Inactif != 2500*time.Millisecond {
		t.Fatalf("relevé : %+v", r)
	}
	r = LireReleve("{ sec = 5 }\nNow drawing from 'AC Power'\n")
	if r.Batterie != -1 || r.LibrePct != -1 || r.InactifOK {
		t.Fatalf("Mac de bureau : %+v", r)
	}
	if r := LireReleve(" -InternalBattery-0 (id=1)\t80%; AC attached; not charging present: true"); !r.Secteur {
		t.Fatal("secteur non vu")
	}
}

func nouvellesAlertesTest(t *testing.T) *Alertes {
	d := t.TempDir()
	return &Alertes{Fichier: filepath.Join(d, "a.json"), FichierEcran: filepath.Join(d, "ecran"), Journal: d, maintenant: time.Now}
}

func TestAlertes(t *testing.T) {
	a := nouvellesAlertesTest(t)
	a.Lever("batterie", "warn", "Mac battery low: 12%", "12%", "test")
	al := a.Lever("inconnu", "bizarre", "x", "", "test")
	if al.Type != "app" || al.Niveau != "warn" {
		t.Fatalf("normalisation : %+v", al)
	}
	l := a.Lister()
	if len(l) != 2 || l[0].ID != al.ID || a.NonLues() != 2 {
		t.Fatalf("liste : %+v", l)
	}
	b, _ := os.ReadFile(a.FichierEcran)
	if !strings.HasPrefix(string(b), al.ID+"\tapp\t") {
		t.Fatalf("écran : %q", b)
	}
	a.MarquerLues(l[1].ID)
	if a.NonLues() != 1 {
		t.Fatal("lue")
	}
	a.MarquerLues("")
	if a.NonLues() != 0 {
		t.Fatal("toutes lues")
	}
	for i := 0; i < alertesMax+10; i++ {
		a.Lever("app", "info", "x", "", "t")
	}
	if len(a.Lister()) != alertesMax {
		t.Fatal("plafond")
	}
}

func TestSurveillanceTransitions(t *testing.T) {
	ancien := FichierAbsence
	defer func() { FichierAbsence = ancien }()
	FichierAbsence = filepath.Join(t.TempDir(), "absence")
	a := nouvellesAlertesTest(t)
	s := &Surveillance{Alertes: a, Journal: t.TempDir()}
	sorties := []any{sortieSondeMac, errors.New("x"), errors.New("x"), errors.New("x"), errors.New("x"),
		strings.Replace(sortieSondeMac, "1796200000", "1796209999", 1)}
	s.sonder = func(context.Context) (string, error) {
		v := sorties[0]
		sorties = sorties[1:]
		if e, ok := v.(error); ok {
			return "", e
		}
		return v.(string), nil
	}
	for len(sorties) > 0 {
		s.Tour(context.Background())
	}
	var types []string
	for _, al := range a.Lister() {
		types = append(types, al.Type+":"+al.Niveau)
	}
	got := strings.Join(types, ",")
	// Plus récente d'abord : redémarrage, retour, injoignable, disque, batterie.
	want := "mac_redemarre:warn,mac_injoignable:info,mac_injoignable:warn,disque:warn,batterie:warn"
	if got != want {
		t.Fatalf("alertes : %s\nattendu : %s", got, want)
	}
}

func TestSurveillanceAbsenceEtEcranFige(t *testing.T) {
	ancienA, ancienD := FichierAbsence, DossierCaptures
	defer func() { FichierAbsence, DossierCaptures = ancienA, ancienD }()
	FichierAbsence = filepath.Join(t.TempDir(), "absence")
	DossierCaptures = t.TempDir()
	a := nouvellesAlertesTest(t)
	img := jpegUni(t, 60, false)
	p := &Pont{Capture: func(context.Context) ([]byte, error) { return img, nil }}
	s := &Surveillance{Alertes: a, Pont: p, Journal: t.TempDir(),
		sonder: func(context.Context) (string, error) { return "idle 1000000000\n", nil }}
	s.Tour(context.Background())
	if a.NonLues() != 0 {
		t.Fatal("alerte sans absence ni écran figé")
	}
	_ = ChoisirAbsence(true)
	s.Tour(context.Background())
	s.Tour(context.Background())
	s.Tour(context.Background())
	var types []string
	for _, al := range a.Lister() {
		types = append(types, al.Type)
	}
	if strings.Join(types, ",") != "ecran_fige,intrusion" {
		t.Fatalf("alertes : %v", types)
	}
	if l, _ := filepath.Glob(filepath.Join(DossierCaptures, "intrusion-*.jpg")); len(l) != 1 {
		t.Fatalf("capture d'intrusion : %v", l)
	}
}

// Le disque du Mac d'Emm le 15/12 (df -k mesuré : 1948455240 Kio, 32758408
// libres) : 1 % et 33 Go, ce que l'alerte doit dire.
func TestReleveDisqueEmm(t *testing.T) {
	r := LireReleve("/dev/disk3s5 1948455240 1915696832 32758408 99% 1 1 0% /System/Volumes/Data\n")
	if r.LibrePct != 1 || r.LibreGo != 33 {
		t.Fatalf("%+v", r)
	}
}

// 26/12 : carte réseau virtuelle coupée, câble branché : pas d'alerte
// « Mac unreachable » ; elle revient à la normale quand le réseau revient.
func TestSurveillanceSansReseauUSB(t *testing.T) {
	a := nouvellesAlertesTest(t)
	reseau := false
	sondes := 0
	s := &Surveillance{Alertes: a, ReseauUSB: func() bool { return reseau }}
	s.sonder = func(ctx context.Context) (string, error) {
		sondes++
		return "", errors.New("no computer seen on the USB cable")
	}
	for i := 0; i < 10; i++ {
		s.Tour(context.Background())
	}
	if sondes != 0 || s.perdu {
		t.Fatalf("réseau coupé : %d sondes, perdu %v", sondes, s.perdu)
	}
	reseau = true
	for i := 0; i < echecsAvantAlerte; i++ {
		s.Tour(context.Background())
	}
	if !s.perdu {
		t.Fatal("réseau actif et Mac muet : l'alerte doit être levée")
	}
}
