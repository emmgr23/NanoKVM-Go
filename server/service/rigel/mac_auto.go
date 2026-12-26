package rigel

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Réglage automatique du lien Mac (C2) retiré le 26/12 : il ouvrait le
// Terminal par Cmd+Espace, que beaucoup de gens (Emm le premier) ont
// réattribué ; chez lui, la frappe a ouvert son gestionnaire de
// presse-papiers et tapé la commande ailleurs. On ne peut pas connaître les
// raccourcis d'un Mac : la commande se copie et se colle à la main.

// Frappe dans le Mac (03/12) : le test du clavier a tourné en boucle 20 fois
// de suite chez Emm. La page était ouverte sur le Mac piloté, le bouton
// gardait le focus, et l'espace de la ligne tapée le recliquait. Une seule
// frappe à la fois, et 10 s de repos après chacune : une boucle de ce genre
// relance en 3,7 s (mesuré dans son journal), elle est donc coupée net.
var (
	frappeMu      sync.Mutex
	frappeEnCours bool
	frappeFin     time.Time
)

const frappeRepos = 10 * time.Second

// PrendreFrappe réserve le clavier du Mac ; rend la fonction à appeler à la
// fin, ou une erreur si une frappe tourne ou vient de finir.
func PrendreFrappe() (func(), error) {
	frappeMu.Lock()
	defer frappeMu.Unlock()
	if frappeEnCours {
		return nil, errors.New("the KVM is already typing on the Mac")
	}
	if attente := frappeRepos - time.Since(frappeFin); attente > 0 {
		return nil, fmt.Errorf("typing finished just now, try again in %d s", int(attente.Seconds())+1)
	}
	frappeEnCours = true
	return func() {
		frappeMu.Lock()
		frappeEnCours = false
		frappeFin = time.Now()
		frappeMu.Unlock()
	}, nil
}
