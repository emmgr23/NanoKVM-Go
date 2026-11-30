// Package rigel sert le journal de Rigel (l'interface tactile intégrée à ce
// firmware) à l'interface web et à l'app iOS.
//
// Rigel et son garde écrivent un objet JSON par ligne, un fichier par jour
// (/var/lib/rigel/journal/AAAA-MM-JJ.jsonl, date locale du boîtier). Rigel
// garde aujourd'hui et les 5 jours d'avant. Ce paquet ne fait que lire : la
// liste des jours, un jour à partir d'un décalage en octets (le Live
// interroge aujourd'hui avec le décalage reçu la fois d'avant), et les
// entrées journald des services de Sipeed pour le même jour.
package rigel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DefaultDir : dossier où Rigel écrit son journal sur le boîtier.
const DefaultDir = "/var/lib/rigel/journal"

const (
	// Bornes d'une réponse : un fichier du jour est plafonné à 2 Mo par Rigel
	// (environ 10 000 lignes) ; 5000 lignes par appel gardent une réponse
	// sous 1 Mo environ.
	DefaultLimit = 2000
	MaxLimit     = 5000
	// Une ligne abîmée plus longue que 64 Ko est sautée, sans échec.
	maxLine = 64 * 1024
)

var dayPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// ValidDay : vrai si day est une date AAAA-MM-JJ (pas de chemin détourné).
func ValidDay(day string) bool {
	if !dayPattern.MatchString(day) {
		return false
	}
	_, err := time.Parse("2006-01-02", day)
	return err == nil
}

// ListDays : les jours qui ont un fichier, du plus récent au plus ancien.
func ListDays(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []string{}, nil
		}
		return nil, err
	}
	days := []string{}
	for _, e := range entries {
		name := e.Name()
		if e.Type().IsRegular() && strings.HasSuffix(name, ".jsonl") {
			day := strings.TrimSuffix(name, ".jsonl")
			if ValidDay(day) {
				days = append(days, day)
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(days)))
	return days, nil
}

// Page : une tranche du fichier d'un jour.
type Page struct {
	Day     string            `json:"day"`
	Offset  int64             `json:"offset"` // décalage à demander ensuite
	Size    int64             `json:"size"`   // taille du fichier à la lecture
	Reset   bool              `json:"reset"`  // décalage au-delà de la fin : relu depuis 0
	More    bool              `json:"more"`   // il reste des lignes complètes après Offset
	Entries []json.RawMessage `json:"entries"`
}

// ReadDay : au plus limit lignes complètes du jour à partir de offset. Un
// fichier absent est un jour vide. Un décalage au-delà de la fin (fichier
// remplacé) repart de 0 avec Reset. Une dernière ligne sans son retour est
// laissée pour l'appel suivant : le Live ne montre jamais une demi-ligne.
func ReadDay(dir, day string, offset int64, limit int) (Page, error) {
	page := Page{Day: day, Entries: []json.RawMessage{}}
	if !ValidDay(day) {
		return page, errors.New("invalid day")
	}
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	if offset < 0 {
		offset = 0
	}
	f, err := os.Open(filepath.Join(dir, day+".jsonl"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			page.Offset = 0
			return page, nil
		}
		return page, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return page, err
	}
	page.Size = st.Size()
	if offset > page.Size {
		offset = 0
		page.Reset = true
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return page, err
	}
	r := bufio.NewReaderSize(f, 32*1024)
	pos := offset
	for len(page.Entries) < limit {
		line, err := r.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			// Ligne trop longue : on saute jusqu'à sa fin.
			skipped := int64(len(line))
			for errors.Is(err, bufio.ErrBufferFull) {
				line, err = r.ReadSlice('\n')
				skipped += int64(len(line))
			}
			if err != nil {
				break
			}
			pos += skipped
			continue
		}
		if err != nil {
			break // fin du fichier, peut-être sur une demi-ligne laissée pour plus tard
		}
		pos += int64(len(line))
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 || len(trimmed) > maxLine || !json.Valid(trimmed) {
			continue
		}
		page.Entries = append(page.Entries, json.RawMessage(append([]byte(nil), trimmed...)))
	}
	page.Offset = pos
	page.More = pos < page.Size && len(page.Entries) == limit
	return page, nil
}

