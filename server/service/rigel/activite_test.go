package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func activiteDeTest(t *testing.T) (*Activite, string, *time.Time) {
	t.Helper()
	dir := t.TempDir()
	a := NouvelleActivite(dir)
	h := time.Date(2026, 12, 3, 11, 0, 0, 0, time.Local)
	a.maintenant = func() time.Time { return h }
	return a, dir, &h
}

func lignesFichier(t *testing.T, dir string) []string {
	t.Helper()
	b, _ := os.ReadFile(filepath.Join(dir, time.Now().Format("2006-01-02")+".jsonl"))
	s := strings.TrimSpace(string(b))
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// La mémoire tourne à 4000 lignes ; l'ouverture du Live rend les 200
// dernières, puis seulement les nouvelles.
func TestActiviteMemoireTournante(t *testing.T) {
	a, _, _ := activiteDeTest(t)
	for i := 0; i < activiteCapacite+50; i++ {
		a.Noter("http", "info", "requete")
	}
	amorce, suivant := a.Depuis(0, 0)
	if len(amorce) != activiteAmorce || suivant != uint64(activiteCapacite+50) {
		t.Fatalf("amorce %d lignes, suivant %d", len(amorce), suivant)
	}
	if amorce[len(amorce)-1].Seq != suivant {
		t.Fatalf("la dernière ligne n'est pas la plus récente")
	}
	a.Noter("etat", "debug", "battement")
	neuves, s2 := a.Depuis(suivant, 0)
	if len(neuves) != 1 || neuves[0].Msg != "battement" || s2 != suivant+1 {
		t.Fatalf("nouvelles : %+v (suivant %d)", neuves, s2)
	}
	if rien, _ := a.Depuis(s2, 0); len(rien) != 0 {
		t.Fatalf("rien de neuf attendu, reçu %d", len(rien))
	}
}

// Une requête réussie reste en mémoire ; un 401 répété va au fichier une fois
// par minute ; un 500 va au fichier ; la page web est en debug.
func TestActiviteRequetes(t *testing.T) {
	a, dir, h := activiteDeTest(t)
	a.noterRequete("GET", "/api/vm/info", "192.168.8.20", false, 200, 512, 3*time.Millisecond)
	a.noterRequete("GET", "/assets/main.js", "192.168.8.20", false, 200, 9000, time.Millisecond)
	l, _ := a.Depuis(0, 0)
	if len(l) != 2 || l[0].Lvl != "info" || l[1].Lvl != "debug" || !strings.Contains(l[0].Msg, "GET /api/vm/info 200 3 ms 512 B") {
		t.Fatalf("lignes : %+v", l)
	}
	for i := 0; i < 30; i++ {
		a.noterRequete("GET", "/api/vm/info", "192.168.8.20", false, 401, 0, time.Millisecond)
	}
	if n := len(lignesFichier(t, dir)); n != 1 {
		t.Fatalf("401 répétés : %d lignes au fichier, 1 attendue", n)
	}
	*h = h.Add(61 * time.Second)
	a.noterRequete("GET", "/api/vm/info", "192.168.8.20", false, 401, 0, time.Millisecond)
	a.noterRequete("POST", "/api/rigel/screen", "192.168.8.20", false, 500, 0, time.Millisecond)
	f := lignesFichier(t, dir)
	if len(f) != 3 || !strings.Contains(f[2], `"lvl":"error"`) {
		t.Fatalf("fichier : %v", f)
	}
}

// Les entrées sont comptées par genre, sans les touches, et résumées.
func TestActiviteEntrees(t *testing.T) {
	a, dir, _ := activiteDeTest(t)
	for i := 0; i < 84; i++ {
		a.CompterEntree("relative-pointer", "")
	}
	a.CompterEntree("keyboard-state", "")
	a.CompterEntree("keyboard-state", "write /dev/hidg0: broken pipe")
	a.bilanEntrees()
	l, _ := a.Depuis(0, 0)
	if len(l) != 1 || l[0].Msg != "last 2 s: keyboard-state 2, relative-pointer 84 (keys not recorded)" {
		t.Fatalf("bilan : %+v", l)
	}
	if f := lignesFichier(t, dir); len(f) != 1 || !strings.Contains(f[0], "broken pipe") {
		t.Fatalf("erreur d'entrée au fichier : %v", f)
	}
	a.bilanEntrees()
	if l2, _ := a.Depuis(0, 0); len(l2) != 1 {
		t.Fatalf("pas de bilan sans entrée, reçu %d lignes", len(l2))
	}
}

func TestActiviteCheminsMuets(t *testing.T) {
	if !cheminMuet("/api/rigel/journal/system") || !cheminMuet("/api/rigel/activity") || cheminMuet("/api/rigel/screen") {
		t.Fatal("chemins muets")
	}
}
