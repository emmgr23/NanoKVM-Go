package rigel

// Copie du firmware Rigel installé (11/12, demande d'Emm : « imagine, la
// 0.2.8 de Sipeed arrive, quelqu'un l'installe et tout disparaît »).
//
// Quand une version est confirmée (essai.go), Rigel garde une copie des
// fichiers de son paquet (/root/.kvmcache/nanokvm-go_<v>/ : les deux .deb et
// leurs fiches .json) dans DossierFirmware. La page Mise à jour la propose en
// téléchargement sous la forme exacte d'un paquet de mise à jour hors ligne
// (nanokvm-go_<v>.tar.gz, dossier racine nanokvm-go_<v>/, comme
// support/scripts/package_update.py). Si un autre firmware remplace Rigel,
// ce fichier se réinstalle par « Mise à jour hors ligne », puis le fichier
// de réglages se restaure.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var DossierFirmware = "/var/lib/rigel/firmware"

// Fichiers attendus dans le dossier d'un paquet : kvmcomm et nanokvm-go, un
// .deb et un .json chacun (package_update.py, PACKAGES), exactement à la
// version v (0.2.7 ne doit pas prendre les fichiers de 0.2.70).
func fichierDeVersion(nom, v string) bool {
	for _, p := range []string{"kvmcomm", "nanokvm-go"} {
		if nom == p+"_"+v+"_armhf.deb" || nom == p+"_"+v+".json" {
			return true
		}
	}
	return false
}

// Marge d'espace libre : 2 fois la taille de la copie, pour ne jamais
// remplir le disque du boîtier (paquet d'environ 55 Mo, mesuré au build 40).
const margeEspaceFirmware = 2

type EtatFirmware struct {
	Version    string `json:"version"`
	Disponible bool   `json:"available"`
	Taille     int64  `json:"size"`
	Raison     string `json:"reason,omitempty"`
}

func fichiersDuPaquet(dossier, v string) ([]string, int64, error) {
	entrees, err := os.ReadDir(dossier)
	if err != nil {
		return nil, 0, err
	}
	var noms []string
	var total int64
	for _, e := range entrees {
		if e.Type().IsRegular() && fichierDeVersion(e.Name(), v) {
			info, err := e.Info()
			if err != nil {
				return nil, 0, err
			}
			noms = append(noms, e.Name())
			total += info.Size()
		}
	}
	// Les 4 fichiers : le vérificateur de la mise à jour hors ligne exige
	// la fiche .json de chaque .deb (offline.go : « both signed package
	// metadata files »), sans elles la copie ne se réinstallerait pas.
	if len(noms) != 4 {
		return nil, 0, fmt.Errorf("package of %s incomplete (%d of 4 files: 2 .deb and their .json)", v, len(noms))
	}
	trierChaines(noms)
	return noms, total, nil
}

func espaceLibre(dossier string) (int64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dossier, &s); err != nil {
		return 0, err
	}
	return int64(s.Bavail) * int64(s.Bsize), nil
}

// GarderFirmware : copie le paquet de la version v dans DossierFirmware et
// retire les copies d'autres versions (une seule gardée). copie vaut faux
// quand la copie existait déjà (rien à dire au journal).
func GarderFirmware(v string) (copie bool, err error) {
	if v == "" {
		return false, errors.New("no installed version")
	}
	cible := filepath.Join(DossierFirmware, "nanokvm-go_"+v)
	source := filepath.Join(DossierCacheMaj, "nanokvm-go_"+v)
	noms, total, err := fichiersDuPaquet(source, v)
	if err != nil {
		// Pas de paquet en cache : on garde la copie existante si elle est
		// complète.
		if _, _, e2 := fichiersDuPaquet(cible, v); e2 == nil {
			return false, nil
		}
		return false, err
	}
	// Copie à jour seulement si chaque fichier est identique à celui du
	// cache. Tous les builds de Rigel portent la version 0.2.7 : le 17/12,
	// la copie gardée datait du 12/12 alors que le build 45 était installé
	// (md5 différents), et la réinstaller aurait ramené un vieux build.
	if memesFichiers(source, cible, noms) {
		return false, nil
	}
	if err := os.MkdirAll(DossierFirmware, 0o755); err != nil {
		return false, err
	}
	if libre, err := espaceLibre(DossierFirmware); err == nil && libre < margeEspaceFirmware*total {
		return false, fmt.Errorf("not enough free space to keep a copy (%d MB free, %d MB needed)", libre>>20, (margeEspaceFirmware*total)>>20)
	}
	tmp := cible + ".tmp"
	_ = os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return false, err
	}
	for _, n := range noms {
		if err := copierFichier(filepath.Join(source, n), filepath.Join(tmp, n)); err != nil {
			_ = os.RemoveAll(tmp)
			return false, err
		}
	}
	_ = os.RemoveAll(cible)
	if err := os.Rename(tmp, cible); err != nil {
		return false, err
	}
	// Une seule copie : les autres versions partent.
	if entrees, err := os.ReadDir(DossierFirmware); err == nil {
		for _, e := range entrees {
			if e.Name() != filepath.Base(cible) {
				_ = os.RemoveAll(filepath.Join(DossierFirmware, e.Name()))
			}
		}
	}
	return true, nil
}

