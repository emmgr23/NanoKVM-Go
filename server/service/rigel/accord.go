package rigel

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Accord sur l'écran du boîtier (B6) : une application demande, la personne
// devant le boîtier touche Autoriser ou Refuser. Rien ne passe sans réponse :
// au bout de 30 s, c'est un refus. L'écran (rigel_ui) lit la demande toutes
// les 300 ms et écrit la réponse.
//   demande : « id<TAB>application<TAB>question<TAB>échéance »
//   réponse : « id<TAB>oui|non »

var DossierAccord = "/run/rigel/accord"

const (
	// 30 s pour répondre : le temps de lever les yeux vers le boîtier.
	delaiAccord = 30 * time.Second
	// Lecture de la réponse toutes les 200 ms.
	periodeAccord = 200 * time.Millisecond
	// 80 caractères de question : 3 lignes au plus sur la carte de l'écran
	// (environ 36 caractères par ligne en paysage), boutons toujours visibles.
	questionMax = 80
	// 48 octets de nom d'application (la carte coupe au-delà).
	nomAccordMax = 48
)

var ErrAccordRefuse = errors.New("denied on the KVM screen")

type Accords struct {
	Dossier string
	Journal string
	mu      sync.Mutex // une demande à la fois : l'écran n'en montre qu'une
	delai   time.Duration
}

func NouveauxAccords(journal string) *Accords {
	return &Accords{Dossier: DossierAccord, Journal: journal, delai: delaiAccord}
}

func nettoyerChamp(s string, max int) string {
	s = strings.Join(strings.Fields(imprimable(s)), " ")
	for utf8.RuneCountInString(s) > max {
		_, n := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-n]
	}
	return s
}

// Demander : attend la réponse de l'écran (vrai = autorisé). Erreur si la
// question est vide ou trop longue, ou si l'écran ne répond pas à temps.
func (a *Accords) Demander(ctx context.Context, appli, question string) (bool, error) {
	q := strings.Join(strings.Fields(imprimable(question)), " ")
	if q == "" || utf8.RuneCountInString(q) > questionMax {
		return false, fmt.Errorf("question of 1 to %d characters expected", questionMax)
	}
	nom := nettoyerChamp(appli, nomAccordMax)
	a.mu.Lock()
	defer a.mu.Unlock()
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)
	delai := a.delai
	if delai == 0 {
		delai = delaiAccord
	}
	echeance := time.Now().Add(delai)
	if err := os.MkdirAll(a.Dossier, 0o755); err != nil {
		return false, err
	}
	demande := filepath.Join(a.Dossier, "demande")
	reponse := filepath.Join(a.Dossier, "reponse")
	_ = os.Remove(reponse)
	ligne := fmt.Sprintf("%s\t%s\t%s\t%d\n", id, nom, q, echeance.Unix())
	if err := ecrireCertificat(demande, []byte(ligne), 0o644); err != nil {
		return false, err
	}
	defer os.Remove(demande)
	NoterJournal(a.Journal, "accord", "info", fmt.Sprintf("%s asks on the screen: %s", nom, q))
	t := time.NewTicker(periodeAccord)
	defer t.Stop()
	for {
		if b, err := os.ReadFile(reponse); err == nil {
			champs := strings.Split(strings.TrimSpace(string(b)), "\t")
			if len(champs) == 2 && champs[0] == id {
				_ = os.Remove(reponse)
				oui := champs[1] == "oui"
				etat := "denied"
				if oui {
					etat = "allowed"
				}
				NoterJournal(a.Journal, "accord", "info", fmt.Sprintf("%s: %s on the screen", nom, etat))
				return oui, nil
			}
		}
		if time.Now().After(echeance) {
			NoterJournal(a.Journal, "accord", "info", nom+": no answer on the screen, denied")
			return false, nil
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-t.C:
		}
	}
}

// FichierLancer : l'écran ouvre l'application nommée dedans (rigel_ui,
// demandes_serveur), puis efface le fichier.
var FichierLancer = "/run/rigel/lancer"

func DemanderOuverture(dossier string) error {
	if !reDossierAppli.MatchString(dossier) {
		return errors.New("invalid app id")
	}
	_ = os.MkdirAll(filepath.Dir(FichierLancer), 0o755)
	return ecrireCertificat(FichierLancer, []byte(dossier+"\n"), 0o644)
}
