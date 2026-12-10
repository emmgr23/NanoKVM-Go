package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRapportDemarrages(t *testing.T) {
	ancien := DossierDemarrages
	defer func() { DossierDemarrages = ancien }()
	DossierDemarrages = t.TempDir()
	ecrire := func(nom, v string) {
		if err := os.WriteFile(filepath.Join(DossierDemarrages, nom), []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Démarrage 4 bloqué (jamais « server up »), démarrage 5 en cours.
	ecrire("4.log", "1.20 boot 4, kernel 4.19.125\n2.10 waiting: usbdev.service(running) | server: non\nkernel: [ 3.1] dwc3: timeout\n")
	ecrire("5.log", "1.30 boot 5, kernel 4.19.125\n")
	ecrire("compteur", "5\n")
	l := RapportDemarrages("13.40")
	if len(l) != 4 || !strings.Contains(l[0], "boot 4") || !strings.Contains(l[3], "dwc3: timeout") {
		t.Fatalf("%q", l)
	}
	if b, _ := os.ReadFile(filepath.Join(DossierDemarrages, "5.log")); !strings.Contains(string(b), "13.40 server up") {
		t.Fatalf("marque absente : %q", b)
	}
	// Démarrage 5 a abouti : au 6, rien à signaler.
	ecrire("6.log", "1.10 boot 6\n")
	ecrire("compteur", "6")
	if l := RapportDemarrages("12.00"); l != nil {
		t.Fatalf("rien attendu, %q", l)
	}
}
