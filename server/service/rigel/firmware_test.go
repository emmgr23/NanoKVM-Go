package rigel

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestFirmwareGardeEtArchive(t *testing.T) {
	oldF, oldC, oldV := DossierFirmware, DossierCacheMaj, VersionInstallee
	defer func() { DossierFirmware, DossierCacheMaj, VersionInstallee = oldF, oldC, oldV }()
	DossierFirmware = filepath.Join(t.TempDir(), "firmware")
	DossierCacheMaj = t.TempDir()
	VersionInstallee = func() string { return "0.3.0" }

	if e := EtatDuFirmware(); e.Disponible {
		t.Fatal("copie annoncée avant d'exister")
	}
	src := filepath.Join(DossierCacheMaj, "nanokvm-go_0.3.0")
	_ = os.MkdirAll(src, 0o755)
	contenu := map[string]string{
		"kvmcomm_0.3.0_armhf.deb": "deb-a", "kvmcomm_0.3.0.json": "{}",
		"nanokvm-go_0.3.0_armhf.deb": "deb-b", "nanokvm-go_0.3.0.json": "{}",
	}
	for n, v := range contenu {
		_ = os.WriteFile(filepath.Join(src, n), []byte(v), 0o644)
	}
	// Une vieille copie d'une autre version doit partir.
	_ = os.MkdirAll(filepath.Join(DossierFirmware, "nanokvm-go_0.2.7"), 0o755)

	if copie, err := GarderFirmware("0.3.0"); err != nil || !copie {
		t.Fatalf("copie %v, %v", copie, err)
	}
	if copie, err := GarderFirmware("0.3.0"); err != nil || copie {
		t.Fatalf("deuxième appel : copie %v, %v", copie, err)
	}
	// Nouveau build, même numéro de version (cas du 17/12) : la copie suit.
	_ = os.WriteFile(filepath.Join(src, "nanokvm-go_0.3.0_armhf.deb"), []byte("deb-B"), 0o644)
	contenu["nanokvm-go_0.3.0_armhf.deb"] = "deb-B"
	if copie, err := GarderFirmware("0.3.0"); err != nil || !copie {
		t.Fatalf("nouveau build même version : copie %v, %v", copie, err)
	}
	if b, _ := os.ReadFile(filepath.Join(DossierFirmware, "nanokvm-go_0.3.0", "nanokvm-go_0.3.0_armhf.deb")); string(b) != "deb-B" {
		t.Fatalf("copie restée sur l'ancien build : %q", b)
	}
	if _, err := os.Stat(filepath.Join(DossierFirmware, "nanokvm-go_0.2.7")); err == nil {
		t.Fatal("ancienne copie gardée")
	}
	e := EtatDuFirmware()
	if !e.Disponible || e.Taille != 14 {
		t.Fatalf("%+v", e)
	}

	// L'archive a la forme du paquet hors ligne : dossier racine puis les
	// quatre fichiers, avec leur contenu.
	var buf bytes.Buffer
	if err := EcrireArchive(&buf, "0.3.0"); err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	var noms []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		noms = append(noms, h.Name)
		if h.Typeflag == tar.TypeReg {
			b, _ := io.ReadAll(tr)
			if string(b) != contenu[filepath.Base(h.Name)] {
				t.Fatalf("%s : %q", h.Name, b)
			}
		}
	}
	if len(noms) != 5 || noms[0] != "nanokvm-go_0.3.0/" {
		t.Fatalf("%v", noms)
	}

	// Paquet incomplet : pas de copie.
	_ = os.Remove(filepath.Join(src, "kvmcomm_0.3.0_armhf.deb"))
	_ = os.RemoveAll(DossierFirmware)
	if _, err := GarderFirmware("0.3.0"); err == nil {
		t.Fatal("paquet incomplet copié")
	}
}
