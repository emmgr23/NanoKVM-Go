package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Lignes au format réel du formateur de Sipeed, dont une sortie de dpkg sur
// deux lignes et une ligne écrite par nanokvm.sh lui-même (sans en-tête).
const extraitServeur = `[2026-11-29 23:59:59.900] [info] [server.go:40] veille
[2026-11-30 10:09:46.958] [info] [worker.go:190] started application update operation 9c142aa3
[2026-11-30 10:09:47.001] [error] [worker.go:452] application package installation failed: installing a.deb
dpkg: error processing archive a.deb
[2026-11-30 10:10:00.000] [warning] [offline.go:115] offline application upload failed
Mon Nov 30 10:11:00 WET 2026 - Log file exceeded 10MB, rotating...
`

func TestLireServeurJour(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "nanokvm-go.log")
	if err := os.WriteFile(chemin, []byte(extraitServeur), 0o644); err != nil {
		t.Fatal(err)
	}
	e, fin, err := LireServeurJour(chemin, "2026-11-30", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if len(e) != 3 {
		t.Fatalf("3 lignes du 30/11 attendues, %d : %+v", len(e), e)
	}
	if e[1].Lvl != "error" || !strings.Contains(e[1].Msg, "\ndpkg: error processing archive a.deb") {
		t.Fatalf("erreur et suite de dpkg attendues : %+v", e[1])
	}
	if e[2].Lvl != "warn" || strings.Contains(e[2].Msg, "Log file exceeded") == false {
		t.Fatalf("avertissement attendu, la ligne de nanokvm.sh rattachée : %+v", e[2])
	}
	if e[0].T != "2026-11-30T10:09:46.958+00:00" || e[0].Src != SrcServeur {
		t.Fatalf("heure ou source : %+v", e[0])
	}
	if fin != int64(len(extraitServeur)) {
		t.Fatalf("fin %d, attendu %d", fin, len(extraitServeur))
	}
}

func TestLireServeurLive(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "nanokvm-go.log")
	debut := "[2026-11-30 10:00:00.000] [info] [a.go:1] un\n"
	os.WriteFile(chemin, []byte(debut), 0o644)
	_, pos, _ := LireServeur(chemin, "", 0, time.UTC)
	// Une ligne entière puis une ligne en cours d'écriture.
	f, _ := os.OpenFile(chemin, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("[2026-11-30 10:00:01.000] [error] [a.go:2] deux\n[2026-11-30 10:00:02.000] [info] [a.go:3] tr")
	f.Close()
	e, pos2, _ := LireServeur(chemin, "", pos, time.UTC)
	if len(e) != 1 || e[0].Msg != "[a.go:2] deux" {
		t.Fatalf("une seule ligne complète attendue : %+v", e)
	}
	f, _ = os.OpenFile(chemin, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("ois\n")
	f.Close()
	e, _, _ = LireServeur(chemin, "", pos2, time.UTC)
	if len(e) != 1 || e[0].Msg != "[a.go:3] trois" {
		t.Fatalf("la ligne finie au passage suivant : %+v", e)
	}
	// Rotation : le fichier redevient plus court que la position.
	os.WriteFile(chemin, []byte(debut), 0o644)
	e, _, _ = LireServeur(chemin, "", pos2+100, time.UTC)
	if len(e) != 1 || e[0].Msg != "[a.go:1] un" {
		t.Fatalf("après rotation, on relit depuis le début : %+v", e)
	}
	// Fichier absent : aucune erreur, rien à lire.
	e, fin, err := LireServeur(filepath.Join(dir, "absent.log"), "", 0, time.UTC)
	if err != nil || len(e) != 0 || fin != 0 {
		t.Fatalf("absent : %v %v %d", e, err, fin)
	}
}

func TestCurseurSysteme(t *testing.T) {
	j := "s=1039;i=2ec9;b=1182;m=7092;t=6617;x=21d6"
	c := CurseurSysteme(j, 4242)
	if jc, o := LireCurseurSysteme(c); jc != j || o != 4242 {
		t.Fatalf("aller-retour : %q %d", jc, o)
	}
	if jc, o := LireCurseurSysteme(j); jc != j || o != -1 {
		t.Fatalf("ancien curseur : %q %d", jc, o)
	}
	if jc, o := LireCurseurSysteme("|17"); jc != "" || o != 17 {
		t.Fatalf("sans journald : %q %d", jc, o)
	}
}

// Message de systemd sur un service : rangé sous le service, pas sous init.scope.
func TestParseJournalctlInitScope(t *testing.T) {
	ligne := `{"__REALTIME_TIMESTAMP":"1796033046958000","_SYSTEMD_UNIT":"init.scope","UNIT":"nanokvm-self-update.service","PRIORITY":"3","MESSAGE":"nanokvm-self-update.service: Failed with result 'exit-code'.","__CURSOR":"s=1"}`
	e := ParseJournalctl([]byte(ligne+"\n"), time.UTC)
	if len(e) != 1 || e[0].Src != "nanokvm-self-update" || e[0].Lvl != "error" {
		t.Fatalf("%+v", e)
	}
}
