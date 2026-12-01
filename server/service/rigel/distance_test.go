package rigel

import "testing"

func TestLigneTailscale(t *testing.T) {
	if got := LigneTailscale("Running", "100.87.54.46", "kvm-8fbf"); got != "Running\t100.87.54.46\tkvm-8fbf\n" {
		t.Fatalf("%q", got)
	}
	if got := LigneTailscale("", "", "a\tb\nc"); got != "\t\tabc\n" {
		t.Fatalf("champs nettoyés : %q", got)
	}
}
