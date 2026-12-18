package rigel

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- Bluetooth : rapports, SDP, clés ---

func TestRapportsBT(t *testing.T) {
	r, err := RapportClavierBT([]byte{2, 0, 4, 0, 0, 0, 0, 0}) // Maj + A
	if err != nil || !bytes.Equal(r, []byte{0xA1, 1, 2, 0, 4, 0, 0, 0, 0, 0}) {
		t.Fatal(r, err)
	}
	r, _ = RapportRelatifBT([]byte{1, 5, 0xFB, 0})
	if !bytes.Equal(r, []byte{0xA1, 2, 1, 5, 0xFB, 0}) {
		t.Fatal(r)
	}
	r, _ = RapportAbsoluBT([]byte{1, 1, 0xFF, 0x3F, 0x00, 0x40, 0})
	if !bytes.Equal(r, []byte{0xA1, 3, 1, 0xFF, 0x3F, 0x00, 0x40, 0}) {
		t.Fatal(r)
	}
	if _, err := RapportClavierBT([]byte{1}); err == nil {
		t.Fatal("longueur fausse acceptée")
	}
}

// Le descripteur ouvre et ferme autant de collections (3 applications, 2
// physiques).
func TestDescripteurBT(t *testing.T) {
	ouvre, ferme := 0, 0
	for i := 0; i < len(descripteurBT); {
		p := descripteurBT[i]
		taille := int(p & 3)
		if taille == 3 {
			taille = 4
		}
		if p == 0xA1 {
			ouvre++
		}
		if p == 0xC0 {
			ferme++
		}
		i += 1 + taille
	}
	if ouvre != 5 || ferme != 5 {
		t.Fatalf("collections %d/%d", ouvre, ferme)
	}
}

func pduRecherche(txn uint16, uuid uint16, max uint16) []byte {
	params := append(sdpSeq(sdpUUID(uuid)), byte(max>>8), byte(max))
	params = append(params, sdpSeq(sdpU32(0x0000FFFF))...) // tous les attributs
	params = append(params, 0)
	return append([]byte{sdpRechercheAttr, byte(txn >> 8), byte(txn), byte(len(params) >> 8), byte(len(params))}, params...)
}

// SDP : la recherche HID renvoie l'enregistrement HID (avec le descripteur),
// la recherche PnP le Device ID ; une petite limite force la continuation et
// les morceaux recollés redonnent la réponse entière.
func TestServeurSDP(t *testing.T) {
	s := ServeurSDP{Enregistrements: []enregistrementSDP{enregistrementHID("Rigel KVM"), enregistrementPnP()}}
	rep := s.Repondre(pduRecherche(7, 0x1124, 0xFFFF))
	if rep[0] != sdpRechercheAttrRe || binary.BigEndian.Uint16(rep[1:3]) != 7 {
		t.Fatalf("réponse %x", rep[:5])
	}
	n := int(binary.BigEndian.Uint16(rep[5:7]))
	entier := rep[7 : 7+n]
	if rep[7+n] != 0 {
		t.Fatal("continuation inattendue")
	}
	if !bytes.Contains(entier, descripteurBT) || !bytes.Contains(entier, []byte("Rigel KVM")) {
		t.Fatal("descripteur ou nom absent")
	}
	if bytes.Contains(entier, sdpU16(0x1D6B)) {
		t.Fatal("PnP renvoyé pour une recherche HID")
	}
	pnp := s.Repondre(pduRecherche(8, 0x1200, 0xFFFF))
	if !bytes.Contains(pnp, sdpU16(0x1D6B)) {
		t.Fatal("PnP absent")
	}
	// Morceaux de 64 octets.
	var recolle []byte
	cont := []byte{0}
	for i := 0; i < 50; i++ {
		pdu := pduRecherche(9, 0x1124, 64)
		pdu = append(pdu[:len(pdu)-1], cont...)
		binary.BigEndian.PutUint16(pdu[3:5], uint16(len(pdu)-5))
		r := s.Repondre(pdu)
		if r[0] != sdpRechercheAttrRe {
			t.Fatalf("erreur %x", r)
		}
		m := int(binary.BigEndian.Uint16(r[5:7]))
		recolle = append(recolle, r[7:7+m]...)
		cont = r[7+m:]
		if cont[0] == 0 {
			break
		}
	}
	if !bytes.Equal(recolle, entier) {
		t.Fatal("morceaux recollés différents")
	}
	// Filtrage : seulement le nom de service.
	params := append(sdpSeq(sdpUUID(0x1124)), 0xFF, 0xFF)
	params = append(params, sdpSeq(sdpU16(0x0100))...)
	params = append(params, 0)
	r := s.Repondre(append([]byte{sdpRechercheAttr, 0, 1, byte(len(params) >> 8), byte(len(params))}, params...))
	if bytes.Contains(r, descripteurBT) || !bytes.Contains(r, []byte("Rigel KVM")) {
		t.Fatal("filtrage des attributs")
	}
	// Requête tronquée : erreur, pas de panique.
	if r := s.Repondre([]byte{sdpRechercheAttr, 0, 2, 0, 9, 0x35}); r[0] != sdpErreur {
		t.Fatalf("pas d'erreur : %x", r)
	}
}

