package rigel

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Résultat réel de nano_ocr_app (forme de result_writer.cpp) : deux blocs sur
// une ligne, un en dessous ; boîtes décalées de la zone (100, 50).
func TestLireResultatOCR(t *testing.T) {
	brut := []byte(`{"ocr":{"language":"zh","text":"Build Succeeded 12:04","block_count":3,"blocks":[
	{"id":1,"text":"Succeeded","bbox":[80,10,170,30],"confidence":0.97},
	{"id":2,"text":"12:04","bbox":[5,40,50,58],"confidence":0.91},
	{"id":3,"text":"Build","bbox":[10,12,70,31],"confidence":0.99}]}}`)
	r, err := LireResultatOCR(brut, 100, 50)
	if err != nil {
		t.Fatal(err)
	}
	if r.Texte != "Build Succeeded\n12:04" {
		t.Fatalf("texte %q", r.Texte)
	}
	if r.Blocs[0].Boite != [4]int{180, 60, 270, 80} {
		t.Fatalf("boîte %v", r.Blocs[0].Boite)
	}
	if !ContientTexte(r.Texte, "build  SUCCEEDED") || ContientTexte(r.Texte, "failed") || ContientTexte(r.Texte, " ") {
		t.Fatal("ContientTexte")
	}
}

// Faux nano_ocr_app : script qui écrit le JSON là où le vrai l'écrit.
func TestLecteurTexteFaux(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "nano_ocr_app")
	script := "#!/bin/sh\nimg=\"$2\"\nprintf '{\"ocr\":{\"blocks\":[{\"text\":\"OK\",\"bbox\":[1,2,3,4],\"confidence\":0.9}]}}' > \"${img%.*}_output_result.json\"\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	l := &LecteurTexte{Binaire: bin, Dossier: filepath.Join(dir, "ocr"), Delai: 5 * time.Second}
	r, err := l.Lire(context.Background(), []byte("jpeg"), 10, 20)
	if err != nil || r.Texte != "OK" || r.Blocs[0].Boite != [4]int{11, 22, 13, 24} {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := (&LecteurTexte{Binaire: filepath.Join(dir, "absent")}).Lire(context.Background(), nil, 0, 0); !errors.Is(err, ErrPasDeLecteur) {
		t.Fatalf("absent : %v", err)
	}
}

func TestZonePixels(t *testing.T) {
	x, y, w, h := Zone{0.5, 0.5, 0.25, 0.1}.Pixels(1920, 1080)
	if x != 960 || y != 540 || w != 480 || h != 108 {
		t.Fatal(x, y, w, h)
	}
	if x, y, w, h = (Zone{}).Pixels(1920, 1080); x != 0 || y != 0 || w != 1920 || h != 1080 {
		t.Fatal("zone vide", x, y, w, h)
	}
	// Minimum de 32 pixels pairs, ramené dans l'image.
	if x, _, w, _ = (Zone{0.999, 0, 0.001, 0.5}).Pixels(1920, 1080); w != 32 || x+w > 1920 || x%2 != 0 {
		t.Fatal("minimum", x, w)
	}
}

func TestValiderAutomates(t *testing.T) {
	ok := []Macro{{ID: "ctrl-alt-del", Nom: "Ctrl Alt Del", Combos: [][]string{{"ControlLeft", "AltLeft", "Delete"}}}}
	if err := ValiderMacros(ok); err != nil {
		t.Fatal(err)
	}
	for _, m := range [][]Macro{
		{{ID: "A", Nom: "x", Texte: "t"}},                                       // majuscule
		{{ID: "a", Nom: "x"}},                                                   // ni touches ni texte
		{{ID: "a", Nom: "x", Texte: "t", Combos: [][]string{{"KeyA"}}}},         // les deux
		{{ID: "a", Nom: "x", Texte: "t"}, {ID: "a", Nom: "y", Texte: "u"}},      // doublon
		{{ID: "a", Nom: "x", Combos: [][]string{make([]string, touchesMax+1)}}}, // trop de touches
	} {
		if ValiderMacros(m) == nil {
			t.Fatalf("accepté : %+v", m)
		}
	}
	if err := ValiderScenarios([]Scenario{{ID: "s", Nom: "S", Etapes: []Etape{{Type: "click", X: 0.5, Y: 0.5}, {Type: "wait_text", Texte: "OK", Ms: 5000}}}}); err != nil {
		t.Fatal(err)
	}
	if ValiderScenarios([]Scenario{{ID: "s", Nom: "S", Etapes: []Etape{{Type: "click", X: 2}}}}) == nil {
		t.Fatal("clic hors écran accepté")
	}
	if ValiderGuetteurs([]Guetteur{{ID: "g", Nom: "G", Mode: "text"}}) == nil {
		t.Fatal("guetteur texte sans texte accepté")
	}
}

func automatesDeTest(t *testing.T) (*Automates, *[]string, *uint8, *string) {
	dir := t.TempDir()
	FichierMacros, FichierScenarios, FichierGuetteurs = filepath.Join(dir, "m.json"), filepath.Join(dir, "s.json"), filepath.Join(dir, "g.json")
	frappes := &[]string{}
	gris := new(uint8)
	texte := new(string)
	p := &Pont{
		Touches:     func(k []string) error { *frappes = append(*frappes, strings.Join(k, "+")); return nil },
		Taper:       func(s string) error { *frappes = append(*frappes, "texte:"+s); return nil },
		Cliquer:     func(x, y float64) error { *frappes = append(*frappes, "clic"); return nil },
		CaptureZone: func(ctx context.Context, z Zone) ([]byte, int, int, error) { return jpegGris(t, *gris), 0, 0, nil },
	}
	a := NouveauxAutomates(p, nil)
	a.dormir = func(ctx context.Context, d time.Duration) error { return ctx.Err() }
	a.lireTexte = func(ctx context.Context, z Zone) (string, error) { return *texte, nil }
	return a, frappes, gris, texte
}

