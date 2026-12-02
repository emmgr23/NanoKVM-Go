package rigel

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ecrireAppli : une application de test dans racine/dossier.
func ecrireAppli(t *testing.T, racine, dossier, manifeste string, fichiers map[string]string) {
	t.Helper()
	d := filepath.Join(racine, dossier)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "app.json"), []byte(manifeste), 0o644); err != nil {
		t.Fatal(err)
	}
	for nom, contenu := range fichiers {
		f := filepath.Join(d, nom)
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		if err := os.WriteFile(f, []byte(contenu), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func manif(id string, rigel string) string {
	return `{"app_id":"dev.rigel.` + strings.ReplaceAll(id, "-", "_") + `","name":"` + id +
		`","creator":"Rigel","create_time":"2026-12-02","version":"0.1.0"` + rigel + `}`
}

func TestValiderSection(t *testing.T) {
	bons := []SectionRigel{
		{Types: []string{"ecran"}},
		{Types: []string{"service", "outils_ia"}, Permissions: []string{"mac_ssh"}, Service: "service.py", OutilsIA: "outils.json"},
		{Types: []string{"web"}, Web: "web"},
	}
	for _, s := range bons {
		s := s
		if err := ValiderSection(&s); err != nil {
			t.Errorf("%+v refusée : %v", s, err)
		}
	}
	mauvais := []SectionRigel{
		{},
		{Types: []string{"inconnu"}},
		{Types: []string{"ecran", "ecran"}},
		{Types: []string{"ecran"}, Permissions: []string{"root"}},
		{Types: []string{"ecran"}, Permissions: []string{"mac_ssh", "mac_ssh"}},
		{Types: []string{"service"}},
		{Types: []string{"service"}, Service: "../x.py"},
		{Types: []string{"service"}, Service: "/bin/sh"},
		{Types: []string{"web"}, Web: "web/../.."},
		{Types: []string{"ecran"}, Service: "service.py"},
	}
	for _, s := range mauvais {
		s := s
		if err := ValiderSection(&s); err == nil {
			t.Errorf("%+v acceptée", s)
		}
	}
	if ValiderSection(nil) != nil {
		t.Error("sans section : application Sipeed, valable")
	}
}

func TestListerApplisEtEnv(t *testing.T) {
	r := t.TempDir()
	ecrireAppli(t, r, "hello", manif("hello", ""), nil)
	ecrireAppli(t, r, "etat", manif("etat", `,"rigel":{"types":["ecran"]}`), nil)
	ecrireAppli(t, r, "casse", manif("casse", `,"rigel":{"types":["volant"]}`), nil)
	ecrireAppli(t, r, "_tmp", manif("tmp", ""), nil)
	ecrireAppli(t, r, "env", manif("env", `,"env":{"A":{"default":"1"},"B":{"value":"2","default":"9"},"C":{}}`), nil)
	l := ListerApplis(r)
	var noms []string
	for _, a := range l {
		noms = append(noms, a.Dossier)
	}
	if strings.Join(noms, ",") != "casse,env,etat,hello" {
		t.Fatalf("liste : %v", noms)
	}
	if l[0].Erreur == "" || l[0].A("ecran") {
		t.Fatalf("section invalide non signalée : %+v", l[0])
	}
	if !l[2].A("ecran") || l[3].A("ecran") {
		t.Fatal("types mal lus")
	}
	env, err := EnvAppli(l[1])
	if err != nil || strings.Join(env, ",") != "A=1,B=2" {
		t.Fatalf("env : %v %v", env, err)
	}
	ecrireAppli(t, r, "oblig", manif("oblig", `,"env":{"CLE":{"required":true}}`), nil)
	a, _ := LireAppli(r, "oblig")
	if _, err := EnvAppli(a); err == nil {
		t.Fatal("valeur obligatoire manquante acceptée")
	}
}

func TestServicesActifs(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.json")
	if len(LireServicesActifs(f)) != 0 {
		t.Fatal("absent : aucun")
	}
	_ = EcrireServiceActif(f, "gardien", true)
	_ = EcrireServiceActif(f, "taches", true)
	_ = EcrireServiceActif(f, "gardien", false)
	a := LireServicesActifs(f)
	if !a["taches"] || a["gardien"] || len(a) != 1 {
		t.Fatalf("actifs : %v", a)
	}
	if EcrireServiceActif(f, "../x", true) == nil {
		t.Fatal("identifiant douteux accepté")
	}
}

func lireJournalDuJour(t *testing.T, dir string) string {
	t.Helper()
	jours, _ := ListDays(dir)
	if len(jours) == 0 {
		return ""
	}
	b, _ := os.ReadFile(filepath.Join(dir, jours[0]+".jsonl"))
	if len(b) == 0 {
		// Nom de fichier du journal : celui de journal.go.
		m, _ := filepath.Glob(filepath.Join(dir, "*"))
		for _, f := range m {
			c, _ := os.ReadFile(f)
			b = append(b, c...)
		}
	}
	return string(b)
}

func TestSuperviseurLanceRelanceArrete(t *testing.T) {
	r := t.TempDir()
	journal := t.TempDir()
	actifs := filepath.Join(t.TempDir(), "actifs.json")
	// Service qui écrit une ligne puis s'arrête : il doit être relancé.
	ecrireAppli(t, r, "bip", manif("bip", `,"rigel":{"types":["service"],"service":"service.py"}`),
		map[string]string{"service.py": "import os\nprint('bonjour', os.environ.get('RIGEL_APP_ID'))\n"})
	s := &Superviseur{Racine: r, Fichier: actifs, Journal: journal, procs: map[string]*procService{}, etats: map[string]EtatService{}}
	ctx, annuler := context.WithCancel(context.Background())
	defer annuler()
	s.Reconcilier(ctx)
	if s.Etat("bip").Etat != "off" {
		t.Fatal("lancé sans être activé")
	}
	_ = EcrireServiceActif(actifs, "bip", true)
	s.Reconcilier(ctx)
	// Premier passage, arrêt, attente de 2 s, second passage.
	limite := time.Now().Add(8 * time.Second)
	for time.Now().Before(limite) && s.Etat("bip").Relances < 1 {
		time.Sleep(100 * time.Millisecond)
	}
	if s.Etat("bip").Relances < 1 {
		t.Fatalf("pas relancé : %+v", s.Etat("bip"))
	}
	j := lireJournalDuJour(t, journal)
	if !strings.Contains(j, "bonjour bip") || !strings.Contains(j, "app:bip") || !strings.Contains(j, "restart in 2s") {
		t.Fatalf("journal : %s", j)
	}
	_ = EcrireServiceActif(actifs, "bip", false)
	s.Reconcilier(ctx)
	if s.Etat("bip").Etat != "off" {
		t.Fatalf("pas arrêté : %+v", s.Etat("bip"))
	}
}

func TestSuperviseurArreteUnServiceLong(t *testing.T) {
	r := t.TempDir()
	actifs := filepath.Join(t.TempDir(), "actifs.json")
	ecrireAppli(t, r, "long", manif("long", `,"rigel":{"types":["service"],"service":"service.py"}`),
		map[string]string{"service.py": "import time\nwhile True:\n    time.sleep(0.1)\n"})
	s := &Superviseur{Racine: r, Fichier: actifs, Journal: t.TempDir(), procs: map[string]*procService{}, etats: map[string]EtatService{}}
	_ = EcrireServiceActif(actifs, "long", true)
	ctx, annuler := context.WithCancel(context.Background())
	s.Reconcilier(ctx)
	time.Sleep(300 * time.Millisecond)
	if s.Etat("long").Etat != "running" {
		t.Fatalf("état : %+v", s.Etat("long"))
	}
	debut := time.Now()
	annuler()
	s.toutArreter()
	// SIGTERM arrête python tout de suite ; 3 s au plus avec SIGKILL.
	if d := time.Since(debut); d > 4*time.Second {
		t.Fatalf("arrêt en %s", d)
	}
}

func appelPont(t *testing.T, h http.Handler, methode, chemin, jeton, corps string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(methode, chemin, strings.NewReader(corps))
	if jeton != "" {
		req.Header.Set("Authorization", "Bearer "+jeton)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func TestPontPermissions(t *testing.T) {
	r := t.TempDir()
	ancien := DossierJetons
	DossierJetons = t.TempDir()
	defer func() { DossierJetons = ancien }()
	ecrireAppli(t, r, "boutons", manif("boutons", `,"rigel":{"types":["ecran"],"permissions":["clavier_souris"]}`), nil)
	ecrireAppli(t, r, "etat", manif("etat", `,"rigel":{"types":["ecran"]}`), nil)
	p := &Pont{Racine: r, Journal: t.TempDir(), jetons: map[string]string{}, parAppli: map[string]string{}}
	var touches []string
	p.Touches = func(k []string) error { touches = k; return nil }
	h := p.Handler()
	jb, je := p.Jeton("boutons"), p.Jeton("etat")
	if jb == je || len(jb) != 64 {
		t.Fatal("jetons")
	}
	if b, _ := os.ReadFile(filepath.Join(DossierJetons, "boutons")); string(b) != jb {
		t.Fatal("jeton non écrit pour l'écran")
	}
	if code, _ := appelPont(t, h, "GET", "/v1/moi", "", ""); code != 401 {
		t.Fatalf("sans jeton : %d", code)
	}
	if code, _ := appelPont(t, h, "GET", "/v1/moi", "faux", ""); code != 401 {
		t.Fatalf("faux jeton : %d", code)
	}
	if code, corps := appelPont(t, h, "GET", "/v1/moi", jb, ""); code != 200 || !strings.Contains(corps, `"clavier_souris"`) {
		t.Fatalf("moi : %d %s", code, corps)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/clavier/touches", je, `{"keys":["MetaLeft","Space"]}`); code != 403 {
		t.Fatalf("sans la permission : %d", code)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/clavier/touches", jb, `{"keys":["MetaLeft","Space"]}`); code != 200 || len(touches) != 2 {
		t.Fatalf("avec la permission : %d %v", code, touches)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/clavier/touches", jb, `{"keys":[]}`); code != 400 {
		t.Fatalf("aucune touche : %d", code)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/mac/exec", jb, `{"command":"ls"}`); code != 403 {
		t.Fatalf("mac sans permission : %d", code)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/journal", je, `{"level":"warn","message":"coucou"}`); code != 200 {
		t.Fatalf("journal : %d", code)
	}
	if !strings.Contains(lireJournalDuJour(t, p.Journal), "coucou") {
		t.Fatal("ligne absente du journal")
	}
	// Corps de plus de 16 Ko refusé.
	gros := `{"text":"` + strings.Repeat("a", 20000) + `"}`
	if code, _ := appelPont(t, h, "POST", "/v1/clavier/taper", jb, gros); code != 400 {
		t.Fatalf("corps trop gros : %d", code)
	}
}

func TestLigneAuthorizedKeys(t *testing.T) {
	pub := ed25519.PublicKey(bytes.Repeat([]byte{7}, 32))
	l := LigneAuthorizedKeys(pub, "kvm-rigel")
	champs := strings.Fields(l)
	if len(champs) != 3 || champs[0] != "ssh-ed25519" || champs[2] != "kvm-rigel" {
		t.Fatalf("ligne : %s", l)
	}
	b, err := base64.StdEncoding.DecodeString(champs[1])
	if err != nil || len(b) != 4+11+4+32 {
		t.Fatalf("blob : %v %d", err, len(b))
	}
	if binary.BigEndian.Uint32(b) != 11 || string(b[4:15]) != "ssh-ed25519" || !bytes.Equal(b[19:], pub) {
		t.Fatal("blob mal formé")
	}
	if !strings.Contains(CommandeInstallation(l), "grep -qxF '"+l+"'") {
		t.Fatal("commande d'installation")
	}
}

func TestMacEmpreinteRetenue(t *testing.T) {
	d := t.TempDir()
	m := &Mac{FichierCle: filepath.Join(d, "cle"), FichierConfig: filepath.Join(d, "mac.json"),
		AdresseMac: func() string { return "10.47.127.100" }}
	var connues []string
	m.executer = func(_ context.Context, adresse, u string, _ ed25519.PrivateKey, connue, cmd string, _ time.Duration) ([]byte, int, string, error) {
		connues = append(connues, connue)
		return []byte("macOS\n27.0\n"), 0, "SHA256:abc", nil
	}
	if _, err := m.Executer(context.Background(), "sw_vers", time.Second); err == nil {
		t.Fatal("sans utilisateur : accepté")
	}
	if m.RegleUtilisateur("emm; rm -rf /") == nil {
		t.Fatal("nom douteux accepté")
	}
	_ = m.RegleUtilisateur("emm")
	r, err := m.Executer(context.Background(), "sw_vers", time.Second)
	if err != nil || r.Sortie != "macOS\n27.0\n" {
		t.Fatalf("exécution : %v %+v", err, r)
	}
	_, _ = m.Executer(context.Background(), "sw_vers", time.Second)
	if len(connues) != 2 || connues[0] != "" || connues[1] != "SHA256:abc" {
		t.Fatalf("empreinte non retenue : %v", connues)
	}
	cle1, _ := m.Cle()
	cle2, _ := m.Cle()
	if !cle1.Equal(cle2) {
		t.Fatal("clé recréée")
	}
	if st, _ := os.Stat(m.FichierCle); st.Mode().Perm() != 0o600 {
		t.Fatalf("droits de la clé : %v", st.Mode().Perm())
	}
	_ = m.RegleUtilisateur("autre")
	if m.Config().EmpreinteMac != "" {
		t.Fatal("autre compte : empreinte gardée")
	}
	m.AdresseMac = func() string { return "" }
	if _, err := m.Executer(context.Background(), "x", time.Second); err == nil || !strings.Contains(err.Error(), "USB") {
		t.Fatalf("sans Mac sur le câble : %v", err)
	}
}

const outilsTest = `{"script":"outils.py","tools":[
 {"name":"echo","description":"Renvoie ses arguments","inputSchema":{"type":"object","properties":{"x":{"type":"string"}}}},
 {"name":"panne","description":"Échoue","inputSchema":{"type":"object"}}]}`

const scriptOutilsTest = `import json, sys, os
req = json.load(sys.stdin)
if req["name"] == "echo":
    print(json.dumps({"result": {"x": req["arguments"].get("x"), "app": os.environ["RIGEL_APP_ID"]}}))
else:
    print(json.dumps({"error": "en panne"}))
`

func TestOutilsApplis(t *testing.T) {
	r := t.TempDir()
	ecrireAppli(t, r, "fiche-mac", manif("fiche-mac", `,"rigel":{"types":["outils_ia"],"outils_ia":"outils.json"}`),
		map[string]string{"outils.json": outilsTest, "outils.py": scriptOutilsTest})
	ecrireAppli(t, r, "casse", manif("casse", `,"rigel":{"types":["outils_ia"],"outils_ia":"outils.json"}`),
		map[string]string{"outils.json": `{"script":"../x.py","tools":[]}`})
	l := ListerOutils(r)
	if len(l) != 2 || l[0].NomComplet != "app_fiche_mac_echo" {
		t.Fatalf("outils : %+v", l)
	}
	p := &Pont{Racine: r, jetons: map[string]string{}, parAppli: map[string]string{}}
	res, err := AppelerOutil(context.Background(), r, p, "app_fiche_mac_echo", json.RawMessage(`{"x":"bonjour"}`))
	if err != nil || string(res) != `{"x": "bonjour", "app": "fiche-mac"}` {
		t.Fatalf("appel : %s %v", res, err)
	}
	if _, err := AppelerOutil(context.Background(), r, p, "app_fiche_mac_panne", nil); err == nil || err.Error() != "en panne" {
		t.Fatalf("erreur de l'outil : %v", err)
	}
	if _, err := AppelerOutilAppli(context.Background(), r, p, "fiche-mac", "echo", json.RawMessage(`{}`)); err != nil {
		t.Fatalf("depuis la page : %v", err)
	}
	if _, err := AppelerOutil(context.Background(), r, p, "app_inconnu", nil); err == nil {
		t.Fatal("outil inconnu accepté")
	}
}

func TestFichierWeb(t *testing.T) {
	r := t.TempDir()
	ecrireAppli(t, r, "sauvegarde", manif("sauvegarde", `,"rigel":{"types":["web"],"web":"web"}`),
		map[string]string{"web/index.html": "<html>", "web/app.js": "1", "secret.txt": "non"})
	if f := FichierWeb(r, "sauvegarde", "/"); !strings.HasSuffix(f, "web/index.html") {
		t.Fatalf("index : %q", f)
	}
	if f := FichierWeb(r, "sauvegarde", "/app.js"); !strings.HasSuffix(f, "web/app.js") {
		t.Fatalf("app.js : %q", f)
	}
	for _, c := range []string{"/../secret.txt", "/../app.json", "/%2e%2e/secret.txt", "/web/../../x"} {
		if f := FichierWeb(r, "sauvegarde", c); f != "" {
			t.Fatalf("%s sort du dossier : %q", c, f)
		}
	}
	_ = os.Symlink(filepath.Join(r, "sauvegarde", "secret.txt"), filepath.Join(r, "sauvegarde", "web", "lien.txt"))
	if f := FichierWeb(r, "sauvegarde", "/lien.txt"); f != "" {
		t.Fatalf("lien symbolique suivi : %q", f)
	}
	if f := FichierWeb(r, "../etc", "/passwd"); f != "" {
		t.Fatal("dossier douteux")
	}
}
