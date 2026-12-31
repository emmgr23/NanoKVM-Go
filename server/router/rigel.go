package router

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"NanoKVM-Server/common"
	"NanoKVM-Server/middleware"
	"NanoKVM-Server/proto"
	"NanoKVM-Server/service/ai"
	"NanoKVM-Server/service/application"
	"NanoKVM-Server/service/auth"
	"NanoKVM-Server/service/disposition"
	"NanoKVM-Server/service/extensions/netbird"
	"NanoKVM-Server/service/extensions/tailscale"
	"NanoKVM-Server/service/hid"
	"NanoKVM-Server/service/inputrouter"
	"NanoKVM-Server/service/rigel"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// rigelRouter sert le journal de Rigel (interface tactile de ce firmware) à
// l'interface web et à l'app iOS. Même jeton que le reste de l'API :
// Authorization: Bearer ou le cookie nano-kvm-token.
func rigelRouter(r *gin.Engine) {
	service := rigel.NewService()
	// Adresse Tailscale du boîtier (première IPv4 et nom), vide hors réseau.
	service.Tailscale = func() (string, string) {
		st, err := tailscale.NewLocalClient().Status()
		if err != nil || st == nil || st.BackendState != "Running" {
			return "", ""
		}
		for _, ip := range st.Self.TailscaleIPs {
			if !strings.Contains(ip, ":") {
				return ip, st.Self.HostName
			}
		}
		return "", ""
	}
	// NetBird, next to Tailscale: an address for the app and a line for the screen.
	nb := netbird.DefaultService()
	service.NetBird = func() (string, string) {
		state, ip, name := nb.RemoteAccess(context.Background())
		if state != "Running" {
			return "", ""
		}
		return ip, name
	}

	api := r.Group("/api/rigel").Use(middleware.CheckToken())

	api.GET("/journal/days", service.Days)     // jours qui ont un journal, du plus récent
	api.GET("/journal", service.Journal)       // un jour à partir d'un décalage
	api.GET("/journal/system", service.System) // services de Sipeed (journald)
	// Activité continue (03/12) : requêtes, entrées, état toutes les 6 s.
	api.GET("/activity", rigel.DefaultActivite.HandlerActivite)

	api.GET("/timezone", service.TimezoneMode)     // {mode: auto|manual, zone}
	api.POST("/timezone", service.SetTimezoneMode) // {mode: auto|manual}

	api.POST("/device", service.Appareil)                // {id} : signal de présence de KVM Remote
	api.POST("/devices/register", service.Associer)      // {name, type} -> {id, key}
	api.GET("/host", service.HoteAPI)                    // ordinateur branché en USB (sonde)
	api.GET("/devices", service.Appareils)               // fiches des appareils associés
	api.POST("/devices/forget", service.OublierAppareil) // {id}

	// Autorité du boîtier, à installer une fois sur le Mac pour ne plus voir
	// l'avertissement du navigateur : {pem, sha256, name}. Demande d'être
	// connecté : l'empreinte affichée permet de vérifier le fichier reçu.
	api.GET("/certificate", func(c *gin.Context) {
		var rsp proto.Response
		pemAC, empreinte, err := rigel.CertificatsParDefaut().AutoritePEM()
		if err != nil {
			rsp.ErrRsp(c, -1, "no certificate authority")
			return
		}
		// Nom affiché dans le trousseau du Mac (sujet de l'AC) et nom du
		// fichier téléchargé, sans espace.
		sujet := "KVM Rigel"
		if bloc, _ := pem.Decode(pemAC); bloc != nil {
			if ac, err := x509.ParseCertificate(bloc.Bytes); err == nil {
				sujet = ac.Subject.CommonName
			}
		}
		rsp.OkRspWithData(c, gin.H{
			"pem": string(pemAC), "sha256": empreinte, "name": sujet,
			"file": strings.ReplaceAll(sujet, " ", "-") + ".crt",
		})
	})

	// The owner's own certificate, for names Rigel's may not certify.
	rigel.RoutesCertificatPropre(api, rigel.CertificatPropreParDefaut, confirmerCertificat)

	// Oublier un appareil invalide aussi les jetons en cours (clé des jetons
	// changée) : le sien ne doit pas rester valable jusqu'à 31 jours. Les
	// autres appareils associés en reprennent un tout seul avec leur clé ; les
	// navigateurs redemandent le mot de passe.
	service.ApresOubli = func(id string) {
		if err := auth.InvalidateAllSessions(); err != nil {
			log.Errorf("forget device %s: cannot invalidate sessions: %v", id, err)
		}
		log.Infof("forgot paired device %s", id)
		rigel.NoterJournal(rigel.DefaultDir, "appareils", "info", "forgot paired device "+id)
	}
	service.Registre.Rafraichir()
	go service.Registre.Surveiller(context.Background(), service.ApresOubli)
	// Mises à jour pour l'écran : dernière release du fork, installation à la
	// demande de l'écran par le même chemin que le bouton de la page web.
	appli := application.NewService(tailscale.DefaultService())
	veille := &rigel.VeilleMaj{
		Courante:    func() string { return rigel.VersionAComparer(application.CurrentVersion()) },
		Derniere:    application.DerniereVersion,
		Automatique: application.AutoCheckEnabled,
		AucuneRelease: func(err error) bool {
			return errors.Is(err, application.ErrNoRelease)
		},
		Installer: func() error {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/application/update", nil)
			appli.Update(c)
			var rep struct {
				Code int    `json:"code"`
				Msg  string `json:"msg"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
				return err
			}
			if rep.Code != 0 {
				return fmt.Errorf("update refused: %d %s", rep.Code, rep.Msg)
			}
			return nil
		},
	}
	veille.Noter = func(niveau, message string) { rigel.NoterJournal(rigel.DefaultDir, "maj", niveau, message) }
	application.ApresVerification = veille.VerifierBientot
	go veille.Lancer(context.Background())
	// Tailscale pour l'écran (page Distance) : état, adresse et nom écrits
	// toutes les 10 s dans /run/rigel/tailscale.
	go rigel.EcrireTailscale(context.Background(), func() (string, string, string) {
		st, err := tailscale.NewLocalClient().Status()
		if err != nil || st == nil {
			return "", "", ""
		}
		ip := ""
		for _, a := range st.Self.TailscaleIPs {
			if !strings.Contains(a, ":") {
				ip = a
				break
			}
		}
		return st.BackendState, ip, st.Self.HostName
	})
	go rigel.EcrireReseau(context.Background(), rigel.FichierNetBird, func() (string, string, string) {
		return nb.RemoteAccess(context.Background())
	})
	// Fuseau horaire automatique : tourne tant que le serveur tourne.
	go service.Fuseau.Lancer(context.Background())

	// Sonde de l'ordinateur branché sur le lien USB (02/12, mesure) : ce
	// qu'il dit de lui (bail DHCP, Bonjour) va dans le journal, source « hote ».
	go rigel.SurveillerHote(context.Background(), rigel.DefaultDir)

	// Applications Rigel (B7) : pont des applications, lien SSH vers le Mac,
	// services en arrière-plan, outils IA, pages web.
	applis := rigel.DemarrerApplis(context.Background(), rigel.DefaultDir)
	branchePontApplis(applis.Pont)
	api.GET("/apps", applis.Liste)
	api.POST("/apps/service", applis.ActiverService) // {id, enabled}
	api.POST("/apps/call", applis.Appeler)           // {id, tool, arguments}
	api.GET("/mac", applis.EtatMac)                  // clé du boîtier, utilisateur, empreinte
	api.POST("/mac", applis.RegleMac)                // {user}
	api.POST("/mac/test", applis.TesterMac)
	api.POST("/mac/forget-host", applis.OublierMac)
	// Disposition du clavier de l'ordinateur (A15) et ligne de test tapée
	// sur l'ordinateur, à comparer avec celle de la page.
	api.GET("/keyboard-layout", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, gin.H{"layout": disposition.Courante(), "layouts": disposition.Noms, "test": ligneTestClavier})
	})
	api.POST("/keyboard-layout", func(c *gin.Context) {
		var rsp proto.Response
		var req struct {
			Layout string `json:"layout"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || !disposition.Choisir(req.Layout) {
			rsp.ErrRsp(c, -1, "unknown layout")
			return
		}
		rigel.NoterJournal(rigel.DefaultDir, "clavier", "info", "keyboard layout "+req.Layout)
		rsp.OkRsp(c)
	})
	api.POST("/keyboard-layout/test", func(c *gin.Context) {
		var rsp proto.Response
		if applis.Pont.Taper == nil {
			rsp.ErrRsp(c, -1, "keyboard not available")
			return
		}
		fin, err := rigel.PrendreFrappe()
		if err != nil {
			rigel.NoterJournal(rigel.DefaultDir, "clavier", "warn", "keyboard test refused: "+err.Error())
			rsp.ErrRsp(c, -3, err.Error())
			return
		}
		defer fin()
		rigel.NoterJournal(rigel.DefaultDir, "clavier", "info", "keyboard test line typed on the Mac")
		if err := applis.Pont.Taper(ligneTestClavier); err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRsp(c)
	})
	r.Group("/rigel-apps").Use(middleware.CheckToken()).GET("/:id/*chemin", applis.Web)
	api.GET("/screen", applis.Ecran)
	api.POST("/screen", applis.RegleEcran)   // réglages de l'écran (W1)
	api.POST("/screen/pin", applis.ReglePin) // {pin} ; vide : retiré (Q8)
	api.POST("/screen/sipeed", applis.BasculeSipeed)
	api.GET("/tasks", applis.Taches)
	api.POST("/tasks", applis.RegleTaches) // {tasks} (V5)
	api.POST("/tasks/run", applis.LancerTache)
	api.POST("/wake", applis.Reveil)                // Q9
	api.GET("/mac/clipboard", applis.PressePapiers) // C5
	api.POST("/mac/clipboard", applis.ReglePressePapiers)
	api.GET("/mac/ui", applis.InterfaceMac)         // C3
	api.GET("/mac/files", applis.FichiersMac)       // C6 : ?path=, Bureau par défaut
	api.POST("/mac/upload", applis.EnvoiMac)        // fichier « file », dossier « path »
	api.GET("/mac/download", applis.TelechargerMac) // ?path=
	api.GET("/alerts", applis.Pont.Alertes.Liste)
	api.POST("/alerts/read", applis.Pont.Alertes.Lues) // {id?} ; sans id : toutes
	api.GET("/away", applis.Absence)
	api.POST("/away", applis.RegleAbsence) // {away}
	api.GET("/captures", applis.Captures)
	api.GET("/captures/:nom", applis.Capture)
	// Texte de l'écran (F1), macros, scénarios, guetteurs (F2, A1, A2), suivi
	// des versions de Sipeed (04/12).
	api.POST("/screen-text", applis.Pont.HandlerTexteEcran) // {x, y, w, h} en fractions
	rigel.RoutesBoitier(api, confirmerRestauration)         // diagnostic, état, sauvegarde (ex apps)
	go rigel.CertificatPropreParDefaut.SurveillerEcheance(context.Background(), applis.Pont.Alertes)
	automates := rigel.NouveauxAutomates(applis.Pont, applis.Pont.Alertes)
	automates.Routes(api)
	go automates.Boucle(context.Background())
	amont := rigel.NouvelAmont(applis.Pont.Alertes)
	amont.Automatique = application.AutoCheckEnabled
	api.GET("/upstream", amont.Handler)
	go amont.Boucle(context.Background())
	// Bloc 075 (04/12) : Bluetooth HID, lecteurs supplémentaires, mises à
	// jour à l'essai, rapports de test, flotte de KVM.
	noterBloc := func(source string) func(string) {
		// Aussi dans le Live (08/12) : le journal copié par Emm pendant le
		// test Bluetooth n'avait aucune ligne « bluetooth », même défaut que
		// la sonde de l'ordinateur le 03/12.
		return func(m string) {
			rigel.NoterJournal(rigel.DefaultDir, source, "info", m)
			rigel.DefaultActivite.Noter(source, "info", m)
		}
	}
	// Barre d'outils (08/12) : boutons épinglés, gardés sur le KVM.
	(&rigel.Barre{}).Routes(api)
	// Copie du firmware à télécharger (11/12), voir firmware.go.
	rigel.RoutesFirmware(api)
	// Intégrité du stockage et état d'Orion (17/12), voir integrite.go.
	integrite := rigel.NouvelleIntegrite(applis.Pont.Alertes, func(niveau, m string) {
		// Activite.Noter écrit déjà au journal les warn et error : l'appeler
		// avec NoterJournal doublait chaque ligne (vu le 17/12, 22 lignes
		// pour 11). Les info vont aux deux.
		if niveau == "info" {
			rigel.NoterJournal(rigel.DefaultDir, "integrite", niveau, m)
		}
		rigel.DefaultActivite.Noter("integrite", niveau, m)
	})
	integrite.Routes(api)
	go integrite.Boucle(context.Background())
	// Base Orion posée par Rigel (O13, 17/12), voir orion.go.
	orion := &rigel.Orion{Alertes: applis.Pont.Alertes, Noter: func(niveau, m string) {
		if niveau == "info" {
			rigel.NoterJournal(rigel.DefaultDir, "orion", niveau, m)
		}
		rigel.DefaultActivite.Noter("orion", niveau, m)
	}}
	orion.Routes(api)
	rigel.RoutesDiag(api)
	api.GET("/orion/crash-log", func(c *gin.Context) {
		c.Header("Content-Disposition", `inline; filename="orion-crash-log.txt"`)
		c.String(200, rigel.TexteCrashLog())
	})
	go orion.Boucle(context.Background())
	// Traces de démarrage gardées sur le boîtier (11/12), en texte, à
	// ouvrir ou télécharger depuis le navigateur.
	api.GET("/boot-traces", func(c *gin.Context) {
		c.Header("Content-Disposition", `inline; filename="rigel-boot-traces.txt"`)
		c.String(200, rigel.TexteDemarrages())
	})
	bt := rigel.NouveauBluetooth(noterBloc("bluetooth"))
	bt.Routes(api)
	hid.RigelRediriger(bt)
	go bt.Demarrer()
	lecteurs := &rigel.Lecteurs{RedemarrerUSB: redemarrerUSB}
	lecteurs.Routes(api)
	automates.Lecteurs = lecteurs
	api.GET("/update-trial", rigel.HandlerEssai)
	go rigel.ConfirmerVersion(context.Background(), noterBloc("maj"))
	rapports := rigel.NouveauxRapports(applis.Pont.Capture)
	rapports.Routes(api)
	flotte := rigel.NouvelleFlotte(applis.Pont)
	flotte.Version = application.CurrentVersion
	flotte.Ordi = rigel.NomOrdinateur
	flotte.Signal = func() string {
		e := common.GetScreen()
		if e.Width == 0 {
			return ""
		}
		return fmt.Sprintf("%dx%d", e.Width, e.Height)
	}
	flotte.JouerMacro = automates.JouerMacroID
	flotte.Routes(api)
	// Requêtes des autres KVM : signées par la clé de flotte, sans jeton.
	r.Any("/api/rigel-fleet/*chemin", gin.WrapH(flotte))
	automates.Flotte = flotte
	brancherWebcam(api)
	// API v2 pour KVM Remote (W2) : ce que ce boîtier sait faire, pour que
	// l'app n'ait plus à le deviner. Version 1 du contrat.
	r.Group("/api/v2").Use(middleware.CheckToken()).GET("/capabilities", func(c *gin.Context) {
		var rsp proto.Response
		build := map[string]any{}
		if exe, err := os.Executable(); err == nil {
			if b, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "web", "rigel-build.json")); err == nil {
				_ = json.Unmarshal(b, &build)
			}
		}
		rsp.OkRspWithData(c, gin.H{
			"contract": 1,
			"firmware": "rigel",
			"version":  application.CurrentVersion(),
			"build":    build,
			"features": []string{"journal", "devices", "certificate", "host", "apps", "app_services",
				"app_tools", "app_web", "mac_link", "keyboard_layout", "trust", "screen_approval",
				"alerts", "away_mode", "captures", "mcp_mac_run", "mcp_act_and_wait",
				"screen_settings", "screen_pin", "scheduled_tasks", "wake",
				"mac_clipboard", "mac_ui", "mac_files", "screen_ai_page", "screen_memory_page",
				"screen_text", "macros", "scenarios", "watchers", "upstream", "mcp_read_screen_text",
				"diagnostic", "status", "backup", "bluetooth", "extra_drives", "update_trial", "test_reports",
				"mcp_test_reports", "fleet", "mcp_fleet", "webcam", "toolbar", "firmware_backup", "storage_integrity", "orion"},
			"endpoints": gin.H{
				"journal": "/api/rigel/journal", "devices": "/api/rigel/devices", "host": "/api/rigel/host",
				"apps": "/api/rigel/apps", "mac": "/api/rigel/mac", "keyboard_layout": "/api/rigel/keyboard-layout",
				"trust": "/api/rigel/trust", "alerts": "/api/rigel/alerts", "away": "/api/rigel/away",
				"captures": "/api/rigel/captures", "mcp": "/api/mcp",
				"screen": "/api/rigel/screen", "tasks": "/api/rigel/tasks", "wake": "/api/rigel/wake",
				"screen_text": "/api/rigel/screen-text", "macros": "/api/rigel/macros",
				"scenarios": "/api/rigel/scenarios", "watchers": "/api/rigel/watchers", "upstream": "/api/rigel/upstream",
				"bluetooth": "/api/rigel/bluetooth", "drives": "/api/rigel/drives", "update_trial": "/api/rigel/update-trial",
				"reports": "/api/rigel/reports", "fleet": "/api/rigel/fleet",
				"webcam": "/api/rigel/webcam", "toolbar": "/api/rigel/toolbar",
				"integrity": "/api/rigel/integrity",
			},
		})
	})
	api.GET("/trust", applis.Confiance)
	api.POST("/trust", applis.RegleConfiance) // {level}
	// Pages IA et Mémoire de l'écran (03/12) : état écrit chaque seconde,
	// demandes de l'écran appliquées (couper le MCP, Memory Fabric, confiance).
	go rigel.HooksIA{
		Etat:       ai.RigelEtatServices,
		CouperMCP:  ai.RigelCouperMCP,
		MemFab:     ai.RigelMemoryFabric,
		Journal:    rigel.DefaultDir,
		FichierAct: rigel.FichierActiviteIA,
	}.Boucle(context.Background())
	// Journal d'activité (03/12) : chaque entrée clavier, souris ou tactile est
	// comptée par genre (jamais les touches), et l'état du boîtier est noté
	// toutes les 6 s. Lecture de l'écran sans verrou, comme ui/streamer.go :
	// des valeurs entières, au pire d'une image en retard.
	inputrouter.GetRouter().Traces().Observe(func(r inputrouter.TraceRecord) {
		if r.Stage == "browser-capture" {
			return // copie de débogage du navigateur, déjà comptée une fois routée
		}
		rigel.DefaultActivite.CompterEntree(r.Kind, r.Error)
	})
	rigel.DefaultActivite.Charger()
	rigel.DefaultActivite.NoterDemarrage()
	go rigel.DefaultActivite.Boucle(func() (int, int, int) {
		ecran := common.GetScreen()
		return int(ecran.Width), int(ecran.Height), ecran.RealFPS
	}, nil)
	natifs := append(applis.IA.Outils(), automates.OutilsIA()...)
	natifs = append(natifs, rapports.OutilsIA()...)
	natifs = append(natifs, flotte.OutilsIA()...)
	ai.RigelAppTools = func() []ai.RigelAppTool {
		var out []ai.RigelAppTool
		for _, o := range natifs {
			out = append(out, ai.RigelAppTool{Name: o.Nom, Description: o.Description, InputSchema: o.Schema})
		}
		for _, o := range rigel.ListerOutils(applis.Racine) {
			out = append(out, ai.RigelAppTool{Name: o.NomComplet, Description: o.Description, InputSchema: o.Schema})
		}
		return out
	}
	ai.RigelCallAppTool = func(ctx context.Context, name string, arguments json.RawMessage) (json.RawMessage, error) {
		for _, o := range natifs {
			if o.Nom == name {
				return o.Appel(ctx, arguments)
			}
		}
		rigel.NoterJournal(rigel.DefaultDir, "applis", "info", "AI called app tool "+name)
		return rigel.AppelerOutil(ctx, applis.Racine, applis.Pont, name, arguments)
	}
}

