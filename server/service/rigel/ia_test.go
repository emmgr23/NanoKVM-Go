package rigel

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCategorieCommande(t *testing.T) {
	cas := map[string]int{
		"ls -la ~/Desktop":                          CatLecture,
		"sw_vers; uptime":                           CatLecture,
		"ps aux | grep Xcode | head -n 5":           CatLecture,
		"df -h / 2>&1":                              CatLecture,
		"brew outdated":                             CatLecture,
		"git status && git log -3":                  CatLecture,
		"defaults read com.apple.dock":              CatLecture,
		"log show --last 5m":                        CatLecture,
		"LANG=C ls":                                 CatLecture,
		"/bin/ls /Applications":                     CatLecture,
		"brew upgrade":                              CatEcriture,
		"touch ~/a.txt":                             CatEcriture,
		"echo hi > ~/a.txt":                         CatEcriture,
		"echo hi | tee ~/a.txt":                     CatEcriture,
		"open -a Safari":                            CatEcriture,
		"sed -i '' s/a/b/ f":                        CatEcriture,
		"defaults write com.apple.dock tilesize 40": CatEcriture,
		"rm -rf ~/Library/Caches":                   CatDestructive,
		"ls; rm x":                                  CatDestructive,
		"sudo softwareupdate -ia":                   CatDestructive,
		"diskutil eraseDisk APFS X disk4":           CatDestructive,
		"killall Dock":                              CatDestructive,
		"security find-generic-password -s x -w":    CatDestructive,
		"git push --force":                          CatDestructive,
		"echo $(rm -rf ~)":                          CatDestructive,
		"inconnu --foo":                             CatEcriture,
	}
	for c, attendu := range cas {
		if g := CategorieCommande(c); g != attendu {
			t.Errorf("%q : %s, attendu %s", c, nomsCategorie[g], nomsCategorie[attendu])
		}
	}
}

func TestConfiance(t *testing.T) {
	ancien := FichierConfiance
	defer func() { FichierConfiance = ancien }()
	FichierConfiance = filepath.Join(t.TempDir(), "c")
	if LireConfiance() != ConfianceApprouve {
		t.Fatal("défaut : approuve")
	}
	if ChoisirConfiance("tout") == nil {
		t.Fatal("niveau inconnu accepté")
	}
	_ = ChoisirConfiance(ConfianceLecture)
	if LireConfiance() != ConfianceLecture {
		t.Fatal("lecture non retenue")
	}
}

func nouvelleIATest(t *testing.T) (*IA, *[]string, string) {
	t.Helper()
	d := t.TempDir()
	m := &Mac{FichierCle: filepath.Join(d, "cle"), FichierConfig: filepath.Join(d, "mac.json"),
		AdresseMac: func() string { return "10.47.127.100" }}
	var cmds []string
	m.executer = func(_ context.Context, _, _ string, _ ed25519.PrivateKey, _, cmd string, _ time.Duration) ([]byte, int, string, error) {
		cmds = append(cmds, cmd)
		return []byte("ok\n"), 0, "SHA256:x", nil
	}
	_ = m.RegleUtilisateur("emm")
	acc := filepath.Join(d, "accord")
	p := &Pont{Journal: d, Mac: m, Accords: &Accords{Dossier: acc, Journal: d, delai: 2 * time.Second},
		jetons: map[string]string{}, parAppli: map[string]string{}}
	ia := &IA{Pont: p, Journal: d, FichierActivite: filepath.Join(d, "activite"), maintenant: time.Now}
	return ia, &cmds, acc
}

func TestMacRunEchelle(t *testing.T) {
	ancien := FichierConfiance
	defer func() { FichierConfiance = ancien }()
	FichierConfiance = filepath.Join(t.TempDir(), "c")
	ia, cmds, acc := nouvelleIATest(t)
	appel := func(c string) (map[string]any, error) {
		b, _ := json.Marshal(map[string]string{"command": c})
		r, err := ia.macRun(context.Background(), b)
		var m map[string]any
		_ = json.Unmarshal(r, &m)
		return m, err
	}
	// Approuvé (défaut) : la lecture passe sans accord.
	if r, err := appel("ls ~"); err != nil || r["category"] != "read" {
		t.Fatalf("lecture : %v %v", r, err)
	}
	// Écriture : accord demandé ; refusé sur l'écran, rien n'est lancé.
	repondreEcran(t, acc, false)
	n := len(*cmds)
	if _, err := appel("touch ~/x"); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("écriture refusée : %v", err)
	}
	if len(*cmds) != n {
		t.Fatal("commande lancée malgré le refus")
	}
	repondreEcran(t, acc, true)
	if _, err := appel("touch ~/x"); err != nil {
		t.Fatalf("écriture autorisée : %v", err)
	}
	// Lecture seule : l'écriture est refusée sans même demander.
	_ = ChoisirConfiance(ConfianceLecture)
	if _, err := appel("touch ~/y"); err == nil || !strings.Contains(err.Error(), "read-only") {
		t.Fatalf("lecture seule : %v", err)
	}
	// Autonome : l'écriture passe, le destructif demande encore.
	_ = ChoisirConfiance(ConfianceAutonome)
	if _, err := appel("touch ~/z"); err != nil {
		t.Fatalf("autonome écriture : %v", err)
	}
	repondreEcran(t, acc, false)
	if _, err := appel("rm -rf ~/z"); err == nil {
		t.Fatal("autonome destructif sans accord")
	}
	if b, _ := os.ReadFile(ia.FichierActivite); !strings.Contains(string(b), "touch ~/z") && !strings.Contains(string(b), "rm -rf") {
		t.Fatalf("activité : %q", b)
	}
}

func jpegUni(t *testing.T, v uint8, carre bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			c := v
			if carre && x > 100 && x < 220 && y > 40 && y < 140 {
				c = 255 - v
			}
			img.Set(x, y, color.RGBA{c, c, c, 255})
		}
	}
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, &jpeg.Options{Quality: 70})
	return b.Bytes()
}

func TestEmpreinteEtActAndWait(t *testing.T) {
	a, b := jpegUni(t, 40, false), jpegUni(t, 40, false)
	ea, _ := Empreinte(a)
	eb, _ := Empreinte(b)
	if Ecart(ea, eb) > seuilChangement {
		t.Fatal("même image : changement vu")
	}
	ec, _ := Empreinte(jpegUni(t, 40, true))
	if Ecart(ea, ec) <= seuilChangement {
		t.Fatalf("fenêtre ouverte : changement non vu (%.2f)", Ecart(ea, ec))
	}
	ia, _, _ := nouvelleIATest(t)
	n := 0
	ia.Pont.Capture = func(context.Context) ([]byte, error) {
		n++
		if n > 3 {
			return jpegUni(t, 40, true), nil
		}
		return a, nil
	}
	var touches []string
	ia.Pont.Touches = func(k []string) error { touches = k; return nil }
	r, err := ia.actAndWait(context.Background(), json.RawMessage(`{"keys":["MetaLeft","Space"],"timeout_ms":3000}`))
	if err != nil || !strings.Contains(string(r), `"changed":true`) || len(touches) != 2 {
		t.Fatalf("act_and_wait : %s %v", r, err)
	}
	ia.Pont.Capture = func(context.Context) ([]byte, error) { return a, nil }
	r, _ = ia.actAndWait(context.Background(), json.RawMessage(`{"timeout_ms":700}`))
	if !strings.Contains(string(r), `"changed":false`) {
		t.Fatalf("sans changement : %s", r)
	}
}
