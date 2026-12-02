package rigel

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

// Services des applications (type « service ») : lancés quand l'utilisateur
// les active, relancés s'ils s'arrêtent, arrêtés quand il les désactive ou
// quand l'application disparaît. Chaque ligne de sortie va au journal de
// Rigel, sous la source « app:<dossier> ».

var (
	// Interprète des services ; python3 comme les applications de Sipeed.
	InterpreteService = "python3"
)

const (
	// Relecture de la liste des applications et des services activés : 5 s,
	// le temps de réaction après un clic sur la page web.
	periodeServices = 5 * time.Second
	// Relance après un arrêt : 2 s, doublée à chaque échec jusqu'à 60 s ; un
	// service resté en marche 60 s repart de 2 s.
	relanceMin  = 2 * time.Second
	relanceMax  = 60 * time.Second
	dureeStable = 60 * time.Second
	// Arrêt : SIGTERM, puis SIGKILL 3 s plus tard.
	attenteArret = 3 * time.Second
	// 512 octets par ligne de journal : une trace Python complète reste
	// lisible, une sortie binaire ne remplit pas le journal.
	longueurLigneService = 512
)

type EtatService struct {
	Etat     string `json:"state"`              // « off », « running », « waiting », « error »
	Erreur   string `json:"error,omitempty"`    // dernière cause d'arrêt
	Relances int    `json:"restarts,omitempty"` // relances depuis l'activation
	Depuis   int64  `json:"since,omitempty"`    // démarrage, secondes Unix
}

type procService struct {
	annuler context.CancelFunc
	fini    chan struct{}
}

type Superviseur struct {
	Racine, Fichier, Journal string
	Pont                     *Pont
	mu                       sync.Mutex
	procs                    map[string]*procService
	etats                    map[string]EtatService
}

func NouveauSuperviseur(journal string, pont *Pont) *Superviseur {
	return &Superviseur{Racine: DossierApplis, Fichier: FichierServicesActifs, Journal: journal, Pont: pont,
		procs: map[string]*procService{}, etats: map[string]EtatService{}}
}

func (s *Superviseur) noterEtat(id string, e EtatService) {
	s.mu.Lock()
	s.etats[id] = e
	s.mu.Unlock()
}

// Etat : pour la page web ; « off » si le service n'est pas lancé.
func (s *Superviseur) Etat(id string) EtatService {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.etats[id]; ok {
		return e
	}
	return EtatService{Etat: "off"}
}

// Boucle : réconcilie toutes les 5 s jusqu'à l'annulation de ctx, puis
// arrête tous les services.
func (s *Superviseur) Boucle(ctx context.Context) {
	t := time.NewTicker(periodeServices)
	defer t.Stop()
	for {
		s.Reconcilier(ctx)
		select {
		case <-ctx.Done():
			s.toutArreter()
			return
		case <-t.C:
		}
	}
}

// Reconcilier : lance les services activés absents, arrête les autres.
func (s *Superviseur) Reconcilier(ctx context.Context) {
	actifs := LireServicesActifs(s.Fichier)
	voulus := map[string]Appli{}
	for _, a := range ListerApplis(s.Racine) {
		if actifs[a.Dossier] && a.A("service") {
			voulus[a.Dossier] = a
		}
	}
	s.mu.Lock()
	var arreter []*procService
	for id, p := range s.procs {
		if _, ok := voulus[id]; !ok {
			arreter = append(arreter, p)
			delete(s.procs, id)
			delete(s.etats, id)
		}
	}
	var lancer []Appli
	for id, a := range voulus {
		if _, ok := s.procs[id]; !ok {
			lancer = append(lancer, a)
		}
	}
	s.mu.Unlock()
	for _, p := range arreter {
		p.annuler()
		<-p.fini
	}
	for _, a := range lancer {
		cctx, annuler := context.WithCancel(ctx)
		p := &procService{annuler: annuler, fini: make(chan struct{})}
		s.mu.Lock()
		s.procs[a.Dossier] = p
		s.mu.Unlock()
		NoterJournal(s.Journal, "app:"+a.Dossier, "info", "service enabled")
		go func(a Appli) {
			defer close(p.fini)
			s.garder(cctx, a)
		}(a)
	}
}

func (s *Superviseur) toutArreter() {
	s.mu.Lock()
	procs := s.procs
	s.procs = map[string]*procService{}
	s.mu.Unlock()
	for _, p := range procs {
		p.annuler()
		<-p.fini
	}
}

// garder : lance, attend, relance avec un délai croissant.
func (s *Superviseur) garder(ctx context.Context, a Appli) {
	attente := relanceMin
	relances := 0
	for {
		debut := time.Now()
		s.noterEtat(a.Dossier, EtatService{Etat: "running", Relances: relances, Depuis: debut.Unix()})
		err := s.lancer(ctx, a)
		if ctx.Err() != nil {
			NoterJournal(s.Journal, "app:"+a.Dossier, "info", "service stopped")
			return
		}
		cause := "exited"
		if err != nil {
			cause = err.Error()
		}
		if time.Since(debut) >= dureeStable {
			attente = relanceMin
		}
		NoterJournal(s.Journal, "app:"+a.Dossier, "warn", "service "+cause+", restart in "+attente.String())
		s.noterEtat(a.Dossier, EtatService{Etat: "waiting", Erreur: cause, Relances: relances})
		select {
		case <-ctx.Done():
			return
		case <-time.After(attente):
		}
		relances++
		if attente *= 2; attente > relanceMax {
			attente = relanceMax
		}
	}
}

// lancer : un passage du service, jusqu'à sa fin ou l'annulation.
func (s *Superviseur) lancer(ctx context.Context, a Appli) error {
	env, err := EnvAppli(a)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, InterpreteService, filepath.Join(a.Chemin, a.Manif.Rigel.Service))
	cmd.Dir = a.Chemin
	cmd.Env = append(EnvBaseAppli(a, s.Pont), env...)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = attenteArret
	sortie, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	s.copierJournal(a.Dossier, sortie)
	return cmd.Wait()
}

func (s *Superviseur) copierJournal(id string, r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 64*1024)
	for sc.Scan() {
		l := imprimable(sc.Text())
		if len(l) > longueurLigneService {
			l = l[:longueurLigneService]
		}
		if l != "" {
			NoterJournal(s.Journal, "app:"+id, "info", l)
		}
	}
}

// EnvBaseAppli : ce que reçoit chaque processus d'application lancé par
// Rigel (service ou outil) : PATH, appbase de Sipeed dans PYTHONPATH, et le
// pont avec le jeton de l'application.
func EnvBaseAppli(a Appli, p *Pont) []string {
	env := []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
		"HOME=/root",
		"LANG=C.UTF-8",
		"PYTHONUNBUFFERED=1",
		"PYTHONPATH=" + filepath.Dir(a.Chemin),
		"RIGEL_APP_ID=" + a.Dossier,
		"RIGEL_APP_DIR=" + a.Chemin,
		"NANOKVM_APP_DIR=" + a.Chemin,
	}
	if p != nil {
		env = append(env, "RIGEL_PONT="+p.Chemin, "RIGEL_JETON="+p.Jeton(a.Dossier))
	}
	if tz := os.Getenv("TZ"); tz != "" {
		env = append(env, "TZ="+tz)
	}
	return env
}
