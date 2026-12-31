package rigel

// Diagnostic, état et sauvegarde du boîtier, passés des apps au firmware
// (04/12) : les apps « Diagnostic », « Device Status » et « Settings
// Backup » faisaient double emploi avec le serveur. Ici, en Go, sans Python
// lancé à chaque appel. Le diagnostic dit aussi si le boîtier voit une puce
// Bluetooth (mesure M12 : le noyau 4.19 de Sipeed l'expose-t-il ?).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var (
	RacineSys       = "" // préfixe des chemins /proc et /sys (tests)
	DossierLT7911   = "/proc/lt7911_info"
	DossierUDC      = "/sys/class/udc"
	DossierBT       = "/sys/class/bluetooth"
	DossierRfkill   = "/sys/class/rfkill"
	FichierRoute    = "/proc/net/route"
	HoteInternet    = "github.com:443"
	MinStockageGo   = 0.2 // Go libres : en dessous, une mise à jour (53 Mo de paquet, plus son dépaquetage) risque de ne pas tenir
	delaiDiagnostic = 3 * time.Second
	// Copie modifiable de FichierModeFuseau (constante de fuseau.go), pour les tests.
	cheminFuseau = FichierModeFuseau
)

type Verification struct {
	Nom    string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

func lireSys(chemin string) (string, error) {
	b, err := os.ReadFile(RacineSys + chemin)
	return strings.TrimSpace(string(b)), err
}

// passerelle : route par défaut de /proc/net/route (passerelle en hexadécimal
// petit-boutiste).
func passerelle() string {
	t, err := lireSys(FichierRoute)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(t, "\n")[1:] {
		c := strings.Fields(l)
		if len(c) > 2 && c[1] == "00000000" && c[2] != "00000000" {
			g, err := strconv.ParseUint(c[2], 16, 32)
			if err != nil {
				continue
			}
			return fmt.Sprintf("%d.%d.%d.%d", g&0xff, g>>8&0xff, g>>16&0xff, g>>24&0xff)
		}
	}
	return ""
}

func essaiTCP(ctx context.Context, adresse string) (time.Duration, error) {
	d := net.Dialer{Timeout: delaiDiagnostic}
	debut := time.Now()
	c, err := d.DialContext(ctx, "tcp", adresse)
	if err != nil {
		return 0, err
	}
	c.Close()
	return time.Since(debut), nil
}

func verifReseau() Verification {
	c, err := net.Dial("udp", "1.1.1.1:53")
	if err != nil {
		return Verification{"Network", false, "no route: " + err.Error()}
	}
	defer c.Close()
	return Verification{"Network", true, c.LocalAddr().(*net.UDPAddr).IP.String()}
}

func verifRouteur(ctx context.Context) Verification {
	g := passerelle()
	if g == "" {
		return Verification{"Router", false, "no default gateway"}
	}
	// Port 53 ou 80 de la box ; un refus prouve aussi qu'elle répond.
	for _, port := range []string{"53", "80"} {
		if _, err := essaiTCP(ctx, net.JoinHostPort(g, port)); err == nil || errors.Is(err, syscall.ECONNREFUSED) {
			return Verification{"Router", true, g}
		}
	}
	return Verification{"Router", false, g + " does not answer"}
}

func verifDNS(ctx context.Context) Verification {
	cctx, annuler := context.WithTimeout(ctx, delaiDiagnostic)
	defer annuler()
	debut := time.Now()
	hote, _, _ := net.SplitHostPort(HoteInternet)
	if _, err := net.DefaultResolver.LookupHost(cctx, hote); err != nil {
		return Verification{"DNS", false, err.Error()}
	}
	return Verification{"DNS", true, fmt.Sprintf("%d ms", time.Since(debut).Milliseconds())}
}

func verifInternet(ctx context.Context) Verification {
	d, err := essaiTCP(ctx, HoteInternet)
	if err != nil {
		return Verification{"Internet", false, err.Error()}
	}
	return Verification{"Internet", true, fmt.Sprintf("%d ms", d.Milliseconds())}
}

func verifVideo() Verification {
	statut, err := lireSys(DossierLT7911 + "/status")
	if err != nil {
		return Verification{"Video input", false, "cannot read the HDMI chip"}
	}
	n := func(nom string) int {
		v, _ := lireSys(DossierLT7911 + "/" + nom)
		i, _ := strconv.Atoi(v)
		return i
	}
	l, h, f := n("width"), n("height"), n("fps")
	if l > 0 && h > 0 && statut != "disappear" {
		return Verification{"Video input", true, fmt.Sprintf("%dx%d %d fps", l, h, f)}
	}
	return Verification{"Video input", false, "no signal (" + statut + ")"}
}

func verifUSB() Verification {
	l, _ := os.ReadDir(RacineSys + DossierUDC)
	for _, e := range l {
		etat, err := lireSys(DossierUDC + "/" + e.Name() + "/state")
		if err == nil {
			return Verification{"USB link", etat == "configured", etat}
		}
	}
	return Verification{"USB link", false, "no USB device controller"}
}

// verifOrdinateur : dernière sonde de l'ordinateur branché (FichierHote,
// « ip, DHCP, Bonjour, modèle, nom, système »).
func verifOrdinateur() Verification {
	b, _ := os.ReadFile(FichierHote)
	c := strings.Split(strings.TrimRight(string(b), "\n"), "\t")
	for len(c) < 6 {
		c = append(c, "")
	}
	if c[0] == "" {
		if _, err := os.Stat(FichierIfnameNCM); err != nil {
			return Verification{"Computer", false, "USB network is off: Settings, USB, virtual network card"}
		}
		return Verification{"Computer", false, "none on the USB network"}
	}
	nom := c[4]
	if nom == "" {
		nom = c[0]
	}
	if c[5] != "" {
		nom += " (" + c[5] + ")"
	}
	return Verification{"Computer", true, nom}
}

func verifStockage() Verification {
	var s syscall.Statfs_t
	if err := syscall.Statfs("/", &s); err != nil {
		return Verification{"Storage", false, err.Error()}
	}
	libre := float64(s.Bavail) * float64(s.Bsize) / 1e9
	return Verification{"Storage", libre >= MinStockageGo, fmt.Sprintf("%.1f GB free", libre)}
}

func verifLecteurTexte() Verification {
	if LecteurDefaut.Disponible() {
		return Verification{"Text reader (NPU)", true, LecteurDefaut.Binaire}
	}
	return Verification{"Text reader (NPU)", false, "not installed"}
}

// verifBluetooth : contrôleur vu par le noyau (/sys/class/bluetooth/hciN) ou
// au moins un interrupteur radio Bluetooth (/sys/class/rfkill/*/type).
func verifBluetooth() Verification {
	if l, err := os.ReadDir(RacineSys + DossierBT); err == nil {
		for _, e := range l {
			if strings.HasPrefix(e.Name(), "hci") {
				return Verification{"Bluetooth", true, e.Name()}
			}
		}
	}
	l, _ := os.ReadDir(RacineSys + DossierRfkill)
	for _, e := range l {
		t, _ := lireSys(DossierRfkill + "/" + e.Name() + "/type")
		if t == "bluetooth" {
			bloque, _ := lireSys(DossierRfkill + "/" + e.Name() + "/soft")
			return Verification{"Bluetooth", false, "radio present but no controller (rfkill soft=" + bloque + ")"}
		}
	}
	return Verification{"Bluetooth", false, "no Bluetooth controller seen by the kernel"}
}

// Diagnostic : chaque vérification indépendante, réseau en parallèle (3 s
// au plus chacune).
func Diagnostic(ctx context.Context) []Verification {
	reseau := make([]Verification, 3)
	fini := make(chan struct{}, 3)
	for i, f := range []func(context.Context) Verification{verifRouteur, verifDNS, verifInternet} {
		go func(i int, f func(context.Context) Verification) {
			reseau[i] = f(ctx)
			fini <- struct{}{}
		}(i, f)
	}
	out := []Verification{verifReseau()}
	for range reseau {
		<-fini
	}
	out = append(out, reseau...)
	out = append(out, verifVideo(), verifUSB(), verifOrdinateur(), verifStockage(), verifLecteurTexte(), verifBluetooth())
	for _, v := range out {
		if !v.OK {
			DefaultActivite.Noter("diagnostic", "info", v.Nom+": "+v.Detail)
		}
	}
	return out
}

// EtatBoitier : mêmes mesures que la ligne « etat » du journal, en champs.
func EtatBoitier() map[string]any {
	e := map[string]any{}
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			v, _ := strconv.ParseFloat(f[0], 64)
			e["uptime_s"] = int64(v)
		}
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		if f := strings.Fields(string(b)); len(f) > 0 {
			v, _ := strconv.ParseFloat(f[0], 64)
			e["load"] = v
		}
	}
	if total, dispo := lireMemoire(); total > 0 {
		e["ram_total_mb"] = total / 1024
		e["ram_used_pct"] = 100 - 100*dispo/total
	}
	if b, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		if v, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil {
			e["temp_c"] = float64(v) / 1000
		}
	}
	var s syscall.Statfs_t
	if syscall.Statfs("/", &s) == nil {
		e["disk_free_gb"] = float64(s.Bavail) * float64(s.Bsize) / 1e9
		e["disk_total_gb"] = float64(s.Blocks) * float64(s.Bsize) / 1e9
	}
	return e
}

