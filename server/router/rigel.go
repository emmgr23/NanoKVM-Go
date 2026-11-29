package router

import (
	"context"

	"NanoKVM-Server/middleware"
	"NanoKVM-Server/service/rigel"

	"github.com/gin-gonic/gin"
)

// rigelRouter sert le journal de Rigel (interface tactile de ce firmware) à
// l'interface web et à l'app iOS. Même jeton que le reste de l'API :
// Authorization: Bearer ou le cookie nano-kvm-token.
func rigelRouter(r *gin.Engine) {
	service := rigel.NewService()

	api := r.Group("/api/rigel").Use(middleware.CheckToken())

	api.GET("/journal/days", service.Days)     // jours qui ont un journal, du plus récent
	api.GET("/journal", service.Journal)       // un jour à partir d'un décalage
	api.GET("/journal/system", service.System) // services de Sipeed (journald)

	api.GET("/timezone", service.TimezoneMode)     // {mode: auto|manual, zone}
	api.POST("/timezone", service.SetTimezoneMode) // {mode: auto|manual}

	// Fuseau horaire automatique : tourne tant que le serveur tourne.
	go service.Fuseau.Lancer(context.Background())
}
