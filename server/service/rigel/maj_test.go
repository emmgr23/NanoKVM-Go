package rigel

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestPlusRecente(t *testing.T) {
	cas := []struct {
		a, b string
		plus bool
	}{
		{"0.2.7", "0.3.0", true},
		{"0.3.0", "0.3.0", false},
		{"0.3.1", "0.3.0", false},
		{"0.9.0", "0.10.0", true},
		{"v0.3.0", "0.3.1", true},
		{"", "0.3.0", true},
		{"0.3.0", "abc", false},
		{"0.3.0", "0.3", false},
	}
	for _, c := range cas {
		if got := PlusRecente(c.a, c.b); got != c.plus {
			t.Errorf("PlusRecente(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestVerifierMaj(t *testing.T) {
	d := t.TempDir()
	ancien := FichierMaj
	FichierMaj = filepath.Join(d, "maj")
	t.Cleanup(func() { FichierMaj = ancien })
	v := &VeilleMaj{Courante: func() string { return "0.2.7" },
		Derniere: func() (string, int64, error) { return "0.3.0", 52428800, nil }}
	if attente := v.Verifier(); attente != periodeVerifMaj {
		t.Fatalf("attente %v", attente)
	}
	if b, _ := os.ReadFile(FichierMaj); string(b) != "0.2.7\t0.3.0\t52428800\n" {
		t.Fatalf("fichier : %q", b)
	}
	v.Courante = func() string { return "0.3.0" }
	v.Verifier()
	if b, _ := os.ReadFile(FichierMaj); string(b) != "0.3.0\t\t52428800\n" {
		t.Fatalf("à jour : %q", b)
	}
	v.Derniere = func() (string, int64, error) { return "", 0, errors.New("pas de réseau") }
	if attente := v.Verifier(); attente != reessaiVerifMaj {
		t.Fatalf("échec : %v", attente)
	}
	if b, _ := os.ReadFile(FichierMaj); string(b) != "0.3.0\t\t0\n" {
		t.Fatalf("échec : %q", b)
	}
}

func TestInstallerMaj(t *testing.T) {
	d := t.TempDir()
	ancien := EtatMaj
	EtatMaj = filepath.Join(d, "etat")
	t.Cleanup(func() { EtatMaj = ancien })
	v := &VeilleMaj{Installer: func() error { return nil }}
	v.installer()
	if b, _ := os.ReadFile(EtatMaj); string(b) != "installing\n" {
		t.Fatalf("état : %q", b)
	}
	v.Installer = func() error { return errors.New("refusé") }
	v.installer()
	if b, _ := os.ReadFile(EtatMaj); string(b) != "error\n" {
		t.Fatalf("état après échec : %q", b)
	}
	v.Installer = func() error { return &EchecMaj{Code: "no_space"} }
	v.installer()
	if b, _ := os.ReadFile(EtatMaj); string(b) != "error no_space\n" {
		t.Fatalf("state after a failure with a code: %q", b)
	}
}

// The package is verified after Installer has returned: a refused signature
// must replace « installing » on the screen, with its code.
func TestSuivreMaj(t *testing.T) {
	d := t.TempDir()
	ancien := EtatMaj
	EtatMaj = filepath.Join(d, "etat")
	t.Cleanup(func() { EtatMaj = ancien })
	lire := func() string {
		b, err := os.ReadFile(EtatMaj)
		if errors.Is(err, os.ErrNotExist) {
			return "absent"
		}
		return string(b)
	}
	enCours, issue, appels := true, error(nil), 0
	var notes []string
	v := &VeilleMaj{
		Installer: func() error { return nil },
		Suivre:    func() (bool, error) { appels++; return enCours, issue },
		Noter:     func(niveau, message string) { notes = append(notes, niveau+" "+message) },
	}
	v.suivre(time.Now().Add(time.Hour))
	if appels != 0 {
		t.Fatal("status read although no installation was asked for")
	}

	v.installer()
	v.suivre(time.Now())
	if appels != 0 {
		t.Fatal("status read before the first interval")
	}
	t1 := time.Now().Add(periodeSuiviMaj)
	v.suivre(t1)
	if got := lire(); appels != 1 || got != "installing\n" {
		t.Fatalf("while running: %d reads, %q", appels, got)
	}
	enCours, issue = false, &EchecMaj{Code: "signature_invalid"}
	v.suivre(t1.Add(periodeSuiviMaj))
	if got := lire(); got != "error signature_invalid\n" {
		t.Fatalf("after a refused signature: %q", got)
	}
	if last := notes[len(notes)-1]; last != "error installation failed: signature_invalid" {
		t.Fatalf("journal: %q", last)
	}
	v.suivre(t1.Add(time.Hour))
	if appels != 2 {
		t.Fatalf("still followed after the end: %d reads", appels)
	}

	// Finished without an error and without a restart of the server.
	v.installer()
	issue = nil
	v.suivre(time.Now().Add(periodeSuiviMaj))
	if got := lire(); got != "absent" {
		t.Fatalf("after success: %q", got)
	}
}

// Aucune Release publiée (mesuré le 02/12 sur le boîtier) : information, pas
// avertissement, et nouvelle vérification dans 6 h, pas 15 min.
func TestVerifierMajSansRelease(t *testing.T) {
	d := t.TempDir()
	ancien := FichierMaj
	FichierMaj = filepath.Join(d, "maj")
	t.Cleanup(func() { FichierMaj = ancien })
	aucune := errors.New("no release published")
	var niveaux []string
	v := &VeilleMaj{
		Courante:      func() string { return "0.2.7" },
		Derniere:      func() (string, int64, error) { return "", 0, aucune },
		AucuneRelease: func(err error) bool { return errors.Is(err, aucune) },
		Noter:         func(niveau, _ string) { niveaux = append(niveaux, niveau) },
	}
	if attente := v.Verifier(); attente != periodeVerifMaj {
		t.Fatalf("attente %v, want %v", attente, periodeVerifMaj)
	}
	if len(niveaux) != 1 || niveaux[0] != "info" {
		t.Fatalf("niveaux %v, want [info]", niveaux)
	}
	if b, _ := os.ReadFile(FichierMaj); string(b) != "0.2.7\t\t0\n" {
		t.Fatalf("fichier : %q", b)
	}
	// Une vraie panne reste un avertissement, avec nouvel essai dans 15 min.
	v.Derniere = func() (string, int64, error) { return "", 0, errors.New("pas de réseau") }
	if attente := v.Verifier(); attente != reessaiVerifMaj || niveaux[len(niveaux)-1] != "warn" {
		t.Fatalf("panne : attente %v, niveaux %v", attente, niveaux)
	}
}

// 25/12 : build de test (paquet 0.2.7) fait après la release 0.3.0.
func TestVersionAComparer(t *testing.T) {
	if v := VersionAComparer("0.2.7"); v != VersionRigel {
		t.Fatalf("0.2.7 -> %q", v)
	}
	if v := VersionAComparer("9.0.0"); v != "9.0.0" {
		t.Fatalf("9.0.0 -> %q", v)
	}
	if v := VersionAComparer(VersionRigel); v != VersionRigel {
		t.Fatalf("%s -> %q", VersionRigel, v)
	}
}

// 25/12 : l'annonce faite avant une installation disparaît dès le démarrage
// si la version installée a changé ; elle reste si rien n'a changé.
func TestLancerEffaceAnnoncePerimee(t *testing.T) {
	d := t.TempDir()
	aF, aD, aE := FichierMaj, DemandeMaj, EtatMaj
	FichierMaj, DemandeMaj, EtatMaj = filepath.Join(d, "maj"), filepath.Join(d, "dem"), filepath.Join(d, "etat")
	t.Cleanup(func() { FichierMaj, DemandeMaj, EtatMaj = aF, aD, aE })
	for _, c := range []struct {
		courante string
		reste    bool
	}{{"0.3.0", false}, {"0.2.7", true}} {
		_ = os.WriteFile(FichierMaj, []byte("0.2.7\t0.3.0\t34282480\n"), 0o644)
		ctx, fin := context.WithCancel(context.Background())
		fin()
		(&VeilleMaj{Courante: func() string { return c.courante }}).Lancer(ctx)
		_, err := os.Stat(FichierMaj)
		if (err == nil) != c.reste {
			t.Fatalf("installée %s : annonce gardée = %v", c.courante, err == nil)
		}
	}
}

// 26/12 : la page web proposait 0.3.2, l'écran rien (vérification de
// l'écran toutes les 6 h). Une vérification de la page fait vérifier l'écran.
func TestVerifierBientot(t *testing.T) {
	d := t.TempDir()
	aF, aD, aE := FichierMaj, DemandeMaj, EtatMaj
	FichierMaj, DemandeMaj, EtatMaj = filepath.Join(d, "maj"), filepath.Join(d, "dem"), filepath.Join(d, "etat")
	t.Cleanup(func() { FichierMaj, DemandeMaj, EtatMaj = aF, aD, aE })
	v := &VeilleMaj{
		Courante: func() string { return "0.3.1" },
		Derniere: func() (string, int64, error) { return "0.3.2", 34294449, nil },
	}
	ctx, fin := context.WithCancel(context.Background())
	defer fin()
	go v.Lancer(ctx)
	time.Sleep(50 * time.Millisecond)
	if _, err := os.Stat(FichierMaj); err == nil {
		t.Fatal("pas de vérification avant les 2 min ni la demande")
	}
	v.VerifierBientot()
	for i := 0; i < 50; i++ {
		if b, err := os.ReadFile(FichierMaj); err == nil {
			if string(b) != "0.3.1\t0.3.2\t34294449\n" {
				t.Fatalf("%q", b)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("l'écran n'a pas vérifié dans la seconde")
}

// Automatic checks off: nothing is asked on a schedule, the screen is told so
// (size -1); a check by hand still works, and switching back checks at once.
func TestLancerSansVerificationAutomatique(t *testing.T) {
	d := t.TempDir()
	aF, aD, aE := FichierMaj, DemandeMaj, EtatMaj
	FichierMaj, DemandeMaj, EtatMaj = filepath.Join(d, "maj"), filepath.Join(d, "dem"), filepath.Join(d, "etat")
	t.Cleanup(func() { FichierMaj, DemandeMaj, EtatMaj = aF, aD, aE })

	var auto atomic.Bool
	var demandes atomic.Int32
	v := &VeilleMaj{
		Automatique: auto.Load,
		Courante:    func() string { return "0.3.5" },
		Derniere: func() (string, int64, error) {
			demandes.Add(1)
			return "0.3.5", 100, nil
		},
	}
	attendre := func(contenu string) {
		t.Helper()
		var b []byte
		for i := 0; i < 150; i++ {
			if b, _ = os.ReadFile(FichierMaj); string(b) == contenu {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("fichier : %q, attendu %q", b, contenu)
	}
	ctx, fin := context.WithCancel(context.Background())
	arrete := make(chan struct{})
	go func() { v.Lancer(ctx); close(arrete) }()
	defer func() { fin(); <-arrete }()

	attendre("0.3.5\t\t-1\n")
	time.Sleep(1200 * time.Millisecond)
	if n := demandes.Load(); n != 0 {
		t.Fatalf("%d demandes sans rien avoir demandé", n)
	}
	v.VerifierBientot()
	attendre("0.3.5\t\t100\n")
	auto.Store(true)
	attendre("0.3.5\t\t100\n")
	for i := 0; i < 150 && demandes.Load() < 2; i++ {
		time.Sleep(20 * time.Millisecond)
	}
	if n := demandes.Load(); n != 2 {
		t.Fatalf("après retour en automatique : %d demandes", n)
	}
	auto.Store(false)
	attendre("0.3.5\t\t-1\n")
}

// An update found by hand stays announced while automatic checks are off.
func TestSansVerificationGardeAnnonce(t *testing.T) {
	d := t.TempDir()
	ancien := FichierMaj
	FichierMaj = filepath.Join(d, "maj")
	t.Cleanup(func() { FichierMaj = ancien })
	v := &VeilleMaj{Courante: func() string { return "0.3.5" }}

	_ = os.WriteFile(FichierMaj, []byte("0.3.5\t0.3.6\t34282480\n"), 0o644)
	v.sansVerification()
	if b, _ := os.ReadFile(FichierMaj); string(b) != "0.3.5\t0.3.6\t34282480\n" {
		t.Fatalf("annonce perdue : %q", b)
	}
	// Made for another installed version: no longer true.
	v.Courante = func() string { return "0.3.6" }
	v.sansVerification()
	if b, _ := os.ReadFile(FichierMaj); string(b) != "0.3.6\t\t-1\n" {
		t.Fatalf("annonce périmée : %q", b)
	}
}