// ligneTestClavier : lettres échangées en AZERTY, chiffres, accents, touches
// mortes et symboles avec Option ; tapée dans un champ de texte du Mac.
const ligneTestClavier = "azqwm AZQWM 0123456789 éèàçù êëî @#&$*%?!.,;:/=+-_()[]{}<>|\\ \"'"

// confirmerRestauration checks the password or two-factor confirmation that a
// settings restore needs, as for other security settings.
func confirmerRestauration(c *gin.Context, challenge string) error {
	return auth.VerifySensitiveActionChallenge(c, challenge, auth.SensitiveActionRestoreSettings)
}

// confirmerCertificat: the same for a change of the own certificate.
func confirmerCertificat(c *gin.Context, challenge string) error {
	return auth.VerifySensitiveActionChallenge(c, challenge, auth.SensitiveActionOwnCertificate)
}

// branchePontApplis : image, clavier du MCP de Sipeed (paquet ai) pour les
// applications qui les déclarent. Mêmes délais que les outils du MCP : 30 ms
// entre deux touches tapées, 50 ms d'appui pour un raccourci (mcp.go).
func branchePontApplis(p *rigel.Pont) {
	remote := ai.NewRemote()
	p.Capture = func(ctx context.Context) ([]byte, error) {
		h, jpeg, err := ai.CaptureSnapshotContext(ctx, ai.SnapshotRequest{Quality: 80})
		if err != nil {
			return nil, err
		}
		if !h.OK {
			return nil, fmt.Errorf("capture failed: %s", h.Message)
		}
		return jpeg, nil
	}
	p.Taper = func(texte string) error {
		_, err := remote.TypeText(texte, 30*time.Millisecond)
		return err
	}
	p.Touches = func(touches []string) error {
		return remote.PressKeys(touches, 50*time.Millisecond)
	}
	p.Maintenir = func(touches []string, d time.Duration) error {
		return remote.PressKeys(touches, d)
	}
	p.Souris = remote.MoveRelative
	// Zone découpée par kvm_vin (x, y, w, h en pixels de la source), qualité
	// 92 : au-dessus de 80, les lettres fines restent nettes pour la lecture
	// du texte (PP-OCR perd des caractères sur un JPEG très compressé).
	p.CaptureZone = func(ctx context.Context, z rigel.Zone) ([]byte, int, int, error) {
		ecran := common.GetScreen()
		l, h := int(ecran.Width), int(ecran.Height)
		if l <= 0 || h <= 0 {
			return nil, 0, 0, fmt.Errorf("no video signal")
		}
		x, y, w, hh := z.Pixels(l, h)
		entete, jpeg, err := ai.CaptureSnapshotContext(ctx, ai.SnapshotRequest{Quality: 92, X: x, Y: y, W: w, H: hh})
		if err != nil {
			return nil, 0, 0, err
		}
		if !entete.OK {
			return nil, 0, 0, fmt.Errorf("capture failed: %s", entete.Message)
		}
		return jpeg, x, y, nil
	}
	// Clic gauche de 60 ms (au moins deux images à 30 Hz, pour que l'appareil
	// le voie) à une position absolue.
	p.Cliquer = func(x, y float64) error {
		return remote.TouchAbsoluteButton(x, y, "left", 60*time.Millisecond)
	}
}

