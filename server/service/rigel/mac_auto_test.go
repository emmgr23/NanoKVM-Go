package rigel

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestEtapesAutoMac(t *testing.T) {
	var journal []string
	p := &Pont{
		Touches: func(k []string) error { journal = append(journal, "k:"+strings.Join(k, "+")); return nil },
		Taper:   func(s string) error { journal = append(journal, "t:"+s); return nil },
	}
	etapes := etapesAutoMac("echo x")
	for i := range etapes {
		etapes[i].attente = time.Millisecond
	}
	if err := jouerEtapes(context.Background(), p, etapes); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(journal, " | ")
	want := "k:MetaLeft+Space | t:Terminal | k:Enter | t:clear; echo x && echo 'KVM Rigel: key added' | k:Enter"
	if got != want {
		t.Fatalf("étapes :\n%s\nattendu :\n%s", got, want)
	}
	if jouerEtapes(context.Background(), &Pont{}, etapes) == nil {
		t.Fatal("sans clavier : erreur attendue")
	}
}

// Une seule frappe à la fois, puis 10 s de repos (boucle du test du clavier
// relancée toutes les 3,7 s chez Emm le 03/12).
func TestPrendreFrappe(t *testing.T) {
	frappeMu.Lock()
	frappeEnCours, frappeFin = false, time.Time{}
	frappeMu.Unlock()
	fin, err := PrendreFrappe()
	if err != nil {
		t.Fatalf("première frappe refusée : %v", err)
	}
	if _, err := PrendreFrappe(); err == nil {
		t.Fatal("deuxième frappe acceptée pendant la première")
	}
	fin()
	if _, err := PrendreFrappe(); err == nil || !strings.Contains(err.Error(), "try again") {
		t.Fatalf("frappe acceptée juste après la fin : %v", err)
	}
	frappeMu.Lock()
	frappeFin = time.Now().Add(-frappeRepos - time.Second)
	frappeMu.Unlock()
	fin2, err := PrendreFrappe()
	if err != nil {
		t.Fatalf("frappe refusée après le repos : %v", err)
	}
	fin2()
}
