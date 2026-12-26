package rigel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// The presence reply tells the app which VPN addresses reach this KVM.
func TestPresenceReportsVPNAddresses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	none := func() (string, string) { return "", "" }
	ts := func() (string, string) { return "100.87.54.46", "kvm-8fbf" }
	nb := func() (string, string) { return "100.91.0.25", "kvm.netbird.cloud" }
	wantTS := map[string]any{"ip": "100.87.54.46", "host": "kvm-8fbf"}
	wantNB := map[string]any{"ip": "100.91.0.25", "host": "kvm.netbird.cloud"}
	cases := []struct {
		name               string
		tailscale, netbird func() (string, string)
		want               map[string]any
	}{
		{"neither", none, none, map[string]any{"known": false}},
		{"not wired", nil, nil, map[string]any{"known": false}},
		{"Tailscale", ts, none, map[string]any{"known": false, "tailscale": wantTS}},
		{"NetBird", none, nb, map[string]any{"known": false, "netbird": wantNB}},
		{"both", ts, nb, map[string]any{"known": false, "tailscale": wantTS, "netbird": wantNB}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/api/rigel/device", strings.NewReader("{}"))
			c.Request.Header.Set("Content-Type", "application/json")
			(&Service{Tailscale: tc.tailscale, NetBird: tc.netbird}).Appareil(c)
			var reply struct {
				Data map[string]any `json:"data"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(reply.Data, tc.want) {
				t.Fatalf("got %v, want %v", reply.Data, tc.want)
			}
		})
	}
}

// The screen reads one file per VPN, both with the same line format.
func TestEcrireReseauWritesTheGivenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "netbird")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // one write, then return
	EcrireReseau(ctx, path, func() (string, string, string) {
		return "Running", "100.91.0.25", "kvm.netbird.cloud"
	})
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Running\t100.91.0.25\tkvm.netbird.cloud\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if FichierNetBird != "/run/rigel/netbird" {
		t.Fatalf("the screen reads /run/rigel/netbird, not %q", FichierNetBird)
	}
}
