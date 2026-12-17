package rigel

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Diagnostic d'Orion (17/12) :
//   - O8 : messages du noyau gardés à travers un redémarrage à chaud (ramoops,
//     1 Mo à 0x55f00000 dans l'arbre Orion 3), archivés au démarrage par
//     systemd-pstore dans /var/lib/systemd/pstore ;
//   - cause du dernier redémarrage : registre « abort status » de COMM_SYS
//     (0x023400B4), effacé ensuite comme le fait le SPL d'Axera (boot.c,
//     axera_get_boot_reason) ;
//   - O10 : écritures sur la mémoire (compteur ext4 de toute la vie du
//     système de fichiers, et total du démarrage en cours).

var (
	DossierPstore         = "/var/lib/systemd/pstore"
	DossierPstoreBrut     = "/sys/fs/pstore"
	FichierEcrituresExt4  = "/sys/fs/ext4/mmcblk1p2/lifetime_write_kbytes"
	FichierStatBloc       = "/sys/block/mmcblk1/stat"
	FichierDiagOrion      = "/var/lib/rigel/orion/diag.json"
	FichierHistEcritures  = "/var/lib/rigel/orion/ecritures.json"
	lireRaisonRedemarrage = lireAbortStatus
)

const (
	// Registres COMM_SYS (chip_reg.h du kit : COMM_SYS_GLB 0x02340000,
	// COMM_ABORT_CFG +0xA8, COMM_ABORT_STATUS +0xB4).
	commSysBase    = 0x02340000
	commAbortCfg   = 0xA8
	commAbortEtat  = 0xB4
	abortEffacer   = 1<<5 | 1<<3 | 1<<2 | 1<<1 // WDT2, WDT0, THM, SWRST : effacer
	abortActiver   = 1<<9 | 1<<7 | 1<<6        // WDT2, WDT0, THM : actifs (0x2C0, lu le 17/12)
	pageRegistres  = 4096
	histEcrituresN = 60 // 60 jours gardés
)

type EtatDiagOrion struct {
	Demarrage     int64    `json:"boot"`       // heure du démarrage en cours
	AbortBrut     string   `json:"abort_raw"`  // valeur lue avant effacement
	Abort         bool     `json:"abort"`      // redémarré par un chien de garde, la chaleur ou un reset logiciel
	Plantages     []string `json:"crash_logs"` // fichiers gardés par pstore
	EcritKo       int64    `json:"written_kb"` // depuis la création du système de fichiers
	EcritDemarKo  int64    `json:"written_boot_kb"`
	MoyenneJourKo int64    `json:"avg_day_kb"` // sur l'historique gardé
	Erreur        string   `json:"error,omitempty"`
}

// lireAbortStatus : lit puis efface le registre par /dev/mem, en accès de
// 32 bits. Mesuré le 17/12 : binary.LittleEndian.PutUint32 sur la page
// projetée écrivait octet par octet et laissait COMM_ABORT_CFG à 0 (les
// fonctions « abort » du chien de garde coupées) ; avec atomic.StoreUint32,
// le registre relu vaut bien 0x2C0.
func lireAbortStatus() (uint32, error) {
	f, err := os.OpenFile("/dev/mem", os.O_RDWR|os.O_SYNC, 0)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	m, err := syscall.Mmap(int(f.Fd()), commSysBase, pageRegistres, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return 0, err
	}
	defer syscall.Munmap(m)
	reg := func(off int) *uint32 { return (*uint32)(unsafe.Pointer(&m[off])) }
	v := atomic.LoadUint32(reg(commAbortEtat))
	atomic.StoreUint32(reg(commAbortCfg), abortEffacer)
	atomic.StoreUint32(reg(commAbortCfg), abortActiver)
	if c := atomic.LoadUint32(reg(commAbortCfg)); c != abortActiver {
		return v, fmt.Errorf("abort config reads 0x%x after writing 0x%x", c, abortActiver)
	}
	return v, nil
}

func lireEntier(chemin string) int64 {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return 0
	}
	var n int64
	fmt.Sscan(strings.TrimSpace(string(b)), &n)
	return n
}

// secteursEcrits : 7e champ de /sys/block/<d>/stat, en secteurs de 512 octets.
func secteursEcrits(chemin string) int64 {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return 0
	}
	c := strings.Fields(string(b))
	if len(c) < 7 {
		return 0
	}
	var n int64
	fmt.Sscan(c[6], &n)
	return n
}

