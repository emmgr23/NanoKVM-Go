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

// L'activité est écrite sur le boîtier et revient en mémoire au redémarrage
// (03/12 : 26 minutes perdues quand le boîtier s'est éteint).
func TestActiviteFichierSurvitAuRedemarrage(t *testing.T) {
	a, _, h := activiteDeTest(t)
	a.Dossier = filepath.Join(t.TempDir(), "activite")
	for i := 0; i < 250; i++ {
		a.Noter("etat", "debug", "battement")
	}
	a.Noter("http", "info", "GET /api/vm/info 200")
	b := NouvelleActivite(a.Journal)
	b.Dossier = a.Dossier
	b.maintenant = func() time.Time { return *h }
	b.Charger()
	l, suivant := b.Depuis(0, 0)
	if len(l) != activiteAmorce || l[len(l)-1].Msg != "GET /api/vm/info 200" || suivant != activiteAmorce {
		t.Fatalf("rechargé %d lignes (suivant %d), dernière %+v", len(l), suivant, l[len(l)-1])
	}
	jour := lireActivite(filepath.Join(a.Dossier, h.Format("2006-01-02")+".jsonl"), 20000)
	if len(jour) != 251 {
		t.Fatalf("fichier du jour : %d lignes, 251 attendues", len(jour))
	}
}

// Les fichiers de plus de 3 jours sont effacés au changement de jour.
func TestActivitePurge(t *testing.T) {
	a, _, h := activiteDeTest(t)
	a.Dossier = t.TempDir()
	vieux := filepath.Join(a.Dossier, h.AddDate(0, 0, -4).Format("2006-01-02")+".jsonl")
	recent := filepath.Join(a.Dossier, h.AddDate(0, 0, -2).Format("2006-01-02")+".jsonl")
	os.WriteFile(vieux, []byte("{}\n"), 0o644)
	os.WriteFile(recent, []byte("{}\n"), 0o644)
	a.Noter("etat", "debug", "x")
	if _, err := os.Stat(vieux); err == nil {
		t.Fatal("fichier de 4 jours gardé")
	}
	if _, err := os.Stat(recent); err != nil {
		t.Fatal("fichier de 2 jours effacé")
	}
}

// Débrancher et rebrancher le câble USB est noté dans le journal.
func TestActiviteUSB(t *testing.T) {
	a, dir, _ := activiteDeTest(t)
	sys := t.TempDir()
	os.MkdirAll(filepath.Join(sys, "4340000.usb"), 0o755)
	etat := filepath.Join(sys, "4340000.usb", "state")
	ancien := MotifUDC
	MotifUDC = filepath.Join(sys, "*", "state")
	defer func() { MotifUDC = ancien }()
	vus := map[string]string{}
	os.WriteFile(etat, []byte("configured\n"), 0o644)
	a.suivreUSB(vus)
	a.suivreUSB(vus)
	os.WriteFile(etat, []byte("not attached\n"), 0o644)
	a.suivreUSB(vus)
	f := lignesFichier(t, dir)
	if len(f) != 2 || !strings.Contains(f[1], `configured -\u003e not attached`) || !strings.Contains(f[1], `"lvl":"warn"`) {
		t.Fatalf("journal USB : %v", f)
	}
}

// Horloge remise à l'heure au démarrage : un saut de plus de 60 s est noté.
func TestSautHorloge(t *testing.T) {
	if m, _ := sautHorloge(2*time.Second, 2*time.Second+3*time.Second); m != "" {
		t.Fatalf("petite dérive notée : %q", m)
	}
	if m, e := sautHorloge(2*time.Second, 2*time.Second+7*time.Minute); m != "clock changed by +420 s" || e != 7*time.Minute {
		t.Fatalf("saut en avant : %q %v", m, e)
	}
	if m, _ := sautHorloge(2*time.Second, 2*time.Second-2*time.Hour); !strings.Contains(m, "-7200 s") {
		t.Fatalf("saut en arrière : %q", m)
	}
}

