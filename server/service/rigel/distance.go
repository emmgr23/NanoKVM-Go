package rigel

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Tailscale pour l'écran Rigel (page Distance, 01/12) : « état<TAB>ip<TAB>nom »
// dans FichierTailscale. État vide : Tailscale ne répond pas (pas installé ou
// arrêté) ; sinon l'état de tailscaled (« Running », « NeedsLogin »,
// « Stopped »...).
var FichierTailscale = "/run/rigel/tailscale"

// FichierNetBird has the same line format for NetBird. A file of its own keeps
// an older screen program working with a newer server, and the reverse.
var FichierNetBird = "/run/rigel/netbird"

// 10 s : un changement d'état se voit vite, pour une requête locale peu chère.
const periodeTailscale = 10 * time.Second

// LigneTailscale : la ligne écrite pour l'écran ; pas de tabulation ni de
// saut de ligne dans les champs.
func LigneTailscale(etat, ip, nom string) string {
	propre := func(v string) string {
		return strings.Map(func(r rune) rune {
			if r == '\t' || r == '\n' || r == '\r' {
				return -1
			}
			return r
		}, v)
	}
	return fmt.Sprintf("%s\t%s\t%s\n", propre(etat), propre(ip), propre(nom))
}

func EcrireTailscale(ctx context.Context, lire func() (string, string, string)) {
	EcrireReseau(ctx, FichierTailscale, lire)
}

// EcrireReseau keeps one VPN's line up to date in fichier until ctx ends.
func EcrireReseau(ctx context.Context, fichier string, lire func() (string, string, string)) {
	t := time.NewTicker(periodeTailscale)
	defer t.Stop()
	derniere := ""
	for {
		l := LigneTailscale(lire())
		if l != derniere {
			if ecrireAtomique(fichier, []byte(l)) == nil {
				derniere = l
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
