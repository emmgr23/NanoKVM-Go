package rigel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func preparerIntegrite(t *testing.T) (string, func()) {
	t.Helper()
	racine := t.TempDir()
	etat := t.TempDir()
	anc := []any{RacineIntegrite, FichierIntegrite, FichierGraine, FichierEtatIntegrite, DossiersIntegrite, FichierChienGardeOrion}
	RacineIntegrite = racine
	FichierIntegrite = filepath.Join(etat, "reference.json")
	FichierIntegriteV1 = ""
	FichierGraine = filepath.Join(etat, "reference.sha256")
	FichierEtatIntegrite = filepath.Join(etat, "etat.json")
	FichierChienGardeOrion = filepath.Join(racine, "etc/systemd/system.conf.d/orion-watchdog.conf")
	DossiersIntegrite = []string{"usr", "boot"}
	// os.Chtimes ne règle que le mtime : les tests datent par le mtime.
	ancDate := dateFichier
	dateFichier = func(info fs.FileInfo) int64 { return info.ModTime().UnixNano() }
	return racine, func() {
		dateFichier = ancDate
		RacineIntegrite = anc[0].(string)
		FichierIntegrite = anc[1].(string)
		FichierGraine = anc[2].(string)
		FichierEtatIntegrite = anc[3].(string)
		DossiersIntegrite = anc[4].([]string)
		FichierChienGardeOrion = anc[5].(string)
	}
}

