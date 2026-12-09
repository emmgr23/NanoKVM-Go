package rigel

// Lecteurs supplémentaires (F4, 04/12) : Sipeed présente un seul support à
// la fois (lun.0 du stockage USB). Rigel ajoute jusqu'à 3 lecteurs de plus
// dans la même fonction de stockage : des LUN 1 à 3, qui ne coûtent aucun
// point d'accès USB (le contrôleur n'en a que 7 en entrée et 7 en sortie,
// relevé par Kuroneko). Exemple : l'ISO d'installation sur lun.0 (menu
// Stockage de Sipeed), les pilotes sur lun.1, une clé de données sur lun.2.
//
// Les LUN se créent au démarrage de l'USB (usbdev.sh lit /boot/rigel.luns),
// le support se change ensuite à chaud en écrivant lun.N/file. Le choix est
// aussi écrit dans /boot/rigel.lunN pour revenir après un redémarrage de
// l'USB. Lun.0 reste entièrement à Sipeed.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var (
	RacineGadget  = "/sys/kernel/config/usb_gadget/g0"
	DossierBoot   = "/boot"
	DossierImages = "/data"
	MaxLecteurs   = 3 // lun.1 à lun.3 : au-delà, Windows et macOS montent mal (8 LUN au plus pour le noyau)
)

type Lecteur struct {
	Index    int    `json:"index"`
	Fichier  string `json:"file"` // chemin relatif à /data, vide : éjecté
	CDROM    bool   `json:"cdrom"`
	Lecture  bool   `json:"read_only"`
	Presente bool   `json:"present"` // la LUN existe dans le gadget actuel
}

type EtatLecteurs struct {
	Disponible bool      `json:"available"` // une fonction de stockage USB existe
	Raison     string    `json:"reason,omitempty"`
	Nombre     int       `json:"count"`  // lecteurs voulus (/boot/rigel.luns)
	Actifs     int       `json:"active"` // LUN présentes maintenant
	Fonction   string    `json:"function,omitempty"`
	Principal  string    `json:"main,omitempty"` // support de lun.0 (Sipeed)
	Lecteurs   []Lecteur `json:"drives"`
	Images     []string  `json:"images"`
	Redemarrer bool      `json:"restart_needed"`
}

type Lecteurs struct {
	mu sync.Mutex
	// RedemarrerUSB : relance l'USB avec les verrous de Sipeed (branché par
	// le routeur) ; nil dans les tests.
	RedemarrerUSB func() error
}

func (l *Lecteurs) fonction() string {
	for _, f := range []string{"mass_storage.disk0", "mass_storage.disk1"} {
		if _, err := os.Stat(filepath.Join(RacineGadget, "configs/c.1", f)); err == nil {
			return f
		}
	}
	return ""
}

func lireFichierTexte(chemin string) string {
	b, _ := os.ReadFile(chemin)
	return strings.TrimSpace(string(b))
}

func nombreVoulu() int {
	n, err := strconv.Atoi(lireFichierTexte(filepath.Join(DossierBoot, "rigel.luns")))
	if err != nil || n < 0 {
		return 0
	}
	if n > MaxLecteurs {
		return MaxLecteurs
	}
	return n
}

func relImage(chemin string) string {
	return strings.TrimPrefix(chemin, DossierImages+"/")
}

// images : fichiers .iso et .img de /data, comme le menu Stockage de Sipeed.
func images() []string {
	var out []string
	_ = filepath.Walk(DossierImages, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !info.Mode().IsRegular() {
			return nil
		}
		n := strings.ToLower(info.Name())
		if strings.HasPrefix(n, ".") || !(strings.HasSuffix(n, ".iso") || strings.HasSuffix(n, ".img")) {
			return nil
		}
		out = append(out, relImage(p))
		return nil
	})
	sort.Strings(out)
	return out
}

func (l *Lecteurs) Etat() EtatLecteurs {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.etatSansVerrou()
}