func TestJouerMacro(t *testing.T) {
	a, frappes, _, _ := automatesDeTest(t)
	m := Macro{ID: "m", Nom: "M", Combos: [][]string{{"ControlLeft", "KeyC"}, {"Enter"}}}
	if err := a.JouerMacro(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	if strings.Join(*frappes, ",") != "ControlLeft+KeyC,Enter" {
		t.Fatal(*frappes)
	}
}

// Scénario : clic, macro enregistrée, attente d'un texte déjà affiché.
func TestScenario(t *testing.T) {
	a, frappes, _, texte := automatesDeTest(t)
	*texte = "Installation terminée"
	_ = ecrireListe(FichierMacros, []Macro{{ID: "ok", Nom: "OK", Combos: [][]string{{"Enter"}}}})
	s := Scenario{ID: "s", Nom: "S", Etapes: []Etape{{Type: "click", X: 0.5, Y: 0.5}, {Type: "macro", Macro: "ok"}, {Type: "wait_text", Texte: "terminée"}}}
	if err := a.Lancer(s); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		if e := a.Etat(); e != nil && !e.Fin.IsZero() {
			if e.Erreur != "" {
				t.Fatal(e.Erreur)
			}
			if strings.Join(*frappes, ",") != "clic,Enter" {
				t.Fatal(*frappes)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("scénario pas fini")
}

// Guetteurs : « change » alerte au changement, « stable » quand la zone ne
// bouge plus depuis 10 s, « text » quand le texte apparaît (une fois).
func TestGuetteurs(t *testing.T) {
	a, _, gris, texte := automatesDeTest(t)
	al := NouvellesAlertes("")
	al.Fichier, al.FichierEcran = filepath.Join(t.TempDir(), "al.json"), ""
	a.Alertes = al
	_ = ecrireListe(FichierGuetteurs, []Guetteur{
		{ID: "c", Nom: "Change", Mode: "change", Actif: true, Repos: 1},
		{ID: "s", Nom: "Stable", Mode: "stable", Actif: true, Repos: 1},
		{ID: "t", Nom: "Texte", Mode: "text", Texte: "done", Actif: true, Repos: 1},
	})
	t0 := time.Now()
	ctx := context.Background()
	a.TourGuetteurs(ctx, t0) // références
	*gris = 200
	a.TourGuetteurs(ctx, t0.Add(10*time.Second))
	*texte = "Export done"
	a.TourGuetteurs(ctx, t0.Add(20*time.Second))
	a.TourGuetteurs(ctx, t0.Add(30*time.Second))
	msgs := []string{}
	for _, x := range al.Lister() {
		msgs = append(msgs, x.Message)
	}
	j := strings.Join(msgs, "|")
	for _, attendu := range []string{"Change: the watched area changed", "Stable: the watched area stopped changing", `Texte: "done" appeared`} {
		if !strings.Contains(j, attendu) {
			t.Fatalf("manque %q dans %s", attendu, j)
		}
	}
	if strings.Count(j, "appeared") != 1 {
		t.Fatalf("texte signalé plusieurs fois : %s", j)
	}
}

// jpegGris : image JPEG 64 x 36 d'un seul gris.
func jpegGris(t *testing.T, gris uint8) []byte {
	img := image.NewGray(image.Rect(0, 0, 64, 36))
	for i := range img.Pix {
		img.Pix[i] = gris
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Pont : l'app Macros de l'écran liste et joue les macros (permission
// clavier_souris) ; sans la permission, refus.
func TestPontMacros(t *testing.T) {
	a, frappes, _, _ := automatesDeTest(t)
	_ = ecrireListe(FichierMacros, []Macro{{ID: "ok", Nom: "Valider", Combos: [][]string{{"Enter"}}}})
	r := t.TempDir()
	ancien := DossierJetons
	DossierJetons = t.TempDir()
	defer func() { DossierJetons = ancien }()
	ecrireAppli(t, r, "boutons", manif("boutons", `,"rigel":{"types":["ecran"],"permissions":["clavier_souris"]}`), nil)
	ecrireAppli(t, r, "etat", manif("etat", `,"rigel":{"types":["ecran"]}`), nil)
	p := a.Pont
	p.Racine, p.Journal, p.jetons, p.parAppli = r, t.TempDir(), map[string]string{}, map[string]string{}
	h := p.Handler()
	jb, je := p.Jeton("boutons"), p.Jeton("etat")
	if code, corps := appelPont(t, h, "GET", "/v1/macros", jb, ""); code != 200 || !strings.Contains(corps, `"Valider"`) {
		t.Fatalf("liste : %d %s", code, corps)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/macros/run", je, `{"id":"ok"}`); code != 403 {
		t.Fatalf("sans permission : %d", code)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/macros/run", jb, `{"id":"ok"}`); code != 200 || strings.Join(*frappes, ",") != "Enter" {
		t.Fatalf("jouer : %d %v", code, *frappes)
	}
	if code, _ := appelPont(t, h, "POST", "/v1/macros/run", jb, `{"id":"absente"}`); code != 502 {
		t.Fatalf("absente : %d", code)
	}
}