func TestClesLien(t *testing.T) {
	p := make([]byte, 26)
	p[0] = 1
	copy(p[1:7], []byte{0x66, 0x55, 0x44, 0x33, 0x22, 0x11})
	p[8] = 4
	for i := 0; i < 16; i++ {
		p[9+i] = byte(i)
	}
	c, garder, err := LireNouvelleCle(p)
	if err != nil || !garder || c.Adresse != "11:22:33:44:55:66" || c.TypeCle != 4 {
		t.Fatal(c, garder, err)
	}
	params := ParamsChargerCles([]CleLien{c, {Adresse: "mauvaise"}})
	if len(params) != 3+25 || params[1] != 1 || !bytes.Equal(params[3:9], p[1:7]) || !bytes.Equal(params[11:27], p[9:25]) {
		t.Fatalf("%x", params)
	}
	a, err := adresseOctets("11:22:33:44:55:66")
	if err != nil || adresseTexte(a[:]) != "11:22:33:44:55:66" {
		t.Fatal(a, err)
	}
}

func TestBluetoothSansControleur(t *testing.T) {
	old, oldF := RacineSys, FichierBluetooth
	RacineSys, FichierBluetooth = t.TempDir(), filepath.Join(t.TempDir(), "bt.json")
	defer func() { RacineSys, FichierBluetooth = old, oldF }()
	b := NouveauBluetooth(nil)
	oui := true
	if err := b.Regler(&oui, "bluetooth", ""); err == nil || !strings.Contains(err.Error(), "hci0") {
		t.Fatal(err)
	}
	e := b.Etat()
	if e.Present || !e.Actif || e.Sortie != "bluetooth" || e.Erreur == "" {
		t.Fatalf("%+v", e)
	}
	if b.Active() {
		t.Fatal("sortie Bluetooth sans appareil relié")
	}
	// Réglages gardés.
	if b2 := NouveauBluetooth(nil); !b2.Etat().Actif {
		t.Fatal("réglage perdu")
	}
}

// --- Lecteurs supplémentaires ---

func lecteursDeTest(t *testing.T) (*Lecteurs, string) {
	g, boot, data := t.TempDir(), t.TempDir(), t.TempDir()
	oldG, oldB, oldD := RacineGadget, DossierBoot, DossierImages
	RacineGadget, DossierBoot, DossierImages = g, boot, data
	t.Cleanup(func() { RacineGadget, DossierBoot, DossierImages = oldG, oldB, oldD })
	_ = os.MkdirAll(filepath.Join(g, "configs/c.1/mass_storage.disk0"), 0o755)
	for _, l := range []string{"lun.0", "lun.1", "lun.2"} {
		_ = os.MkdirAll(filepath.Join(g, "functions/mass_storage.disk0", l), 0o755)
	}
	_ = os.WriteFile(filepath.Join(g, "functions/mass_storage.disk0/lun.0/file"), []byte(filepath.Join(data, "win.iso")+"\n"), 0o644)
	for _, n := range []string{"win.iso", "pilotes.img", "notes.txt"} {
		_ = os.WriteFile(filepath.Join(data, n), []byte("x"), 0o644)
	}
	// Contrôleur USB simulé : on compte les détachements et rattachements.
	oldDet, oldRat := detacherUDC, rattacherUDC
	t.Cleanup(func() { detacherUDC, rattacherUDC = oldDet, oldRat })
	udcTest = [2]int{}
	detacherUDC = func() (string, error) { udcTest[0]++; return "udc-test", nil }
	rattacherUDC = func(string) error { udcTest[1]++; return nil }
	return &Lecteurs{}, g
}

