package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIAEcran(t *testing.T) {
	d := t.TempDir()
	anciens := []string{FichierEtatIA, FichierDemandeIA, FichierConfiance}
	defer func() { FichierEtatIA, FichierDemandeIA, FichierConfiance = anciens[0], anciens[1], anciens[2] }()
	FichierEtatIA, FichierDemandeIA, FichierConfiance = filepath.Join(d, "etat"), filepath.Join(d, "demande"), filepath.Join(d, "conf")
	act := filepath.Join(d, "act")
	_ = os.WriteFile(act, []byte("1796000000\tmac_run: ls\n"), 0o644)
	coupe, memfab := false, false
	h := HooksIA{
		Etat:       func() (bool, bool, error) { return !coupe, memfab, nil },
		CouperMCP:  func() error { coupe = true; return nil },
		MemFab:     func(on bool) error { memfab = on; return nil },
		Journal:    d,
		FichierAct: act,
	}
	for _, dem := range []string{"confiance=lecture", "mcp=1", "mcp=0", "memfab=1"} {
		_ = os.WriteFile(FichierDemandeIA, []byte(dem+"\n"), 0o644)
		h.TraiterDemande()
		if _, err := os.Stat(FichierDemandeIA); err == nil {
			t.Fatalf("demande %s non effacée", dem)
		}
	}
	h.EcrireEtat(5, 7)
	b, _ := os.ReadFile(FichierEtatIA)
	want := "mcp=0\nmemfab=1\nconfiance=lecture\nderniere=mac_run: ls\nderniere_t=1796000000\nmemfab_octets=5\nmemfab_derniere=7\n"
	if string(b) != want {
		t.Fatalf("état :\n%s", b)
	}
	_ = os.MkdirAll(filepath.Join(d, "m", "x"), 0o755)
	_ = os.WriteFile(filepath.Join(d, "m", "x", "a"), []byte(strings.Repeat("a", 100)), 0o644)
	if n, last := TailleDossier(filepath.Join(d, "m")); n != 100 || last == 0 {
		t.Fatalf("taille %d %d", n, last)
	}
}
