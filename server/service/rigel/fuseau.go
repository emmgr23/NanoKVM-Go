package rigel

// Fuseau horaire automatique (demande d'Emm, 29/11) : brancher le boîtier et
// n'avoir rien à faire. Le boîtier demande son fuseau à partir de sa propre
// adresse internet (celle de la box, pas celle du Mac : un VPN sur le Mac ne
// change rien), le vérifie, puis le règle avec la même commande que la page
// web de Sipeed (timedatectl set-timezone, service/vm/datetime.go).
//
// Mode « auto » par défaut ; « manual » dès qu'on choisit un fuseau à la main
// (page web, écran Rigel) : alors rien n'est envoyé aux services de fuseau.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

const (
	// FichierModeFuseau : « auto » ou « manual », une ligne. Absent = auto.
	FichierModeFuseau = "/etc/kvm/rigel_timezone_mode"
	// Dossier des fuseaux du système : un fuseau n'est appliqué que s'il y existe.
	DossierZoneinfo = "/usr/share/zoneinfo"

	// Après un échec (pas encore de réseau au démarrage), on réessaie toutes les
	// 2 minutes ; après un succès, toutes les 6 heures (changement de réseau,
	// boîtier déplacé). L'heure d'été, elle, est gérée par le fichier du fuseau.
	attenteEchec  = 2 * time.Minute
	attenteSucces = 6 * time.Hour
	// 8 s par service : au delà, on passe au suivant.
	delaiService = 8 * time.Second
	// Mode relu toutes les 30 s : un retour en automatique agit en 30 s au plus.
	relectureMode = 30 * time.Second
	// Réponse de 4 Kio au plus : un nom de fuseau en fait moins de 40.
	tailleMaxReponse = 4 << 10
)

