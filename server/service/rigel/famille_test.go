package rigel

import (
	"strings"
	"testing"
)

func TestFamilleMac(t *testing.T) {
	cas := map[string]string{
		"MacBookPro18,2": "MacBook Pro", // M1 Max 16 pouces
		"MacBookPro18,4": "MacBook Pro",
		"MacBookAir10,1": "MacBook Air",
		"Macmini9,1":     "Mac mini",
		"iMac21,1":       "iMac",
		"iMacPro1,1":     "iMac Pro",
		"MacPro7,1":      "Mac Pro",
		"MacBook10,1":    "MacBook",
		"Mac14,3":        "Mac mini",
		"Mac16,10":       "Mac mini",
		"Mac15,9":        "MacBook Pro",
		"Mac13,1":        "Mac Studio",
		"Mac99,1":        "Mac", // récent, absent de la table
		"MacBookPro":     "",
		"MacBookProX,1":  "",
		"iPhone17,2":     "",
		"":               "",
		"Windows":        "",
	}
	for modele, attendu := range cas {
		if n := FamilleMac(modele); n != attendu {
			t.Errorf("FamilleMac(%q) = %q, attendu %q", modele, n, attendu)
		}
	}
}

func TestAffichageHote(t *testing.T) {
	cas := []struct {
		h            Hote
		nom, systeme string
	}{
		{Hote{IP: "10.47.127.100", Modele: "MacBookPro18,2", NomDHCP: "Emms-MacBook-Pro"}, "MacBook Pro", "macOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "Emms-MacBook-Pro"}, "MacBook Pro", "macOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "MacBook-Air-de-Emm"}, "MacBook Air", "macOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "Mac-mini"}, "Mac mini", "macOS"},
		{Hote{IP: "10.47.127.100", NomBonjour: "Emm’s Mac mini"}, "Mac mini", "macOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "DESKTOP-4F2K9QA"}, "PC Windows", "Windows"},
		// Mesuré le 02/12 sur le Mac d'Emm (journal, source « hote »).
		{Hote{IP: "10.47.127.100", NomDHCP: "Emms-MBP"}, "MacBook Pro", "macOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "Emms-MBA"}, "MacBook Air", "macOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "MBPeter"}, "", ""},
		{Hote{IP: "10.47.127.100", NomDHCP: "LAPTOP-AB12CD3"}, "PC Windows", "Windows"},
		{Hote{IP: "10.47.127.100", NomDHCP: "ubuntu"}, "", ""},
		{Hote{IP: "10.47.127.100", Modele: "iPad13,8"}, "iPad", "iPadOS"},
		{Hote{IP: "10.47.127.100", Modele: "iPhone18,2"}, "iPhone", "iOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "iPad"}, "iPad", "iPadOS"},
		{Hote{IP: "10.47.127.100", NomDHCP: "iPhone-de-Emm"}, "iPhone", "iOS"},
		{Hote{IP: "10.47.127.100", NomBonjour: "iPad de Emm"}, "iPad", "iPadOS"},
		{Hote{IP: "10.47.127.100"}, "", ""},
		{Hote{}, "", ""},
	}
	for _, c := range cas {
		if n, s := AffichageHote(c.h); n != c.nom || s != c.systeme {
			t.Errorf("AffichageHote(%+v) = %q, %q ; attendu %q, %q", c.h, n, s, c.nom, c.systeme)
		}
	}
}

func TestLigneHoteSixChamps(t *testing.T) {
	l := Hote{IP: "10.47.127.100", NomDHCP: "x", NomBonjour: "Emm", Modele: "Mac14,3"}.ligne()
	champs := strings.Split(strings.TrimSuffix(l, "\n"), "\t")
	if len(champs) != 6 || champs[4] != "Mac mini" || champs[5] != "macOS" {
		t.Fatalf("ligne = %q", l)
	}
}

func TestGarderBonjour(t *testing.T) {
	avant := Hote{IP: "10.47.127.100", NomBonjour: "Emm", Modele: "MacBookPro18,2"}
	if h := garderBonjour(avant, Hote{IP: "10.47.127.100"}); h.Modele != "MacBookPro18,2" {
		t.Fatalf("réponse perdue : modèle effacé (%+v)", h)
	}
	if h := garderBonjour(avant, Hote{IP: "10.47.127.101"}); h.Modele != "" {
		t.Fatalf("autre adresse : ancien modèle gardé (%+v)", h)
	}
	if h := garderBonjour(avant, Hote{}); h.Modele != "" {
		t.Fatalf("débranché : ancien modèle gardé (%+v)", h)
	}
}

func TestHotePublic(t *testing.T) {
	h := hotePublic([]byte("10.47.127.100\tx\tEmm\tMac14,3\tMac mini\tmacOS\n"))
	if h["name"] != "Mac mini" || h["system"] != "macOS" || h["ip"] != "10.47.127.100" || h["model"] != "Mac14,3" {
		t.Fatalf("champs : %v", h)
	}
	if h := hotePublic([]byte("10.47.127.100\tx\ty\tMac14,3\n")); h["name"] != "" {
		t.Fatalf("4 champs : %v", h)
	}
	if h := hotePublic(nil); h["name"] != "" || h["ip"] != "" {
		t.Fatalf("absent : %v", h)
	}
}
