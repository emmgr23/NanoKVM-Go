package router

import (
	"context"
	"strings"

	"NanoKVM-Server/middleware"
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
	}
	service.Registre.Rafraichir()
	go service.Registre.Surveiller(context.Background(), service.ApresOubli)
	// Fuseau horaire automatique : tourne tant que le serveur tourne.
	go service.Fuseau.Lancer(context.Background())
}
