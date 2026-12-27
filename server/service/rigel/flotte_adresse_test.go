package rigel

import "testing"

// A KVM is added to the fleet by whatever address the user types.
func TestFleetAddressForms(t *testing.T) {
	ok := map[string]string{
		"kvm.local":              "kvm.local:443",
		"192.168.1.5":            "192.168.1.5:443",
		"192.168.1.5:8443":       "192.168.1.5:8443",
		"https://kvm.local/":     "kvm.local:443",
		"fd00::1":                "[fd00::1]:443",
		"[fd00::1]":              "[fd00::1]:443",
		"[fd00::1]:8443":         "[fd00::1]:8443",
		"https://[fd00::1]/":     "[fd00::1]:443",
		"https://[fd00::1]:8443": "[fd00::1]:8443",
	}
	for in, want := range ok {
		got, err := normaliserAdresse(in)
		if err != nil || got != want {
			t.Errorf("%q: got %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "a b", "user@kvm.local", "kvm.local/path"} {
		if got, err := normaliserAdresse(in); err == nil {
			t.Errorf("%q: accepted as %q", in, got)
		}
	}
}
