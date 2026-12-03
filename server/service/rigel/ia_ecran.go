package rigel

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Pages IA et Mémoire de l'écran (03/12). Le serveur écrit l'état dans
// FichierEtatIA chaque seconde et applique les demandes que l'écran pose dans
// FichierDemandeIA (une ligne « clé=valeur »), puis efface la demande.

var (
	FichierEtatIA    = "/run/rigel/ia_etat"
	FichierDemandeIA = "/run/rigel/ia_demande"
	DossierMemfab    = "/var/lib/memfab"
)

// Taille de Memory Fabric relue toutes les 30 s : parcourir la base et les
// captures prend du temps sur la carte, et la taille bouge lentement.
const periodeTailleMemfab = 30 * time.Second

type HooksIA struct {
	Etat       func() (mcp, memfab bool, err error)
	CouperMCP  func() error
	MemFab     func(on bool) error
	Journal    string
	FichierAct string // activité de l'IA, « instant<TAB>texte » (ia.go)
}

// TailleDossier : octets et dernière modification sous un dossier.
func TailleDossier(d string) (int64, int64) {
	var total, derniere int64
	_ = filepath.WalkDir(d, func(_ string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		if info, err := e.Info(); err == nil {
			total += info.Size()
			if t := info.ModTime().Unix(); t > derniere {
				derniere = t
			}
		}
		return nil
	})
	return total, derniere
}

func (h HooksIA) Boucle(ctx context.Context) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var octets, derniere int64 = -1, 0
	var lu time.Time
	for {
		h.TraiterDemande()
		if time.Since(lu) > periodeTailleMemfab {
			octets, derniere = TailleDossier(DossierMemfab)
			lu = time.Now()
		}
		h.EcrireEtat(octets, derniere)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (h HooksIA) EcrireEtat(octets, derniere int64) {
	var b strings.Builder
	if h.Etat != nil {
		if mcp, memfab, err := h.Etat(); err == nil {
			b.WriteString("mcp=" + unZero(mcp) + "\nmemfab=" + unZero(memfab) + "\n")
		}
	}
	b.WriteString("confiance=" + LireConfiance() + "\n")
	if a, err := os.ReadFile(h.FichierAct); err == nil {
		if instant, texte, ok := strings.Cut(strings.TrimSpace(string(a)), "\t"); ok {
			b.WriteString("derniere=" + strings.ReplaceAll(texte, "\n", " ") + "\nderniere_t=" + instant + "\n")
		}
	}
	b.WriteString("memfab_octets=" + strconv.FormatInt(octets, 10) + "\nmemfab_derniere=" + strconv.FormatInt(derniere, 10) + "\n")
	_ = os.MkdirAll(filepath.Dir(FichierEtatIA), 0o755)
	_ = ecrireAtomique(FichierEtatIA, []byte(b.String()))
}

func unZero(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func (h HooksIA) TraiterDemande() {
	b, err := os.ReadFile(FichierDemandeIA)
	if err != nil {
		return
	}
	_ = os.Remove(FichierDemandeIA)
	cle, val, _ := strings.Cut(strings.TrimSpace(string(b)), "=")
	var e error
	switch cle {
	case "confiance":
		e = ChoisirConfiance(val)
	case "mcp":
		// Seule la coupure est acceptée depuis l'écran.
		if val == "0" && h.CouperMCP != nil {
			e = h.CouperMCP()
		}
	case "memfab":
		if h.MemFab != nil {
			e = h.MemFab(val == "1")
		}
	default:
		return
	}
	if e != nil {
		NoterJournal(h.Journal, "ia", "error", "screen request "+cle+"="+val+": "+e.Error())
		return
	}
	NoterJournal(h.Journal, "ia", "info", "screen request applied: "+cle+"="+val)
}
