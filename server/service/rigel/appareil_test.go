package rigel

import (
	"path/filepath"
	"testing"
	"time"
)

func TestNomAppareilPropre(t *testing.T) {
	cas := map[string]string{
		"  iPhone d’Emmanuel ": "iPhone d’Emmanuel",
		"Mac\tmini\n":          "Macmini",
		"<script>":             "script",
		"":                     "",
		"abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGH": "abcdefghijklmnopqrstuvwxyz0123456789ABCD",
	}
	for entree, attendu := range cas {
		if got := NomAppareilPropre(entree); got != attendu {
			t.Errorf("%q : %q, attendu %q", entree, got, attendu)
		}
	}
}

func TestEcrireLireAppareil(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "run", "appareil")
	quand := time.Unix(1796050000, 0)
	if err := EcrireAppareil(chemin, "iPhone", quand); err != nil {
		t.Fatal(err)
	}
	nom, t2, err := LireAppareil(chemin)
	if err != nil || nom != "iPhone" || !t2.Equal(quand) {
		t.Fatalf("%q %v %v", nom, t2, err)
	}
	if _, _, err := LireAppareil(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("absent : erreur attendue")
	}
}
