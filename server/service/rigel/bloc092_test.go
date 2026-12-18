package rigel

import (
	"os"
	"path/filepath"
	"testing"
)

// 18/12 : réglage webcam resté allumé alors que le noyau l'a refusé ; il
// s'efface. Un refus pour une autre raison (périphérique absent) le garde.
func TestWebcamOublieeSiImpossible(t *testing.T) {
	d := t.TempDir()
	ab, ae := FichierUVCBoot, FichierUVCEtat
	defer func() { FichierUVCBoot, FichierUVCEtat = ab, ae }()
	FichierUVCBoot, FichierUVCEtat = filepath.Join(d, "uvc"), filepath.Join(d, "etat")
	w := &Webcam{}
	os.WriteFile(FichierUVCBoot, []byte("1"), 0o644)
	os.WriteFile(FichierUVCEtat, []byte("starting"), 0o644)
	if w.OublierSiImpossible() {
		t.Fatal("effacé sans refus du noyau")
	}
	os.WriteFile(FichierUVCEtat, []byte("this KVM's system has no USB webcam function (uvc), so the webcam cannot work on it"), 0o644)
	if !w.OublierSiImpossible() {
		t.Fatal("pas effacé")
	}
	if _, err := os.Stat(FichierUVCBoot); err == nil {
		t.Fatal("fichier encore là")
	}
}
