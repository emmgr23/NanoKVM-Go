package router

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"NanoKVM-Server/service/rigel"

	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func Init(r *gin.Engine) {
	web(r)
	server(r)
	log.Debugf("router init done")
}

func web(r *gin.Engine) {
	execPath, err := os.Executable()
	if err != nil {
		panic("invalid executable path")
	}

	execDir := filepath.Dir(execPath)
	webPath := fmt.Sprintf("%s/web", execDir)

	// Journal d'activité (03/12) : chaque requête, page web comprise, va dans
	// le Live (service/rigel/activite.go). Avant tout le reste, pour mesurer
	// aussi les fichiers servis par static.
	r.Use(rigel.DefaultActivite.MiddlewareHTTP())
	r.Use(webCacheControl())
	r.Use(static.Serve("/", static.LocalFile(webPath, true)))

	r.GET("/kvm", func(c *gin.Context) {
		c.Redirect(302, "/")
	})
}

// webCacheControl keeps the entry document revalidating while allowing the
// content-hashed assets to be cached. Without this, browsers can keep serving
// an old index.html and its old locale chunks after a Web redeploy.
func webCacheControl() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		switch {
		case path == "/" || strings.HasSuffix(path, ".html") || path == "/rigel-build.json" || path == "/manifest.webmanifest":
			// Rigel (02/12) : tous les builds donnent aux fichiers web la même
			// date (05/11/2026 10:16:51, build reproductible). Brave renvoyait
			// If-Modified-Since, le boîtier répondait 304 et Brave gardait
			// l'index.html du build 26, dont les morceaux /assets/ n'existent
			// plus : page grise « Untitled » après l'installation du build 29
			// (mesuré : 304 pour cette date). Ces petits fichiers (12 Ko pour
			// index.html) sont donc toujours envoyés en entier et jamais gardés.
			c.Request.Header.Del("If-Modified-Since")
			c.Request.Header.Del("If-None-Match")
			c.Header("Cache-Control", "no-store, must-revalidate")
		case strings.HasPrefix(path, "/assets/"):
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		}
		c.Next()
	}
}

func server(r *gin.Engine) {
	routers := []func(c *gin.Engine){
		authRouter,
		applicationRouter,
		appsRouter,
		vmRouter,
		streamRouter,
		storageRouter,
		networkRouter,
		hidRouter,
		aiRouter,
		wsRouter,
		localRouter,
		extensionsRouter,
		speedtestRouter,
		rigelRouter,
		syslogRouter,
	}

	for _, fn := range routers {
		fn(r)
	}
}
