package rigel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"regexp"
	"strings"
	"time"
)

// IA qui pilote le Mac par le texte (C1 de 16_FONCTIONNALITES.md), avec
// l'échelle de confiance (Q5) et l'accord sur l'écran (C4) :
//   - mac_run : une commande shell sur le Mac, par le câble USB ;
//   - act_and_wait : une action clavier, puis l'attente d'un changement à
//     l'écran (au lieu de captures à l'aveugle).
// Chaque appel va au journal, source « ia ».

var FichierConfiance = "/etc/kvm/rigel_confiance"

// Niveaux de confiance, du plus prudent au plus libre.
const (
	ConfianceLecture  = "lecture"  // seulement les commandes qui lisent
	ConfianceApprouve = "approuve" // écrire demande l'accord sur l'écran
	ConfianceAutonome = "autonome" // seul le destructif demande l'accord
)

var NiveauxConfiance = []string{ConfianceLecture, ConfianceApprouve, ConfianceAutonome}

func LireConfiance() string {
	b, err := os.ReadFile(FichierConfiance)
	if err == nil {
		n := strings.TrimSpace(string(b))
		for _, k := range NiveauxConfiance {
			if n == k {
				return n
			}
		}
	}
	return ConfianceApprouve
}

func ChoisirConfiance(n string) error {
	for _, k := range NiveauxConfiance {
		if n == k {
			return ecrireAtomique(FichierConfiance, []byte(n+"\n"))
		}
	}
	return errors.New("unknown trust level")
}

// Catégories d'une commande.
const (
	CatLecture     = 0
	CatEcriture    = 1
	CatDestructive = 2
)

// Premiers mots des commandes qui ne font que lire (macOS).
var commandesLecture = map[string]bool{
	"ls": true, "cat": true, "head": true, "tail": true, "grep": true, "egrep": true, "find": true,
	"ps": true, "df": true, "du": true, "uptime": true, "sw_vers": true, "system_profiler": true,
	"mdfind": true, "which": true, "echo": true, "pwd": true, "whoami": true, "id": true, "date": true,
	"ifconfig": true, "stat": true, "file": true, "wc": true, "sort": true, "uniq": true, "ioreg": true,
	"sysctl": true, "lsof": true, "netstat": true, "hostname": true, "uname": true, "vm_stat": true,
	"memory_pressure": true, "pbpaste": true, "md5": true, "shasum": true, "otool": true, "codesign": true,
	"mdls": true, "sed": true, "awk": true, "cut": true, "tr": true, "less": true, "more": true, "true": true,
	"test": true, "[": true, "printf": true, "env": true, "printenv": true, "last": true, "w": true, "who": true,
	"top": true, "log": true, "pmset": true, "defaults": true, "scutil": true, "networksetup": true,
	"brew": true, "git": true, "tmutil": true, "launchctl": true, "diskutil": true, "softwareupdate": true,
	"security": true, "xcodebuild": true, "swift": true,
}

// Sous-commandes qui lisent, pour les outils qui font aussi autre chose.
var sousLecture = map[string]*regexp.Regexp{
	"top":            regexp.MustCompile(`(^|\s)-l\s*\d`),
	"log":            regexp.MustCompile(`^(show|stream|stats)\b`),
	"pmset":          regexp.MustCompile(`^-g\b`),
	"defaults":       regexp.MustCompile(`^(read|read-type|domains|find)\b`),
	"scutil":         regexp.MustCompile(`^--(get|dns|proxy|nwi)\b`),
	"networksetup":   regexp.MustCompile(`^-(list|get)`),
	"brew":           regexp.MustCompile(`^(list|ls|outdated|info|search|config|doctor|--version|deps|leaves)\b`),
	"git":            regexp.MustCompile(`^(status|log|diff|show|branch|remote|rev-parse|ls-files|blame)\b`),
	"tmutil":         regexp.MustCompile(`^(status|latestbackup|listbackups|destinationinfo|isexcluded)\b`),
	"launchctl":      regexp.MustCompile(`^(list|print)\b`),
	"diskutil":       regexp.MustCompile(`^(list|info|apfs list)\b`),
	"softwareupdate": regexp.MustCompile(`^(-l|--list|--history)\b`),
	"security":       regexp.MustCompile(`^(find-certificate|list-keychains|show-keychain-info)\b`),
	"xcodebuild":     regexp.MustCompile(`^(-version|-showsdks|-list)\b`),
	"swift":          regexp.MustCompile(`^--version\b`),
	"sed":            regexp.MustCompile(`^[^-]|^-n\b|^-E\b`),
}