// memesFichiers : mêmes tailles et même contenu pour chaque nom. Les .json
// sont lus en entier (quelques centaines d'octets, ils portent l'empreinte du
// .deb) ; les .deb sont comparés par la taille puis octet par octet.
func memesFichiers(a, b string, noms []string) bool {
	for _, n := range noms {
		ia, err1 := os.Stat(filepath.Join(a, n))
		ib, err2 := os.Stat(filepath.Join(b, n))
		if err1 != nil || err2 != nil || ia.Size() != ib.Size() {
			return false
		}
		if !memeContenu(filepath.Join(a, n), filepath.Join(b, n)) {
			return false
		}
	}
	return true
}

func memeContenu(a, b string) bool {
	fa, err := os.Open(a)
	if err != nil {
		return false
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false
	}
	defer fb.Close()
	// 64 Ko par lecture : 27 Mo comparés en environ 3 s sur le boîtier
	// (11 Mo/s mesurés le 13/12), une fois par démarrage.
	ba, bb := make([]byte, 64<<10), make([]byte, 64<<10)
	for {
		na, ea := io.ReadFull(fa, ba)
		nb, eb := io.ReadFull(fb, bb)
		if na != nb || !bytes.Equal(ba[:na], bb[:nb]) {
			return false
		}
		if ea == io.EOF || ea == io.ErrUnexpectedEOF {
			return eb == io.EOF || eb == io.ErrUnexpectedEOF
		}
		if ea != nil || eb != nil {
			return false
		}
	}
}

func copierFichier(de, vers string) error {
	src, err := os.Open(de)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(vers)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return err
	}
	if err := dst.Sync(); err != nil {
		dst.Close()
		return err
	}
	return dst.Close()
}

func EtatDuFirmware() EtatFirmware {
	v := VersionInstallee()
	e := EtatFirmware{Version: v}
	if v == "" {
		e.Raison = "installed version unknown"
		return e
	}
	_, total, err := fichiersDuPaquet(filepath.Join(DossierFirmware, "nanokvm-go_"+v), v)
	if err != nil {
		e.Raison = "no copy of version " + v + " yet: it is made once this version is confirmed, 90 s after it starts"
		return e
	}
	e.Disponible, e.Taille = true, total
	return e
}

// EcrireArchive : le paquet de mise à jour hors ligne, même forme que
// package_update.py (gzip, tar, dossier racine puis ses fichiers).
func EcrireArchive(w io.Writer, v string) error {
	dossier := filepath.Join(DossierFirmware, "nanokvm-go_"+v)
	noms, _, err := fichiersDuPaquet(dossier, v)
	if err != nil {
		return err
	}
	// Compression la plus rapide : les .deb sont déjà compressés, gagner
	// quelques Ko coûterait des secondes de processeur au boîtier.
	gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	racine := "nanokvm-go_" + v
	if err := tw.WriteHeader(&tar.Header{Name: racine + "/", Typeflag: tar.TypeDir, Mode: 0o755, Format: tar.FormatPAX}); err != nil {
		return err
	}
	for _, n := range noms {
		f, err := os.Open(filepath.Join(dossier, n))
		if err != nil {
			return err
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return err
		}
		if err := tw.WriteHeader(&tar.Header{Name: racine + "/" + n, Typeflag: tar.TypeReg, Mode: 0o644, Size: info.Size(), Format: tar.FormatPAX}); err != nil {
			f.Close()
			return err
		}
		if _, err := io.Copy(tw, f); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// RoutesFirmware : GET /firmware-backup (état), GET /firmware-backup/file
// (le paquet à télécharger).
func RoutesFirmware(api gin.IRoutes) {
	api.GET("/firmware-backup", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, EtatDuFirmware())
	})
	api.GET("/firmware-backup/file", func(c *gin.Context) {
		e := EtatDuFirmware()
		if !e.Disponible {
			var rsp proto.Response
			rsp.ErrRsp(c, -1, e.Raison)
			return
		}
		c.Header("Content-Type", "application/gzip")
		c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="nanokvm-go_%s.tar.gz"`, e.Version))
		_ = EcrireArchive(c.Writer, e.Version)
	})
}
