package rigel

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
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
	FichierPlantagesVus   = "/var/lib/rigel/orion/plantages_vus.json"
	lireRaisonRedemarrage = lireAbortStatus
	// Messages du noyau du démarrage en cours (dmesg), variable pour les tests.
	lireMessagesNoyau = func() string {
		b, _ := exec.Command("dmesg").Output()
		return string(b)
	}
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
	// 22/12 : ce que disent les fichiers gardés, et le démarrage en cours.
	Cause      string   `json:"crash_cause,omitempty"` // « kernel panic: … » du plus récent
	Nouveaux   int      `json:"new_crash_logs"`        // pas encore signalés
	Coupure    bool     `json:"power_cut"`             // ext4 a repris son journal : arrêt brutal avant ce démarrage
	EtapesInit []string `json:"boot_steps"`            // lignes « orion-init: » d'Orion 2, avec l'instant
}

// analyserPlantage : la ligne qui dit pourquoi le noyau s'est arrêté, et la
// dernière étape du démarrage écrite par Orion 2. Le 20/12 : « Kernel panic -
// not syncing: Attempted to kill init! exitcode=0x00007f00 », le script de
// démarrage n'avait pas pu lancer le système (127).
func analyserPlantage(texte string) string {
	cause, etape := "", ""
	for _, l := range strings.Split(texte, "\n") {
		// 27/12 : le gardien relance par une panique voulue (« sysrq
		// triggered crash ») pour garder tout le tampon du noyau ; ce n'est
		// pas la cause, la cause est le démarrage bloqué plus bas.
		// Mesuré le 27/12 sur le Go+ : la panique se dit « Fatal exception »
		// (l'oops de sysrq passe par panic_on_oops), après « sysrq: Trigger
		// a crash ».
		voulue := (strings.Contains(l, "sysrq triggered crash") || strings.Contains(texte, "sysrq: Trigger a crash")) &&
			strings.Contains(texte, "orion-garde: restarting the box")
		if i := strings.Index(l, "Kernel panic - not syncing: "); i >= 0 && cause == "" && !voulue {
			cause = "kernel panic: " + strings.TrimSpace(l[i+len("Kernel panic - not syncing: "):])
		}
		if i := strings.Index(l, "orion-init: "); i >= 0 {
			etape = strings.TrimSpace(l[i+len("orion-init: "):])
		}
	}
	// Gardien du démarrage (24/12) : il écrit pourquoi il relance le boîtier.
	// Seulement s'il a vraiment relancé : un essai à la main (--essai, 26/12)
	// écrit les mêmes lignes sans relancer.
	if garde, bloques := ligneApres(texte, "orion-garde: start-up not complete after "), ligneApres(texte, "orion-garde: waiting on disk (D state): "); garde != "" && cause == "" &&
		strings.Contains(texte, "orion-garde: restarting the box") {
		cause = "start-up stuck (not complete after " + garde + "), restarted by the Orion start-up guard"
		if bloques != "" && bloques != "none" {
			cause += ", waiting on disk: " + bloques
		}
		if strings.Contains(texte, "orion-garde: pending writes still not flushed") {
			cause += ", disk writes stuck"
		}
	}
	if strings.Contains(cause, "Attempted to kill init") {
		cause += " (the start-up script could not start the system)"
	}
	// Le script de démarrage d'Orion s'est arrêté lui même (« stopped: … »)
	// et a redémarré le boîtier : c'est la cause, pas une étape parmi
	// d'autres. Vu le 25/12 : /sbin/init illisible 3 fois de suite.
	if strings.HasPrefix(etape, "stopped: ") && cause == "" {
		raison := strings.TrimSuffix(strings.TrimPrefix(etape, "stopped: "), ", restarting in 3 s")
		return "start-up script stop (" + raison + "), restarted by Orion"
	}
	if etape != "" {
		if cause == "" {
			cause = "start-up stopped"
		}
		cause += ", last step: " + etape
	}
	return cause
}

// ligneApres : ce qui suit le dernier « motif » du texte, jusqu'à la fin de
// la ligne.
func ligneApres(texte, motif string) string {
	i := strings.LastIndex(texte, motif)
	if i < 0 {
		return ""
	}
	r := texte[i+len(motif):]
	if j := strings.IndexByte(r, '\n'); j >= 0 {
		r = r[:j]
	}
	return strings.TrimSpace(r)
}

// etapesDemarrage : les lignes « orion-init: » du démarrage en cours, et si
// ext4 a dû reprendre son journal (arrêt sans démontage, le plus souvent un
// câble débranché).
func etapesDemarrage(dmesg string) (etapes []string, coupure bool) {
	etapes = []string{}
	for _, l := range strings.Split(dmesg, "\n") {
		if i := strings.Index(l, "orion-init: "); i >= 0 {
			instant := ""
			if a, b := strings.Index(l, "["), strings.Index(l, "]"); a >= 0 && b > a {
				instant = strings.TrimSpace(l[a+1:b]) + " s "
			}
			etapes = append(etapes, instant+strings.TrimSpace(l[i+len("orion-init: "):]))
		}
		if strings.Contains(l, "EXT4-fs (mmcblk1p2): recovery complete") {
			coupure = true
		}
	}
	return etapes, coupure
}

