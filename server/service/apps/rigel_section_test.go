package apps

import (
	"encoding/json"
	"strings"
	"testing"
)

// Rigel ajoute une section « rigel » à app.json (17_APPLICATIONS.md) : le lecteur
// de Sipeed doit l'accepter sans erreur, pour qu'une application Rigel reste une
// application Sipeed valable.
func TestRigelSectionIgnoredBySipeed(t *testing.T) {
	data := []byte(`{
  "app_id": "dev.rigel.presse_papiers",
  "name": "Presse-papiers",
  "creator": "Rigel",
  "create_time": "2026-11-29",
  "version": "0.1.0",
  "rigel": {"min_rigel": "0.4.0", "types": ["service"], "permissions": ["mac_ssh"]}
}`)
	m, err := parseManifest(data)
	if err != nil {
		t.Fatalf("section rigel refusée : %v", err)
	}
	if m.AppID != "dev.rigel.presse_papiers" {
		t.Fatalf("app_id lu : %q", m.AppID)
	}
}

// L'installation et UpdateEnv réécrivent app.json depuis Manifest : la
// section rigel doit survivre à l'aller-retour.
func TestRigelSectionKeptWhenRewritten(t *testing.T) {
	data := []byte(`{"app_id":"dev.rigel.gardien","name":"Gardien","creator":"Rigel","create_time":"2026-12-02","version":"0.1.0",
"rigel":{"types":["service"],"permissions":["mac_ssh"],"service":"service.py"}}`)
	m, err := parseManifest(data)
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(publicManifest(m))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"rigel":{"types":["service"],"permissions":["mac_ssh"],"service":"service.py"}`) {
		t.Fatalf("section perdue : %s", out)
	}
}