// Motifs destructifs : effacement, formatage, arrêt, droits, mots de passe.
var reDestructif = regexp.MustCompile(`(^|[\s;&|(])(rm|rmdir|srm|dd|mkfs\S*|shutdown|reboot|halt|kill|killall|pkill|sudo|su|chown|chmod|chflags|truncate|shred)(\s|$)` +
	`|diskutil\s+(erase|partition|zero|secure|apfs\s+delete)|tmutil\s+(delete|disable)|defaults\s+delete` +
	`|security\s+(delete|add|import|set|unlock|find-generic-password|find-internet-password)|launchctl\s+(unload|remove|bootout|disable)` +
	`|csrutil|nvram|bless|spctl|osascript.*(shut down|restart|delete)|git\s+(push|reset\s+--hard|clean)|>\s*/(System|Library|etc|usr|bin|sbin)`)

var reRedirSure = regexp.MustCompile(`\d?>&\d|&?\d?>>?\s*/dev/null`)

// reSeparateurs : les morceaux d'une commande composée.
var reSeparateurs = regexp.MustCompile(`\|\||&&|[;|&\n]|\$\(|` + "`")

// CategorieCommande : la catégorie la plus haute de ses morceaux. Une
// redirection vers un fichier (« > », « >> », « tee ») compte comme une
// écriture. Prudente par défaut : ce qu'elle ne reconnaît pas est une écriture.
func CategorieCommande(cmd string) int {
	if reDestructif.MatchString(cmd) {
		return CatDestructive
	}
	// Redirections sans effet sur un fichier (« 2>&1 », « >/dev/null ») retirées
	// avant l'analyse : elles ne sont ni une écriture ni un séparateur.
	cmd = reRedirSure.ReplaceAllString(cmd, " ")
	cat := CatLecture
	if strings.Contains(cmd, ">") {
		cat = CatEcriture
	}
	for _, morceau := range reSeparateurs.Split(cmd, -1) {
		champs := strings.Fields(strings.TrimLeft(strings.TrimSpace(morceau), "({"))
		if len(champs) == 0 {
			continue
		}
		mot := champs[0]
		// Affectations « VAR=x commande » : le vrai premier mot vient après.
		for len(champs) > 1 && strings.Contains(mot, "=") && !strings.HasPrefix(mot, "-") {
			champs = champs[1:]
			mot = champs[0]
		}
		if i := strings.LastIndexByte(mot, '/'); i >= 0 {
			mot = mot[i+1:]
		}
		if mot == "tee" || !commandesLecture[mot] {
			cat = max(cat, CatEcriture)
			continue
		}
		if re, ok := sousLecture[mot]; ok {
			if !re.MatchString(strings.Join(champs[1:], " ")) {
				cat = max(cat, CatEcriture)
			}
		}
	}
	return cat
}

var nomsCategorie = []string{"read", "write", "destructive"}

// IA : les outils natifs de Rigel pour le MCP.
type IA struct {
	Pont    *Pont
	Journal string
	// Activité de l'IA pour l'écran du boîtier (bandeau, T6).
	FichierActivite string
	maintenant      func() time.Time
}

var FichierActiviteIA = "/run/rigel/ia_activite"

func NouvelleIA(p *Pont, journal string) *IA {
	return &IA{Pont: p, Journal: journal, FichierActivite: FichierActiviteIA, maintenant: time.Now}
}

// noterActivite : « secondes Unix<TAB>texte » lu par l'écran (bandeau 10 s).
func (ia *IA) noterActivite(texte string) {
	if ia.FichierActivite == "" {
		return
	}
	_ = ecrireAtomique(ia.FichierActivite, []byte(fmt.Sprintf("%d\t%s\n", ia.maintenant().Unix(), tronquer(texte, 60))))
}

type OutilNatif struct {
	Nom, Description string
	Schema           json.RawMessage
	Appel            func(ctx context.Context, args json.RawMessage) (json.RawMessage, error)
}

func (ia *IA) Outils() []OutilNatif {
	return append(append(ia.outilsBase(), ia.outilTexteEcran()), ia.outilsMac()...)
}

