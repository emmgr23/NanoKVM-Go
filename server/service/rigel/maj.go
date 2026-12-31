package rigel

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// Mises à jour de Rigel pour l'écran (01/12). Le serveur demande la dernière
// version publiée (Releases du fork, voir application.StableURL) et écrit pour
// l'écran « courante<TAB>disponible<TAB>taille » dans FichierMaj ; disponible
// est vide quand rien de plus récent n'est publié. L'écran demande
// l'installation en créant DemandeMaj ; l'état de l'installation va dans
// EtatMaj (« installing » ou « error <code> », the code being the one of the
// web page, application.UpdateErrorCode). Size -1 with nothing available: the
// automatic checks are switched off (see Automatique).

var (
	FichierMaj = "/run/rigel/maj"
	DemandeMaj = "/run/rigel/maj_installer"
	EtatMaj    = "/run/rigel/maj_etat"
)

const (
	// Premier regard 2 min après le démarrage : le Wi-Fi et l'heure ont eu le
	// temps de s'établir (le fuseau automatique attend aussi le réseau).
	premiereVerifMaj = 2 * time.Minute
	// Puis toutes les heures (26/12 : à 6 h, la 0.3.2 publiée à 10:49 n'était
	// pas sur l'écran à 11:26, la vérification d'avant datait de 9:10). 24
	// lectures de latest.json par jour et par boîtier : un fichier de 186
	// octets servi par les téléchargements de GitHub, hors limite de l'API.
	periodeVerifMaj = time.Hour
	// Après un échec (pas de réseau), nouvel essai 15 min plus tard.
	reessaiVerifMaj = 15 * time.Minute
	// While an installation asked for on the screen runs: each look at its
	// status runs systemctl, so not every second.
	periodeSuiviMaj = 2 * time.Second
)

// EchecMaj is a failed installation with its public error code
// (application.UpdateErrorCode), which the screen turns into a short text.
type EchecMaj struct{ Code string }

func (e *EchecMaj) Error() string { return e.Code }

type VeilleMaj struct {
	Courante func() string
	Derniere func() (string, int64, error)
	// Installer lance l'installation en ligne (POST /api/application/update).
	Installer func() error
	// Suivre reports on the installation started by Installer: still running,
	// or finished, with an *EchecMaj when it failed. The package is verified
	// and installed after Installer has returned, so a refused signature only
	// shows up here. Nil: the installation is not followed.
	Suivre func() (enCours bool, err error)
	// AucuneRelease reconnaît l'erreur « aucune version publiée » (404 sur
	// latest.json, application.ErrNoRelease) : ce n'est pas une panne, la
	// vérification suivante attend la période normale.
	AucuneRelease func(error) bool
	// Automatique : false while automatic update checks are switched off (nil:
	// on). A check started by hand (VerifierBientot) still runs.
	Automatique func() bool
	// Noter écrit dans le journal de Rigel (vue Live de l'app et de la page
	// web) : le serveur de Sipeed ne garde que ses erreurs (niveau du
	// journal par défaut, mesuré le 01/12 : aucune ligne Info ni Warn).
	Noter func(niveau, message string)

	// bientot : vérifier tout de suite (VerifierBientot).
	bientot chan struct{}
	once    sync.Once

	// suivi: next look at the running installation (zero: none is followed).
	suivi time.Time
}

func (v *VeilleMaj) canal() chan struct{} {
	v.once.Do(func() { v.bientot = make(chan struct{}, 1) })
	return v.bientot
}

// VerifierBientot : la page web vient de vérifier les mises à jour. Le
// 26/12, elle proposait 0.3.1 -> 0.3.2 alors que l'écran n'affichait rien :
// la vérification de l'écran ne passe que toutes les 6 h (la dernière à
// 9:10, la release à 10:49). L'écran vérifie donc à son tour, dans la seconde.
func (v *VeilleMaj) VerifierBientot() {
	select {
	case v.canal() <- struct{}{}:
	default:
	}
}

func (v *VeilleMaj) noter(niveau, message string) {
	if v.Noter != nil {
		v.Noter(niveau, message)
	}
}

// VersionRigel : la version de Rigel de ce code, la même que la page web
// (web/src/lib/rigel-version.ts) et l'écran (rigel/src/pages.hpp, VERSION_RIGEL) ;
// web/scripts/rigel-version.test.mjs vérifie les trois, et
// ci/scripts/rigel_set_version.py les règle à la version d'une release.
const VersionRigel = "0.3.0"

// VersionAComparer : la plus récente de la version du paquet et de celle de
// Rigel. Un build de test garde le paquet en 0.2.7 (version de Sipeed) alors
// que son code est celui de la 0.3.0 ou d'après : le 25/12, le boîtier d'Emm
// sous build 73 (fait après la release 0.3.0) annonçait la 0.3.0 comme une
// mise à jour.
func VersionAComparer(paquet string) string {
	if PlusRecente(paquet, VersionRigel) {
		return VersionRigel
	}
	return paquet
}

// PlusRecente : b est-elle plus récente que a ? Versions « X.Y.Z » (un « v »
// devant est accepté) ; une version illisible n'est jamais plus récente.
func PlusRecente(a, b string) bool {
	lire := func(v string) ([3]uint64, bool) {
		var n [3]uint64
		parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
		if len(parts) != 3 {
			return n, false
		}
		for i, p := range parts {
			x, err := strconv.ParseUint(p, 10, 64)
			if err != nil {
				return n, false
			}
			n[i] = x
		}
		return n, true
	}
	va, oka := lire(a)
	vb, okb := lire(b)
	if !okb {
		return false
	}
	if !oka {
		return true
	}
	for i := 0; i < 3; i++ {
		if vb[i] != va[i] {
			return vb[i] > va[i]
		}
	}
	return false
}