// SystemEntry : une ligne journald mise au format des lignes de Rigel.
type SystemEntry struct {
	T   string `json:"t"`
	Src string `json:"src"`
	Lvl string `json:"lvl"`
	Msg string `json:"msg"`
	// Curseur journald de l'entrée, pour demander la suite (Live).
	Cursor string `json:"cursor,omitempty"`
}

// SystemUnits : services de Sipeed montrés à côté du journal de Rigel.
// nanokvm-self-update : le service passager qui installe les mises à jour ;
// sa raison d'échec n'est écrite que là (mesuré le 30/11 : « status identity
// does not match »).
var SystemUnits = []string{"kvmcomm", "nanokvm-go", "nanokvm-self-update"}

// levelFromPriority : priorité syslog (PRIORITY de journald) vers les niveaux de Rigel.
func levelFromPriority(p string) string {
	n, err := strconv.Atoi(p)
	if err != nil {
		return "info"
	}
	switch {
	case n <= 3:
		return "error"
	case n == 4:
		return "warn"
	case n == 7:
		return "debug"
	default:
		return "info"
	}
}

// ParseJournalctl lit la sortie de `journalctl -o json` (un objet par ligne).
func ParseJournalctl(out []byte, loc *time.Location) []SystemEntry {
	entries := []SystemEntry{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(sc.Bytes(), &raw); err != nil {
			continue
		}
		str := func(k string) string {
			var s string
			if v, ok := raw[k]; ok {
				if json.Unmarshal(v, &s) != nil {
					// journald écrit les messages non UTF-8 en tableau d'octets.
					var b []byte
					if json.Unmarshal(v, &b) == nil {
						s = string(b)
					}
				}
			}
			return s
		}
		us, err := strconv.ParseInt(str("__REALTIME_TIMESTAMP"), 10, 64)
		if err != nil {
			continue
		}
		unit := strings.TrimSuffix(str("_SYSTEMD_UNIT"), ".service")
		// Messages de systemd sur un service (« Started nanokvm-go.service ») :
		// _SYSTEMD_UNIT vaut init.scope (mesuré le 30/11), UNIT nomme le service.
		if u := strings.TrimSuffix(str("UNIT"), ".service"); (unit == "" || unit == "init.scope") && u != "" {
			unit = u
		}
		if unit == "" {
			unit = str("SYSLOG_IDENTIFIER")
		}
		entries = append(entries, SystemEntry{
			T:      time.UnixMicro(us).In(loc).Format("2006-01-02T15:04:05.000-07:00"),
			Src:    unit,
			Lvl:    levelFromPriority(str("PRIORITY")),
			Msg:    str("MESSAGE"),
			Cursor: str("__CURSOR"),
		})
	}
	return entries
}

// JournalctlArgs : la commande journalctl pour un jour, ou pour la suite
// d'un curseur (Live). Les bornes du jour sont à l'heure locale du boîtier.
func JournalctlArgs(day, cursor string, limit int, loc *time.Location) ([]string, error) {
	if !ValidDay(day) {
		return nil, errors.New("invalid day")
	}
	start, err := time.ParseInLocation("2006-01-02", day, loc)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	args := []string{"--no-pager", "-o", "json", "-n", strconv.Itoa(limit)}
	for _, u := range SystemUnits {
		args = append(args, "-u", u)
	}
	if cursor != "" {
		args = append(args, "--after-cursor", cursor)
	} else {
		args = append(args, "--since", start.Format("2006-01-02 15:04:05"))
	}
	args = append(args, "--until", start.AddDate(0, 0, 1).Format("2006-01-02 15:04:05"))
	return args, nil
}

// ReadSystem lance journalctl pour les services de Sipeed. Sans journald
// persistant, les jours précédents reviennent vides.
func ReadSystem(ctx context.Context, day, cursor string, limit int) ([]SystemEntry, error) {
	args, err := JournalctlArgs(day, cursor, limit, time.Local)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "journalctl", args...).Output()
	if err != nil && len(out) == 0 {
		return nil, err
	}
	return ParseJournalctl(out, time.Local), nil
}

// DernierCurseurJournald : curseur de la dernière entrée des services suivis,
// d'où le Live repart quand le jour n'en a encore aucune.
func DernierCurseurJournald(ctx context.Context) string {
	args := []string{"--no-pager", "-o", "json", "-n", "1"}
	for _, u := range SystemUnits {
		args = append(args, "-u", u)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "journalctl", args...).Output()
	e := ParseJournalctl(out, time.Local)
	if len(e) == 0 {
		return ""
	}
	return e[len(e)-1].Cursor
}
