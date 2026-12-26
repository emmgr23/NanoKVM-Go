package rigel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Surveillance du Mac par le câble (V1, V2, V6), dans le firmware : une sonde
// par minute dès que le lien Mac est réglé. Elle lève une alerte quand :
//   - le Mac ne répond plus depuis 3 sondes, puis quand il revient ;
//   - il a redémarré (son heure de démarrage a changé) ;
//   - sa batterie passe sous 15 % hors secteur ;
//   - son disque a moins de 5 % de libre ;
//   - en mode Absence, quelqu'un se sert du clavier ou de la souris du Mac
//     (capture gardée dans DossierCaptures) ;
//   - son écran ne bouge plus depuis 3 minutes alors qu'on s'en sert
//     (écran figé).

var (
	FichierAbsence  = "/etc/kvm/rigel_absence"
	DossierCaptures = "/var/lib/rigel/captures"
)

const (
	periodeSurveillance = time.Minute
	// 3 sondes manquées de suite avant « injoignable » : une veille courte du
	// Mac ne doit pas alerter.
	echecsAvantAlerte = 3
	// Batterie : 15 % (seuil d'alerte de macOS lui-même, « batterie faible »).
	seuilBatterie = 15
	// Disque : 5 % de libre ; macOS ralentit nettement en dessous.
	seuilDisquePct = 5
	// Utilisation détectée en mode Absence : clavier ou souris touchés dans
	// les 90 dernières secondes (la sonde passe toutes les 60 s).
	inactiviteAbsence = 90 * time.Second
	// Écran figé : 3 sondes de suite (3 min) avec la même image alors que le
	// Mac reçoit des frappes ou des mouvements (inactivité de moins de 60 s).
	sondesFige = 3
	// 50 captures d'intrusion gardées au plus (environ 10 Mo).
	capturesMax = 50
)

// Une seule connexion SSH par sonde : démarrage, batterie, disque, inactivité.
const commandeSonde = "sysctl -n kern.boottime; pmset -g batt | tail -n 1; df -k /System/Volumes/Data | tail -n 1; " +
	"ioreg -c IOHIDSystem | awk '/HIDIdleTime/ {print \"idle \" $NF; exit}'"

var (
	reBoot     = regexp.MustCompile(`sec = (\d+)`)
	reBatterie = regexp.MustCompile(`(\d{1,3})%;\s*([a-zA-Z ]+);`)
	reIdle     = regexp.MustCompile(`(?m)^idle (\d+)$`)
	// df -k : « /dev/disk3s5 966… 614… 290… 68% … » ; 2e et 4e champs.
	reDf = regexp.MustCompile(`(?m)^\S+\s+(\d+)\s+\d+\s+(\d+)\s+\d+%`)
)

// Releve : ce qu'une sonde a lu sur le Mac.
type Releve struct {
	Boot      int64
	Batterie  int // -1 : pas de batterie (Mac de bureau)
	Secteur   bool
	LibrePct  int // -1 : illisible
	LibreGo   int // espace libre en Go (1 Go = 10^9 octets, comme le Finder)
	Inactif   time.Duration
	InactifOK bool
}

func LireReleve(sortie string) Releve {
	r := Releve{Batterie: -1, LibrePct: -1}
	if m := reBoot.FindStringSubmatch(sortie); m != nil {
		r.Boot, _ = strconv.ParseInt(m[1], 10, 64)
	}
	if m := reBatterie.FindStringSubmatch(sortie); m != nil {
		r.Batterie, _ = strconv.Atoi(m[1])
		etat := strings.ToLower(strings.TrimSpace(m[2]))
		r.Secteur = etat == "charging" || etat == "charged" || etat == "finishing charge" || strings.Contains(etat, "ac attached")
	}
	if m := reDf.FindStringSubmatch(sortie); m != nil {
		total, _ := strconv.ParseFloat(m[1], 64)
		libre, _ := strconv.ParseFloat(m[2], 64)
		if total > 0 {
			r.LibrePct = int(libre * 100 / total)
			// df -k compte en Kio : × 1024 octets, puis en Go comme le Finder.
			r.LibreGo = int(libre * 1024 / 1e9)
		}
	}
	if m := reIdle.FindStringSubmatch(sortie); m != nil {
		// HIDIdleTime est en nanosecondes.
		ns, _ := strconv.ParseInt(m[1], 10, 64)
		r.Inactif, r.InactifOK = time.Duration(ns), true
	}
	return r
}

func AbsenceActive() bool {
	b, err := os.ReadFile(FichierAbsence)
	return err == nil && strings.TrimSpace(string(b)) == "1"
}

func ChoisirAbsence(oui bool) error {
	v := "0"
	if oui {
		v = "1"
	}
	return ecrireAtomique(FichierAbsence, []byte(v+"\n"))
}

// Surveillance : état entre deux sondes.
type Surveillance struct {
	Mac     *Mac
	Pont    *Pont
	Alertes *Alertes
	Journal string
	// ReseauUSB : carte réseau virtuelle active (ReseauUSBActif) ; nil dans
	// les tests, qui sondent toujours.
	ReseauUSB func() bool
	sonder    func(ctx context.Context) (string, error)
	echecs    int
	perdu     bool
	boot      int64
	batBasse  bool
	disque    bool
	memeImg   int
	empr      []float64
	figeVu    bool
	intrus    time.Time
}

