package rigel

import (
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Le serveur de Sipeed n'écrit pas dans journald : /kvmapp/scripts/nanokvm.sh
// envoie sa sortie dans ce fichier (rotation à 10 Mo vers .1). Mesuré le
// 30/11 : l'échec d'une mise à jour n'apparaissait que là, la source System
// du journal restait vide.
var FichierServeur = "/var/log/nanokvm-go/nanokvm-go.log"

// SrcServeur : nom de source des lignes de ce fichier dans le journal.
const SrcServeur = "nanokvm-server"

// Ligne du formateur de Sipeed (server/logger/formatter.go) :
// [2026-11-30 10:09:47.123] [error] [worker.go:286] message
var motifLigneServeur = regexp.MustCompile(`^\[(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\.\d{3})\] \[([a-z]+)\] (.*)$`)

// 10 Mo : la taille à laquelle nanokvm.sh fait tourner le fichier ; on ne lit
// jamais plus d'un fichier entier d'un coup.
const maxLectureServeur = 10 * 1024 * 1024

func niveauServeur(l string) string {
	switch l {
	case "panic", "fatal", "error":
		return "error"
	case "warning", "warn":
		return "warn"
	case "debug", "trace":
		return "debug"
	default:
		return "info"
	}
}

// LireServeur lit les lignes du fichier du serveur à partir de l'octet `depuis`.
// Avec jour non vide, ne garde que les lignes de ce jour (heure locale du
// boîtier, celle qu'écrit logrus). Rend les entrées et la position atteinte.
// Les lignes sans en-tête (sortie de dpkg sur plusieurs lignes, par exemple)
// sont rattachées à l'entrée précédente.
func LireServeur(chemin, jour string, depuis int64, loc *time.Location) ([]SystemEntry, int64, error) {
	f, err := os.Open(chemin)
	if err != nil {
		if os.IsNotExist(err) {
			return []SystemEntry{}, 0, nil
		}
		return nil, depuis, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, depuis, err
	}
	taille := info.Size()
	// Fichier plus court que la position : il a tourné, on repart du début.
	if depuis < 0 || depuis > taille {
		depuis = 0
	}
	if taille-depuis > maxLectureServeur {
		depuis = taille - maxLectureServeur
	}
	if _, err := f.Seek(depuis, io.SeekStart); err != nil {
		return nil, depuis, err
	}
	donnees, err := io.ReadAll(io.LimitReader(f, taille-depuis))
	if err != nil {
		return nil, depuis, err
	}
	// Une ligne en cours d'écriture (sans « \n » final) attend le prochain
	// passage : on s'arrête au dernier saut de ligne.
	fin := strings.LastIndexByte(string(donnees), '\n') + 1
	entrees := []SystemEntry{}
	garder := false
	for _, ligne := range strings.Split(string(donnees[:fin]), "\n") {
		ligne = strings.TrimRight(ligne, "\r")
		m := motifLigneServeur.FindStringSubmatch(ligne)
		if m == nil {
			if garder && len(entrees) > 0 && strings.TrimSpace(ligne) != "" {
				entrees[len(entrees)-1].Msg += "\n" + ligne
			}
			continue
		}
		garder = jour == "" || strings.HasPrefix(m[1], jour)
		if !garder {
			continue
		}
		t, err := time.ParseInLocation("2006-01-02 15:04:05.000", m[1], loc)
		if err != nil {
			garder = false
			continue
		}
		entrees = append(entrees, SystemEntry{
			T:   t.Format("2006-01-02T15:04:05.000-07:00"),
			Src: SrcServeur,
			Lvl: niveauServeur(m[2]),
			Msg: m[3],
		})
	}
	return entrees, depuis + int64(fin), nil
}

// TailleServeur : la fin actuelle du fichier (0 s'il n'existe pas encore).
func TailleServeur(chemin string) (int64, error) {
	info, err := os.Stat(chemin)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// LireServeurJour : le jour entier, fichier tourné (.1) compris, et la taille
// actuelle du fichier, d'où le Live repartira.
func LireServeurJour(chemin, jour string, loc *time.Location) ([]SystemEntry, int64, error) {
	ancien, _, err := LireServeur(chemin+".1", jour, 0, loc)
	if err != nil {
		ancien = nil
	}
	actuel, fin, err := LireServeur(chemin, jour, 0, loc)
	if err != nil {
		return ancien, 0, err
	}
	return append(ancien, actuel...), fin, nil
}

// Curseur combiné du Live de la source System : « curseur journald|octet du
// fichier du serveur ». Un curseur journald ne contient jamais « | ».
func CurseurSysteme(journald string, octet int64) string {
	return journald + "|" + strconv.FormatInt(octet, 10)
}

// LireCurseurSysteme : l'inverse. Un ancien curseur (journald seul) donne
// octet -1 : le fichier du serveur repart alors de sa fin.
func LireCurseurSysteme(c string) (string, int64) {
	i := strings.LastIndex(c, "|")
	if i < 0 {
		return c, -1
	}
	n, err := strconv.ParseInt(c[i+1:], 10, 64)
	if err != nil {
		return c[:i], -1
	}
	return c[:i], n
}

// TrierEntrees : par heure, l'ordre d'arrivée départage les égalités.
func TrierEntrees(e []SystemEntry) {
	sort.SliceStable(e, func(i, j int) bool { return e[i].T < e[j].T })
}