func (l *Lecteurs) etatSansVerrou() EtatLecteurs {
	e := EtatLecteurs{Nombre: nombreVoulu(), Images: images(), Lecteurs: []Lecteur{}}
	f := l.fonction()
	if f == "" {
		e.Raison = "USB storage is off: turn it on in the Storage menu first"
	} else {
		e.Disponible = true
		e.Fonction = f
		e.Principal = relImage(lireFichierTexte(filepath.Join(RacineGadget, "functions", f, "lun.0/file")))
	}
	for i := 1; i <= MaxLecteurs; i++ {
		d := Lecteur{Index: i}
		base := filepath.Join(DossierBoot, "rigel.lun"+strconv.Itoa(i))
		d.Fichier = relImage(lireFichierTexte(base))
		_, err := os.Stat(base + ".cdrom")
		d.CDROM = err == nil
		_, err = os.Stat(base + ".ro")
		d.Lecture = err == nil || d.CDROM
		if f != "" {
			lun := filepath.Join(RacineGadget, "functions", f, "lun."+strconv.Itoa(i))
			if _, err := os.Stat(lun); err == nil {
				d.Presente = true
				e.Actifs++
				if v := lireFichierTexte(filepath.Join(lun, "file")); v != "" {
					d.Fichier = relImage(v)
				}
			}
		}
		if i <= e.Nombre || d.Presente {
			e.Lecteurs = append(e.Lecteurs, d)
		}
	}
	e.Redemarrer = e.Disponible && e.Actifs != e.Nombre
	return e
}

func ecrireOuEffacer(chemin string, oui bool, contenu string) error {
	if oui {
		return os.WriteFile(chemin, []byte(contenu), 0o644)
	}
	if err := os.Remove(chemin); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// RegleNombre : nombre de lecteurs en plus ; prend effet au prochain
// démarrage de l'USB (relancé tout de suite si RedemarrerUSB est branché).
func (l *Lecteurs) RegleNombre(n int) (EtatLecteurs, error) {
	if n < 0 || n > MaxLecteurs {
		return EtatLecteurs{}, errors.New("count must be between 0 and 3")
	}
	l.mu.Lock()
	err := ecrireOuEffacer(filepath.Join(DossierBoot, "rigel.luns"), n > 0, strconv.Itoa(n))
	redemarrer := l.RedemarrerUSB
	l.mu.Unlock()
	if err != nil {
		return EtatLecteurs{}, err
	}
	if redemarrer != nil {
		if err := redemarrer(); err != nil {
			return l.Etat(), err
		}
	}
	return l.Etat(), nil
}

// cheminImage : chemin sûr dans /data, sans lien symbolique ni remontée.
func cheminImage(rel string) (string, error) {
	if rel == "" || strings.Contains(rel, "\x00") {
		return "", errors.New("no image")
	}
	propre := filepath.Clean("/" + rel)
	complet := filepath.Join(DossierImages, propre)
	reel, err := filepath.EvalSymlinks(complet)
	if err != nil {
		return "", errors.New("image not found")
	}
	racine, err := filepath.EvalSymlinks(DossierImages)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(reel, racine+"/") {
		return "", errors.New("image outside /data")
	}
	info, err := os.Stat(reel)
	if err != nil || !info.Mode().IsRegular() {
		return "", errors.New("image not found")
	}
	n := strings.ToLower(reel)
	if !strings.HasSuffix(n, ".iso") && !strings.HasSuffix(n, ".img") {
		return "", errors.New("only .iso and .img files")
	}
	return reel, nil
}

// Inserer : met une image dans le lecteur index (1 à 3), ou l'éjecte quand
// rel est vide. Une image déjà dans un autre lecteur (ou dans celui de
// Sipeed) est refusée : deux écritures sur le même fichier l'abîmeraient.
func (l *Lecteurs) Inserer(index int, rel string, cdrom, lecture bool) (EtatLecteurs, error) {
	if index < 1 || index > MaxLecteurs {
		return EtatLecteurs{}, errors.New("drive must be 1 to 3")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	e := l.etatSansVerrou()
	chemin := ""
	if rel != "" {
		c, err := cheminImage(rel)
		if err != nil {
			return e, err
		}
		chemin = c
		if relImage(c) == e.Principal {
			return e, errors.New("this image is already in the main drive")
		}
		for _, d := range e.Lecteurs {
			if d.Index != index && d.Fichier == relImage(c) {
				return e, errors.New("this image is already in drive " + strconv.Itoa(d.Index))
			}
		}
	}
	lecture = lecture || cdrom
	base := filepath.Join(DossierBoot, "rigel.lun"+strconv.Itoa(index))
	if err := ecrireOuEffacer(base, chemin != "", chemin); err != nil {
		return e, err
	}
	if err := ecrireOuEffacer(base+".cdrom", cdrom && chemin != "", ""); err != nil {
		return e, err
	}
	if err := ecrireOuEffacer(base+".ro", lecture && chemin != "", ""); err != nil {
		return e, err
	}
	// À chaud, si la LUN existe. Mesuré le 09/12 : après le X du lecteur 1,
	// la page disait « Empty » mais le Mac gardait le disque. Sur le noyau
	// 4.19 de Sipeed il n'y a pas de forced_eject (arrivé en 5.11), et
	// l'ordinateur verrouille le support (PREVENT MEDIUM REMOVAL) : vider
	// lun.N/file est alors refusé, et l'erreur était ignorée. On fait donc
	// comme Sipeed pour son lecteur (attachMedium puis rebindUDC) : le
	// contrôleur est détaché, ce qui lève le verrou, la LUN est réglée, puis
	// le contrôleur est rattaché et l'ordinateur relit les disques.
	if e.Fonction != "" {
		lun := filepath.Join(RacineGadget, "functions", e.Fonction, "lun."+strconv.Itoa(index))
		if _, err := os.Stat(lun); err == nil {
			udc, errDet := detacherUDC()
			defer func() {
				if errDet == nil {
					_ = rattacherUDC(udc)
				}
			}()
			if err := os.WriteFile(filepath.Join(lun, "file"), []byte("\n"), 0o644); err != nil {
				return l.etatSansVerrou(), errors.New("the computer kept the drive locked: " + err.Error())
			}
			if chemin != "" {
				_ = os.WriteFile(filepath.Join(lun, "cdrom"), []byte(unZero(cdrom)), 0o644)
				_ = os.WriteFile(filepath.Join(lun, "ro"), []byte(unZero(lecture)), 0o644)
				// Nom vu par l'ordinateur, comme le lecteur de Sipeed (09/12 :
				// l'Utilitaire de disque montrait « Linux File-Stor Gadget »
				// pour le lecteur 1 et « sipeed rigel-a » pour le principal).
				nom := nomDeLecteur(chemin)
				_ = os.WriteFile(filepath.Join(lun, "inquiry_string"), []byte(nom), 0o644)
				if _, err := os.Stat(filepath.Join(lun, "inquiry_string_cdrom")); err == nil {
					_ = os.WriteFile(filepath.Join(lun, "inquiry_string_cdrom"), []byte(nom), 0o644)
				}
				if err := os.WriteFile(filepath.Join(lun, "file"), []byte(chemin), 0o644); err != nil {
					return l.etatSansVerrou(), errors.New("the drive refused the image: " + err.Error())
				}
			}
		}
	}
	return l.etatSansVerrou(), nil
}

// Routes : GET /drives ; POST /drives/count {count} ; POST /drives/insert
// {index, image, cdrom, read_only} (image vide : éjecter).
func (l *Lecteurs) Routes(api gin.IRoutes) {
	api.GET("/drives", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, l.Etat())
	})
	api.POST("/drives/count", func(c *gin.Context) {
		var rsp proto.Response
		var req struct {
			Nombre int `json:"count"`
		}
		if c.ShouldBindJSON(&req) != nil {
			rsp.ErrRsp(c, -1, "invalid arguments")
			return
		}
		e, err := l.RegleNombre(req.Nombre)
		if err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, e)
	})
	api.POST("/drives/insert", func(c *gin.Context) {
		var rsp proto.Response
		var req struct {
			Index   int    `json:"index"`
			Image   string `json:"image"`
			CDROM   bool   `json:"cdrom"`
			Lecture bool   `json:"read_only"`
		}
		if c.ShouldBindJSON(&req) != nil {
			rsp.ErrRsp(c, -1, "invalid arguments")
			return
		}
		e, err := l.Inserer(req.Index, req.Image, req.CDROM, req.Lecture)
		if err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, e)
	})
}

