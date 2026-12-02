package rigel

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Écran simulé : lit la demande et répond comme rigel_ui.
func repondreEcran(t *testing.T, dossier string, oui bool) {
	t.Helper()
	go func() {
		for i := 0; i < 100; i++ {
			b, err := os.ReadFile(filepath.Join(dossier, "demande"))
			if err == nil {
				id := strings.SplitN(string(b), "\t", 2)[0]
				rep := "non"
				if oui {
					rep = "oui"
				}
				_ = os.WriteFile(filepath.Join(dossier, "reponse"), []byte(id+"\t"+rep+"\n"), 0o644)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
}

func TestAccordOuiNonEtDelai(t *testing.T) {
	d := t.TempDir()
	a := &Accords{Dossier: d, Journal: t.TempDir(), delai: 2 * time.Second}
	repondreEcran(t, d, true)
	if oui, err := a.Demander(context.Background(), "Keychain", "Give the password of \"Maison-5G\" to the AI?"); err != nil || !oui {
		t.Fatalf("oui attendu : %v %v", oui, err)
	}
	if _, err := os.Stat(filepath.Join(d, "demande")); !os.IsNotExist(err) {
		t.Fatal("demande non effacée")
	}
	repondreEcran(t, d, false)
	if oui, _ := a.Demander(context.Background(), "Keychain", "Again?"); oui {
		t.Fatal("non attendu")
	}
	debut := time.Now()
	if oui, err := a.Demander(context.Background(), "Keychain", "Nobody there?"); oui || err != nil {
		t.Fatalf("sans réponse : %v %v", oui, err)
	}
	if time.Since(debut) < 2*time.Second {
		t.Fatal("refus avant l'échéance")
	}
	if _, err := a.Demander(context.Background(), "X", strings.Repeat("a", 81)); err == nil {
		t.Fatal("question trop longue acceptée")
	}
	if _, err := a.Demander(context.Background(), "X", "  "); err == nil {
		t.Fatal("question vide acceptée")
	}
}

func TestAccordReponseAncienneIgnoree(t *testing.T) {
	d := t.TempDir()
	a := &Accords{Dossier: d, Journal: t.TempDir(), delai: time.Second}
	_ = os.WriteFile(filepath.Join(d, "reponse"), []byte("deadbeef\toui\n"), 0o644)
	if oui, _ := a.Demander(context.Background(), "X", "Old answer?"); oui {
		t.Fatal("réponse d'une autre demande acceptée")
	}
}

func TestPontAccordEtOuverture(t *testing.T) {
	r := t.TempDir()
	ancien, ancienL := DossierJetons, FichierLancer
	DossierJetons, FichierLancer = t.TempDir(), filepath.Join(t.TempDir(), "lancer")
	defer func() { DossierJetons, FichierLancer = ancien, ancienL }()
	ecrireAppli(t, r, "qr-code", manif("qr-code", `,"rigel":{"types":["ecran","outils_ia"],"outils_ia":"o.json"}`), nil)
	ecrireAppli(t, r, "outil", manif("outil", `,"rigel":{"types":["outils_ia"],"outils_ia":"o.json"}`), nil)
	d := t.TempDir()
	p := &Pont{Racine: r, Journal: t.TempDir(), jetons: map[string]string{}, parAppli: map[string]string{},
		Accords: &Accords{Dossier: d, Journal: t.TempDir(), delai: 2 * time.Second}}
	h := p.Handler()
	repondreEcran(t, d, true)
	if code, corps := appelPont(t, h, "POST", "/v1/accord", p.Jeton("outil"), `{"question":"OK?"}`); code != 200 || !strings.Contains(corps, `"granted":true`) {
		t.Fatalf("accord : %d %s", code, corps)
	}
	b, _ := os.ReadFile(filepath.Join(p.Journal, "x"))
	_ = b
	if code, _ := appelPont(t, h, "POST", "/v1/ecran/ouvrir", p.Jeton("outil"), ""); code != 403 {
		t.Fatalf("ouvrir sans écran : %d", code)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/ecran/ouvrir", p.Jeton("qr-code"), ""); code != 200 {
		t.Fatalf("ouvrir : %d", code)
	}
	if b, _ := os.ReadFile(FichierLancer); string(b) != "qr-code\n" {
		t.Fatalf("fichier lancer : %q", b)
	}
}
