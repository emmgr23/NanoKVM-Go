package rigel

import (
	"os"
	"path/filepath"
	"testing"
)

// Rejoue la mesure du 08/12 : image montée par le menu Stockage, script de
// redémarrage qui recrée disk0 vide, puis remise par Rigel.
func TestPrincipalRemisApresRedemarrage(t *testing.T) {
	racine := t.TempDir()
	donnees := t.TempDir()
	ancienneRacine, ancienRebranche := RacineGadget, rebrancherUDC
	defer func() { RacineGadget, rebrancherUDC = ancienneRacine, ancienRebranche }()
	RacineGadget = racine
	rebranche := 0
	rebrancherUDC = func() error { rebranche++; return nil }

	lun := filepath.Join(racine, "functions/mass_storage.disk0/lun.0")
	ecrireT := func(chemin, v string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(chemin, []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	image := filepath.Join(donnees, "rigel-a.img")
	ecrireT(image, "x")
	ecrireT(filepath.Join(racine, "configs/c.1/mass_storage.disk0"), "")
	ecrireT(filepath.Join(lun, "file"), image+"\n")
	ecrireT(filepath.Join(lun, "ro"), "1\n")
	ecrireT(filepath.Join(lun, "cdrom"), "0\n")
	ecrireT(filepath.Join(lun, "inquiry_string"), "sipeed  rigel-a         1.00\n")
	ecrireT(filepath.Join(racine, "strings/0x409/product"), "rigel-a\n")

	s := SauverPrincipal()
	if s.Fichier != image || s.Lecture != "1" {
		t.Fatalf("sauvé %+v", s)
	}
	// Le script recrée disk0 sans fichier et avec les noms par défaut.
	ecrireT(filepath.Join(lun, "file"), "")
	ecrireT(filepath.Join(lun, "ro"), "0")
	ecrireT(filepath.Join(lun, "inquiry_string"), "sipeed  Flash Drive     1.00")
	if err := RemettrePrincipal(s); err != nil {
		t.Fatal(err)
	}
	if got := lireFichierTexte(filepath.Join(lun, "file")); got != image {
		t.Fatalf("fichier %q", got)
	}
	if got := lireFichierTexte(filepath.Join(lun, "ro")); got != "1" {
		t.Fatalf("ro %q", got)
	}
	if got := lireFichierTexte(filepath.Join(lun, "inquiry_string")); got != "sipeed  rigel-a         1.00" {
		t.Fatalf("nom %q", got)
	}
	if rebranche != 1 {
		t.Fatalf("rebranché %d fois", rebranche)
	}
	// Deuxième appel : le fichier est là, rien ne bouge.
	if err := RemettrePrincipal(s); err != nil || rebranche != 1 {
		t.Fatalf("second appel : %v, %d", err, rebranche)
	}
	// Image supprimée entre temps : rien n'est remis.
	ecrireT(filepath.Join(lun, "file"), "")
	_ = os.Remove(image)
	if err := RemettrePrincipal(s); err != nil || rebranche != 1 || lireFichierTexte(filepath.Join(lun, "file")) != "" {
		t.Fatal("image absente remise")
	}
	// Aucune image montée : rien à sauver.
	if s := SauverPrincipal(); s.Fichier != "" {
		t.Fatalf("vide attendu, %+v", s)
	}
}

func TestNomDeLecteur(t *testing.T) {
	if got := nomDeLecteur("/data/rigel-b.img"); got != "sipeed  rigel-b         1.00" {
		t.Fatalf("%q", got)
	}
	if got := nomDeLecteur("/data/un-nom-vraiment-tres-long.iso"); got != "sipeed  un-nom-vraiment-1.00" {
		t.Fatalf("%q", got)
	}
}
