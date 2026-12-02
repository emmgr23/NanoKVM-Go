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
