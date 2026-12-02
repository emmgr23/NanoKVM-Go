package disposition

import (
	"path/filepath"
	"testing"
)

func TestCouranteEtChoisir(t *testing.T) {
	ancien := Fichier
	defer func() { Fichier = ancien }()
	Fichier = filepath.Join(t.TempDir(), "layout")
	if Courante() != "us" {
		t.Fatal("absent : us")
	}
	if Choisir("dvorak") {
		t.Fatal("inconnue acceptée")
	}
	if !Choisir("fr-mac") || Courante() != "fr-mac" {
		t.Fatal("fr-mac non retenue")
	}
}

func TestFrMac(t *testing.T) {
	if _, ok := Frappes("us", 'a'); ok {
		t.Fatal("us doit laisser la table de Sipeed")
	}
	cas := map[rune][]Frappe{
		'a': {{0, kQ}}, 'q': {{0, kA}}, 'z': {{0, kW}}, 'w': {{0, kZ}}, 'm': {{0, kPointVirgule}},
		'A': {{Maj, kQ}}, '1': {{Maj, k1}}, '0': {{Maj, k0}}, 'é': {{0, k2}}, '@': {{0, kGrave}},
		'.': {{Maj, kVirgule}}, '/': {{Maj, kPoint}}, ' ': {{0, kEspace}},
		'ê': {{0, kCrochetG}, {0, kE}}, 'Ê': {{0, kCrochetG}, {Maj, kE}}, 'ë': {{Maj, kCrochetG}, {0, kE}},
		'[': {{Alt | Maj, k5}},
	}
	for r, attendu := range cas {
		f, ok := Frappes("fr-mac", r)
		if !ok || len(f) != len(attendu) {
			t.Fatalf("%q : %v", r, f)
		}
		for i := range f {
			if f[i] != attendu[i] {
				t.Fatalf("%q : %v, attendu %v", r, f, attendu)
			}
		}
	}
	// Tout l'ASCII imprimable est couvert.
	for r := rune(32); r < 127; r++ {
		if _, ok := Frappes("fr-mac", r); !ok {
			t.Errorf("%q absent", r)
		}
	}
	// Deux caractères différents ne donnent jamais la même suite d'appuis.
	vus := map[string]rune{}
	for r, f := range frMac {
		k := ""
		for _, x := range f {
			k += string(rune(x.Mod)) + string(rune(x.Code))
		}
		if autre, ok := vus[k]; ok {
			t.Errorf("%q et %q donnent les mêmes appuis", r, autre)
		}
		vus[k] = r
	}
}
