package rigel

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Intégrité du stockage (Orion, 17/12). La mémoire du Go+ peut rendre de
// mauvais bits (ticket NanoKVM-Go #11 : 7 271 octets faux dans kernel.img,
// 187 fichiers abîmés, taille et date inchangées). On garde l'empreinte de
// chaque fichier du système et on la recalcule :
//   - empreinte différente, taille et date identiques : corruption (erreur) ;
//   - empreinte différente, taille ou date changée : mise à jour légitime,
//     la référence suit ;
//   - lecture impossible (EIO) : erreur ;
//   - fichier disparu : retiré de la référence, noté.
// Une seule passe à la fois, en priorité disque la plus basse.

var (
	// Dossiers surveillés : ceux de la référence prise le 17/12 (18 910
	// fichiers, 950 Mo environ, 82 s de lecture à pleine vitesse).
	DossiersIntegrite = []string{"boot", "usr", "etc", "opt", "kvmapp", "kvmcomm", "soc", "res"}
	RacineIntegrite   = "/"
	// v2 (17/12, build 44) : la date retenue est le ctime. La v1 (mtime)
	// prenait les fichiers d'une mise à jour pour des fichiers abîmés.
	FichierIntegrite = "/var/lib/rigel/orion/reference-v2.json"
	// Référence v1, effacée au lancement : ses empreintes « d'origine »
	// gardées pour les faux fichiers abîmés du build 43 relanceraient l'alerte.
	FichierIntegriteV1 = "/var/lib/rigel/orion/reference.json"
	// Référence de départ en format sha256sum, prise le 17/12 juste après un
	// dpkg --verify propre ; sert à juger les fichiers déjà là au premier
	// passage.
	FichierGraine        = "/var/lib/rigel/orion/reference.sha256"
	FichierEtatIntegrite = "/var/lib/rigel/orion/etat.json"
)

const (
	// Premier passage 10 min après le lancement du serveur : le démarrage
	// (trace Rigel, vidéo, écran) a fini de lire le disque.
	integriteDelaiInitial = 10 * time.Minute
	// Puis une fois par jour : 950 Mo lus, environ 3 min au rythme bridé.
	integritePeriode = 24 * time.Hour
	// Pause de 40 ms par Mo lu : la lecture brute fait 11 Mo/s (mesuré le
	// 13/12), la passe reste donc sous la moitié du débit du disque.
	integritePauseParMo = 40 * time.Millisecond
	// 200 fichiers suspects listés au plus : au-delà, la mémoire est
	// clairement en train de lâcher et la liste n'apprend plus rien.
	integriteMaxListe = 200
)

// Empreinte d'un fichier dans la référence.
type EmpreinteFichier struct {
	Chemin string `json:"p"`
	Taille int64  `json:"s"`
	Date   int64  `json:"c"` // ctime en nanosecondes, voir dateFichier
	Sha256 string `json:"h"`
}

type ProblemeIntegrite struct {
	Chemin string `json:"path"`
	Genre  string `json:"kind"` // « corrupt », « unreadable », « reread »
	Detail string `json:"detail,omitempty"`
}

type EtatIntegrite struct {
	EnCours   bool                `json:"running"`
	Debut     int64               `json:"started,omitempty"`
	Fin       int64               `json:"finished,omitempty"`
	Duree     int64               `json:"duration_s,omitempty"`
	Fichiers  int                 `json:"files"`
	Octets    int64               `json:"bytes"`
	MisAJour  int                 `json:"updated"`
	Nouveaux  int                 `json:"added"`
	Disparus  int                 `json:"removed"`
	Problemes []ProblemeIntegrite `json:"problems"`
	NbProblem int                 `json:"problem_count"`
	// Fichiers lus faux une fois puis justes à la relecture (24/12) : pas
	// abîmés sur le disque, mais le signe d'une erreur de mémoire ou de
	// transfert pendant la lecture.
	NbRelu    int       `json:"reread_count"`
	Erreur    string    `json:"error,omitempty"`
	Reference string    `json:"reference,omitempty"` // date de la référence
	Orion     EtatOrion `json:"orion"`
}

