package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 26/12 : les lignes notées avant le réglage de l'horloge doivent arriver au
// fichier du bon jour, décalées du saut, et pas à l'heure enregistrée.
func TestJournalAttendHorloge(t *testing.T) {
	d := t.TempDir()
	// Restes d'un démarrage coupé avant le réglage : versés tels quels.
	ecrireLigneJournal(d, fichierAttenteJournal, time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local), "orion", "info", "reste")
	JournalAttendreHorloge(d)
	NoterJournal(d, "orion", "info", "avant le saut")
	if _, err := os.Stat(filepath.Join(d, fichierAttenteJournal)); err != nil {
		t.Fatal("la ligne devait attendre l'horloge")
	}
	ecart := 41483 * time.Second // le saut mesuré le 26/12
	if n := JournalHorlogeReglee(ecart); n != 1 {
		t.Fatalf("lignes versées : %d, attendu 1", n)
	}
	if _, err := os.Stat(filepath.Join(d, fichierAttenteJournal)); !os.IsNotExist(err) {
		t.Fatal("attente-journal.jsonl devait disparaître")
	}
	reste, _ := os.ReadFile(filepath.Join(d, "2026-12-24.jsonl"))
	if !strings.Contains(string(reste), "reste") || !strings.Contains(string(reste), "T10:00:00.000") {
		t.Fatalf("reste du démarrage coupé : %q", reste)
	}
	jour := time.Now().Add(ecart).Format("2006-01-02")
	b, _ := os.ReadFile(filepath.Join(d, jour+".jsonl"))
	if !strings.Contains(string(b), "avant le saut") {
		t.Fatalf("ligne décalée absente du fichier du %s", jour)
	}
	// Après le réglage, écriture directe.
	NoterJournal(d, "orion", "info", "après")
	b, _ = os.ReadFile(filepath.Join(d, time.Now().Format("2006-01-02")+".jsonl"))
	if !strings.Contains(string(b), "après") {
		t.Fatal("après le réglage, la ligne va directement au fichier du jour")
	}
	if JournalHorlogeReglee(0) != 0 {
		t.Fatal("un second réglage ne verse plus rien")
	}
}
