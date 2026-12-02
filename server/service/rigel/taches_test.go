package rigel

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValiderTache(t *testing.T) {
	ok := Tache{Nom: "Réveil", Heure: "07:30", Jours: []int{1, 2, 3, 4, 5}, Action: "wake", Active: true}
	if err := ValiderTache(&ok); err != nil || ok.ID == "" {
		t.Fatalf("valide refusée : %v", err)
	}
	for _, mauvaise := range []Tache{
		{Nom: "x", Heure: "24:00", Action: "wake"},
		{Nom: "x", Heure: "7:30", Action: "wake"},
		{Nom: "x", Heure: "07:30", Action: "formater"},
		{Nom: "x", Heure: "07:30", Action: "mac_run"},
		{Nom: "", Heure: "07:30", Action: "wake"},
		{Nom: "x", Heure: "07:30", Jours: []int{7}, Action: "wake"},
	} {
		m := mauvaise
		if ValiderTache(&m) == nil {
			t.Fatalf("acceptée : %+v", mauvaise)
		}
	}
}

func TestTacheDue(t *testing.T) {
	lundi := time.Date(2026, 11, 30, 7, 30, 10, 0, time.Local) // lundi 30/11/2026
	tc := Tache{Heure: "07:30", Jours: []int{1}, Active: true}
	if !tc.Due(lundi) || tc.Due(lundi.Add(time.Minute)) || tc.Due(lundi.AddDate(0, 0, 1)) {
		t.Fatal("jour ou minute")
	}
	tc.Jours = nil
	if !tc.Due(lundi.AddDate(0, 0, 3)) {
		t.Fatal("tous les jours")
	}
	tc.Active = false
	if tc.Due(lundi) {
		t.Fatal("désactivée")
	}
}

func TestPlanificateurUneFoisParMinute(t *testing.T) {
	d := t.TempDir()
	anciens := []string{FichierTaches, FichierEtatTaches, MotifSrp}
	defer func() { FichierTaches, FichierEtatTaches, MotifSrp = anciens[0], anciens[1], anciens[2] }()
	FichierTaches, FichierEtatTaches, MotifSrp = filepath.Join(d, "t.json"), filepath.Join(d, "e.json"), filepath.Join(d, "udc", "*", "srp")
	_ = os.MkdirAll(filepath.Join(d, "udc", "x"), 0o755)
	_ = os.WriteFile(filepath.Join(d, "udc", "x", "srp"), nil, 0o644)
	if err := EcrireTaches([]Tache{{Nom: "Réveil", Heure: "07:30", Action: "wake", Active: true}}); err != nil {
		t.Fatal(err)
	}
	var appuis, souris int
	p := &Pont{Touches: func([]string) error { appuis++; return nil }, Souris: func(int, int) error { souris++; return nil }}
	pl := NouveauPlanificateur(nil, p, nil, d)
	pl.maintenant = func() time.Time { return time.Date(2026, 12, 2, 7, 30, 0, 0, time.Local) }
	pl.Tour(context.Background())
	pl.Tour(context.Background())
	time.Sleep(200 * time.Millisecond)
	if appuis != 1 || souris != 2 {
		t.Fatalf("appuis %d, souris %d", appuis, souris)
	}
	b, _ := os.ReadFile(FichierEtatTaches)
	if !strings.Contains(string(b), "usb remote wakeup sent; shift pressed; mouse moved") {
		t.Fatalf("état : %s", b)
	}
}

func TestReglagesEcran(t *testing.T) {
	d := t.TempDir()
	ancien, ancienPin := FichierReglagesEcran, FichierPin
	defer func() { FichierReglagesEcran, FichierPin = ancien, ancienPin }()
	FichierReglagesEcran, FichierPin = filepath.Join(d, "rigel.conf"), filepath.Join(d, "pin")
	if r := LireReglagesEcran(); r.Theme != 2 || r.Luminosite != 75 {
		t.Fatalf("défaut : %+v", r)
	}
	_ = os.WriteFile(FichierReglagesEcran, []byte("langue=fr\nluminosite=50\nautre=1\n"), 0o644)
	r := LireReglagesEcran()
	r.Luminosite, r.Orientation = 5, 9
	if err := EcrireReglagesEcran(r); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(FichierReglagesEcran)
	want := "langue=fr\nluminosite=20\nveille=0\norientation=3\ntheme=2\neconomiseur=0\nautre=1\n"
	if string(b) != want {
		t.Fatalf("fichier :\n%s", b)
	}
	if PinValide("123") || PinValide("12a4") || !PinValide("123456") {
		t.Fatal("validation du code")
	}
	_ = ChoisirPin("4321")
	if !PinDefini() {
		t.Fatal("code non enregistré")
	}
	if st, _ := os.Stat(FichierPin); st.Mode().Perm() != 0o600 {
		t.Fatalf("droits %v", st.Mode().Perm())
	}
	_ = ChoisirPin("")
	if PinDefini() {
		t.Fatal("code non retiré")
	}
}
