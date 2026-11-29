package rigel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ecrire(t *testing.T, dir, nom, contenu string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, nom), []byte(contenu), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestValidDay(t *testing.T) {
	for _, ok := range []string{"2026-11-29", "2024-02-29"} {
		if !ValidDay(ok) {
			t.Errorf("%s refusé", ok)
		}
	}
	for _, ko := range []string{"", "2026-13-01", "2026-02-30", "../etc/passwd", "2026-11-29.jsonl", "2026-1-29"} {
		if ValidDay(ko) {
			t.Errorf("%q accepté", ko)
		}
	}
}

func TestListDays(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"2026-11-27.jsonl", "2026-11-29.jsonl", "2026-11-28.jsonl", "notes.txt", "2026-99-01.jsonl"} {
		ecrire(t, dir, n, "{}\n")
	}
	days, err := ListDays(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(days, ",") != "2026-11-29,2026-11-28,2026-11-27" {
		t.Errorf("jours : %v", days)
	}
	vide, err := ListDays(filepath.Join(dir, "absent"))
	if err != nil || len(vide) != 0 {
		t.Errorf("dossier absent : %v %v", vide, err)
	}
}

func TestReadDayLiveEtDemiLigne(t *testing.T) {
	dir := t.TempDir()
	l1 := `{"t":"2026-11-29T10:00:00.000+00:00","src":"ecran","lvl":"info","msg":"page accueil"}`
	l2 := `{"t":"2026-11-29T10:00:01.000+00:00","src":"garde","lvl":"info","msg":"ok"}`
	ecrire(t, dir, "2026-11-29.jsonl", l1+"\n"+"pas du json\n"+l2+"\n"+`{"t":"de`)
	p, err := ReadDay(dir, "2026-11-29", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Entries) != 2 || string(p.Entries[1]) != l2 {
		t.Fatalf("entrées : %d %s", len(p.Entries), p.Entries)
	}
	attendu := int64(len(l1) + 1 + len("pas du json\n") + len(l2) + 1)
	if p.Offset != attendu {
		t.Errorf("décalage %d, attendu %d (la demi-ligne reste pour plus tard)", p.Offset, attendu)
	}
	// La ligne se termine : le Live la reçoit au tour suivant, seule.
	f, _ := os.OpenFile(filepath.Join(dir, "2026-11-29.jsonl"), os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString(`mi","x":1}` + "\n")
	f.Close()
	p2, _ := ReadDay(dir, "2026-11-29", p.Offset, 0)
	if len(p2.Entries) != 1 || !json.Valid(p2.Entries[0]) {
		t.Errorf("suite : %s", p2.Entries)
	}
	// Décalage au-delà de la fin : relu depuis 0.
	p3, _ := ReadDay(dir, "2026-11-29", 1<<20, 0)
	if !p3.Reset || len(p3.Entries) != 3 {
		t.Errorf("reset %v, %d entrées", p3.Reset, len(p3.Entries))
	}
	// Limite : 1 ligne, More vrai.
	p4, _ := ReadDay(dir, "2026-11-29", 0, 1)
	if len(p4.Entries) != 1 || !p4.More {
		t.Errorf("limite : %d more=%v", len(p4.Entries), p4.More)
	}
	// Jour absent : vide, sans erreur.
	p5, err := ReadDay(dir, "2026-11-01", 0, 0)
	if err != nil || len(p5.Entries) != 0 {
		t.Errorf("jour absent : %v %v", p5, err)
	}
	if _, err := ReadDay(dir, "../x", 0, 0); err == nil {
		t.Error("jour invalide accepté")
	}
}

func TestParseJournalctl(t *testing.T) {
	sortie := `{"__REALTIME_TIMESTAMP":"1796000000123456","_SYSTEMD_UNIT":"kvmcomm.service","PRIORITY":"3","MESSAGE":"kvm_ui restarted","__CURSOR":"s=abc"}
{"__REALTIME_TIMESTAMP":"1796000001000000","SYSLOG_IDENTIFIER":"nanokvm","PRIORITY":"6","MESSAGE":[104,105]}
pas du json
`
	e := ParseJournalctl([]byte(sortie), time.UTC)
	if len(e) != 2 {
		t.Fatalf("%d entrées", len(e))
	}
	if e[0].Src != "kvmcomm" || e[0].Lvl != "error" || e[0].Msg != "kvm_ui restarted" || e[0].Cursor != "s=abc" {
		t.Errorf("%+v", e[0])
	}
	if e[0].T != "2026-11-30T00:53:20.123+00:00" {
		t.Errorf("heure %s", e[0].T)
	}
	if e[1].Src != "nanokvm" || e[1].Msg != "hi" || e[1].Lvl != "info" {
		t.Errorf("%+v", e[1])
	}
}

func TestJournalctlArgs(t *testing.T) {
	a, err := JournalctlArgs("2026-11-29", "", 0, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(a, " ")
	for _, attendu := range []string{"-u kvmcomm", "-u nanokvm-go", "--since 2026-11-29 00:00:00", "--until 2026-11-30 00:00:00", "-n 2000"} {
		if !strings.Contains(s, attendu) {
			t.Errorf("manque %q dans %s", attendu, s)
		}
	}
	b, _ := JournalctlArgs("2026-11-29", "s=abc", 10, time.UTC)
	if s := strings.Join(b, " "); !strings.Contains(s, "--after-cursor s=abc") || strings.Contains(s, "--since") {
		t.Errorf("curseur : %s", s)
	}
	if _, err := JournalctlArgs("x", "", 0, time.UTC); err == nil {
		t.Error("jour invalide accepté")
	}
}