func ecrireDate(t *testing.T, chemin, contenu string, date time.Time) {
	t.Helper()
	_ = os.MkdirAll(filepath.Dir(chemin), 0o755)
	if err := os.WriteFile(chemin, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(chemin, date, date); err != nil {
		t.Fatal(err)
	}
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// Le cas du ticket #11 : même taille, même date, contenu différent.
func TestIntegriteCorruptionMemeTailleMemeDate(t *testing.T) {
	racine, fin := preparerIntegrite(t)
	defer fin()
	vieux := time.Now().Add(-48 * time.Hour)
	ecrireDate(t, filepath.Join(racine, "usr/bin/a"), "abcdef", vieux)
	ecrireDate(t, filepath.Join(racine, "usr/bin/b"), "123456", vieux)
	ecrireDate(t, filepath.Join(racine, "boot/kernel.img"), "noyau", vieux)
	var notes []string
	al := nouvellesAlertesTest(t)
	g := NouvelleIntegrite(al, func(n, m string) { notes = append(notes, n+" "+m) })
	g.pause = 0
	e, err := g.Verifier(context.Background())
	if err != nil || e.NbProblem != 0 || e.Fichiers != 3 {
		t.Fatalf("premier passage: %+v %v", e, err)
	}
	// Un bit inversé dans a, date remise à l'identique.
	ecrireDate(t, filepath.Join(racine, "usr/bin/a"), "abcdeg", vieux)
	// b réécrit normalement (date neuve) : mise à jour légitime.
	ecrireDate(t, filepath.Join(racine, "usr/bin/b"), "654321", time.Now())
	// c ajouté, kernel.img effacé.
	ecrireDate(t, filepath.Join(racine, "usr/bin/c"), "nouveau", time.Now())
	_ = os.Remove(filepath.Join(racine, "boot/kernel.img"))
	e, _ = g.Verifier(context.Background())
	if e.NbProblem != 1 || e.Problemes[0].Chemin != "usr/bin/a" || e.Problemes[0].Genre != "corrupt" {
		t.Fatalf("corruption non vue: %+v", e)
	}
	if e.MisAJour != 1 || e.Nouveaux != 1 || e.Disparus != 1 {
		t.Fatalf("comptes: maj %d nouveaux %d disparus %d", e.MisAJour, e.Nouveaux, e.Disparus)
	}
	// La référence garde l'empreinte d'origine de a : la corruption reste
	// signalée au passage suivant.
	e, _ = g.Verifier(context.Background())
	if e.NbProblem != 1 {
		t.Fatalf("corruption oubliée au troisième passage: %+v", e)
	}
	// Et si le fichier redevient bon, plus rien.
	ecrireDate(t, filepath.Join(racine, "usr/bin/a"), "abcdef", vieux)
	e, _ = g.Verifier(context.Background())
	if e.NbProblem != 0 {
		t.Fatalf("faux positif après réparation: %+v", e)
	}
	// 26/12 : l'alerte rouge ne reste pas seule, une alerte « ok » la suit.
	l := al.Lister()
	if len(l) == 0 || l[0].Type != "stockage" || l[0].Detail != "ok" {
		t.Fatalf("alertes après une passe propre : %+v", l)
	}
	if len(notes) == 0 {
		t.Fatal("rien au journal")
	}
}

// Premier passage avec la graine du 17/12 : un fichier plus vieux que la
// graine et différent d'elle est abîmé.
func TestIntegriteGraine(t *testing.T) {
	racine, fin := preparerIntegrite(t)
	defer fin()
	vieux := time.Now().Add(-72 * time.Hour)
	ecrireDate(t, filepath.Join(racine, "usr/lib/x.so"), "bon contenu", vieux)
	ecrireDate(t, filepath.Join(racine, "usr/lib/y.so"), "neuf", time.Now().Add(time.Hour))
	graine := fmt.Sprintf("%s  usr/lib/x.so\n%s  usr/lib/y.so\n", sha("autre contenu"), sha("ancien y"))
	if err := os.WriteFile(FichierGraine, []byte(graine), 0o644); err != nil {
		t.Fatal(err)
	}
	g := NouvelleIntegrite(nil, nil)
	g.pause = 0
	e, _ := g.Verifier(context.Background())
	// x.so : plus vieux que la graine et différent : abîmé. y.so : réécrit
	// après la graine : mise à jour, pas un problème.
	if e.NbProblem != 1 || e.Problemes[0].Chemin != "usr/lib/x.so" {
		t.Fatalf("graine: %+v", e)
	}
}

func TestEtatOrion(t *testing.T) {
	racine, fin := preparerIntegrite(t)
	defer fin()
	if v := LireEtatOrion(); v.Version != "none" || v.Dtb != "unknown" {
		t.Fatalf("vide: %+v", v)
	}
	ecrireDate(t, FichierChienGardeOrion, "[Manager]\n", time.Now())
	if v := LireEtatOrion(); v.Version != "partial" || !v.ChienGarde {
		t.Fatalf("chien de garde seul: %+v", v)
	}
	_ = racine
}

func TestIntegriteUnePasseALaFois(t *testing.T) {
	_, fin := preparerIntegrite(t)
	defer fin()
	g := NouvelleIntegrite(nil, nil)
	g.etat.EnCours = true
	if _, err := g.Verifier(context.Background()); err != errPasseEnCours {
		t.Fatalf("deuxième passe acceptée: %v", err)
	}
}

// La vraie fonction lit le ctime : un fichier installé avec un vieux mtime
// (cas des paquets de mise à jour) a un ctime récent.
func TestDateFichierCtime(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "x")
	vieux := time.Date(2026, 11, 5, 10, 16, 51, 0, time.UTC)
	ecrireDate(t, f, "contenu", vieux)
	info, err := os.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	if got := dateFichier(info); got <= vieux.UnixNano() {
		t.Fatalf("ctime attendu récent, obtenu %v", time.Unix(0, got))
	}
}

// 24/12 : copie fausse en mémoire, fichier juste sur le disque. La relecture
// sans cache (simulée ici en remettant le bon contenu) le range à part :
// « reread », sans alerte d'abîme.
func TestIntegriteRelectureJuste(t *testing.T) {
	racine, fin := preparerIntegrite(t)
	defer fin()
	vieux := time.Now().Add(-48 * time.Hour)
	a := filepath.Join(racine, "usr/bin/a")
	ecrireDate(t, a, "abcdef", vieux)
	g := NouvelleIntegrite(nil, func(string, string) {})
	g.pause = 0
	if e, err := g.Verifier(context.Background()); err != nil || e.NbProblem != 0 {
		t.Fatalf("premier passage: %+v %v", e, err)
	}
	ecrireDate(t, a, "abcdeg", vieux)
	anc := relireSansCacheFn
	defer func() { relireSansCacheFn = anc }()
	relireSansCacheFn = func(c string) { ecrireDate(t, c, "abcdef", vieux) }
	e, _ := g.Verifier(context.Background())
	if e.NbProblem != 0 || e.NbRelu != 1 || len(e.Problemes) != 1 || e.Problemes[0].Genre != "reread" {
		t.Fatalf("relecture: %+v", e)
	}
	// Vraiment abîmé : la relecture rend aussi le mauvais contenu.
	ecrireDate(t, a, "abcdeg", vieux)
	relireSansCacheFn = func(string) {}
	e, _ = g.Verifier(context.Background())
	if e.NbProblem != 1 || e.NbRelu != 0 || e.Problemes[0].Genre != "corrupt" {
		t.Fatalf("abîmé: %+v", e)
	}
}
