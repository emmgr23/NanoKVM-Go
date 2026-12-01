package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/unrolled/secure"
)

const (
	contentSecurityPolicy = "default-src 'self'; base-uri 'self'; connect-src 'self'; font-src 'self' data:; form-action 'self'; frame-ancestors 'none'; frame-src 'none'; img-src 'self' data: blob:; manifest-src 'self'; media-src 'self' blob:; object-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; worker-src 'self' blob:"
	// Page Signaler (/report.html, 01/12) : la seule qui charge CloudKit JS
	// d'Apple pour créer une fiche « Rapport » dans iCloud. Script permis
	// depuis cdn.apple-cloudkit.com, appels vers api.apple-cloudkit.com et
	// l'envoi du journal vers *.icloud-content.com ; images et styles du
	// bouton « Se connecter avec Apple ». Le reste comme l'interface.
	reportContentSecurityPolicy = "default-src 'self'; base-uri 'self'; connect-src 'self' https://*.apple-cloudkit.com https://*.icloud-content.com https://*.icloud.com; font-src 'self' data: https://*.apple-cloudkit.com; form-action 'self'; frame-ancestors 'none'; frame-src https://*.apple-cloudkit.com https://*.apple.com https://*.icloud.com; img-src 'self' data: blob: https://*.apple-cloudkit.com https://*.apple.com https://*.icloud.com; manifest-src 'self'; object-src 'none'; script-src 'self' https://cdn.apple-cloudkit.com; style-src 'self' 'unsafe-inline' https://*.apple-cloudkit.com; worker-src 'self'"
	permissionsPolicy           = "accelerometer=(), autoplay=(self), camera=(), clipboard-read=(), clipboard-write=(self), display-capture=(), encrypted-media=(), fullscreen=(self), geolocation=(), gyroscope=(), magnetometer=(), microphone=(self), midi=(), payment=(), picture-in-picture=(self), publickey-credentials-get=(self), screen-wake-lock=(self), usb=()"
)

func Tls() gin.HandlerFunc {
	secureMiddleware := secure.New(secure.Options{
		SSLRedirect:          false,
		STSSeconds:           31536000,
		STSIncludeSubdomains: true,
	})

	return func(c *gin.Context) {
		if err := secureMiddleware.Process(c.Writer, c.Request); err != nil {
			c.Abort()
		}
	}
}

// SecurityHeaders applies browser protections that are safe on both HTTP and
// HTTPS. Transport-specific HSTS remains in Tls so plaintext development mode
// cannot accidentally assert a policy browsers should honor only over TLS.
// isReportPage : la page Signaler, servie avec sa propre politique.
func isReportPage(path string) bool {
	return path == "/report.html"
}

func SecurityHeaders() gin.HandlerFunc {
	// Page Signaler : la fenêtre de connexion d'Apple renvoie son résultat à
	// la page par postMessage, ce que « same-origin » couperait ; les fenêtres
	// ouvertes par la page gardent donc leur lien (same-origin-allow-popups).
	// Pas de Cross-Origin-Embedder-Policy : le script d'Apple n'envoie pas
	// l'en-tête qu'elle exige.
	reportMiddleware := secure.New(secure.Options{
		FrameDeny:               true,
		ContentTypeNosniff:      true,
		ContentSecurityPolicy:   reportContentSecurityPolicy,
		ReferrerPolicy:          "no-referrer",
		PermissionsPolicy:       permissionsPolicy,
		CrossOriginOpenerPolicy: "same-origin-allow-popups",
	})
	secureMiddleware := secure.New(secure.Options{
		FrameDeny:               true,
		ContentTypeNosniff:      true,
		ContentSecurityPolicy:   contentSecurityPolicy,
		ReferrerPolicy:          "no-referrer",
		PermissionsPolicy:       permissionsPolicy,
		CrossOriginOpenerPolicy: "same-origin",
	})

	return func(c *gin.Context) {
		if isReportPage(c.Request.URL.Path) {
			if err := reportMiddleware.Process(c.Writer, c.Request); err != nil {
				c.Abort()
			}
			return
		}

		err := secureMiddleware.Process(c.Writer, c.Request)
		if err != nil {
			c.Abort()
			return
		}

		// The SPA embeds only same-origin resources; its cross-origin URLs are
		// external navigations. Blob workers and media are permitted explicitly
		// by the CSP, so cross-origin isolation does not break the application.
		c.Header("Cross-Origin-Embedder-Policy", "require-corp")
		c.Header("Cross-Origin-Resource-Policy", "same-origin")

		// Check if redirect response was set
		if status := c.Writer.Status(); status >= 300 && status < 400 {
			c.Abort()
		}
	}
}