// EtatOrion : ce qui est posé d'Orion sur le boîtier (vu par Info).
type EtatOrion struct {
	Dtb        string `json:"dtb"` // « orion », « sipeed » ou « unknown »
	DtbMd5     string `json:"dtb_md5"`
	ChienGarde bool   `json:"watchdog"` // réglage systemd présent
	Version    string `json:"version"`
	Retire     bool   `json:"removed"`        // retiré par l'utilisateur
	Prochain   bool   `json:"pending"`        // posé, servira au prochain démarrage
	Noyau      string `json:"kernel"`         // posé : « orion », « sipeed » ou « unknown »
	NoyauActif string `json:"kernel_running"` // qui tourne : « orion » ou « sipeed »
	NoyauMd5   string `json:"kernel_md5"`
}

// Empreintes des dtb.img connus (md5 mesurés le 17/12).
func dtbConnus() map[string]string {
	return map[string]string{md5DtbSipeed: "sipeed", md5DtbOrion1: "orion", md5DtbOrionV3: "orion"}
}

var FichierChienGardeOrion = "/etc/systemd/system.conf.d/orion-watchdog.conf"

func LireEtatOrion() EtatOrion {
	e := EtatOrion{Dtb: "unknown"}
	if _, err := os.Stat(FichierOrionRetire); err == nil {
		e.Retire = true
	}
	// Arbre posé mais pas encore celui du démarrage en cours : le noyau
	// garde une interruption sur le chien de garde 0 tant qu'on n'a pas
	// redémarré.
	if b, err := os.ReadFile("/sys/firmware/devicetree/base/soc/watchdog@4840000/status"); err == nil && len(b) > 0 {
		if _, err := os.Stat("/sys/firmware/devicetree/base/soc/watchdog@4840000/interrupts"); err == nil {
			e.Prochain = true
		}
	}
	if b, err := os.ReadFile(filepath.Join(RacineIntegrite, "boot/dtb.img")); err == nil {
		s := md5.Sum(b)
		e.DtbMd5 = hex.EncodeToString(s[:])
		if n, ok := dtbConnus()[e.DtbMd5]; ok {
			e.Dtb = n
		}
	}
	_, err := os.Stat(FichierChienGardeOrion)
	e.ChienGarde = err == nil
	if e.Dtb != "orion" {
		e.Prochain = false
	}
	e.Noyau, e.NoyauActif = "unknown", "sipeed"
	if b, err := os.ReadFile(filepath.Join(RacineIntegrite, "boot/kernel.img")); err == nil {
		e.NoyauMd5 = md5Hex(b)
		switch e.NoyauMd5 {
		case md5NoyauOrion0, md5NoyauOrion1, md5NoyauOrion2:
			e.Noyau = "orion"
		case md5NoyauSipeed:
			e.Noyau = "sipeed"
		}
	}
	if b, err := os.ReadFile(FichierVersionNoyau); err == nil &&
		(bytes.Contains(b, []byte(signatureNoyauOrion0)) || bytes.Contains(b, []byte(signatureNoyauOrion))) {
		e.NoyauActif = "orion"
	}
	// Noyau posé mais pas encore celui qui tourne : prochain démarrage.
	if e.Noyau == "orion" && e.NoyauActif != "orion" {
		e.Prochain = true
	}
	switch {
	case e.Dtb == "orion" && e.ChienGarde && e.Noyau == "orion" && e.NoyauMd5 == md5NoyauOrion0:
		e.Version = "2"
	case e.Dtb == "orion" && e.ChienGarde && e.Noyau == "orion" && e.NoyauMd5 == md5NoyauOrion1:
		e.Version = "3"
	case e.Dtb == "orion" && e.ChienGarde && e.Noyau == "orion":
		e.Version = VersionOrion
	case e.Dtb == "orion" && e.ChienGarde:
		e.Version = VersionOrionSansNoyau
	case e.Dtb == "orion" || e.ChienGarde:
		e.Version = "partial"
	default:
		e.Version = "none"
	}
	return e
}

type Integrite struct {
	Alertes *Alertes
	Noter   func(niveau, msg string)

	mu   sync.Mutex
	etat EtatIntegrite
	// abimesAvant : fichiers abîmés à la passe d'avant, pour dire quand
	// tout est redevenu juste.
	abimesAvant int
	// pause entre deux Mo ; nul dans les tests.
	pause time.Duration
}