// empreintePlantage : nom, taille et date d'un fichier gardé, pour ne
// signaler chacun qu'une fois. Avant le 22/12, l'alerte revenait à chaque
// lancement du serveur tant que les fichiers restaient (ils restent).
func empreintePlantage(p string) string {
	if st, err := os.Stat(p); err == nil {
		return fmt.Sprintf("%s|%d|%d", p, st.Size(), st.ModTime().Unix())
	}
	return p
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

// ecritKoMonotone : le compteur ext4 vit dans le superbloc, qui n'est écrit
// qu'à certains moments ; après une coupure de courant il revient en arrière
// (26/12 : 2248 Mo le soir, 1892 Mo le lendemain matin après la coupure de
// 22:05). Le total affiché ne descend donc jamais sous le plus haut relevé.
func ecritKoMonotone(lu int64) int64 {
	h := map[string]int64{}
	if b, err := os.ReadFile(FichierHistEcritures); err == nil {
		_ = json.Unmarshal(b, &h)
	}
	for _, v := range h {
		if v > lu {
			lu = v
		}
	}
	return lu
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
	e.EtapesInit, e.Coupure = etapesDemarrage(lireMessagesNoyau())
	vus := map[string]bool{}
	if b, err := os.ReadFile(FichierPlantagesVus); err == nil {
		var l []string
		if json.Unmarshal(b, &l) == nil {
			for _, x := range l {
				vus[x] = true
			}
		}
	}
	var empreintes []string
	// La cause vient d'abord des fichiers nouveaux : le 25/12, un vieux
	// dmesg-ramoops du 20/12 (panique « Attempted to kill init ») passait
	// devant la console du redémarrage du jour, et l'alerte donnait la
	// mauvaise raison. Parmi des fichiers de même âge, dmesg-ramoops (tout le
	// tampon à la panique) passe devant console-ramoops (la console).
	causeNeuve := ""
	for _, p := range e.Plantages {
		em := empreintePlantage(p)
		empreintes = append(empreintes, em)
		neuf := !vus[em]
		if neuf {
			e.Nouveaux++
		}
		if !neuf {
			continue
		}
		if d, err := os.ReadFile(p); err == nil {
			if c := analyserPlantage(string(d)); c != "" && (causeNeuve == "" || strings.Contains(p, "dmesg")) {
				causeNeuve = c
			}
		}
	}
	// Seulement la cause d'un fichier nouveau : le 26/12 à 13:23, après un
	// simple débranchement, le journal disait encore « last kernel stop:
	// kernel panic » pour la panique du 20/12 (0 fichier nouveau). Un vieux
	// fichier ne dit rien du dernier arrêt ; il reste lisible dans À propos.
	e.Cause = causeNeuve
	if b, err := json.Marshal(empreintes); err == nil {
		_ = os.MkdirAll(filepath.Dir(FichierPlantagesVus), 0o755)
		_ = ecrireAtomique(FichierPlantagesVus, b)
	}
	e.EcritKo = ecritKoMonotone(lireEntier(FichierEcrituresExt4))
	e.EcritDemarKo = secteursEcrits(FichierStatBloc) / 2
	e.MoyenneJourKo = moyenneEcritures(time.Now(), e.EcritKo)
	if b, err := json.Marshal(e); err == nil {
		_ = os.MkdirAll(filepath.Dir(FichierDiagOrion), 0o755)
		_ = ecrireAtomique(FichierDiagOrion, b)
	}
	o.noter("info", fmt.Sprintf("orion: previous reset abort status %s, %d kernel crash logs kept (%d new), %d MB written since the filesystem was created",
		e.AbortBrut, len(e.Plantages), e.Nouveaux, e.EcritKo>>10))
	if e.Coupure {
		o.noter("info", "orion: the previous stop was not clean (file system journal replayed), usually a power cut")
	}
	if len(e.EtapesInit) > 0 {
		o.noter("info", "orion: start-up steps: "+strings.Join(e.EtapesInit, " · "))
	}
	if e.Cause != "" {
		o.noter("warn", "orion: last kernel stop: "+e.Cause)
	}
	// Alerte seulement pour du neuf : un redémarrage par le chien de garde
	// (registre lu puis effacé à chaque démarrage) ou un fichier pas encore
	// signalé.
	if a != nil && (e.Abort || e.Nouveaux > 0) {
		msg := "The KVM restarted by itself after a freeze"
		if e.Nouveaux > 0 && e.Cause != "" {
			msg = "The KVM restarted by itself after a " + e.Cause
		}
		// Un arrêt du script de démarrage redémarre le boîtier système
		// monté : le journal ext4 est repris ensuite sans coupure de courant.
		if e.Coupure && !strings.HasPrefix(e.Cause, "start-up script stop") {
			msg += ", after a power cut"
		}
		a.Lever("redemarrage", "warn", msg+" (About, Orion base)", e.AbortBrut, "orion")
	}
	return e
}

func LireDiagOrion() EtatDiagOrion {
	var e EtatDiagOrion
	if b, err := os.ReadFile(FichierDiagOrion); err == nil {
		_ = json.Unmarshal(b, &e)
	}
	// Compteurs du moment, pas ceux du lancement.
	e.EcritKo = ecritKoMonotone(lireEntier(FichierEcrituresExt4))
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
