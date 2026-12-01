package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"NanoKVM-Server/middleware"
	"NanoKVM-Server/service/application"
	"NanoKVM-Server/service/auth"
	"NanoKVM-Server/service/extensions/tailscale"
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

	api := r.Group("/api/rigel").Use(middleware.CheckToken())

	api.GET("/journal/days", service.Days)     // jours qui ont un journal, du plus récent
	api.GET("/journal", service.Journal)       // un jour à partir d'un décalage
	api.GET("/journal/system", service.System) // services de Sipeed (journald)

	api.GET("/timezone", service.TimezoneMode)     // {mode: auto|manual, zone}
	api.POST("/timezone", service.SetTimezoneMode) // {mode: auto|manual}

	api.POST("/device", service.Appareil)                // {id} : signal de présence de KVM Remote
	api.POST("/devices/register", service.Associer)      // {name, type} -> {id, key}
	api.GET("/devices", service.Appareils)               // fiches des appareils associés
	api.POST("/devices/forget", service.OublierAppareil) // {id}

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
		Courante: application.CurrentVersion,
		Derniere: application.DerniereVersion,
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
	// Fuseau horaire automatique : tourne tant que le serveur tourne.
	go service.Fuseau.Lancer(context.Background())
}
