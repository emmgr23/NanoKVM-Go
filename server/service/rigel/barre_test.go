package rigel

import (
	"path/filepath"
	"testing"
)

func TestBarre(t *testing.T) {
	ancien := FichierBarre
	defer func() { FichierBarre = ancien }()
	FichierBarre = filepath.Join(t.TempDir(), "toolbar.json")
	var b Barre
	if r := b.Lire(); r.Epingles != nil {
		t.Fatalf("rien de choisi attendu, %v", r.Epingles)
	}
	if err := b.Ecrire(ReglageBarre{Epingles: []string{"keyboard", "image", "pictureInPicture"}}); err != nil {
		t.Fatal(err)
	}
	if r := b.Lire(); len(r.Epingles) != 3 || r.Epingles[2] != "pictureInPicture" {
		t.Fatalf("relu %v", r.Epingles)
	}
	if err := b.Ecrire(ReglageBarre{Epingles: []string{}}); err != nil {
		t.Fatal(err)
	}
	if r := b.Lire(); r.Epingles == nil || len(r.Epingles) != 0 {
		t.Fatalf("liste vide perdue : %v", r.Epingles)
	}
	for _, mauvais := range [][]string{{"../x"}, {"a", "a"}, {""}} {
		if b.Ecrire(ReglageBarre{Epingles: mauvais}) == nil {
			t.Fatalf("accepté : %v", mauvais)
		}
	}
}
