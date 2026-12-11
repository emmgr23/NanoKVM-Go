package rigel

// Mises à jour à l'essai (F7, 04/12), comme Kuroneko : une nouvelle version
// n'est gardée que si elle tourne. Le serveur confirme sa version après 90 s
// sans s'arrêter, avec le clavier USB en place ; sinon le script
// /opt/scripts/rigel-essai.sh (service systemd, indépendant du serveur)
// réinstalle au bout de 300 s la version confirmée d'avant, gardée par
// Sipeed dans /root/.kvmcache/nanokvm-go_<version>.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var (
	FichierConfirmee = "/var/lib/rigel/version-confirmee"
	DossierEtatRigel = "/var/lib/rigel"
	DossierCacheMaj  = "/root/.kvmcache"
	DelaiConfirmer   = 90 * time.Second // marge pour un plantage au démarrage, bien sous les 300 s du script
	CheminClavierUSB = "/dev/hidg0"
	// VersionInstallee : version du paquet nanokvm-go vue par dpkg (même
	// valeur que le script) ; remplaçable dans les tests.
	VersionInstallee = func() string {
		b, err := exec.Command("dpkg-query", "-W", "-f=${Version}", "nanokvm-go").Output()
		if err != nil {
			return ""
		}
		return strings.TrimPrefix(strings.TrimSpace(string(b)), "v")
	}
	lancerSurveillanceEssai = func() {
		_ = exec.Command("systemctl", "start", "--no-block", "rigel-essai.service").Run()
	}
)

type EtatEssai struct {
	Installee  string   `json:"installed"`
	Confirmee  string   `json:"confirmed"`
	EnEssai    bool     `json:"on_trial"`
	Precedente bool     `json:"previous_cached"` // la version confirmée est en cache : retour possible
	Retour     string   `json:"last_rollback,omitempty"`
	Impossible string   `json:"last_failed_rollback,omitempty"`
	Caches     []string `json:"cached_versions"`
}

func lireVersion(chemin string) string {
	return strings.TrimPrefix(lireFichierTexte(chemin), "v")
}

func versionsEnCache() []string {
	var out []string
	entrees, _ := os.ReadDir(DossierCacheMaj)
	for _, e := range entrees {
		if e.IsDir() && strings.HasPrefix(e.Name(), "nanokvm-go_") {
			out = append(out, strings.TrimPrefix(e.Name(), "nanokvm-go_"))
		}
	}
	return out
}

func paquetsEnCache(v string) bool {
	d := filepath.Join(DossierCacheMaj, "nanokvm-go_"+v)
	a, _ := filepath.Glob(filepath.Join(d, "kvmcomm_"+v+"_*.deb"))
	b, _ := filepath.Glob(filepath.Join(d, "nanokvm-go_"+v+"_*.deb"))
	return len(a) > 0 && len(b) > 0
}

// retourTexte : « horodatage installée confirmée » écrit par le script.
func retourTexte(chemin string) string {
	c := strings.Fields(lireFichierTexte(chemin))
	if len(c) != 3 {
		return ""
	}
	s, err := strconv.ParseInt(c[0], 10, 64)
	if err != nil {
		return ""
	}
	return time.Unix(s, 0).UTC().Format(time.RFC3339) + " " + c[1] + " -> " + c[2]
}

func EtatMiseAEssai() EtatEssai {
	e := EtatEssai{Installee: VersionInstallee(), Confirmee: lireVersion(FichierConfirmee), Caches: versionsEnCache()}
	e.EnEssai = e.Installee != "" && e.Confirmee != "" && e.Installee != e.Confirmee
	e.Precedente = e.Confirmee != "" && paquetsEnCache(e.Confirmee)
	e.Retour = retourTexte(filepath.Join(DossierEtatRigel, "retour-arriere"))
	e.Impossible = retourTexte(filepath.Join(DossierEtatRigel, "retour-impossible"))
	return e
}

// ConfirmerVersion : au démarrage, relance la surveillance si la version
// n'est pas confirmée (une installation sans redémarrage du boîtier), puis
// confirme après DelaiConfirmer si le clavier USB est là (ou si le mode HID
// seul est choisi, où il l'est aussi).
func ConfirmerVersion(ctx context.Context, journal func(string)) {
	v := VersionInstallee()
	if v == "" {
		return
	}
	confirmee := lireVersion(FichierConfirmee)
	if confirmee != "" && confirmee != v {
		lancerSurveillanceEssai()
	}
	if confirmee == v {
		garderFirmwareJournal(v, journal)
		return
	}
	select {
	case <-ctx.Done():
		return
	case <-time.After(DelaiConfirmer):
	}
	if _, err := os.Stat(CheminClavierUSB); err != nil {
		if journal != nil {
			journal("update trial: " + v + " not confirmed, USB keyboard missing")
		}
		return
	}
	_ = os.MkdirAll(filepath.Dir(FichierConfirmee), 0o755)
	if err := ecrireAtomique(FichierConfirmee, []byte(v+"\n")); err == nil && journal != nil {
		if confirmee == "" {
			journal("update trial: " + v + " recorded as the confirmed version")
		} else {
			journal("update trial: " + v + " confirmed (previous " + confirmee + ")")
		}
	}
	garderFirmwareJournal(v, journal)
}

// garderFirmwareJournal : la copie de sauvegarde du firmware (firmware.go),
// faite une fois la version confirmée, et dite dans le journal.
func garderFirmwareJournal(v string, journal func(string)) {
	copie, err := GarderFirmware(v)
	if journal == nil {
		return
	}
	if err != nil {
		journal("firmware backup: no copy of " + v + ": " + err.Error())
	} else if copie {
		journal("firmware backup: copy of " + v + " kept, ready to download in Settings, Update")
	}
}

func HandlerEssai(c *gin.Context) {
	var rsp proto.Response
	rsp.OkRspWithData(c, EtatMiseAEssai())
}
