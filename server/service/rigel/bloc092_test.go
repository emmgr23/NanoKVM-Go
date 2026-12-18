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

// 18/12, build 48 : l'adresse d'un canal accepté sortait à l'envers, et le
// « dernier appareil » gardé aussi. Valeurs relevées sur le boîtier.
func TestAdresseBluetoothAcceptee(t *testing.T) {
	brute := [6]byte{0xD7, 0x80, 0xEF, 0xCC, 0x13, 0x5C} // ordre du noyau
	if a := adresseAcceptee(brute); a != "5C:13:CC:EF:80:D7" {
		t.Fatalf("adresse %s", a)
	}
	cles := []CleLien{{Adresse: "5C:13:CC:EF:80:D7"}}
	if d := dernierCorrige("D7:80:EF:CC:13:5C", cles); d != "5C:13:CC:EF:80:D7" {
		t.Fatalf("dernier %s", d)
	}
	if d := dernierCorrige("5C:13:CC:EF:80:D7", cles); d != "5C:13:CC:EF:80:D7" {
		t.Fatalf("dernier juste modifié : %s", d)
	}
	if d := dernierCorrige("11:22:33:44:55:66", cles); d != "11:22:33:44:55:66" {
		t.Fatalf("adresse inconnue modifiée : %s", d)
	}
}