func NouvelleIntegrite(a *Alertes, noter func(niveau, msg string)) *Integrite {
	g := &Integrite{Alertes: a, Noter: noter, pause: integritePauseParMo}
	if FichierIntegriteV1 != "" {
		_ = os.Remove(FichierIntegriteV1)
	}
	if b, err := os.ReadFile(FichierEtatIntegrite); err == nil {
		_ = json.Unmarshal(b, &g.etat)
		g.etat.EnCours = false
	}
	return g
}

func (g *Integrite) noter(niveau, msg string) {
	if g.Noter != nil {
		g.Noter(niveau, msg)
	}
}

func (g *Integrite) Etat() EtatIntegrite {
	g.mu.Lock()
	e := g.etat
	g.mu.Unlock()
	if e.Problemes == nil {
		e.Problemes = []ProblemeIntegrite{}
	}
	e.Orion = LireEtatOrion()
	return e
}

// prioriteDisqueBasse : classe « idle » pour le fil courant (ioprio_set,
// IOPRIO_WHO_PROCESS = 1 avec le tid, classe 3 décalée de 13 bits). Le fil
// reste attaché le temps de la passe.
func prioriteDisqueBasse() {
	runtime.LockOSThread()
	_, _, _ = syscall.Syscall(syscall.SYS_IOPRIO_SET, 1, uintptr(syscall.Gettid()), 3<<13)
}

func lireReference(chemin string) (map[string]EmpreinteFichier, time.Time, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer f.Close()
	info, _ := f.Stat()
	ref := map[string]EmpreinteFichier{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var e EmpreinteFichier
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Chemin != "" {
			ref[e.Chemin] = e
		}
	}
	if err := sc.Err(); err != nil {
		return nil, time.Time{}, err
	}
	return ref, info.ModTime(), nil
}

// lireGraine : format sha256sum (« empreinte  chemin »), chemins relatifs.
func lireGraine(chemin string) (map[string]string, time.Time, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, time.Time{}, err
	}
	defer f.Close()
	info, _ := f.Stat()
	g := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		l := sc.Text()
		if len(l) > 66 && l[64] == ' ' {
			g[strings.TrimPrefix(l[66:], "./")] = l[:64]
		}
	}
	return g, info.ModTime(), sc.Err()
}

func ecrireReference(chemin string, ref map[string]EmpreinteFichier) error {
	noms := make([]string, 0, len(ref))
	for n := range ref {
		noms = append(noms, n)
	}
	sort.Strings(noms)
	var b strings.Builder
	for _, n := range noms {
		l, _ := json.Marshal(ref[n])
		b.Write(l)
		b.WriteByte('\n')
	}
	_ = os.MkdirAll(filepath.Dir(chemin), 0o755)
	return ecrireAtomique(chemin, []byte(b.String()))
}

// relireSansCache : vide le cache du fichier (posix_fadvise DONTNEED, après
// sync des pages sales) puis refait l'empreinte, lue depuis le disque.
var relireSansCacheFn = func(chemin string) {
	if f, err := os.Open(chemin); err == nil {
		_ = unix.Fadvise(int(f.Fd()), 0, 0, unix.FADV_DONTNEED)
		f.Close()
	}
}

func (g *Integrite) relireSansCache(ctx context.Context, chemin string) (string, int64, error) {
	relireSansCacheFn(chemin)
	return g.empreinte(ctx, chemin)
}

