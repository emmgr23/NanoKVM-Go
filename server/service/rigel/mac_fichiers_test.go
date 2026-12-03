package rigel

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Faux Mac : les commandes tournent dans bash avec un HOME temporaire, les
// outils de macOS remplacés par leurs équivalents Linux (base64 -D, stat -f,
// pbcopy et pbpaste sur un fichier).
func macLocal(t *testing.T) (*Mac, string, *int) {
	t.Helper()
	d := t.TempDir()
	home := filepath.Join(d, "home")
	_ = os.MkdirAll(filepath.Join(home, "Desktop"), 0o755)
	m := &Mac{FichierCle: filepath.Join(d, "cle"), FichierConfig: filepath.Join(d, "mac.json"),
		AdresseMac: func() string { return "10.47.127.100" }}
	appels := 0
	m.executer = func(ctx context.Context, _, _ string, _ ed25519.PrivateKey, _, cmd string, _ time.Duration) ([]byte, int, string, error) {
		appels++
		if len(cmd) > 128<<10 {
			t.Fatalf("commande de %d octets, au delà de 128 Ko", len(cmd))
		}
		r := strings.NewReplacer("base64 -D", "base64 -d", "stat -f %z", "stat -c %s",
			"stat -f '%HT|%z|%N'", "stat -c '%F|%s|%n'", "pbcopy", "cat > "+d+"/pp", "pbpaste", "cat "+d+"/pp")
		c := exec.CommandContext(ctx, "bash", "-c", r.Replace(cmd))
		c.Env = append(os.Environ(), "HOME="+home)
		out, err := c.CombinedOutput()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			return nil, 0, "", err
		}
		return out, code, "SHA256:x", nil
	}
	_ = m.RegleUtilisateur("emm")
	return m, home, &appels
}

func TestPressePapiersEtFichiers(t *testing.T) {
	m, home, appels := macLocal(t)
	ctx := context.Background()
	texte := "Bonjour, l'été à Lisbonne : 東京 \"ok\""
	if err := m.EcrirePressePapiers(ctx, texte); err != nil {
		t.Fatal(err)
	}
	if got, err := m.LirePressePapiers(ctx); err != nil || got != texte {
		t.Fatalf("presse-papiers %q %v", got, err)
	}
	// 600 Ko : sept morceaux de 90 Ko au plus, nom pris : « (2) ».
	data := bytes.Repeat([]byte("abcdefghij"), 60000)
	_ = os.WriteFile(filepath.Join(home, "Desktop", "note l'été.txt"), []byte("x"), 0o644)
	avant := *appels
	nom, err := m.EnvoyerFichier(ctx, "~/Desktop", "../../note l'été.txt", data)
	if err != nil || nom != "note l'été (2).txt" {
		t.Fatalf("envoi : %q %v", nom, err)
	}
	if n := *appels - avant; n != 8 {
		t.Fatalf("%d appels, attendu 1 + 7 morceaux", n)
	}
	if b, _ := os.ReadFile(filepath.Join(home, "Desktop", nom)); !bytes.Equal(b, data) {
		t.Fatalf("contenu envoyé différent (%d octets)", len(b))
	}
	relu, err := m.LireFichier(ctx, "~/Desktop/"+nom)
	if err != nil || !bytes.Equal(relu, data) {
		t.Fatalf("relecture : %d octets, %v", len(relu), err)
	}
	l, err := m.ListerMac(ctx, "~/Desktop")
	if err != nil || len(l) != 2 {
		t.Fatalf("liste : %+v %v", l, err)
	}
	if _, err := m.EnvoyerFichier(ctx, "~/Desktop", "gros", make([]byte, fichierMax+1)); err == nil {
		t.Fatal("fichier trop gros accepté")
	}
	if urlNom("été 1.txt") != "%C3%A9t%C3%A9%201.txt" {
		t.Fatal(urlNom("été 1.txt"))
	}
}
