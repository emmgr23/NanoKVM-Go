package rigel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Canal de Sipeed simulé : 0.2.7 ne prévient pas ; 0.2.8 prévient une fois.
func TestAmontPrevientUneFois(t *testing.T) {
	version := "0.2.7"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version":"` + version + `","name":"nanokvm-go_` + version + `.tar.gz"}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	AdresseAmont, FichierAmont = srv.URL, filepath.Join(dir, "amont.json")
	al := NouvellesAlertes("")
	al.Fichier, al.FichierEcran = filepath.Join(dir, "al.json"), ""
	m := NouvelAmont(al)
	if e := m.Verifier(context.Background()); e.Plus || len(al.Lister()) != 0 {
		t.Fatalf("0.2.7 : %+v", e)
	}
	version = "0.2.8"
	m.Verifier(context.Background())
	m.Verifier(context.Background())
	l := al.Lister()
	if len(l) != 1 || !strings.Contains(l[0].Message, "0.2.8") {
		t.Fatalf("alertes : %+v", l)
	}
	// Redémarrage : déjà prévenu, pas de nouvelle alerte.
	m2 := NouvelAmont(al)
	m2.Verifier(context.Background())
	if len(al.Lister()) != 1 || !m2.Etat().Plus {
		t.Fatal("prévenu deux fois après redémarrage")
	}
}

// Automatic checks off: the scheduled turn and a plain read send nothing,
// ?fresh=1 (a check by hand) does. With them on, ?fresh=1 changes nothing.
func TestAmontSansVerificationAutomatique(t *testing.T) {
	demandes := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		demandes++
		w.Write([]byte(`{"version":"0.2.8"}`))
	}))
	defer srv.Close()
	ancienneAdresse, ancienFichier := AdresseAmont, FichierAmont
	AdresseAmont, FichierAmont = srv.URL, filepath.Join(t.TempDir(), "amont.json")
	t.Cleanup(func() { AdresseAmont, FichierAmont = ancienneAdresse, ancienFichier })

	auto := false
	m := NouvelAmont(nil)
	m.Automatique = func() bool { return auto }
	lire := func(chemin string) {
		gin.SetMode(gin.TestMode)
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, chemin, nil)
		m.Handler(c)
	}

	if attente := m.tour(context.Background()); attente != regardAmont || demandes != 0 {
		t.Fatalf("éteint : attente %v, demandes %d", attente, demandes)
	}
	lire("/api/rigel/upstream")
	if demandes != 0 {
		t.Fatalf("lecture simple : %d demandes", demandes)
	}
	lire("/api/rigel/upstream?fresh=1")
	if demandes != 1 || m.Etat().Derniere != "0.2.8" {
		t.Fatalf("à la main : %d demandes, %+v", demandes, m.Etat())
	}
	auto = true
	lire("/api/rigel/upstream?fresh=1")
	if demandes != 1 {
		t.Fatalf("automatique, fresh : %d demandes", demandes)
	}
	if attente := m.tour(context.Background()); attente != periodeAmont || demandes != 2 {
		t.Fatalf("allumé : attente %v, demandes %d", attente, demandes)
	}
}