// empreinte : sha256 du fichier, avec une pause par Mo lu.
func (g *Integrite) empreinte(ctx context.Context, chemin string) (string, int64, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 1<<20)
	var n int64
	for {
		k, err := f.Read(buf)
		if k > 0 {
			h.Write(buf[:k])
			n += int64(k)
			if g.pause > 0 && k == len(buf) {
				select {
				case <-ctx.Done():
					return "", n, ctx.Err()
				case <-time.After(g.pause):
				}
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", n, err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// dateFichier : le ctime, pas le mtime. Mesuré le 17/12 : les paquets de
// mise à jour gardent le mtime de l'archive (2026-11-05 10:16:51 pour tous
// les fichiers du build 43), alors que le ctime prend l'heure de
// l'installation (13:04). Une inversion de bits dans la mémoire ne touche ni
// l'un ni l'autre. Variable pour les tests (os.Chtimes ne règle pas le ctime).
var dateFichier = func(info fs.FileInfo) int64 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return time.Unix(int64(st.Ctim.Sec), int64(st.Ctim.Nsec)).UnixNano()
	}
	return info.ModTime().UnixNano()
}

var errPasseEnCours = errors.New("a check is already running")

// Verifier : une passe complète. Renvoie l'état final.
func (g *Integrite) Verifier(ctx context.Context) (EtatIntegrite, error) {
	g.mu.Lock()
	if g.etat.EnCours {
		g.mu.Unlock()
		return g.Etat(), errPasseEnCours
	}
	debut := time.Now()
	g.abimesAvant = g.etat.NbProblem
	g.etat = EtatIntegrite{EnCours: true, Debut: debut.Unix(), Problemes: []ProblemeIntegrite{}}
	g.mu.Unlock()

	fini := make(chan EtatIntegrite, 1)
	go func() {
		prioriteDisqueBasse()
		defer runtime.UnlockOSThread()
		fini <- g.passe(ctx, debut)
	}()
	e := <-fini
	g.mu.Lock()
	g.etat = e
	g.mu.Unlock()
	if b, err := json.Marshal(e); err == nil {
		_ = os.MkdirAll(filepath.Dir(FichierEtatIntegrite), 0o755)
		_ = ecrireAtomique(FichierEtatIntegrite, b)
	}
	return g.Etat(), nil
}

func (g *Integrite) passe(ctx context.Context, debut time.Time) EtatIntegrite {
	e := EtatIntegrite{Debut: debut.Unix(), Problemes: []ProblemeIntegrite{}}
	ref, dateRef, errRef := lireReference(FichierIntegrite)
	premiere := errRef != nil
	var graine map[string]string
	var dateGraine time.Time
	if premiere {
		ref = map[string]EmpreinteFichier{}
		graine, dateGraine, _ = lireGraine(FichierGraine)
	}
	vus := map[string]bool{}
	nouvelle := map[string]EmpreinteFichier{}
	probleme := func(p ProblemeIntegrite) {
		e.NbProblem++
		if len(e.Problemes) < integriteMaxListe {
			e.Problemes = append(e.Problemes, p)
		}
	}
	for _, d := range DossiersIntegrite {
		base := filepath.Join(RacineIntegrite, d)
		_ = filepath.WalkDir(base, func(chemin string, de fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) && chemin != base {
					probleme(ProblemeIntegrite{Chemin: chemin, Genre: "unreadable", Detail: err.Error()})
				}
				return nil
			}
			if !de.Type().IsRegular() {
				return nil
			}
			rel, _ := filepath.Rel(RacineIntegrite, chemin)
			info, err := de.Info()
			if err != nil {
				return nil
			}
			h, n, err := g.empreinte(ctx, chemin)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if errors.Is(err, fs.ErrNotExist) {
					return nil // effacé entre la liste et la lecture
				}
				probleme(ProblemeIntegrite{Chemin: rel, Genre: "unreadable", Detail: err.Error()})
				if v, ok := ref[rel]; ok {
					nouvelle[rel] = v
				}
				vus[rel] = true
				return nil
			}
			e.Fichiers++
			e.Octets += n
			vus[rel] = true
			cur := EmpreinteFichier{Chemin: rel, Taille: info.Size(), Date: dateFichier(info), Sha256: h}
			if v, ok := ref[rel]; ok {
				switch {
				case v.Sha256 == h:
					nouvelle[rel] = cur
				case v.Taille == cur.Taille && v.Date == cur.Date:
					// Contenu changé sans écriture. Le 24/12, le journal
					// AXSyslog du 09/12 avait 27 octets faux (bits isolés
					// dans une page de 4 Ko) mais se relisait juste depuis
					// le disque, cache vidé : la copie en mémoire était
					// fausse, pas le fichier. On relit donc sans le cache
					// avant de dire « abîmé ». On garde l'empreinte d'origine.
					if h2, _, err2 := g.relireSansCache(ctx, chemin); err2 == nil && h2 == v.Sha256 {
						e.NbRelu++
						if len(e.Problemes) < integriteMaxListe {
							e.Problemes = append(e.Problemes, ProblemeIntegrite{Chemin: rel, Genre: "reread",
								Detail: "read wrong once, right when read again from the disk: memory or transfer error, the file is intact"})
						}
					} else {
						probleme(ProblemeIntegrite{Chemin: rel, Genre: "corrupt"})
					}
					nouvelle[rel] = v
				default:
					e.MisAJour++
					nouvelle[rel] = cur
				}
				return nil
			}
			if s, ok := graine[rel]; ok && s != h && cur.Date < dateGraine.UnixNano() {
				// Premier passage : le fichier n'a pas été réécrit depuis
				// la graine, mais son contenu a changé.
				probleme(ProblemeIntegrite{Chemin: rel, Genre: "corrupt", Detail: "differs from the 17/12 reference"})
				nouvelle[rel] = EmpreinteFichier{Chemin: rel, Taille: cur.Taille, Date: cur.Date, Sha256: s}
				return nil
			}
			if !premiere {
				e.Nouveaux++
			}
			nouvelle[rel] = cur
			return nil
		})
	}
	if ctx.Err() != nil {
		e.Erreur = "interrupted"
		e.Fin = time.Now().Unix()
		return e
	}
	for n := range ref {
		if !vus[n] {
			e.Disparus++
		}
	}
	if err := ecrireReference(FichierIntegrite, nouvelle); err != nil {
		e.Erreur = "reference not saved: " + err.Error()
	}
	if premiere {
		e.Reference = time.Now().Format("2006-01-02")
	} else {
		e.Reference = dateRef.Format("2006-01-02")
	}
	e.Fin = time.Now().Unix()
	e.Duree = e.Fin - e.Debut
	g.bilan(e, premiere)
	return e
}