// Verifier écrit FichierMaj ; rend le délai avant la prochaine vérification.
func (v *VeilleMaj) Verifier() time.Duration {
	courante := v.Courante()
	derniere, taille, err := v.Derniere()
	if err != nil && v.AucuneRelease != nil && v.AucuneRelease(err) {
		// Mesuré le 02/12 sur le boîtier : « no release published » était
		// noté en avertissement et revérifié toutes les 15 min. Aucune
		// version publiée n'est pas une erreur : information, et 6 h.
		log.Infof("rigel update check: installed %s, no release published", courante)
		v.noter("info", fmt.Sprintf("update check: installed %s, no release published yet", courante))
		_ = ecrireAtomique(FichierMaj, []byte(courante+"\t\t0\n"))
		return periodeVerifMaj
	}
	if err != nil {
		log.Warnf("rigel update check failed: %v", err)
		v.noter("warn", fmt.Sprintf("update check failed (installed %s): %v", courante, err))
		_ = ecrireAtomique(FichierMaj, []byte(courante+"\t\t0\n"))
		return reessaiVerifMaj
	}
	disponible := ""
	if PlusRecente(courante, derniere) {
		disponible = derniere
	}
	log.Infof("rigel update check: installed %s, published %s", courante, derniere)
	v.noter("info", fmt.Sprintf("update check: installed %s, published %s", courante, derniere))
	_ = ecrireAtomique(FichierMaj, []byte(fmt.Sprintf("%s\t%s\t%d\n", courante, disponible, taille)))
	return periodeVerifMaj
}

func (v *VeilleMaj) automatique() bool { return v.Automatique == nil || v.Automatique() }

// sansVerification : automatic checks are off. Keeps an update found by hand
// for the installed version, otherwise tells the screen that nothing is being
// checked (size -1), so that it claims neither "up to date" nor "offline".
func (v *VeilleMaj) sansVerification() {
	courante := v.Courante()
	if b, err := os.ReadFile(FichierMaj); err == nil {
		champs := strings.Split(string(b), "\t")
		if len(champs) == 3 && champs[0] == courante && champs[1] != "" {
			return
		}
	}
	_ = ecrireAtomique(FichierMaj, []byte(courante+"\t\t-1\n"))
}

// Lancer : vérifie au démarrage puis périodiquement, et surveille chaque
// seconde la demande d'installation venue de l'écran.
func (v *VeilleMaj) Lancer(ctx context.Context) {
	_ = os.Remove(DemandeMaj)
	_ = os.Remove(EtatMaj)
	// Annonce écrite avant une installation (première colonne : la version
	// installée d'alors) : effacée tout de suite si la version a changé.
	// Sinon l'écran montrait « Update » pendant les 2 min d'avant la
	// première vérification (25/12, après l'installation du build 73).
	if b, err := os.ReadFile(FichierMaj); err == nil {
		if champs := strings.SplitN(string(b), "\t", 2); champs[0] != v.Courante() {
			_ = os.Remove(FichierMaj)
		}
	}
	automatique := v.automatique()
	prochaine := time.Now().Add(premiereVerifMaj)
	if !automatique {
		prochaine = time.Now()
	}
	t := time.NewTicker(time.Second)
	defer t.Stop()
	bientot := v.canal()
	for {
		select {
		case <-ctx.Done():
			return
		case <-bientot:
			prochaine = time.Now().Add(v.Verifier())
		case maintenant := <-t.C:
			// The switch was changed: act on it now.
			if a := v.automatique(); a != automatique {
				automatique, prochaine = a, maintenant
			}
			if !maintenant.Before(prochaine) {
				if automatique {
					prochaine = maintenant.Add(v.Verifier())
				} else {
					v.sansVerification()
					prochaine = maintenant.Add(periodeVerifMaj)
				}
			}
			if _, err := os.Stat(DemandeMaj); err == nil {
				_ = os.Remove(DemandeMaj)
				v.installer()
			}
			v.suivre(maintenant)
		}
	}
}

func (v *VeilleMaj) installer() {
	log.Infof("rigel update: installation requested from the screen")
	v.noter("info", "installation requested from the screen")
	// Écrit avant : Installer télécharge le paquet avant de rendre la main
	// (application.Update), l'écran montre l'installation pendant ce temps.
	_ = ecrireAtomique(EtatMaj, []byte("installing\n"))
	v.suivi = time.Time{}
	if err := v.Installer(); err != nil {
		log.Errorf("rigel update: cannot start installation: %v", err)
		v.noter("error", fmt.Sprintf("cannot start installation: %v", err))
		ecrireEchecMaj(err)
		return
	}
	if v.Suivre != nil {
		v.suivi = time.Now().Add(periodeSuiviMaj)
	}
}

// suivre writes the outcome of the installation asked for on the screen. A
// successful one normally restarts this server before it is seen here, and
// Lancer clears the state then.
func (v *VeilleMaj) suivre(maintenant time.Time) {
	if v.suivi.IsZero() || maintenant.Before(v.suivi) {
		return
	}
	enCours, err := v.Suivre()
	if enCours {
		v.suivi = maintenant.Add(periodeSuiviMaj)
		return
	}
	v.suivi = time.Time{}
	if err != nil {
		log.Errorf("rigel update: installation failed: %v", err)
		v.noter("error", fmt.Sprintf("installation failed: %v", err))
		ecrireEchecMaj(err)
		return
	}
	_ = os.Remove(EtatMaj)
}

func ecrireEchecMaj(err error) {
	etat := "error"
	var echec *EchecMaj
	if errors.As(err, &echec) && echec.Code != "" {
		etat += " " + echec.Code
	}
	_ = ecrireAtomique(EtatMaj, []byte(etat+"\n"))
}