func listerPlantages() []string {
	var l []string
	for _, d := range []string{DossierPstore, DossierPstoreBrut} {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.Type().IsRegular() {
				l = append(l, p)
			}
			return nil
		})
	}
	sort.Strings(l)
	return l
}

// moyenneEcritures : garde un relevé par jour du compteur ext4 et rend la
// moyenne par jour sur l'historique.
func moyenneEcritures(maintenant time.Time, ecritKo int64) int64 {
	h := map[string]int64{}
	if b, err := os.ReadFile(FichierHistEcritures); err == nil {
		_ = json.Unmarshal(b, &h)
	}
	h[maintenant.Format("2006-01-02")] = ecritKo
	jours := make([]string, 0, len(h))
	for j := range h {
		jours = append(jours, j)
	}
	sort.Strings(jours)
	for len(jours) > histEcrituresN {
		delete(h, jours[0])
		jours = jours[1:]
	}
	if b, err := json.Marshal(h); err == nil {
		_ = os.MkdirAll(filepath.Dir(FichierHistEcritures), 0o755)
		_ = ecrireAtomique(FichierHistEcritures, b)
	}
	if len(jours) < 2 {
		return 0
	}
	t0, _ := time.Parse("2006-01-02", jours[0])
	t1, _ := time.Parse("2006-01-02", jours[len(jours)-1])
	n := int64(t1.Sub(t0).Hours() / 24)
	if n <= 0 {
		return 0
	}
	return (h[jours[len(jours)-1]] - h[jours[0]]) / n
}

// DiagnostiquerDemarrage : une fois au lancement du serveur. Note au journal
// et lève une alerte si le démarrage précédent s'est mal fini.
func (o *Orion) DiagnostiquerDemarrage(a *Alertes) EtatDiagOrion {
	e := EtatDiagOrion{Demarrage: time.Now().Unix()}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		var up float64
		fmt.Sscan(string(b), &up)
		e.Demarrage = time.Now().Add(-time.Duration(up * float64(time.Second))).Unix()
	}
	if v, err := lireRaisonRedemarrage(); err != nil {
		e.Erreur = "abort status: " + err.Error()
	} else {
		e.AbortBrut = fmt.Sprintf("0x%08x", v)
		e.Abort = v != 0
	}
	e.Plantages = listerPlantages()
	if e.Plantages == nil {
		e.Plantages = []string{}
	}
	e.EcritKo = lireEntier(FichierEcrituresExt4)
	e.EcritDemarKo = secteursEcrits(FichierStatBloc) / 2
	e.MoyenneJourKo = moyenneEcritures(time.Now(), e.EcritKo)
	if b, err := json.Marshal(e); err == nil {
		_ = os.MkdirAll(filepath.Dir(FichierDiagOrion), 0o755)
		_ = ecrireAtomique(FichierDiagOrion, b)
	}
	o.noter("info", fmt.Sprintf("orion: previous reset abort status %s, %d kernel crash logs kept, %d MB written since the filesystem was created",
		e.AbortBrut, len(e.Plantages), e.EcritKo>>10))
	if a != nil && (e.Abort || len(e.Plantages) > 0) {
		msg := "The KVM restarted by itself after a freeze"
		if len(e.Plantages) > 0 {
			msg += "; the kernel's last messages were kept (About, Orion base)"
		}
		a.Lever("redemarrage", "warn", msg, e.AbortBrut, "orion")
	}
	return e
}

func LireDiagOrion() EtatDiagOrion {
	var e EtatDiagOrion
	if b, err := os.ReadFile(FichierDiagOrion); err == nil {
		_ = json.Unmarshal(b, &e)
	}
	// Compteurs du moment, pas ceux du lancement.
	e.EcritKo = lireEntier(FichierEcrituresExt4)
	e.EcritDemarKo = secteursEcrits(FichierStatBloc) / 2
	e.Plantages = listerPlantages()
	if e.Plantages == nil {
		e.Plantages = []string{}
	}
	return e
}

// RoutesDiag : GET /orion/diag.
func RoutesDiag(api gin.IRoutes) {
	api.GET("/orion/diag", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, LireDiagOrion())
	})
}

// TexteCrashLog : tous les fichiers gardés par pstore, à la suite (route
// /orion/crash-log dans le routeur).
func TexteCrashLog() string {
	var b strings.Builder
	for _, p := range listerPlantages() {
		d, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		fmt.Fprintf(&b, "===== %s\n%s\n", p, d)
	}
	return b.String()
}
