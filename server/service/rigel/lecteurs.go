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
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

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
	// À chaud, si la LUN existe : éjecter d'abord (forced_eject passe outre
	// le verrou de l'ordinateur), régler, puis insérer.
	if e.Fonction != "" {
		lun := filepath.Join(RacineGadget, "functions", e.Fonction, "lun."+strconv.Itoa(index))
		if _, err := os.Stat(lun); err == nil {
			// forced_eject n'existe qu'à partir du noyau 5.11 ; sur le 4.19 de
			// Sipeed, on vide simplement le fichier (refusé si l'ordinateur
			// verrouille le support : l'erreur remonte alors à l'insertion).
			if err := os.WriteFile(filepath.Join(lun, "forced_eject"), []byte("1"), 0o644); err != nil {
				_ = os.WriteFile(filepath.Join(lun, "file"), []byte("\n"), 0o644)
			}
			if chemin != "" {
				_ = os.WriteFile(filepath.Join(lun, "cdrom"), []byte(unZero(cdrom)), 0o644)
				_ = os.WriteFile(filepath.Join(lun, "ro"), []byte(unZero(lecture)), 0o644)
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