func (ia *IA) outilsBase() []OutilNatif {
	return []OutilNatif{
		{
			Nom: "mac_run",
			Description: "Run a shell command on the Mac connected to the KVM by its USB cable (SSH, user's login shell) and return its output and exit code. " +
				"Prefer this to screenshots and clicks whenever a command can do the job. Read-only commands run freely; commands that write or delete may need " +
				"the user to touch Allow on the KVM screen (trust level set on the KVM web page). Needs the Mac link (KVM web page, Settings, Mac link).",
			Schema: json.RawMessage(`{"type":"object","properties":{"command":{"type":"string","maxLength":4000},"timeout":{"type":"integer","minimum":1,"maximum":300}},"required":["command"],"additionalProperties":false}`),
			Appel:  ia.macRun,
		},
		{
			Nom: "act_and_wait",
			Description: "Press a keyboard shortcut or type text on the remote computer, then wait until its screen visibly changes (or the timeout ends). " +
				"Returns whether the screen changed and how long it took; call screenshot afterwards to see the result. Use it instead of fixed sleeps.",
			Schema: json.RawMessage(`{"type":"object","properties":{"keys":{"type":"array","items":{"type":"string"},"maxItems":8},"text":{"type":"string","maxLength":1000},"timeout_ms":{"type":"integer","minimum":200,"maximum":15000}},"additionalProperties":false}`),
			Appel:  ia.actAndWait,
		},
		{
			Nom:         "trust_level",
			Description: "Return the trust level the user set for the AI on this KVM: lecture (read-only commands only), approuve (writing needs approval on the KVM screen), autonome (only destructive commands need approval).",
			Schema:      json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
			Appel: func(context.Context, json.RawMessage) (json.RawMessage, error) {
				return json.Marshal(map[string]string{"trust_level": LireConfiance()})
			},
		},
	}
}

// ErrRefuse : refus de l'échelle de confiance ou de la personne à l'écran.
var ErrRefuse = errors.New("refused")

func (ia *IA) macRun(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a struct {
		Commande string `json:"command"`
		DelaiS   int    `json:"timeout"`
	}
	if err := json.Unmarshal(args, &a); err != nil || strings.TrimSpace(a.Commande) == "" {
		return nil, errors.New("command expected")
	}
	if ia.Pont == nil || ia.Pont.Mac == nil {
		return nil, errors.New("Mac link not available")
	}
	cat := CategorieCommande(a.Commande)
	niveau := LireConfiance()
	besoinAccord := false
	switch {
	case niveau == ConfianceLecture && cat > CatLecture:
		NoterJournal(ia.Journal, "ia", "warn", "mac_run refused by trust level (read-only): "+tronquer(a.Commande, 120))
		return nil, fmt.Errorf("%w: trust level is read-only and this command %s", ErrRefuse, map[int]string{1: "writes", 2: "is destructive"}[cat])
	case niveau == ConfianceApprouve && cat > CatLecture, cat == CatDestructive:
		besoinAccord = true
	}
	if besoinAccord {
		if ia.Pont.Accords == nil {
			return nil, fmt.Errorf("%w: no screen to ask on", ErrRefuse)
		}
		q := "AI runs on the Mac: " + tronquer(a.Commande, 56)
		ia.noterActivite("asks: " + a.Commande)
		oui, err := ia.Pont.Accords.Demander(ctx, "Claude", q)
		if err != nil {
			return nil, err
		}
		if !oui {
			NoterJournal(ia.Journal, "ia", "info", "mac_run denied on the screen: "+tronquer(a.Commande, 120))
			return nil, fmt.Errorf("%w: denied on the KVM screen", ErrRefuse)
		}
	}
	delai := delaiMacDefaut
	if a.DelaiS > 0 {
		delai = time.Duration(min(a.DelaiS, int(delaiMacMax/time.Second))) * time.Second
	}
	ia.noterActivite("$ " + a.Commande)
	NoterJournal(ia.Journal, "ia", "info", fmt.Sprintf("mac_run (%s): %s", nomsCategorie[cat], tronquer(a.Commande, 160)))
	res, err := ia.Pont.Mac.Executer(ctx, a.Commande, delai)
	if err != nil {
		NoterJournal(ia.Journal, "ia", "warn", "mac_run failed: "+err.Error())
		return nil, err
	}
	NoterJournal(ia.Journal, "ia", "info", fmt.Sprintf("mac_run exit %d in %d ms, %d bytes", res.Code, res.DureeMs, len(res.Sortie)))
	return json.Marshal(map[string]any{"output": res.Sortie, "exit_code": res.Code, "ms": res.DureeMs,
		"truncated": res.Coupee, "category": nomsCategorie[cat]})
}

