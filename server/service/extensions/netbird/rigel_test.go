package netbird

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("daemon gone")
}

// RemoteAccess is what Rigel's screen and companion app get to see of NetBird.
func TestRemoteAccess(t *testing.T) {
	const fqdn = "nanokvm.netbird.cloud"
	cases := []struct {
		name            string
		prepare         func(t *testing.T, m *mockDaemon)
		state, ip, host string
	}{
		{"connected", func(_ *testing.T, m *mockDaemon) { m.connected.Store(true) },
			"Running", "100.91.0.25", fqdn},
		{"never logged in", func(*testing.T, *mockDaemon) {},
			"NeedsLogin", "", fqdn},
		{"switched off", func(_ *testing.T, m *mockDaemon) {
			m.running.Store(false)
			m.enabled.Store(false)
		}, "", "", ""},
		{"enabled but not running", func(_ *testing.T, m *mockDaemon) { m.running.Store(false) },
			"Stopped", "", ""},
		{"daemon does not answer", func(_ *testing.T, m *mockDaemon) {
			m.service.client = &http.Client{Transport: failingTransport{}}
		}, "Stopped", "", ""},
		{"not installed", func(t *testing.T, m *mockDaemon) {
			if err := os.Remove(m.service.paths.binary); err != nil {
				t.Fatal(err)
			}
		}, "", "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newMockDaemon(t)
			tc.prepare(t, m)
			state, ip, host := m.service.RemoteAccess(context.Background())
			if state != tc.state || ip != tc.ip || host != tc.host {
				t.Fatalf("got (%q, %q, %q), want (%q, %q, %q)", state, ip, host, tc.state, tc.ip, tc.host)
			}
		})
	}
}
