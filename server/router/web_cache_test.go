package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// Rigel (02/12) : l'index et la fiche de build ne doivent jamais répondre
// 304, tous les builds ayant la même date de fichier.
func TestWebCacheControlIndexToujoursComplet(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(webCacheControl())
	vu := ""
	r.GET("/*chemin", func(c *gin.Context) {
		vu = c.GetHeader("If-Modified-Since") + c.GetHeader("If-None-Match")
		c.Status(http.StatusOK)
	})
	for _, chemin := range []string{"/", "/index.html", "/rigel-build.json"} {
		req := httptest.NewRequest(http.MethodGet, chemin, nil)
		req.Header.Set("If-Modified-Since", "Thu, 05 Nov 2026 10:16:51 GMT")
		req.Header.Set("If-None-Match", `"x"`)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if vu != "" {
			t.Fatalf("%s : en-têtes conditionnels transmis (%q)", chemin, vu)
		}
		if got := w.Header().Get("Cache-Control"); got != "no-store, must-revalidate" {
			t.Fatalf("%s : Cache-Control %q", chemin, got)
		}
	}
	req := httptest.NewRequest(http.MethodGet, "/assets/main-x.js", nil)
	req.Header.Set("If-Modified-Since", "Thu, 05 Nov 2026 10:16:51 GMT")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if vu == "" || w.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("assets : %q, %q", vu, w.Header().Get("Cache-Control"))
	}
}
