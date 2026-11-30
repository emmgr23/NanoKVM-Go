package rigel

import (
	"testing"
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
