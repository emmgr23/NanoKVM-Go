package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRapportDemarrages(t *testing.T) {
	ancien := DossierDemarrages
	defer func() { DossierDemarrages = ancien }()
	DossierDemarrages = t.TempDir()
	ecrire := func(nom, v string) {
		if err := os.WriteFile(filepath.Join(DossierDemarrages, nom), []byte(v), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lire := func(nom string) string {
		b, _ := os.ReadFile(filepath.Join(DossierDemarrages, nom))
		return string(b)
	}

	// Rien sur le disque : le service n'a pas tourné, c'est dit.
	if l, p := RapportDemarrages("13.0"); !p || !strings.Contains(l[0], "did not run") {
		t.Fatalf("%v %q", p, l)
	}
	// Rien sur le disque juste après l'installation (boîtier allumé depuis
	// longtemps) : pas une alerte.
	if l, p := RapportDemarrages("5000.0"); p || !strings.Contains(l[0], "next power on") {
		t.Fatalf("%v %q", p, l)
	}

	// Démarrages 3 et 4 bloqués (jamais « server up »), 5 en cours.
	ecrire("3.log", "1.10 boot 3\nkernel: [ 2.0] mmc0: error\n")
	ecrire("4.log", "1.20 boot 4, kernel 4.19.125\n2.10 waiting: usbdev.service(running) | server: non\nkernel: [ 3.1] dwc3: timeout\n")
	ecrire("5.log", "1.30 boot 5, kernel 4.19.125\n")
	l, p := RapportDemarrages("13.40")
	texte := strings.Join(l, "\n")
	if !p || !strings.Contains(l[0], "start 5 traced from 1 s") || !strings.Contains(texte, "start 3 never") ||
		!strings.Contains(texte, "start 4 never") || !strings.Contains(texte, "dwc3: timeout") {
		t.Fatalf("%q", l)
	}
	if !strings.Contains(lire("5.log"), "13.40 server up") || !strings.Contains(lire("4.log"), marqueSignale) {
		t.Fatal("marques absentes")
	}

	// Démarrage 6 normal : une ligne d'état, pas d'alerte, rien redit.
	ecrire("6.log", "1.10 boot 6\n")
	if l, p := RapportDemarrages("12.00"); p || len(l) != 1 || !strings.Contains(l[0], "start 6 traced") {
		t.Fatalf("%v %q", p, l)
	}

	// Serveur relancé seul longtemps après, sur le même démarrage : pas une
	// alerte.
	if l, p := RapportDemarrages("3600.00"); p || !strings.Contains(l[0], "server restarted on start 6") {
		t.Fatalf("%v %q", p, l)
	}

	// Démarrage 7 : le service de trace n'a pas tourné (sa dernière trace
	// date d'un démarrage d'il y a longtemps sans « server up »).
	ecrire("7.log", "1.10 boot 7\n")
	if l, p := RapportDemarrages("900.00"); !p || !strings.Contains(l[0], "no trace for this start") {
		t.Fatalf("%v %q", p, l)
	}

	// Démarrage 8 : serveur lancé, mais l'écran jamais (le logo reste) :
	// signalé dès la fin de sa trace, puis plus au démarrage suivant.
	ecrire("8.log", "1.10 boot 8\n13.0 server up\n2.0 waiting: none | screen app: non\nkvmcommd: Restart: /x/kvm_ui\n181.0 "+finIncomplete+" screen-app\n")
	l, _ = RapportDemarrages("1.0")
	_ = l
	if c := ControleDemarrageCourant(); len(c) == 0 || !strings.Contains(c[0], "start 8 reached the server, but the screen") ||
		!strings.Contains(strings.Join(c, "\n"), "kvmcommd: Restart") {
		t.Fatalf("%q", c)
	}
	if c := ControleDemarrageCourant(); c != nil {
		t.Fatalf("signalé deux fois : %q", c)
	}

	ecrire("9.log", "1.0 boot 9\nkernel: [   14.763498] key: 00000000: dc b2 6f 52\n")
	if s := TexteDemarrages(); strings.Contains(s, "dc b2") {
		t.Fatalf("clé Wi-Fi recopiée : %q", s)
	}
	if s := TexteDemarrages(); !strings.Contains(s, "===== start 3 =====") || !strings.Contains(s, "===== start 6 =====") {
		t.Fatalf("%q", s)
	}
}