// Un nom de fuseau IANA : Europe/Lisbon, America/Argentina/Buenos_Aires, Etc/GMT+3.
var motifFuseau = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_+-]*(/[A-Za-z0-9_+-]+){0,2}$`)

// Source : un service qui donne le fuseau de l'adresse qui l'appelle.
type Source struct {
	Nom string
	URL string
	// Lire extrait le fuseau du corps de la réponse.
	Lire func(corps []byte) string
}

// SourcesParDefaut : trois services, chacun en secours du précédent. Mesurés
// depuis le boîtier d'Emm le 29/11 : les trois répondent « Europe/Lisbon » en
// HTTP 200. ipapi.co (« RateLimited ») et worldtimeapi.org (pas de réponse en
// 10 s) ont été écartés à cette mesure. ip-api.com n'est gratuit qu'en HTTP non
// chiffré : il passe en dernier.
var SourcesParDefaut = []Source{
	{Nom: "ipinfo.io", URL: "https://ipinfo.io/timezone", Lire: lireTexte},
	{Nom: "ipwho.is", URL: "https://ipwho.is/?fields=timezone", Lire: func(b []byte) string {
		var r struct {
			Timezone struct {
				ID string `json:"id"`
			} `json:"timezone"`
		}
		if json.Unmarshal(b, &r) != nil {
			return ""
		}
		return r.Timezone.ID
	}},
	{Nom: "ip-api.com", URL: "http://ip-api.com/line/?fields=timezone", Lire: lireTexte},
}

// lireTexte : réponse d'une seule ligne, « Europe/Lisbon\n ».
func lireTexte(b []byte) string { return strings.TrimSpace(string(b)) }

// Fuseau règle le fuseau automatiquement. Les champs sont remplaçables pour les tests.
type Fuseau struct {
	FichierMode string
	Zoneinfo    string
	Sources     []Source
	Client      *http.Client
	// Actuel lit le fuseau du système ; Appliquer le change.
	Actuel    func() string
	Appliquer func(zone string) error
	// Noter écrit une ligne dans le journal de Rigel.
	Noter func(niveau, message string)

	mu sync.Mutex
}

// reglerFuseauSysteme sets the system time zone, as Sipeed's web page does.
func reglerFuseauSysteme(zone string) error {
	out, err := exec.Command("timedatectl", "set-timezone", zone).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func NouveauFuseau(dossierJournal string) *Fuseau {
	return &Fuseau{
		FichierMode: FichierModeFuseau,
		Zoneinfo:    DossierZoneinfo,
		Sources:     SourcesParDefaut,
		Client:      &http.Client{Timeout: delaiService},
		Actuel:      fuseauSysteme,
		Appliquer:   reglerFuseauSysteme,
		Noter:       func(niveau, message string) { NoterJournal(dossierJournal, "fuseau", niveau, message) },
	}
}

// Mode : « auto » sauf si le fichier dit « manual ».
func (f *Fuseau) Mode() string {
	b, err := os.ReadFile(f.FichierMode)
	if err == nil && strings.TrimSpace(string(b)) == "manual" {
		return "manual"
	}
	return "auto"
}

// ChoisirMode écrit « auto » ou « manual ».
func (f *Fuseau) ChoisirMode(mode string) error {
	if mode != "auto" && mode != "manual" {
		return fmt.Errorf("mode inconnu %q", mode)
	}
	if err := os.MkdirAll(filepath.Dir(f.FichierMode), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f.FichierMode, []byte(mode+"\n"), 0o644)
}

// valable : bon format, et le fichier du fuseau existe sur le boîtier.
func (f *Fuseau) valable(zone string) bool {
	if !motifFuseau.MatchString(zone) || strings.Contains(zone, "..") {
		return false
	}
	st, err := os.Stat(filepath.Join(f.Zoneinfo, zone))
	return err == nil && st.Mode().IsRegular()
}

// Demander interroge les sources dans l'ordre et rend le premier fuseau valable.
func (f *Fuseau) Demander(ctx context.Context) (zone, source string, err error) {
	var erreurs []string
	for _, s := range f.Sources {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
		if e != nil {
			erreurs = append(erreurs, s.Nom+": "+e.Error())
			continue
		}
		req.Header.Set("User-Agent", "Rigel (NanoKVM-Go)")
		rsp, e := f.Client.Do(req)
		if e != nil {
			erreurs = append(erreurs, s.Nom+": "+e.Error())
			continue
		}
		corps, _ := io.ReadAll(io.LimitReader(rsp.Body, tailleMaxReponse))
		rsp.Body.Close()
		if rsp.StatusCode != http.StatusOK {
			erreurs = append(erreurs, fmt.Sprintf("%s: HTTP %d", s.Nom, rsp.StatusCode))
			continue
		}
		z := s.Lire(corps)
		if !f.valable(z) {
			erreurs = append(erreurs, fmt.Sprintf("%s: invalid time zone %q", s.Nom, z))
			continue
		}
		return z, s.Nom, nil
	}
	return "", "", fmt.Errorf("no time zone service answered (%s)", strings.Join(erreurs, "; "))
}

// UneFois : en mode auto, demande le fuseau et l'applique s'il a changé.
// Rend vrai si un fuseau valable a été obtenu (appliqué ou déjà bon).
func (f *Fuseau) UneFois(ctx context.Context) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Mode() != "auto" {
		return true
	}
	zone, source, err := f.Demander(ctx)
	if err != nil {
		log.Debugf("rigel time zone: %v", err)
		return false
	}
	avant := f.Actuel()
	if zone == avant {
		return true
	}
	if err := f.Appliquer(zone); err != nil {
		f.Noter("error", fmt.Sprintf("cannot set time zone %s: %v", zone, err))
		return false
	}
	f.Noter("info", fmt.Sprintf("time zone %s (was %s, from %s)", zone, avant, source))
	return true
}

// Lancer tourne jusqu'à la fin du contexte : premier essai au premier tour
// (30 s après le démarrage, le Wi-Fi a le temps de monter), puis
// toutes les 2 min tant que ça échoue, toutes les 6 h ensuite. Le mode est relu
// toutes les 30 s : repasser en automatique (écran Rigel, page web) relance
// une demande tout de suite, sans attendre 6 h.
func (f *Fuseau) Lancer(ctx context.Context) {
	prochain := time.Now()
	modeAvant := f.Mode()
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(relectureMode):
		}
		mode := f.Mode()
		if mode == "auto" && modeAvant != "auto" {
			prochain = time.Now()
		}
		modeAvant = mode
		if mode != "auto" || time.Now().Before(prochain) {
			continue
		}
		if f.UneFois(ctx) {
			prochain = time.Now().Add(attenteSucces)
		} else {
			prochain = time.Now().Add(attenteEchec)
		}
	}
}

// MarquerFuseauManuel : un fuseau choisi à la main (page web de Sipeed) passe
// le boîtier en mode manuel, sinon le mode auto l'écraserait.
func MarquerFuseauManuel() {
	f := &Fuseau{FichierMode: FichierModeFuseau}
	if err := f.ChoisirMode("manual"); err != nil {
		log.Errorf("rigel time zone: cannot write manual mode: %v", err)
	}
}

// fuseauSysteme lit /etc/localtime comme getIANATimezone de Sipeed.
func fuseauSysteme() string {
	lien, err := os.Readlink("/etc/localtime")
	if err != nil {
		return ""
	}
	if i := strings.LastIndex(lien, "zoneinfo/"); i != -1 {
		return lien[i+len("zoneinfo/"):]
	}
	return ""
}

// NoterJournal ajoute une ligne JSON au fichier du jour du journal de Rigel,
// au même format que journal.cpp. Écriture en ajout : une ligne courte arrive
// d'un bloc même si l'écran Rigel écrit en même temps.
//
// 26/12 : au démarrage, l'horloge repart de l'heure enregistrée (pas de pile)
// et ne se règle que vers 47 s. Les lignes d'Orion du matin du 26/12 étaient
// datées « 25/12 21:37 », mêlées aux lignes de la veille : on les a prises
// pour un redémarrage du serveur la veille au soir. Tant que l'horloge n'est
// pas réglée, les lignes vont donc dans attente-journal.jsonl, puis au
// fichier du jour décalées du saut (JournalHorlogeReglee).
func NoterJournal(dossier, src, niveau, message string) {
	if dossier == "" {
		return
	}
	maintenant := time.Now()
	journalAttente.Lock()
	defer journalAttente.Unlock()
	nom := maintenant.Format("2006-01-02") + ".jsonl"
	if journalAttente.actif && journalAttente.dossier == dossier && journalAttente.n < journalAttenteMax {
		nom = fichierAttenteJournal
		journalAttente.n++
	}
	ecrireLigneJournal(dossier, nom, maintenant, src, niveau, message)
}

const (
	fichierAttenteJournal = "attente-journal.jsonl"
	// 2 000 lignes au plus en attente : un démarrage en note une centaine
	// avant le réglage de l'horloge (journal du 26/12, 17 lignes en 47 s).
	journalAttenteMax = 2000
)

var journalAttente struct {
	sync.Mutex
	actif   bool
	dossier string
	n       int
}

type ligneJournal struct {
	T   string `json:"t"`
	Src string `json:"src"`
	Lvl string `json:"lvl"`
	Msg string `json:"msg"`
}

const formatJournal = "2006-01-02T15:04:05.000-07:00"

func ecrireLigneJournal(dossier, nom string, t time.Time, src, niveau, message string) {
	ligne, err := json.Marshal(ligneJournal{t.Format(formatJournal), src, niveau, message})
	if err != nil {
		return
	}
	if os.MkdirAll(dossier, 0o755) != nil {
		return
	}
	fichier, err := os.OpenFile(filepath.Join(dossier, nom), os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return
	}
	defer fichier.Close()
	_, _ = fichier.Write(append(ligne, '\n'))
}

// JournalAttendreHorloge : à partir de maintenant, les lignes de dossier
// attendent le réglage de l'horloge. Les lignes d'un démarrage précédent coupé
// avant ce réglage (câble débranché) sont d'abord versées telles quelles.
func JournalAttendreHorloge(dossier string) {
	journalAttente.Lock()
	defer journalAttente.Unlock()
	viderAttenteJournal(dossier, 0)
	journalAttente.actif, journalAttente.dossier, journalAttente.n = true, dossier, 0
}

// JournalHorlogeReglee : l'horloge a sauté de ecart (0 : jugée juste). Les
// lignes en attente vont au fichier de leur jour, décalées de ecart.
func JournalHorlogeReglee(ecart time.Duration) int {
	journalAttente.Lock()
	defer journalAttente.Unlock()
	if !journalAttente.actif {
		return 0
	}
	journalAttente.actif = false
	return viderAttenteJournal(journalAttente.dossier, ecart)
}

// viderAttenteJournal : journalAttente tenu.
func viderAttenteJournal(dossier string, ecart time.Duration) int {
	chemin := filepath.Join(dossier, fichierAttenteJournal)
	b, err := os.ReadFile(chemin)
	if err != nil {
		return 0
	}
	n := 0
	for _, l := range strings.Split(string(b), "\n") {
		var e ligneJournal
		if l == "" || json.Unmarshal([]byte(l), &e) != nil {
			continue
		}
		t, err := time.Parse(formatJournal, e.T)
		if err != nil {
			continue
		}
		t = t.Add(ecart)
		ecrireLigneJournal(dossier, t.Format("2006-01-02")+".jsonl", t, e.Src, e.Lvl, e.Msg)
		n++
	}
	os.Remove(chemin)
	return n
}