// SupportPrincipal : l'image que le menu Stockage de Sipeed a mise dans
// mass_storage.disk0/lun.0, avec ses réglages. usbdev.sh ne la garde nulle
// part (le serveur de Sipeed l'écrit dans lun.0/file APRÈS le script) : un
// « usbdev.sh restart » lancé par Rigel la vidait. Mesuré le 08/12 : après le
// changement du nombre de lecteurs, rigel-a.img montée à 19:57 n'était plus
// là (« Storage menu drive : Empty »).
type SupportPrincipal struct {
	Fichier, CDROM, Lecture string
	Inquiry, InquiryCDROM   string
	Produit                 string
}

// lunPrincipal : dossier de lun.0 de disk0, seulement si disk0 est lié dans
// la configuration (disk1 est le disque partagé /exfat.img, que le script
// remet lui même).
func lunPrincipal() string {
	if _, err := os.Stat(filepath.Join(RacineGadget, "configs/c.1/mass_storage.disk0")); err != nil {
		return ""
	}
	return filepath.Join(RacineGadget, "functions/mass_storage.disk0/lun.0")
}

// SauverPrincipal : à appeler juste avant « usbdev.sh restart ». Vide si
// aucune image n'est montée.
func SauverPrincipal() SupportPrincipal {
	lun := lunPrincipal()
	if lun == "" {
		return SupportPrincipal{}
	}
	s := SupportPrincipal{Fichier: lireFichierTexte(filepath.Join(lun, "file"))}
	if s.Fichier == "" {
		return SupportPrincipal{}
	}
	s.CDROM = lireFichierTexte(filepath.Join(lun, "cdrom"))
	s.Lecture = lireFichierTexte(filepath.Join(lun, "ro"))
	s.Inquiry = lireFichierTexte(filepath.Join(lun, "inquiry_string"))
	s.InquiryCDROM = lireFichierTexte(filepath.Join(lun, "inquiry_string_cdrom"))
	s.Produit = lireFichierTexte(filepath.Join(RacineGadget, "strings/0x409/product"))
	return s
}

