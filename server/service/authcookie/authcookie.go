// Package authcookie : nom du cookie de connexion selon le protocole.
//
// Mesuré le 02/12 dans le Brave d'Emm : après des connexions en https, la
// connexion en http (adresse tapée sans https://) tournait en rond. POST
// /api/auth/login répondait 200, la page se rechargeait et revenait sur la
// connexion sans un seul appel à l'API. Le navigateur gardait les cookies
// posés en https avec l'attribut Secure : une page http ne peut ni les lire
// ni les remplacer par un cookie du même nom (règle « Leave Secure Cookies
// Alone » des navigateurs). Le http a donc ses propres noms.
package authcookie

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	NomHTTPS = "nano-kvm-token"
	NomHTTP  = "nano-kvm-token-http"
)

// Securisee : la requête est arrivée en TLS, ou derrière un mandataire qui
// dit https (X-Forwarded-Proto), comme isSecureRequest de Sipeed.
func Securisee(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		return strings.EqualFold(strings.TrimSpace(strings.Split(p, ",")[0]), "https")
	}
	return false
}

// Nom : le cookie à poser pour cette requête.
func Nom(r *http.Request) string {
	if Securisee(r) {
		return NomHTTPS
	}
	return NomHTTP
}

// Lire : le jeton du cookie de ce protocole, sinon celui de l'autre nom (un
// client qui pose lui-même nano-kvm-token en http, comme les outils de
// Sipeed) ; vide s'il n'y en a aucun.
func Lire(c *gin.Context) string {
	for _, nom := range []string{Nom(c.Request), NomHTTPS, NomHTTP} {
		if v, err := c.Cookie(nom); err == nil && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
