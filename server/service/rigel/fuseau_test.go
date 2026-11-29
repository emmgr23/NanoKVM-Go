package rigel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fuseau de test : dossier zoneinfo et fichier de mode temporaires, deux
// services simulés, système simulé.
func fuseauTest(t *testing.T, reponses ...string) (*Fuseau, *string, *[]string) {
	t.Helper()
	dir := t.TempDir()
	for _, z := range []string{"Europe/Lisbon", "Asia/Shanghai"} {
		p := filepath.Join(dir, "zoneinfo", z)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("TZif"), 0o644)
	}
	var sources []Source
	for i, r := range reponses {
		r := r
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if strings.HasPrefix(r, "HTTP ") {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Write([]byte(r))
		}))
		t.Cleanup(srv.Close)
		lire := SourcesParDefaut[0].Lire
		if strings.HasPrefix(r, `{"`) {
			lire = SourcesParDefaut[1].Lire
		}
		sources = append(sources, Source{Nom: string(rune('A' + i)), URL: srv.URL, Lire: lire})
	}
	systeme := "Asia/Shanghai"
	var notes []string
	f := &Fuseau{
		FichierMode: filepath.Join(dir, "mode"),
		Zoneinfo:    filepath.Join(dir, "zoneinfo"),
		Sources:     sources,
		Client:      http.DefaultClient,
		Actuel:      func() string { return systeme },
		Appliquer:   func(z string) error { systeme = z; return nil },
		Noter:       func(n, m string) { notes = append(notes, n+" "+m) },
	}
	return f, &systeme, &notes
}

func TestFuseauAutoApplique(t *testing.T) {
	f, sys, notes := fuseauTest(t, "Europe/Lisbon\n")
	if !f.UneFois(context.Background()) || *sys != "Europe/Lisbon" {
		t.Fatalf("fuseau non appliqué : %s", *sys)
	}
	if len(*notes) != 1 || !strings.Contains((*notes)[0], "Europe/Lisbon (was Asia/Shanghai, from A)") {
		t.Fatalf("journal : %v", *notes)
	}
	// Deuxième passage : déjà bon, rien de réécrit.
	f.UneFois(context.Background())
	if len(*notes) != 1 {
		t.Fatalf("réécrit alors que déjà bon : %v", *notes)
	}
}

func TestFuseauSecoursEtRefus(t *testing.T) {
	// Premier service en panne, second refusé (réponse d'ipapi.co mesurée le
	// 29/11), troisième au format JSON d'ipwho.is mesuré le 29/11 : il est pris.
	f, sys, _ := fuseauTest(t, "HTTP 503", "{'error': True, 'reason': 'RateLimited'}",
		`{"timezone": {"id": "Europe/Lisbon", "abbr": "WET", "is_dst": false, "offset": 0, "utc": "+00:00"}}`)
	if !f.UneFois(context.Background()) || *sys != "Europe/Lisbon" {
		t.Fatalf("secours non utilisé : %s", *sys)
	}
	// Fuseau inconnu du boîtier, ou chemin piégé : refusé, rien appliqué.
	for _, mauvais := range []string{"Mars/Olympus", "../../etc/passwd", "Europe/Lisbon; reboot", ""} {
		f, sys, _ := fuseauTest(t, mauvais)
		if f.UneFois(context.Background()) || *sys != "Asia/Shanghai" {
			t.Fatalf("%q accepté : %s", mauvais, *sys)
		}
	}
}

func TestFuseauManuel(t *testing.T) {
	f, sys, _ := fuseauTest(t, "Europe/Lisbon")
	if f.Mode() != "auto" {
		t.Fatalf("mode par défaut : %s", f.Mode())
	}
	if err := f.ChoisirMode("manual"); err != nil {
		t.Fatal(err)
	}
	if !f.UneFois(context.Background()) || *sys != "Asia/Shanghai" {
		t.Fatalf("mode manuel non respecté : %s", *sys)
	}
	if f.ChoisirMode("n'importe") == nil {
		t.Fatal("mode inconnu accepté")
	}
}

func TestNoterJournal(t *testing.T) {
	dir := t.TempDir()
	NoterJournal(dir, "fuseau", "info", `time zone "Europe/Lisbon"`)
	fichiers, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if len(fichiers) != 1 {
		t.Fatalf("fichiers : %v", fichiers)
	}
	b, _ := os.ReadFile(fichiers[0])
	if !strings.Contains(string(b), `"src":"fuseau","lvl":"info","msg":"time zone \"Europe/Lisbon\""`) || !strings.HasSuffix(string(b), "}\n") {
		t.Fatalf("ligne : %s", b)
	}
}
