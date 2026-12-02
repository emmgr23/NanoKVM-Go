package ai

import (
	"path/filepath"
	"testing"

	"NanoKVM-Server/service/disposition"
)

func TestBuildTypeReportsLayouts(t *testing.T) {
	ancien := disposition.Fichier
	defer func() { disposition.Fichier = ancien }()
	disposition.Fichier = filepath.Join(t.TempDir(), "l")
	r, skipped := buildTypeReports("a1")
	if len(r) != 4 || r[0][2] != 4 || len(skipped) != 0 {
		t.Fatalf("us : %v %v", r, skipped)
	}
	disposition.Choisir("fr-mac")
	r, _ = buildTypeReports("aê")
	// a -> touche Q (0x14) ; ê -> ^ puis e : 3 appuis, 6 rapports.
	if len(r) != 6 || r[0][2] != 0x14 || r[2][2] != 0x2f || r[4][2] != 0x08 {
		t.Fatalf("fr-mac : %v", r)
	}
}
