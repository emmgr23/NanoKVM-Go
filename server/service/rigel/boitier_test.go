package rigel

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ecrireSys(t *testing.T, racine, chemin, contenu string) {
	t.Helper()
	p := filepath.Join(racine, chemin)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Vérifications locales sur un faux /proc et /sys : vidéo, USB, passerelle,
// Bluetooth absent puis présent.
func TestDiagnosticLocal(t *testing.T) {
	r := t.TempDir()
	ancien := RacineSys
	RacineSys = r
	defer func() { RacineSys = ancien }()
	ecrireSys(t, r, "/proc/lt7911_info/status", "appear")
	ecrireSys(t, r, "/proc/lt7911_info/width", "2560")
	ecrireSys(t, r, "/proc/lt7911_info/height", "1440")
	ecrireSys(t, r, "/proc/lt7911_info/fps", "60")
	ecrireSys(t, r, "/sys/class/udc/4340000.usb/state", "configured")
	ecrireSys(t, r, "/proc/net/route", "Iface\tDestination\tGateway\nwlan0\t00000000\t0108A8C0\n")
	if v := verifVideo(); !v.OK || v.Detail != "2560x1440 60 fps" {
		t.Fatal(v)
	}
	if v := verifUSB(); !v.OK {
		t.Fatal(v)
	}
	if g := passerelle(); g != "192.168.8.1" {
		t.Fatal(g)
	}
	ecrireSys(t, r, "/sys/class/rfkill/rfkill0/type", "bluetooth")
	ecrireSys(t, r, "/sys/class/rfkill/rfkill0/soft", "1")
	if v := verifBluetooth(); v.OK || !strings.Contains(v.Detail, "soft=1") {
		t.Fatal(v)
	}
	ecrireSys(t, r, "/sys/class/bluetooth/hci0/type", "")
	if v := verifBluetooth(); !v.OK || v.Detail != "hci0" {
		t.Fatal(v)
	}
}

// Sauvegarde puis restauration : la clé SSH reste, le PIN n'est pas sauvé,
// une valeur refusée n'écrit rien.
func TestSauvegardeAllerRetour(t *testing.T) {
	newDeviceSandbox(t) // the device settings must not touch this machine
	d := t.TempDir()
	anciens := []string{FichierReglagesEcran, cheminFuseau, FichierServicesActifs, FichierConfigMac, FichierConfiance, FichierMacros, FichierScenarios, FichierGuetteurs, FichierTaches}
	defer func() {
		FichierReglagesEcran, cheminFuseau, FichierServicesActifs, FichierConfigMac, FichierConfiance = anciens[0], anciens[1], anciens[2], anciens[3], anciens[4]
		FichierMacros, FichierScenarios, FichierGuetteurs, FichierTaches = anciens[5], anciens[6], anciens[7], anciens[8]
	}()
	f := func(n string) string { return filepath.Join(d, n) }
	FichierReglagesEcran, cheminFuseau, FichierServicesActifs, FichierConfigMac, FichierConfiance = f("rigel.conf"), f("tz"), f("services.json"), f("mac.json"), f("confiance")
	FichierMacros, FichierScenarios, FichierGuetteurs, FichierTaches = f("m.json"), f("s.json"), f("g.json"), f("t.json")
	ancienBoot, ancienneBarre := DossierBoot, FichierBarre
	defer func() { DossierBoot, FichierBarre = ancienBoot, ancienneBarre }()
	DossierBoot, FichierBarre = d, f("toolbar.json")
	// Version 3 (11/12) : barre d'outils et nombre de lecteurs en plus.
	os.WriteFile(f("rigel.luns"), []byte("2\n"), 0o644)
	// Version 4 (25/12) : le réseau USB.
	os.WriteFile(f("usb.ncm"), nil, 0o644)
	_ = (&Barre{}).Ecrire(ReglageBarre{Epingles: []string{"keyboard", "image"}})
	os.WriteFile(FichierReglagesEcran, []byte("langue=fr\ntheme=2\npublique=1\npin=secret\n"), 0o600)
	os.WriteFile(FichierConfigMac, []byte(`{"user":"emm","host_key":"SHA256:abc"}`), 0o600)
	os.WriteFile(FichierConfiance, []byte("approuve\n"), 0o600)
	_ = ecrireListe(FichierMacros, []Macro{{ID: "m", Nom: "M", Texte: "x"}})
	s := Exporter()
	if s.Ecran["pin"] != "" || s.Ecran["theme"] != "2" || s.Ecran["publique"] != "1" || s.UserMac != "emm" || len(s.Macros) != 1 || s.Confiance != "approuve" {
		t.Fatalf("%+v", s)
	}
	if s.Version != 5 || s.Lecteurs != 2 || len(s.Barre) != 2 || !s.ReseauUSB {
		t.Fatalf("version 5 : %+v", s)
	}
	os.Remove(FichierMacros)
	os.Remove(f("rigel.luns"))
	os.Remove(f("usb.ncm"))
	_ = (&Barre{}).Ecrire(ReglageBarre{Epingles: []string{}})
	s.Ecran["theme"] = "3"
	faits, err := Restaurer(s)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(FichierReglagesEcran)
	if !strings.Contains(string(b), "theme=3") || !strings.Contains(string(b), "pin=secret") {
		t.Fatalf("écran : %s", b)
	}
	if m, _ := os.ReadFile(FichierConfigMac); !strings.Contains(string(m), "SHA256:abc") {
		t.Fatalf("clé du Mac perdue : %s", m)
	}
	if len(lireListe[Macro](FichierMacros)) != 1 || !strings.Contains(strings.Join(faits, ","), "macros") {
		t.Fatal("macros pas restaurées", faits)
	}
	if b, _ := os.ReadFile(f("rigel.luns")); strings.TrimSpace(string(b)) != "2" {
		t.Fatalf("lecteurs : %q", b)
	}
	if r := (&Barre{}).Lire(); len(r.Epingles) != 2 || r.Epingles[1] != "image" {
		t.Fatalf("barre : %v", r.Epingles)
	}
	if _, err := os.Stat(f("usb.ncm")); err != nil {
		t.Fatal("réseau USB pas restauré")
	}
	if _, err := os.Stat(f("usb.ncm.choisi")); err != nil {
		t.Fatal("choix du réseau USB pas marqué : usbdev.sh le remettrait par défaut")
	}
	// Une sauvegarde de version 3 ne touche pas au réseau USB.
	v3 := s
	v3.Version, v3.ReseauUSB = 3, false
	if _, err := Restaurer(v3); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f("usb.ncm")); err != nil {
		t.Fatal("réseau USB effacé par une sauvegarde de version 3")
	}
	s.Ecran["theme"] = "9"
	if _, err := Restaurer(s); err == nil {
		t.Fatal("thème 9 accepté")
	}
	if _, err := Restaurer(Sauvegarde{Version: 7}); err == nil {
		t.Fatal("version 7 acceptée")
	}
	_ = context.Background
}