// RemettrePrincipal : après le redémarrage, remet l'image dans le même ordre
// que Sipeed (service/storage/gadget.go, attachMedium) : cdrom, ro, noms,
// fichier, puis débranche et rebranche le contrôleur pour que l'ordinateur
// revoie le disque. Rien à faire si le script a déjà remis un fichier, si
// disk0 n'est plus lié ou si l'image a disparu de /data.
func RemettrePrincipal(s SupportPrincipal) error {
	if s.Fichier == "" {
		return nil
	}
	lun := lunPrincipal()
	if lun == "" || lireFichierTexte(filepath.Join(lun, "file")) != "" {
		return nil
	}
	if info, err := os.Stat(s.Fichier); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	ecrire := func(nom, v string) error {
		if v == "" {
			return nil
		}
		return os.WriteFile(filepath.Join(lun, nom), []byte(v), 0o644)
	}
	for _, e := range []struct{ nom, v string }{{"cdrom", s.CDROM}, {"ro", s.Lecture}} {
		if err := ecrire(e.nom, e.v); err != nil {
			return err
		}
	}
	// Noms : erreurs ignorées comme chez Sipeed (attribut absent sur les
	// anciens noyaux pour inquiry_string_cdrom).
	_ = ecrire("inquiry_string", s.Inquiry)
	if _, err := os.Stat(filepath.Join(lun, "inquiry_string_cdrom")); err == nil {
		_ = ecrire("inquiry_string_cdrom", s.InquiryCDROM)
	}
	if s.Produit != "" {
		_ = os.WriteFile(filepath.Join(RacineGadget, "strings/0x409/product"), []byte(s.Produit), 0o644)
	}
	if err := ecrire("file", s.Fichier); err != nil {
		return err
	}
	return rebrancherUDC()
}

// rebrancherUDC : comme rebindUDC de Sipeed, contrôleur détaché puis
// rattaché après 100 ms (même délai que Sipeed).
var rebrancherUDC = func() error {
	udc, err := detacherUDC()
	if err != nil {
		return err
	}
	return rattacherUDC(udc)
}

// detacherUDC : détache le contrôleur USB du gadget et rend son nom. Le
// clavier et la souris décrochent jusqu'au rattachement (100 ms plus tard,
// même délai que rebindUDC de Sipeed).
var detacherUDC = func() (string, error) {
	noms, err := os.ReadDir("/sys/class/udc")
	if err != nil {
		return "", err
	}
	if len(noms) == 0 {
		return "", errors.New("no USB device controller")
	}
	_ = os.WriteFile(filepath.Join(RacineGadget, "UDC"), []byte("\n"), 0o644)
	time.Sleep(100 * time.Millisecond)
	return noms[0].Name(), nil
}

var rattacherUDC = func(udc string) error {
	return os.WriteFile(filepath.Join(RacineGadget, "UDC"), []byte(udc+"\n"), 0o644)
}

// nomDeLecteur : chaîne SCSI INQUIRY au format de Sipeed (setMediumName de
// service/storage/gadget.go) : fournisseur sur 8 caractères, produit sur 16
// (le nom de l'image sans extension, coupé), révision « 1.00 ».
func nomDeLecteur(chemin string) string {
	nom := strings.TrimSuffix(filepath.Base(chemin), filepath.Ext(chemin))
	if r := []rune(nom); len(r) > 16 {
		nom = string(r[:16])
	}
	return fmt.Sprintf("%-8s%-16s%s", "sipeed", nom, "1.00")
}
