package authcookie

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNom(t *testing.T) {
	r := httptest.NewRequest("GET", "http://192.168.8.114/", nil)
	if Nom(r) != NomHTTP {
		t.Fatal("http : nom http attendu")
	}
	r.TLS = &tls.ConnectionState{}
	if Nom(r) != NomHTTPS {
		t.Fatal("https : nom de Sipeed attendu")
	}
	r = httptest.NewRequest("GET", "http://192.168.8.114/", nil)
	r.Header.Set("X-Forwarded-Proto", "https, http")
	if Nom(r) != NomHTTPS {
		t.Fatal("mandataire https : nom de Sipeed attendu")
	}
}

func TestLireLesDeuxNoms(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, cas := range []struct{ url, nom string }{
		{"http://192.168.8.114/", NomHTTP},
		{"http://192.168.8.114/", NomHTTPS},
		{"https://192.168.8.114/", NomHTTPS},
	} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", cas.url, nil)
		c.Request.AddCookie(&http.Cookie{Name: cas.nom, Value: " jeton "})
		if Lire(c) != "jeton" {
			t.Fatalf("%s avec %s : %q", cas.url, cas.nom, Lire(c))
		}
	}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "http://192.168.8.114/", nil)
	if Lire(c) != "" {
		t.Fatal("sans cookie : vide")
	}
}