// Image réduite en niveaux de gris pour comparer deux captures : 64 x 36
// cases (format 16/9), assez pour voir une fenêtre s'ouvrir, insensible au
// bruit de compression JPEG.
const (
	largeurEmpreinte = 64
	hauteurEmpreinte = 36
	// Écart moyen de luminosité (sur 255) au-delà duquel l'écran a changé :
	// 2, au-dessus du bruit de deux encodages JPEG d'une même image.
	seuilChangement = 2.0
	periodeAttente  = 300 * time.Millisecond
	attenteDefaut   = 5 * time.Second
)

// Empreinte : luminosité moyenne de chaque case.
func Empreinte(jpg []byte) ([]float64, error) {
	img, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		return nil, err
	}
	return empreinteImage(img), nil
}

func empreinteImage(img image.Image) []float64 {
	b := img.Bounds()
	out := make([]float64, largeurEmpreinte*hauteurEmpreinte)
	n := make([]int, len(out))
	// Un pixel sur quatre dans chaque sens : 16 fois moins de calcul, même
	// moyenne à 1 près sur des cases de 30 x 30 pixels (1920 x 1080 / 64 x 36).
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		cy := (y - b.Min.Y) * hauteurEmpreinte / b.Dy()
		for x := b.Min.X; x < b.Max.X; x += 4 {
			cx := (x - b.Min.X) * largeurEmpreinte / b.Dx()
			r, g, bl, _ := img.At(x, y).RGBA()
			// Luminance BT.601, valeurs 16 bits ramenées à 0..255.
			l := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(bl)) / 257
			out[cy*largeurEmpreinte+cx] += l
			n[cy*largeurEmpreinte+cx]++
		}
	}
	for i := range out {
		if n[i] > 0 {
			out[i] /= float64(n[i])
		}
	}
	return out
}

// Ecart : différence moyenne de luminosité entre deux empreintes.
func Ecart(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 255
	}
	s := 0.0
	for i := range a {
		d := a[i] - b[i]
		if d < 0 {
			d = -d
		}
		s += d
	}
	return s / float64(len(a))
}

func (ia *IA) actAndWait(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a struct {
		Touches []string `json:"keys"`
		Texte   string   `json:"text"`
		DelaiMs int      `json:"timeout_ms"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, errors.New("invalid arguments")
	}
	p := ia.Pont
	if p == nil || p.Capture == nil {
		return nil, errors.New("capture not available")
	}
	delai := attenteDefaut
	if a.DelaiMs > 0 {
		delai = time.Duration(a.DelaiMs) * time.Millisecond
	}
	avant, err := p.Capture(ctx)
	if err != nil {
		return nil, err
	}
	ref, err := Empreinte(avant)
	if err != nil {
		return nil, err
	}
	action := "wait"
	switch {
	case len(a.Touches) > 0:
		if p.Touches == nil {
			return nil, errors.New("keyboard not available")
		}
		action = "keys " + strings.Join(a.Touches, "+")
		if err := p.Touches(a.Touches); err != nil {
			return nil, err
		}
	case a.Texte != "":
		if p.Taper == nil {
			return nil, errors.New("keyboard not available")
		}
		action = fmt.Sprintf("type %d characters", len([]rune(a.Texte)))
		if err := p.Taper(a.Texte); err != nil {
			return nil, err
		}
	}
	ia.noterActivite(action)
	debut := time.Now()
	ecart := 0.0
	for time.Since(debut) < delai {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(periodeAttente):
		}
		img, err := p.Capture(ctx)
		if err != nil {
			continue
		}
		e, err := Empreinte(img)
		if err != nil {
			continue
		}
		if ecart = Ecart(ref, e); ecart > seuilChangement {
			ms := time.Since(debut).Milliseconds()
			NoterJournal(ia.Journal, "ia", "info", fmt.Sprintf("act_and_wait %s: screen changed after %d ms", action, ms))
			return json.Marshal(map[string]any{"changed": true, "waited_ms": ms, "difference": ecart})
		}
	}
	NoterJournal(ia.Journal, "ia", "info", fmt.Sprintf("act_and_wait %s: no change in %d ms", action, delai.Milliseconds()))
	return json.Marshal(map[string]any{"changed": false, "waited_ms": delai.Milliseconds(), "difference": ecart})
}
