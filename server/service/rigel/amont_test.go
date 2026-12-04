package rigel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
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
