package rigel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func registreTest(t *testing.T) (*Registre, *time.Time) {
	t.Helper()
	d := t.TempDir()
	r := NouveauRegistre()
	r.Fichier = filepath.Join(d, "etc", "rigel_appareils.json")
	r.Liste = filepath.Join(d, "run", "appareils")
	r.Oublis = filepath.Join(d, "run", "oublier")
	maintenant := time.Unix(1796050000, 0)
	r.maintenant = func() time.Time { return maintenant }
	return r, &maintenant
}

func TestRegistreAjouterVerifierOublier(t *testing.T) {
	r, maintenant := registreTest(t)
	id, cle, err := r.Ajouter("iPhone", "iphone")
	if err != nil || len(id) != 16 || len(cle) < 40 {
		t.Fatalf("ajout : %q %q %v", id, cle, err)
	}
	// La clé elle-même n'est jamais écrite, seulement son empreinte.
	b, _ := os.ReadFile(r.Fichier)
	if strings.Contains(string(b), cle) {
		t.Fatal("la clé ne doit pas être gardée en clair")
	}
	if _, ok := r.Verifier(id, cle+"x"); ok {
		t.Fatal("une mauvaise clé doit être refusée")
	}
	if _, ok := r.Verifier("0000000000000000", cle); ok {
		t.Fatal("un autre id doit être refusé")
	}
	*maintenant = maintenant.Add(10 * time.Minute)
	f, ok := r.Verifier(id, cle)
	if !ok || f.Vu != maintenant.Unix() || f.Nom != "iPhone" {
		t.Fatalf("bonne clé refusée ou date non gardée : %+v %v", f, ok)
	}
	id2, cle2, _ := r.Ajouter("iPad", "IPAD")
	if l := r.Lister(); len(l) != 2 || l[1].Type != "ipad" && l[0].Type != "ipad" {
		t.Fatalf("liste : %+v", l)
	}
	if ok, err := r.Oublier(id); !ok || err != nil {
		t.Fatalf("oubli : %v %v", ok, err)
	}
	if _, ok := r.Verifier(id, cle); ok {
		t.Fatal("un appareil oublié ne doit plus entrer")
	}
	if _, ok := r.Verifier(id2, cle2); !ok {
		t.Fatal("les autres appareils ne doivent pas être touchés")
	}
	if ok, _ := r.Oublier(id); ok {
		t.Fatal("oublier deux fois : faux la seconde")
	}
}

func TestRegistreEnLigneEtListeEcran(t *testing.T) {
	r, maintenant := registreTest(t)
	id, _, _ := r.Ajouter("Mac\tmini", "mac")
	*maintenant = maintenant.Add(time.Hour)
	if l := r.Lister(); l[0].EnLigne {
		t.Fatal("vu il y a une heure : hors ligne")
	}
	if !r.Signaler(id) || !r.Lister()[0].EnLigne {
		t.Fatal("signal : en ligne")
	}
	*maintenant = maintenant.Add(151 * time.Second)
	if r.Lister()[0].EnLigne {
		t.Fatal("151 s sans signal : hors ligne")
	}
	if r.Signaler("inconnu") {
		t.Fatal("id inconnu : faux")
	}
	b, _ := os.ReadFile(r.Liste)
	champs := strings.Split(strings.TrimSpace(string(b)), "\t")
	if len(champs) != 5 || champs[0] != id || champs[1] != "mac" || champs[4] != "Macmini" {
		t.Fatalf("liste de l'écran : %q", b)
	}
}

func TestRegistreOublisDepuisEcran(t *testing.T) {
	r, _ := registreTest(t)
	id, _, _ := r.Ajouter("iPhone", "iphone")
	os.MkdirAll(r.Oublis, 0o700)
	os.WriteFile(filepath.Join(r.Oublis, id), nil, 0o600)
	var oublies []string
	r.TraiterOublis(func(i string) { oublies = append(oublies, i) })
	if len(oublies) != 1 || oublies[0] != id || len(r.Lister()) != 0 {
		t.Fatalf("oubli depuis l'écran : %v %+v", oublies, r.Lister())
	}
	if e, _ := os.ReadDir(r.Oublis); len(e) != 0 {
		t.Fatal("la demande doit être effacée")
	}
}

func TestRegistrePlafond(t *testing.T) {
	r, _ := registreTest(t)
	for i := 0; i < maxAppareils; i++ {
		if _, _, err := r.Ajouter("iPhone", "iphone"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := r.Ajouter("iPhone", "iphone"); err != ErrTropDAppareils {
		t.Fatalf("21e appareil : %v", err)
	}
}
