package router

import (
	"context"
	"strings"

	"NanoKVM-Server/middleware"
	"NanoKVM-Server/service/extensions/tailscale"
	"NanoKVM-Server/service/rigel"

	"github.com/gin-gonic/gin"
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

	api.POST("/device", service.Appareil) // {name} : appareil KVM Remote en ligne
	// Fuseau horaire automatique : tourne tant que le serveur tourne.
	go service.Fuseau.Lancer(context.Background())
}