// 04/12 : trois démarrages repartis de 09:48:07 se mêlaient dans le journal.
// Les lignes d'avant le saut d'horloge sont remises à l'heure, en mémoire et
// au fichier ; celles notées après le saut ne bougent pas.
func TestActiviteHorlogeReglee(t *testing.T) {
	a, _, h := activiteDeTest(t)
	a.Dossier = filepath.Join(t.TempDir(), "activite")
	a.AttendreHorloge = true
	*h = time.Date(2026, 12, 4, 9, 48, 7, 0, time.Local)
	a.Charger()
	a.Noter("demarrage", "info", "server started")
	*h = h.Add(30 * time.Second)
	a.Noter("etat", "debug", "avant le saut")
	if _, err := os.Stat(filepath.Join(a.Dossier, "2026-12-04.jsonl")); err == nil {
		t.Fatal("ligne écrite au fichier du jour avant le réglage de l'horloge")
	}
	ecart := 3884 * time.Second
	*h = h.Add(ecart + time.Second)
	a.Noter("entrees", "info", "après le saut")
	if n := a.HorlogeReglee(ecart); n != 3 {
		t.Fatalf("lignes versées : %d, 3 attendues", n)
	}
	l, _ := a.Depuis(0, 0)
	if l[0].T != "2026-12-04T10:52:51.000"+h.Format("-07:00") || l[2].T != h.Format(formatActivite) {
		t.Fatalf("heures en mémoire : %s, %s", l[0].T, l[2].T)
	}
	jour := lireActivite(filepath.Join(a.Dossier, "2026-12-04.jsonl"), 100)
	if len(jour) != 3 || !strings.HasPrefix(jour[0].T, "2026-12-04T10:52:51") || !strings.HasPrefix(jour[1].T, "2026-12-04T10:53:21") {
		t.Fatalf("fichier : %+v", jour)
	}
	if _, err := os.Stat(filepath.Join(a.Dossier, "attente.jsonl")); err == nil {
		t.Fatal("attente.jsonl pas effacé")
	}
	a.Noter("etat", "debug", "ensuite")
	if len(lireActivite(filepath.Join(a.Dossier, "2026-12-04.jsonl"), 100)) != 4 {
		t.Fatal("écriture directe pas reprise après le réglage")
	}
}

// Câble débranché avant le réglage : au démarrage suivant, les lignes en
// attente sont gardées avec l'heure enregistrée.
func TestActiviteAttenteRecuperee(t *testing.T) {
	a, _, h := activiteDeTest(t)
	a.Dossier = filepath.Join(t.TempDir(), "activite")
	a.AttendreHorloge = true
	a.Charger()
	a.Noter("etat", "debug", "coupé avant le réglage")
	b := NouvelleActivite(a.Journal)
	b.Dossier, b.AttendreHorloge = a.Dossier, true
	b.maintenant = func() time.Time { return *h }
	b.Charger()
	jour := lireActivite(filepath.Join(a.Dossier, h.Format("2006-01-02")+".jsonl"), 100)
	if len(jour) != 1 || jour[0].Msg != "coupé avant le réglage" {
		t.Fatalf("fichier : %+v", jour)
	}
	l, _ := b.Depuis(0, 0)
	if !strings.Contains(l[len(l)-1].Msg, "1 lines kept") {
		t.Fatalf("pas de ligne horloge : %+v", l)
	}
}

// Interrogations répétées : la première notée, les suivantes résumées une
// fois par minute ; une lente est toujours notée.
func TestActiviteSondesRepetees(t *testing.T) {
	a, _, h := activiteDeTest(t)
	for i := 0; i < 20; i++ {
		a.noterRequete("GET", "/api/hid/pointer-mode", "192.168.8.160", false, 200, 71, 0)
		*h = h.Add(2 * time.Second)
	}
	a.noterRequete("GET", "/api/hid/pointer-mode", "192.168.8.160", false, 200, 71, 900*time.Millisecond)
	a.bilanSondes()
	l, _ := a.Depuis(0, 0)
	if len(l) != 3 || !strings.Contains(l[1].Msg, "900 ms") || l[2].Msg != "repeated GET in the last minute (200, not listed one by one): /api/hid/pointer-mode 19" {
		t.Fatalf("lignes : %+v", l)
	}
}

// NoterMemoire (19/12) : la ligne d'état répétée reste en mémoire et
// n'écrit rien sur la mémoire du boîtier.
func TestActiviteNoterMemoire(t *testing.T) {
	d := t.TempDir()
	a := NouvelleActivite("")
	a.Dossier = d
	a.NoterMemoire("etat", "debug", "video 1920x1080 30 fps")
	noms, _ := os.ReadDir(d)
	if len(noms) != 0 {
		t.Fatalf("nothing should be written, got %d files", len(noms))
	}
	a.mu.Lock()
	n := len(a.lignes)
	a.mu.Unlock()
	if n != 1 {
		t.Fatalf("one line expected in memory, got %d", n)
	}
}

// Octets nuls laissés par une coupure de courant (20/12) : la ligne qui les
// suit reste lue.
func TestActiviteOctetsNuls(t *testing.T) {
	d := t.TempDir()
	f := filepath.Join(d, "2026-12-20.jsonl")
	contenu := `{"t":"2026-12-19T23:59:15+00:00","src":"etat","lvl":"debug","msg":"a"}` + "\n" +
		strings.Repeat("\x00", 152) + `{"t":"2026-12-20T00:08:01+00:00","src":"demarrage","lvl":"info","msg":"b"}` + "\n"
	if err := os.WriteFile(f, []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
	l := lireActivite(f, 10)
	if len(l) != 2 || l[1].Msg != "b" {
		t.Fatalf("2 lines expected with the last one kept, got %+v", l)
	}
}
