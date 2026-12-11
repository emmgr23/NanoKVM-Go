package application

// Rigel (11/12) : la copie du firmware que Rigel propose au téléchargement
// (service/rigel/firmware.go) doit passer le contrôle de forme de la mise à
// jour hors ligne, sinon elle ne servirait à rien le jour où il faut la
// réinstaller.

import (
	"os"
	"path/filepath"
	"testing"

	"NanoKVM-Server/service/rigel"
)

func TestRigelFirmwareArchiveIsAcceptedOffline(t *testing.T) {
	oldF, oldC := rigel.DossierFirmware, rigel.DossierCacheMaj
	defer func() { rigel.DossierFirmware, rigel.DossierCacheMaj = oldF, oldC }()
	rigel.DossierFirmware = filepath.Join(t.TempDir(), "firmware")
	rigel.DossierCacheMaj = t.TempDir()
	src := filepath.Join(rigel.DossierCacheMaj, "nanokvm-go_0.3.0")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"kvmcomm_0.3.0_armhf.deb", "kvmcomm_0.3.0.json", "nanokvm-go_0.3.0_armhf.deb", "nanokvm-go_0.3.0.json"} {
		if err := os.WriteFile(filepath.Join(src, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := rigel.GarderFirmware("0.3.0"); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "nanokvm-go_0.3.0.tar.gz")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	if err := rigel.EcrireArchive(f, "0.3.0"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	v, err := discoverOfflineApplicationArchiveVersion(archive)
	if err != nil || v != "0.3.0" {
		t.Fatalf("version %q, %v", v, err)
	}
}