func (g *Integrite) bilan(e EtatIntegrite, premiere bool) {
	resume := fmt.Sprintf("storage check: %d files (%d MB) in %d s, %d updated, %d added, %d removed, %d problems, %d read wrong once",
		e.Fichiers, e.Octets>>20, e.Duree, e.MisAJour, e.Nouveaux, e.Disparus, e.NbProblem, e.NbRelu)
	if premiere {
		resume += " (first pass, reference created)"
	}
	if e.NbProblem == 0 && g.abimesAvant > 0 && g.Alertes != nil {
		// 26/12 : le journal AXSyslog signalé abîmé à 9:23 était juste à
		// 12:27 (même empreinte que la référence), mais l'alerte rouge
		// restait. Une passe propre après une passe en défaut le dit.
		g.Alertes.Lever("stockage", "info",
			fmt.Sprintf("Storage check clean again: the %d files reported before read right now", g.abimesAvant), "ok", "integrite")
	}
	if e.NbProblem == 0 {
		if e.NbRelu == 0 {
			g.noter("info", resume)
			return
		}
		g.noter("warn", resume)
		for _, p := range e.Problemes {
			g.noter("warn", "storage check: "+p.Chemin+" "+p.Detail)
		}
		return
	}
	g.noter("error", resume)
	for i, p := range e.Problemes {
		if i >= 20 {
			g.noter("error", fmt.Sprintf("storage check: %d more problems, see /api/rigel/integrity", e.NbProblem-20))
			break
		}
		g.noter("error", "storage check: "+p.Genre+" "+p.Chemin+" "+p.Detail)
	}
	if g.Alertes != nil {
		g.Alertes.Lever("stockage", "error",
			fmt.Sprintf("Storage check found %d damaged or unreadable files (first: %s)", e.NbProblem, premierAbime(e.Problemes)),
			fmt.Sprintf("%d files", e.NbProblem), "integrite")
	}
}

// premierAbime : le premier fichier vraiment abîmé ou illisible de la liste
// (les fichiers relus justes n'en sont pas).
func premierAbime(l []ProblemeIntegrite) string {
	for _, p := range l {
		if p.Genre != "reread" {
			return p.Chemin
		}
	}
	return ""
}

// Boucle : premier passage après integriteDelaiInitial, puis chaque jour.
func (g *Integrite) Boucle(ctx context.Context) {
	t := time.NewTimer(integriteDelaiInitial)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		_, _ = g.Verifier(ctx)
		t.Reset(integritePeriode)
	}
}

// Routes : GET /integrity (état et Orion), POST /integrity/check (passe
// lancée tout de suite, réponse immédiate).
func (g *Integrite) Routes(api gin.IRoutes) {
	api.GET("/integrity", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, g.Etat())
	})
	api.POST("/integrity/check", func(c *gin.Context) {
		var rsp proto.Response
		g.mu.Lock()
		enCours := g.etat.EnCours
		g.mu.Unlock()
		if enCours {
			rsp.ErrRsp(c, -2, errPasseEnCours.Error())
			return
		}
		go func() { _, _ = g.Verifier(context.Background()) }()
		rsp.OkRsp(c)
	})
}