// redemarrerUSB : relance le gadget USB avec les verrous de Sipeed (même
// suite que le changement de mode HID de service/hid/status.go), pour que
// les lecteurs supplémentaires apparaissent. Refusé en mode HID seul, que
// le script quitterait.
func redemarrerUSB() error {
	if _, err := os.Stat(hid.HidOnlyFlag); err == nil {
		return errors.New("USB is in HID-only mode: switch back to normal mode first")
	}
	hid.LockUsbGadgetMutation()
	defer hid.UnlockUsbGadgetMutation()
	h := hid.GetHid()
	if err := h.ResetInputRouting("Rigel extra drives"); err != nil {
		log.Warnf("failed to release routed input before USB restart: %s", err)
	}
	h.Lock()
	h.CloseNoLock()
	defer func() {
		h.OpenNoLock()
		h.Unlock()
	}()
	// L'image du menu Stockage n'est pas gardée par le script : on la note
	// avant et on la remet après (08/12, elle sautait à chaque changement).
	principal := rigel.SauverPrincipal()
	if out, err := exec.Command("bash", hid.USBScript, "restart").CombinedOutput(); err != nil {
		return fmt.Errorf("USB restart failed: %s", strings.TrimSpace(string(out)))
	}
	if err := rigel.RemettrePrincipal(principal); err != nil {
		log.Warnf("failed to put the Storage menu image back after USB restart: %s", err)
	}
	// 3 s, comme Sipeed après un changement de mode : l'ordinateur doit
	// revoir le clavier avant la prochaine frappe.
	time.Sleep(3 * time.Second)
	return nil
}