func NouvelleSurveillance(m *Mac, p *Pont, a *Alertes, journal string) *Surveillance {
	s := &Surveillance{Mac: m, Pont: p, Alertes: a, Journal: journal, ReseauUSB: ReseauUSBActif}
	s.sonder = func(ctx context.Context) (string, error) {
		r, err := m.Executer(ctx, commandeSonde, 20*time.Second)
		if err != nil {
			return "", err
		}
		if r.Code != 0 && r.Sortie == "" {
			return "", fmt.Errorf("exit %d", r.Code)
		}
		return r.Sortie, nil
	}
	return s
}

// Boucle : une sonde par minute, tant que le lien Mac est réglé.
func (s *Surveillance) Boucle(ctx context.Context) {
	t := time.NewTicker(periodeSurveillance)
	defer t.Stop()
	for {
		if s.Mac.Config().Utilisateur != "" {
			s.Tour(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Surveillance) Tour(ctx context.Context) {
	// Carte réseau virtuelle coupée : le Mac ne peut pas répondre par le
	// câble, et ce n'est pas une panne. Le 26/12, « Mac unreachable » était
	// levé toutes les fois que le serveur redémarrait, câble branché. On ne
	// sonde pas, et on ne compte pas d'échec ; le diagnostic du boîtier dit
	// déjà comment l'activer.
	if s.ReseauUSB != nil && !s.ReseauUSB() {
		s.echecs = 0
		return
	}
	sortie, err := s.sonder(ctx)
	if err != nil {
		s.echecs++
		if s.echecs == echecsAvantAlerte && !s.perdu {
			s.perdu = true
			s.Alertes.Lever("mac_injoignable", "warn", "Mac unreachable for 3 minutes: "+err.Error(), "", "surveillance")
		}
		return
	}
	s.echecs = 0
	if s.perdu {
		s.perdu = false
		s.Alertes.Lever("mac_injoignable", "info", "Mac reachable again", "ok", "surveillance")
	}
	r := LireReleve(sortie)
	if r.Boot != 0 && s.boot != 0 && r.Boot != s.boot {
		s.Alertes.Lever("mac_redemarre", "warn", "Mac restarted at "+time.Unix(r.Boot, 0).Format("2006-01-02 15:04"),
			time.Unix(r.Boot, 0).Format("15:04"), "surveillance")
	}
	if r.Boot != 0 {
		s.boot = r.Boot
	}
	if r.Batterie >= 0 {
		basse := r.Batterie < seuilBatterie && !r.Secteur
		if basse && !s.batBasse {
			s.Alertes.Lever("batterie", "warn", fmt.Sprintf("Mac battery low: %d%%", r.Batterie), fmt.Sprintf("%d%%", r.Batterie), "surveillance")
		}
		s.batBasse = basse
	}
	if r.LibrePct >= 0 {
		plein := r.LibrePct < seuilDisquePct
		if plein && !s.disque {
			// Le détail montré sur l'écran du boîtier dit aussi les Go libres
			// (15/12 : « 1% » seul a été lu comme de la mémoire vive).
			s.Alertes.Lever("disque", "warn", fmt.Sprintf("Mac disk almost full: %d%% free (%d GB left)", r.LibrePct, r.LibreGo),
				fmt.Sprintf("%d%% · %d GB", r.LibrePct, r.LibreGo), "surveillance")
		}
		s.disque = plein
	}
	actif := r.InactifOK && r.Inactif < inactiviteAbsence
	// Mode Absence : quelqu'un se sert du Mac. Une alerte toutes les 10 min
	// au plus, avec une capture d'écran.
	if actif && AbsenceActive() && time.Since(s.intrus) > 10*time.Minute {
		s.intrus = time.Now()
		chemin := s.garderCapture(ctx, "intrusion")
		s.Alertes.Lever("intrusion", "warn", "Someone is using the Mac while you are away "+chemin, "", "surveillance")
	}
	// Écran figé : même image pendant 3 sondes alors que le Mac est utilisé.
	if s.Pont != nil && s.Pont.Capture != nil && r.InactifOK && r.Inactif < time.Minute {
		if img, err := s.Pont.Capture(ctx); err == nil {
			if e, err := Empreinte(img); err == nil {
				if s.empr != nil && Ecart(s.empr, e) <= seuilChangement {
					s.memeImg++
				} else {
					s.memeImg = 0
					s.figeVu = false
				}
				s.empr = e
				if s.memeImg >= sondesFige && !s.figeVu {
					s.figeVu = true
					s.Alertes.Lever("ecran_fige", "warn", "Mac screen has not changed for 3 minutes while it is being used", "", "surveillance")
				}
			}
		}
	} else {
		s.memeImg = 0
	}
}

// garderCapture : image JPEG de l'écran du Mac, nommée par l'heure ; les plus
// anciennes au-delà de capturesMax sont effacées.
func (s *Surveillance) garderCapture(ctx context.Context, motif string) string {
	if s.Pont == nil || s.Pont.Capture == nil {
		return ""
	}
	img, err := s.Pont.Capture(ctx)
	if err != nil {
		return ""
	}
	_ = os.MkdirAll(DossierCaptures, 0o700)
	nom := fmt.Sprintf("%s-%s.jpg", motif, time.Now().Format("20060102-150405"))
	chemin := filepath.Join(DossierCaptures, nom)
	if os.WriteFile(chemin, img, 0o600) != nil {
		return ""
	}
	if l, _ := filepath.Glob(filepath.Join(DossierCaptures, "*.jpg")); len(l) > capturesMax {
		for _, f := range l[:len(l)-capturesMax] {
			_ = os.Remove(f)
		}
	}
	return "(capture " + nom + ")"
}
