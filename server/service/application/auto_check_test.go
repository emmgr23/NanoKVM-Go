package application

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func useAutoCheckFlag(t *testing.T) {
	t.Helper()
	old := AutoCheckOffFlag
	AutoCheckOffFlag = filepath.Join(t.TempDir(), "etc", "rigel_no_auto_update_check")
	t.Cleanup(func() { AutoCheckOffFlag = old })
}

func postAutoCheck(t *testing.T, body string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/application/update/auto-check", strings.NewReader(body))
	ctx.Request.Header.Set("Content-Type", "application/json")
	NewService().SetAutoCheck(ctx)
	return recorder.Body.String()
}

func getAutoCheck(t *testing.T) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/application/update/auto-check", nil)
	NewService().GetAutoCheck(ctx)
	return recorder.Body.String()
}

func TestAutoCheckIsOnUntilSwitchedOff(t *testing.T) {
	useAutoCheckFlag(t)

	if !AutoCheckEnabled() || !strings.Contains(getAutoCheck(t), `"enabled":true`) {
		t.Fatalf("default: %s", getAutoCheck(t))
	}
	for _, step := range []struct {
		body    string
		enabled bool
	}{
		{`{"enable":false}`, false},
		{`{"enable":false}`, false},
		{`{"enable":true}`, true},
		{`{"enable":true}`, true},
	} {
		if rsp := postAutoCheck(t, step.body); !strings.Contains(rsp, `"code":0`) {
			t.Fatalf("%s: %s", step.body, rsp)
		}
		if AutoCheckEnabled() != step.enabled {
			t.Fatalf("%s: enabled = %t", step.body, AutoCheckEnabled())
		}
	}
}

// With automatic checks off, only a check asked for by hand reaches the update
// server; other requests answer from that last check.
func TestGetVersionSendsNothingUnaskedWhileAutoCheckIsOff(t *testing.T) {
	useAutoCheckFlag(t)
	calls := 0
	setupGetVersionTest(t, "0.3.5", func() (*Latest, error) {
		calls++
		return &Latest{Version: "0.3.6"}, nil
	})
	versionCache.latest, versionCache.err = nil, nil
	postAutoCheck(t, `{"enable":false}`)

	if rsp := getVersion(t); calls != 0 || rsp.Code != 0 || rsp.Data.Latest != "0.3.5" || rsp.Data.Current != "0.3.5" {
		t.Fatalf("before any check: calls = %d, %+v", calls, rsp.Data)
	}
	if _, _, err := latestCached(true); err != nil || calls != 1 {
		t.Fatalf("by hand: calls = %d, err %v", calls, err)
	}
	versionCache.at = versionCache.at.Add(-2 * versionCacheTTL)
	if rsp := getVersion(t); calls != 1 || rsp.Data.Latest != "0.3.6" {
		t.Fatalf("after the check by hand: calls = %d, %+v", calls, rsp.Data)
	}
}

// Another update server: what was found on the old one is no longer an answer.
func TestChangingTheUpdateServerForgetsTheLastCheck(t *testing.T) {
	useAutoCheckFlag(t)
	setupGetVersionTest(t, "0.3.5", func() (*Latest, error) {
		return &Latest{Version: "0.3.6"}, nil
	})
	old := saveConfiguredUpdateServer
	saveConfiguredUpdateServer = func(string) error { return nil }
	t.Cleanup(func() { saveConfiguredUpdateServer = old })
	postAutoCheck(t, `{"enable":false}`)
	latestCached(true)

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/application/update/server",
		strings.NewReader(`{"server":"https://updates.example.org/nanokvm"}`))
	ctx.Request.Header.Set("Content-Type", "application/json")
	NewService().SetUpdateServer(ctx)

	if rsp := getVersion(t); rsp.Data.Latest != "0.3.5" {
		t.Fatalf("after changing the server: %+v (%s)", rsp.Data, recorder.Body.String())
	}
}