var udcTest [2]int

func TestLecteurs(t *testing.T) {
	l, g := lecteursDeTest(t)
	e, err := l.RegleNombre(2)
	if err != nil || e.Nombre != 2 || e.Actifs != 2 || e.Redemarrer || e.Principal != "win.iso" {
		t.Fatalf("%+v %v", e, err)
	}
	if strings.Join(e.Images, ",") != "pilotes.img,win.iso" {
		t.Fatal(e.Images)
	}
	if _, err := l.Inserer(1, "win.iso", true, true); err == nil {
		t.Fatal("image du lecteur principal acceptée")
	}
	if _, err := l.Inserer(1, "../../etc/passwd", false, false); err == nil {
		t.Fatal("chemin hors /data accepté")
	}
	if _, err := l.Inserer(1, "notes.txt", false, false); err == nil {
		t.Fatal("fichier non image accepté")
	}
	e, err = l.Inserer(1, "pilotes.img", false, true)
	if err != nil {
		t.Fatal(err)
	}
	lun := filepath.Join(g, "functions/mass_storage.disk0/lun.1")
	if b, _ := os.ReadFile(filepath.Join(lun, "file")); !strings.HasSuffix(string(b), "pilotes.img") {
		t.Fatalf("fichier %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(lun, "ro")); string(b) != "1" {
		t.Fatal("lecture seule")
	}
	if d := e.Lecteurs[0]; d.Fichier != "pilotes.img" || !d.Lecture {
		t.Fatalf("%+v", d)
	}
	if _, err := l.Inserer(2, "pilotes.img", false, false); err == nil {
		t.Fatal("même image dans deux lecteurs")
	}
	if b, _ := os.ReadFile(filepath.Join(lun, "inquiry_string")); string(b) != "sipeed  pilotes         1.00" {
		t.Fatalf("nom vu par l'ordinateur %q", b)
	}
	if _, err := l.Inserer(1, "", false, false); err != nil {
		t.Fatal(err)
	}
	// 09/12 : l'éjection vide bien le fichier et passe par un détachement du
	// contrôleur (le Mac gardait le disque après le X).
	if b, _ := os.ReadFile(filepath.Join(lun, "file")); strings.TrimSpace(string(b)) != "" {
		t.Fatalf("fichier après éjection %q", b)
	}
	if udcTest[0] != 2 || udcTest[1] != 2 {
		t.Fatalf("contrôleur détaché %d fois, rattaché %d fois", udcTest[0], udcTest[1])
	}
	if _, err := os.Stat(filepath.Join(DossierBoot, "rigel.lun1")); err == nil {
		t.Fatal("support gardé après éjection")
	}
	if _, err := l.RegleNombre(4); err == nil {
		t.Fatal("4 lecteurs acceptés")
	}
	if e, _ := l.RegleNombre(3); !e.Redemarrer {
		t.Fatal("redémarrage de l'USB non signalé")
	}
}

// --- Rapports de test ---

func TestRapports(t *testing.T) {
	old := DossierRapports
	DossierRapports = t.TempDir()
	defer func() { DossierRapports = old }()
	rs := NouveauxRapports(func(context.Context) ([]byte, error) { return jpegGris(t, 90), nil })
	h := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)
	rs.maintenant = func() time.Time { return h }
	if _, err := rs.Etape(context.Background(), "x", "", "", "", true); err == nil {
		t.Fatal("étape sans test")
	}
	outils := map[string]OutilNatif{}
	for _, o := range rs.OutilsIA() {
		outils[o.Nom] = o
	}
	appel := func(nom, args string) map[string]any {
		b, err := outils[nom].Appel(context.Background(), json.RawMessage(args))
		if err != nil {
			t.Fatalf("%s: %v", nom, err)
		}
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return m
	}
	appel("test_start", `{"title":"NabuKey dictation","target":"iPhone 17 Pro Max, NabuKey 1.4"}`)
	appel("test_step", `{"action":"Open Notes and tap the mic key","expected":"Recording starts","observed":"Red dot shown","result":"pass"}`)
	m := appel("test_step", `{"action":"Speak","result":"fail","screenshot":false}`)
	if m["screenshot"] != false {
		t.Fatal(m)
	}
	if _, err := outils["test_step"].Appel(context.Background(), json.RawMessage(`{"action":"x","result":"maybe"}`)); err == nil {
		t.Fatal("résultat inconnu accepté")
	}
	appel("test_end", `{"verdict":"fail","summary":"Dictation stops after 2 s"}`)
	l := ListeRapports()
	if len(l) != 1 || l[0].Verdict != "fail" || l[0].ID != "20261204-150000" {
		t.Fatalf("%+v", l)
	}
	r, err := lireRapport(l[0].ID)
	if err != nil || len(r.Etapes) != 2 || !r.Etapes[0].Capture || r.Etapes[1].Capture {
		t.Fatalf("%+v %v", r, err)
	}
	page := PageHTML(r)
	if !strings.Contains(page, "data:image/jpeg;base64,") || !strings.Contains(page, "Dictation stops after 2 s") || strings.Contains(page, "<script") {
		t.Fatal("page")
	}
	if _, err := lireRapport("../x"); err == nil {
		t.Fatal("identifiant dangereux accepté")
	}
	// Élagage : on garde les 10 derniers.
	for i := 0; i < 12; i++ {
		h = h.Add(time.Minute)
		if _, err := rs.Commencer("r", "", ""); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(ListeRapports()); n != MaxRapports {
		t.Fatalf("%d rapports", n)
	}
}

// --- Flotte ---

func TestSignatureFlotte(t *testing.T) {
	old := FichierFlotte
	FichierFlotte = filepath.Join(t.TempDir(), "f.json")
	defer func() { FichierFlotte = old }()
	f := NouvelleFlotte(&Pont{})
	if err := f.RegleCle("abc"); err == nil {
		t.Fatal("clé courte acceptée")
	}
	k := f.NouvelleCle()
	cle, _ := hexDecode(k)
	now := time.Now()
	s := Signer(cle, "POST", "/api/rigel-fleet/type", now.Unix(), []byte(`{"text":"a"}`))
	if err := f.Verifier("POST", "/api/rigel-fleet/type", itoa64(now.Unix()), s, []byte(`{"text":"a"}`)); err != nil {
		t.Fatal(err)
	}
	if err := f.Verifier("POST", "/api/rigel-fleet/type", itoa64(now.Unix()), s, []byte(`{"text":"a"}`)); err == nil {
		t.Fatal("rejeu accepté")
	}
	s2 := Signer(cle, "POST", "/api/rigel-fleet/type", now.Unix(), []byte(`{"text":"b"}`))
	if err := f.Verifier("POST", "/api/rigel-fleet/type", itoa64(now.Unix()), s2, []byte(`{"text":"c"}`)); err == nil {
		t.Fatal("corps changé accepté")
	}
	vieux := now.Add(-2 * time.Minute).Unix()
	s3 := Signer(cle, "GET", "/x", vieux, nil)
	if err := f.Verifier("GET", "/x", itoa64(vieux), s3, nil); err == nil {
		t.Fatal("heure trop ancienne acceptée")
	}
}

// Deux KVM dans le même processus : A ajoute B, B ajoute A en retour (join),
// A lit le texte de l'écran de B et le tape chez lui, A joue une macro de B.
func TestFlotteDeuxKVM(t *testing.T) {
	dir := t.TempDir()
	tapeA, tapeB, macroB := []string{}, []string{}, []string{}
	pontA := &Pont{Taper: func(s string) error { tapeA = append(tapeA, s); return nil }}
	pontB := &Pont{
		Taper:   func(s string) error { tapeB = append(tapeB, s); return nil },
		Capture: func(context.Context) ([]byte, error) { return []byte{0xFF, 0xD8, 1}, nil },
	}
	FichierFlotte = filepath.Join(dir, "a.json")
	a := NouvelleFlotte(pontA)
	FichierFlotte = filepath.Join(dir, "b.json")
	b := NouvelleFlotte(pontB)
	b.JouerMacro = func(_ context.Context, id string) error { macroB = append(macroB, id); return nil }
	cle := a.NouvelleCle()
	if err := b.RegleCle(cle); err != nil {
		t.Fatal(err)
	}
	a.RegleNom("Bureau")
	b.RegleNom("Salon")
	srvA := httptest.NewTLSServer(a)
	srvB := httptest.NewTLSServer(b)
	defer srvA.Close()
	defer srvB.Close()
	// Le pair B voit A à l'adresse de srvA (le join passe par ClientIP).
	clientTest := func(string) *http.Client {
		return &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	}
	a.client, b.client = clientTest, clientTest
	a.PortLocal = srvA.Listener.Addr().(*net.TCPAddr).Port
	ctx := context.Background()
	p, err := a.Ajouter(ctx, strings.TrimPrefix(srvB.URL, "https://"))
	if err != nil {
		t.Fatal(err)
	}
	if p.Nom != "Salon" || p.Empreinte == "" || !p.EnLigne {
		t.Fatalf("%+v", p)
	}
	// B a ajouté A en retour (join), une seule fois.
	for i := 0; i < 200 && len(b.Etat().Pairs) == 0; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if e := b.Etat(); len(e.Pairs) != 1 || e.Pairs[0].Nom != "Bureau" {
		t.Fatalf("join : %+v", e)
	}
	time.Sleep(50 * time.Millisecond)
	if n := len(a.Etat().Pairs); n != 1 {
		t.Fatalf("A a %d pairs (aller-retour sans fin ?)", n)
	}
	j, err := a.EcranPair(ctx, p.ID)
	if err != nil || !bytes.Equal(j, []byte{0xFF, 0xD8, 1}) {
		t.Fatal(j, err)
	}
	if err := a.TaperPair(ctx, p.ID, "bonjour"); err != nil || strings.Join(tapeB, "") != "bonjour" {
		t.Fatal(tapeB, err)
	}
	if err := a.JouerMacroPair(ctx, p.ID, "save"); err != nil || strings.Join(macroB, "") != "save" {
		t.Fatal(macroB, err)
	}
	// Mauvaise clé : refus.
	_ = b.RegleCle(strings.Repeat("ab", 32))
	if err := a.TaperPair(ctx, p.ID, "x"); err == nil || !strings.Contains(err.Error(), "signature") {
		t.Fatal(err)
	}
	if e := a.Etat(); e.Pairs[0].EnLigne {
		t.Fatal("pair hors ligne non noté")
	}
	// Empreinte changée : refus côté client épinglé.
	a.client = clientEpingle
	a.mu.Lock()
	a.reglages.Pairs[0].Empreinte = strings.Repeat("0", 64)
	a.mu.Unlock()
	if _, err := a.EcranPair(ctx, p.ID); err == nil {
		t.Fatal("certificat changé accepté")
	}
}

func hexDecode(s string) ([]byte, error) {
	b := make([]byte, len(s)/2)
	for i := range b {
		var v byte
		for _, c := range s[2*i : 2*i+2] {
			v <<= 4
			switch {
			case c >= '0' && c <= '9':
				v |= byte(c - '0')
			default:
				v |= byte(c-'a') + 10
			}
		}
		b[i] = v
	}
	return b, nil
}

func itoa64(n int64) string { return itoa(int(n)) }

// --- Mises à jour à l'essai ---

func TestEssai(t *testing.T) {
	dir := t.TempDir()
	oldC, oldE, oldK, oldV, oldD, oldH, oldL := FichierConfirmee, DossierEtatRigel, DossierCacheMaj, VersionInstallee, DelaiConfirmer, CheminClavierUSB, lancerSurveillanceEssai
	defer func() {
		FichierConfirmee, DossierEtatRigel, DossierCacheMaj, VersionInstallee, DelaiConfirmer, CheminClavierUSB, lancerSurveillanceEssai = oldC, oldE, oldK, oldV, oldD, oldH, oldL
	}()
	FichierConfirmee, DossierEtatRigel, DossierCacheMaj = filepath.Join(dir, "conf"), dir, filepath.Join(dir, "cache")
	CheminClavierUSB = filepath.Join(dir, "hidg0")
	DelaiConfirmer = time.Millisecond
	lances := 0
	lancerSurveillanceEssai = func() { lances++ }
	version := "0.2.7-rigel.38"
	VersionInstallee = func() string { return version }
	// Premier démarrage : pas de clavier, pas de confirmation.
	ConfirmerVersion(context.Background(), nil)
	if lireVersion(FichierConfirmee) != "" {
		t.Fatal("confirmée sans clavier")
	}
	_ = os.WriteFile(CheminClavierUSB, nil, 0o644)
	ConfirmerVersion(context.Background(), nil)
	if lireVersion(FichierConfirmee) != version || lances != 0 {
		t.Fatal("première confirmation")
	}
	// Nouvelle version : essai, surveillance relancée, retour possible si la
	// version confirmée est en cache.
	_ = os.MkdirAll(filepath.Join(DossierCacheMaj, "nanokvm-go_"+version), 0o755)
	for _, n := range []string{"kvmcomm_" + version + "_armhf.deb", "nanokvm-go_" + version + "_armhf.deb"} {
		_ = os.WriteFile(filepath.Join(DossierCacheMaj, "nanokvm-go_"+version, n), nil, 0o644)
	}
	version = "0.2.7-rigel.39"
	e := EtatMiseAEssai()
	if !e.EnEssai || !e.Precedente || e.Confirmee != "0.2.7-rigel.38" {
		t.Fatalf("%+v", e)
	}
	_ = os.WriteFile(filepath.Join(dir, "retour-arriere"), []byte("1764860400 0.2.7-rigel.39 0.2.7-rigel.38\n"), 0o644)
	ConfirmerVersion(context.Background(), nil)
	if lances != 1 || lireVersion(FichierConfirmee) != version {
		t.Fatal("essai")
	}
	if e := EtatMiseAEssai(); e.EnEssai || !strings.Contains(e.Retour, "0.2.7-rigel.39 -> 0.2.7-rigel.38") {
		t.Fatalf("%+v", e)
	}
}

// --- Pilote d'installation : étapes tap, hold, drive ; action de guetteur ---

func TestEtapesPilote(t *testing.T) {
	a, frappes, _, _ := automatesDeTest(t)
	maintenues := []string{}
	a.Pont.Maintenir = func(k []string, d time.Duration) error {
		maintenues = append(maintenues, strings.Join(k, "+")+"/"+d.String())
		return nil
	}
	l, g := lecteursDeTest(t)
	if _, err := l.RegleNombre(1); err != nil {
		t.Fatal(err)
	}
	a.Lecteurs = l
	dormi := time.Duration(0)
	a.dormir = func(ctx context.Context, d time.Duration) error { dormi += d; time.Sleep(time.Millisecond); return nil }
	s := []Scenario{{ID: "s", Nom: "Boot", Etapes: []Etape{
		{Type: "drive", Lecteur: 1, Texte: "pilotes.img"},
		{Type: "hold", Touches: []string{"AltLeft"}, Ms: 4000},
		{Type: "tap", Touches: []string{"F12"}, Ms: 30},
	}}}
	if err := ValiderScenarios(s); err != nil {
		t.Fatal(err)
	}
	for _, e := range s[0].Etapes {
		if err := a.jouerEtape(context.Background(), e); err != nil {
			t.Fatal(e.Type, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(g, "functions/mass_storage.disk0/lun.1/file")); !strings.HasSuffix(string(b), "pilotes.img") {
		t.Fatal("drive")
	}
	if strings.Join(maintenues, ",") != "AltLeft/4s" || len(*frappes) == 0 || (*frappes)[0] != "F12" {
		t.Fatal(maintenues, *frappes)
	}
	mauvais := []Scenario{{ID: "m", Nom: "M", Etapes: []Etape{{Type: "hold", Touches: []string{"AltLeft"}, Ms: 60000}}}}
	if err := ValiderScenarios(mauvais); err == nil {
		t.Fatal("maintien de 60 s accepté")
	}
	mauvais[0].Etapes = []Etape{{Type: "drive", Lecteur: 4}}
	if err := ValiderScenarios(mauvais); err == nil {
		t.Fatal("lecteur 4 accepté")
	}
	if err := ValiderGuetteurs([]Guetteur{{ID: "g", Nom: "G", Mode: "change", Pair: "abc"}}); err == nil {
		t.Fatal("pair sans macro accepté")
	}
}

func TestSondageUVC(t *testing.T) {
	b := ControleSondage(1, 2)
	if len(b) != 34 || b[2] != 1 || b[3] != 2 || binary.LittleEndian.Uint32(b[4:]) != 333333 || binary.LittleEndian.Uint32(b[18:]) != 640*480*2 {
		t.Fatalf("%x", b)
	}
	if ControleSondage(1, 9)[3] != 1 {
		t.Fatal("cadre hors bornes")
	}
}

// 18/12, capture btmon de l'iPhone 17 Pro Max : MTU 256 annoncé, puis
// ServiceAttributeRequest sur la poignée HID avec 256 octets d'attributs.
// La réponse faisait 266 octets et ne partait pas. Avec le MTU, chaque PDU
// tient en 256 octets et les morceaux recollés redonnent l'enregistrement.
func TestSDPMTUiPhone(t *testing.T) {
	s := ServeurSDP{Enregistrements: []enregistrementSDP{enregistrementHID("Rigel KVM"), enregistrementPnP()}, MTU: 256}
	// PDU relevée octet par octet dans la capture (txn 0x0002).
	brute := []byte{0x04, 0x00, 0x02, 0x00, 0x0e, 0x00, 0x01, 0x00, 0x01, 0x01, 0x00, 0x35, 0x05, 0x0a, 0x00, 0x00, 0xff, 0xff, 0x00}
	h := enregistrementHID("Rigel KVM")
	attendu := h.filtrer([]plageAttr{{0, 0xFFFF}})
	var recolle []byte
	cont := []byte{0}
	for i := 0; i < 20; i++ {
		pdu := append(append([]byte(nil), brute[:len(brute)-1]...), cont...)
		binary.BigEndian.PutUint16(pdu[3:5], uint16(len(pdu)-5))
		r := s.Repondre(pdu)
		if r[0] != sdpAttributsRep {
			t.Fatalf("erreur %x", r)
		}
		if len(r) > 256 {
			t.Fatalf("PDU de %d octets, MTU 256", len(r))
		}
		m := int(binary.BigEndian.Uint16(r[5:7]))
		recolle = append(recolle, r[7:7+m]...)
		cont = r[7+m:]
		if cont[0] == 0 {
			break
		}
	}
	if !bytes.Equal(recolle, attendu) {
		t.Fatalf("recollé %d octets, attendu %d", len(recolle), len(attendu))
	}
	// Sans MTU, l'ancien comportement : 266 octets d'un coup.
	if r := (ServeurSDP{Enregistrements: s.Enregistrements}).Repondre(brute); len(r) != 266 {
		t.Fatalf("témoin : %d octets au lieu de 266", len(r))
	}
}