// --- Sauvegarde ---

// Version 2 (04/12) : macros, scénarios, guetteurs, tâches, confiance de
// l'IA en plus des réglages de l'écran, du fuseau, des services et de
// l'utilisateur du Mac (version 1 de l'app). Jamais de mot de passe, de
// jeton, de clé ni de certificat.
// Version 3 (11/12) : boutons de la barre d'outils et nombre de lecteurs
// en plus (les images elles mêmes restent dans /data, pas dans ce fichier).
// 4 (25/12) : le réseau USB. Emm avait réinitialisé son boîtier le 22/12 ;
// sa sauvegarde ne gardait pas ce réglage, l'écran n'a plus jamais montré
// « MacBook Pro » (dernier nom vu le 19/12 à 15:41).
// 5: the device settings set by hand after a reflash, see boitier_reglages.go.
const versionSauvegarde = 5

// tailleMaxSauvegarde is the largest settings file a restore reads.
const tailleMaxSauvegarde = 1 << 20

// Le réseau USB (fonction ncm du gadget), drapeau de Sipeed lu par usbdev.sh.
func fichierReseauUSB() string { return filepath.Join(DossierBoot, "usb.ncm") }

var (
	clesEcran = map[string]*regexp.Regexp{
		"langue": regexp.MustCompile(`^[a-z]{2}(_[a-z]{2})?$`), "luminosite": regexp.MustCompile(`^\d{1,3}$`),
		"veille": regexp.MustCompile(`^\d{1,5}$`), "orientation": regexp.MustCompile(`^[0-3]$`),
		"theme": regexp.MustCompile(`^[0-3]$`), "economiseur": regexp.MustCompile(`^\d{1,2}$`),
		"publique": regexp.MustCompile(`^[01]$`),
	}
	reService = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,127}$`)
	reUserMac = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

type Sauvegarde struct {
	Version   int               `json:"rigel_settings"`
	Faite     int64             `json:"saved"`
	Ecran     map[string]string `json:"screen"`
	Fuseau    string            `json:"timezone_mode,omitempty"`
	Services  []string          `json:"services"`
	UserMac   string            `json:"mac_user,omitempty"`
	Confiance string            `json:"ai_trust,omitempty"`
	Macros    []Macro           `json:"macros"`
	Scenarios []Scenario        `json:"scenarios"`
	Guetteurs []Guetteur        `json:"watchers"`
	Taches    []Tache           `json:"tasks"`
	Barre     []string          `json:"toolbar,omitempty"`
	Lecteurs  int               `json:"extra_drives,omitempty"`
	ReseauUSB bool              `json:"usb_network,omitempty"`
	ReglagesBoitier
}

func lireCleValeur(chemin string) map[string]string {
	out := map[string]string{}
	b, err := os.ReadFile(chemin)
	if err != nil {
		return out
	}
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(l, "=")
		if ok && k != "" {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

func Exporter() Sauvegarde {
	s := Sauvegarde{Version: versionSauvegarde, Faite: time.Now().Unix(), Ecran: map[string]string{}, Services: []string{}}
	for k, v := range lireCleValeur(FichierReglagesEcran) {
		if re := clesEcran[k]; re != nil && re.MatchString(v) {
			s.Ecran[k] = v
		}
	}
	if b, err := os.ReadFile(cheminFuseau); err == nil {
		if m := strings.TrimSpace(string(b)); m == "auto" || m == "manual" {
			s.Fuseau = m
		}
	}
	var services []string
	if b, err := os.ReadFile(FichierServicesActifs); err == nil && json.Unmarshal(b, &services) == nil {
		for _, x := range services {
			if reService.MatchString(x) {
				s.Services = append(s.Services, x)
			}
		}
	}
	var mac struct {
		User string `json:"user"`
	}
	if b, err := os.ReadFile(FichierConfigMac); err == nil && json.Unmarshal(b, &mac) == nil && reUserMac.MatchString(mac.User) {
		s.UserMac = mac.User
	}
	s.Confiance = LireConfiance()
	s.Macros = lireListe[Macro](FichierMacros)
	s.Scenarios = lireListe[Scenario](FichierScenarios)
	s.Guetteurs = lireListe[Guetteur](FichierGuetteurs)
	s.Taches = LireTaches()
	s.Barre = (&Barre{}).Lire().Epingles
	if n, err := strconv.Atoi(lireFichierTexte(filepath.Join(DossierBoot, "rigel.luns"))); err == nil && n > 0 && n <= MaxLecteurs {
		s.Lecteurs = n
	}
	_, err := os.Stat(fichierReseauUSB())
	s.ReseauUSB = err == nil
	s.ReglagesBoitier = lireReglagesBoitier(s.Fuseau == "manual")
	return s
}

// valider checks every part of a file, so that a refused file writes nothing.
func (s *Sauvegarde) valider() error {
	if s.Version < 1 || s.Version > versionSauvegarde {
		return fmt.Errorf("not a Rigel settings file (version 1 to %d expected)", versionSauvegarde)
	}
	if s.Lecteurs < 0 || s.Lecteurs > MaxLecteurs {
		return errors.New("number of extra drives not accepted")
	}
	for k, v := range s.Ecran {
		if re := clesEcran[k]; re == nil || !re.MatchString(v) {
			return fmt.Errorf("screen setting %q not accepted", k)
		}
	}
	if s.Fuseau != "" && s.Fuseau != "auto" && s.Fuseau != "manual" {
		return errors.New("time zone mode must be auto or manual")
	}
	for _, x := range s.Services {
		if !reService.MatchString(x) {
			return fmt.Errorf("service id %q not accepted", x)
		}
	}
	if s.UserMac != "" && !reUserMac.MatchString(s.UserMac) {
		return errors.New("Mac user not accepted")
	}
	if s.Confiance != "" && s.Confiance != "lecture" && s.Confiance != "approuve" && s.Confiance != "autonome" {
		return errors.New("AI trust level not accepted")
	}
	if err := ValiderMacros(s.Macros); err != nil {
		return err
	}
	if err := ValiderScenarios(s.Scenarios); err != nil {
		return err
	}
	if err := ValiderGuetteurs(s.Guetteurs); err != nil {
		return err
	}
	for i := range s.Taches {
		if err := ValiderTache(&s.Taches[i]); err != nil {
			return fmt.Errorf("task %s: %w", s.Taches[i].Nom, err)
		}
	}
	if s.Version >= 5 {
		return s.ReglagesBoitier.valider()
	}
	return nil
}

// Restaurer : chaque partie vérifiée avant d'écrire quoi que ce soit ; la
// clé SSH du Mac et son empreinte ne sont pas touchées (seul l'utilisateur
// change). Rend la liste de ce qui a été restauré.
func Restaurer(s Sauvegarde) ([]string, error) {
	if err := s.valider(); err != nil {
		return nil, err
	}
	var faits []string
	if len(s.Ecran) > 0 {
		actuel := lireCleValeur(FichierReglagesEcran)
		for k, v := range s.Ecran {
			actuel[k] = v
		}
		var b strings.Builder
		for _, k := range triCles(actuel) {
			fmt.Fprintf(&b, "%s=%s\n", k, actuel[k])
		}
		if err := ecrireFichierDossier(FichierReglagesEcran, []byte(b.String())); err != nil {
			return faits, err
		}
		faits = append(faits, "screen")
	}
	if s.Fuseau != "" {
		if err := ecrireFichierDossier(cheminFuseau, []byte(s.Fuseau+"\n")); err != nil {
			return faits, err
		}
		faits = append(faits, "timezone")
	}
	if s.Services != nil {
		b, _ := json.Marshal(s.Services)
		if err := ecrireFichierDossier(FichierServicesActifs, b); err != nil {
			return faits, err
		}
		faits = append(faits, "services")
	}
	if s.UserMac != "" {
		m := map[string]any{}
		if b, err := os.ReadFile(FichierConfigMac); err == nil {
			_ = json.Unmarshal(b, &m)
		}
		m["user"] = s.UserMac
		b, _ := json.MarshalIndent(m, "", " ")
		if err := ecrireFichierDossier(FichierConfigMac, b); err != nil {
			return faits, err
		}
		faits = append(faits, "mac_user")
	}
	if s.Confiance != "" {
		if err := ecrireFichierDossier(FichierConfiance, []byte(s.Confiance+"\n")); err != nil {
			return faits, err
		}
		faits = append(faits, "ai_trust")
	}
	if s.Version >= 2 {
		for _, p := range []struct {
			nom string
			f   func() error
		}{
			{"macros", func() error { return ecrireListe(FichierMacros, s.Macros) }},
			{"scenarios", func() error { return ecrireListe(FichierScenarios, s.Scenarios) }},
			{"watchers", func() error { return ecrireListe(FichierGuetteurs, s.Guetteurs) }},
			{"tasks", func() error { return EcrireTaches(s.Taches) }},
		} {
			if err := p.f(); err != nil {
				return faits, err
			}
			faits = append(faits, p.nom)
		}
	}
	if s.Version >= 3 {
		if s.Barre != nil {
			if err := (&Barre{}).Ecrire(ReglageBarre{Epingles: s.Barre}); err != nil {
				return faits, err
			}
			faits = append(faits, "toolbar")
		}
		// Le nombre seulement : il prend effet au prochain démarrage de l'USB
		// (comme le réglage de la page), sans relancer l'USB ici.
		if err := ecrireOuEffacer(filepath.Join(DossierBoot, "rigel.luns"), s.Lecteurs > 0, strconv.Itoa(s.Lecteurs)); err != nil {
			return faits, err
		}
		faits = append(faits, "extra_drives")
	}
	if s.Version >= 4 {
		// Comme les lecteurs : pris en compte au prochain démarrage de l'USB.
		if err := ecrireOuEffacer(fichierReseauUSB(), s.ReseauUSB, ""); err != nil {
			return faits, err
		}
		// Le choix restauré compte comme un choix : usbdev.sh ne remet plus
		// la carte réseau par défaut (usb.ncm.choisi, 26/12).
		if err := ecrireOuEffacer(fichierReseauUSB()+".choisi", true, ""); err != nil {
			return faits, err
		}
		faits = append(faits, "usb_network")
	}
	if s.Version >= 5 {
		reglages, err := s.ReglagesBoitier.restaurer(s.Fuseau == "manual")
		faits = append(faits, reglages...)
		if err != nil {
			return faits, err
		}
	}
	DefaultActivite.Noter("sauvegarde", "info", "settings restored: "+strings.Join(faits, ", "))
	return faits, nil
}

func triCles(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	trierChaines(out)
	return out
}

func ecrireFichierDossier(chemin string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return err
	}
	return ecrireAtomique(chemin, b)
}

// lireSauvegarde decodes a settings file and the confirmation sent with it.
// From version 5 on, anything unknown refuses the file.
func lireSauvegarde(r io.Reader) (Sauvegarde, string, error) {
	type demande struct {
		Sauvegarde
		Challenge string `json:"challenge"`
	}
	b, err := io.ReadAll(r)
	if err != nil {
		return Sauvegarde{}, "", errors.New("invalid settings file")
	}
	var d demande
	if err := json.Unmarshal(b, &d); err != nil {
		return Sauvegarde{}, "", errors.New("invalid settings file")
	}
	if d.Version >= 5 {
		d = demande{}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&d); err != nil {
			return Sauvegarde{}, "", fmt.Errorf("invalid settings file: %w", err)
		}
	}
	return d.Sauvegarde, d.Challenge, nil
}

// RoutesBoitier : diagnostic, état, sauvegarde. autoriser checks the password
// or two-factor confirmation of a restore; without it every restore is refused.
func RoutesBoitier(api gin.IRoutes, autoriser func(c *gin.Context, challenge string) error) {
	api.GET("/diagnostic", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, Diagnostic(c.Request.Context()))
	})
	api.GET("/status", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, EtatBoitier())
	})
	api.GET("/backup", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, Exporter())
	})
	api.POST("/backup", func(c *gin.Context) {
		var rsp proto.Response
		refuser := func(code int, err error) {
			NoterJournal(DefaultDir, "reglages", "warn", "settings restore refused: "+err.Error())
			rsp.ErrRsp(c, code, err.Error())
		}
		s, challenge, err := lireSauvegarde(http.MaxBytesReader(c.Writer, c.Request.Body, tailleMaxSauvegarde))
		if err == nil {
			err = s.valider()
		}
		if err != nil {
			refuser(-1, err)
			return
		}
		// Only a file that would be accepted uses up the confirmation.
		if autoriser == nil || autoriser(c, challenge) != nil {
			refuser(-3, errors.New("sensitive action verification required"))
			return
		}
		faits, err := Restaurer(s)
		if err != nil {
			refuser(-1, err)
			return
		}
		// 18/12 : la restauration ne laissait aucune trace au journal.
		NoterJournal(DefaultDir, "reglages", "info", "settings restored from a file: "+strings.Join(faits, ", "))
		rsp.OkRspWithData(c, gin.H{"restored": faits})
	})
}
