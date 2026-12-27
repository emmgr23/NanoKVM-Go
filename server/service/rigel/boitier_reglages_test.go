package rigel

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"NanoKVM-Server/proto"
	"NanoKVM-Server/service/disposition"

	"github.com/gin-gonic/gin"
)

// deviceSandbox is one fake KVM: every file the settings backup reads or writes
// lives under a temporary directory.
type deviceSandbox struct {
	boot, etc, data string
	zone            string // system time zone, as read and set
}

func newDeviceSandbox(t *testing.T) *deviceSandbox {
	t.Helper()
	d := t.TempDir()
	s := &deviceSandbox{
		boot: filepath.Join(d, "boot"),
		etc:  filepath.Join(d, "etc"),
		data: filepath.Join(d, "data"),
		zone: "UTC",
	}
	for _, p := range []string{s.boot, filepath.Join(s.etc, "kvm"), s.data} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	swap := func(p *string, v string) {
		old := *p
		*p = v
		t.Cleanup(func() { *p = old })
	}
	kvm := func(n string) string { return filepath.Join(s.etc, "kvm", n) }
	data := func(n string) string { return filepath.Join(s.data, n) }
	swap(&DossierBoot, s.boot)
	swap(&DossierEtc, s.etc)
	swap(&disposition.Fichier, kvm("rigel_layout"))
	swap(&cheminFuseau, kvm("rigel_timezone_mode"))
	swap(&FichierServicesActifs, kvm("rigel_services.json"))
	swap(&FichierConfigMac, kvm("rigel_mac.json"))
	swap(&FichierConfiance, kvm("rigel_confiance"))
	swap(&FichierTaches, kvm("rigel_taches.json"))
	swap(&FichierReglagesEcran, data("rigel.conf"))
	swap(&FichierMacros, data("macros.json"))
	swap(&FichierScenarios, data("scenarios.json"))
	swap(&FichierGuetteurs, data("guetteurs.json"))
	swap(&FichierBarre, data("toolbar.json"))
	oldZone, oldSet := zoneActuelle, appliquerZone
	zoneActuelle = func() string { return s.zone }
	appliquerZone = func(z string) error { s.zone = z; return nil }
	t.Cleanup(func() { zoneActuelle, appliquerZone = oldZone, oldSet })
	return s
}

func (s *deviceSandbox) write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (s *deviceSandbox) kvm(n string) string      { return filepath.Join(s.etc, "kvm", n) }
func (s *deviceSandbox) bootFile(n string) string { return filepath.Join(s.boot, n) }

func readTrimmed(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "<absent>"
	}
	return strings.TrimSpace(string(b))
}

// configure sets one value for every device setting, in the format the
// firmware itself writes.
func (s *deviceSandbox) configure(t *testing.T) {
	t.Helper()
	s.zone = "Europe/Berlin"
	s.write(t, s.kvm("rigel_timezone_mode"), "manual\n")
	s.write(t, filepath.Join(s.etc, "hostname"), "kvm-desk")
	s.write(t, s.kvm("web-title"), "Desk KVM")
	s.write(t, disposition.Fichier, "fr-mac\n")
	s.write(t, s.kvm("rigel_https_only"), "")
	s.write(t, s.kvm("mouse-jiggler"), "absolute")
	s.write(t, s.kvm("shortcuts.json"), `{"shortcuts":[{"id":"a1","keys":[{"code":"ControlLeft","label":"Ctrl"},{"code":"KeyC","label":"C"}]}]}`)
	s.write(t, s.kvm("leader-key"), "ControlRight")
	s.write(t, s.kvm("cache/wol"), "AA:BB:CC:DD:EE:FF Nas in the cellar\n11:22:33:44:55:66\n")
	s.write(t, s.bootFile("usb.vid"), "0x1D6B\n")
	s.write(t, s.bootFile("usb.pid"), "0x0104\n")
	s.write(t, s.bootFile("usb.bcddevice"), "0x0200\n")
	s.write(t, s.bootFile("usb.serialnumber"), "SN-42\n")
	s.write(t, s.bootFile("usb.manufacturer"), "Acme\n")
	s.write(t, s.bootFile("usb.product"), "Desk Keyboard\n")
	s.write(t, s.bootFile("disk.inquiry_string"), "acme    disk\n")
	s.write(t, s.bootFile("disk.inquiry_string_cdrom"), "acme    cdrom\n")
	s.write(t, s.bootFile("uac2.function_name"), "Desk Audio\n")
	s.write(t, s.bootFile("usb.hid2_mode"), "touch-screen\n")
}

func expectedDeviceSettings() ReglagesBoitier {
	return ReglagesBoitier{
		Hostname:       "kvm-desk",
		WebTitle:       "Desk KVM",
		Timezone:       "Europe/Berlin",
		KeyboardLayout: "fr-mac",
		HTTPSOnly:      true,
		MouseJiggler:   "absolute",
		Shortcuts: []proto.Shortcut{{ID: "a1", Keys: []proto.ShortcutKey{
			{Code: "ControlLeft", Label: "Ctrl"}, {Code: "KeyC", Label: "C"},
		}}},
		LeaderKey: "ControlRight",
		WakeOnLAN: []CibleReveil{{MAC: "AA:BB:CC:DD:EE:FF", Name: "Nas in the cellar"}, {MAC: "11:22:33:44:55:66"}},
		USBIdentity: &IdentiteUSB{
			Vid: "0x1D6B", Pid: "0x0104", BcdDevice: "0x0200",
			SerialNumber: "SN-42", Manufacturer: "Acme", Product: "Desk Keyboard",
		},
		DiskInquiry:      "acme    disk",
		DiskInquiryCdrom: "acme    cdrom",
		UAC2Name:         "Desk Audio",
		PointerMode:      "touch-screen",
	}
}

func TestDeviceSettingsRoundTrip(t *testing.T) {
	source := newDeviceSandbox(t)
	source.configure(t)
	saved := Exporter()
	if saved.Version != 5 {
		t.Fatalf("version %d", saved.Version)
	}
	if want := expectedDeviceSettings(); !reflect.DeepEqual(saved.ReglagesBoitier, want) {
		t.Fatalf("exported\n%+v\nwant\n%+v", saved.ReglagesBoitier, want)
	}

	target := newDeviceSandbox(t)
	done, err := Restaurer(saved)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		filepath.Join(target.etc, "hostname"):        "kvm-desk",
		target.bootFile("hostname"):                  "kvm-desk",
		target.kvm("web-title"):                      "Desk KVM",
		disposition.Fichier:                          "fr-mac",
		target.kvm("rigel_https_only"):               "",
		target.kvm("mouse-jiggler"):                  "absolute",
		target.kvm("leader-key"):                     "ControlRight",
		target.kvm("cache/wol"):                      "AA:BB:CC:DD:EE:FF Nas in the cellar\n11:22:33:44:55:66",
		target.bootFile("usb.vid"):                   "0x1D6B",
		target.bootFile("usb.pid"):                   "0x0104",
		target.bootFile("usb.bcddevice"):             "0x0200",
		target.bootFile("usb.serialnumber"):          "SN-42",
		target.bootFile("usb.manufacturer"):          "Acme",
		target.bootFile("usb.product"):               "Desk Keyboard",
		target.bootFile("disk.inquiry_string"):       "acme    disk",
		target.bootFile("disk.inquiry_string_cdrom"): "acme    cdrom",
		target.bootFile("uac2.function_name"):        "Desk Audio",
		target.bootFile("usb.hid2_mode"):             "touch-screen",
	} {
		if got := readTrimmed(path); got != want {
			t.Errorf("%s: %q, want %q", filepath.Base(path), got, want)
		}
	}
	if target.zone != "Europe/Berlin" {
		t.Errorf("zone %q", target.zone)
	}
	if info, err := os.Stat(filepath.Join(target.etc, "hostname")); err != nil || info.Mode().Perm() != 0o644 {
		t.Errorf("host name file not world readable: %v %v", info, err)
	}
	if again := Exporter(); !reflect.DeepEqual(again.ReglagesBoitier, saved.ReglagesBoitier) {
		t.Errorf("second export differs: %+v", again.ReglagesBoitier)
	}
	for _, name := range []string{"hostname", "shortcuts", "wake_on_lan", "usb"} {
		if !strings.Contains(","+strings.Join(done, ",")+",", ","+name+",") {
			t.Errorf("%q missing from the restored list %v", name, done)
		}
	}
}

// A version 5 file describes the whole state: an absent setting goes back to the
// default. Host name and time zone have no default and stay.
func TestDeviceSettingsAbsent(t *testing.T) {
	s := newDeviceSandbox(t)
	s.configure(t)
	if _, err := Restaurer(Sauvegarde{Version: 5, Fuseau: "manual"}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		s.kvm("web-title"), disposition.Fichier, s.kvm("rigel_https_only"), s.kvm("mouse-jiggler"),
		s.kvm("shortcuts.json"), s.kvm("leader-key"), s.kvm("cache/wol"),
		s.bootFile("usb.vid"), s.bootFile("usb.pid"), s.bootFile("usb.bcddevice"),
		s.bootFile("usb.serialnumber"), s.bootFile("usb.manufacturer"), s.bootFile("usb.product"),
		s.bootFile("disk.inquiry_string"), s.bootFile("disk.inquiry_string_cdrom"),
		s.bootFile("uac2.function_name"), s.bootFile("usb.hid2_mode"),
	} {
		if got := readTrimmed(path); got != "<absent>" {
			t.Errorf("%s still there: %q", filepath.Base(path), got)
		}
	}
	if got := readTrimmed(filepath.Join(s.etc, "hostname")); got != "kvm-desk" {
		t.Errorf("hostname %q", got)
	}
	if s.zone != "Europe/Berlin" {
		t.Errorf("zone %q", s.zone)
	}
}

func TestDeviceSettingsOldFileLeavesThemAlone(t *testing.T) {
	s := newDeviceSandbox(t)
	s.configure(t)
	old := Sauvegarde{Version: 4, ReglagesBoitier: ReglagesBoitier{Hostname: "other", KeyboardLayout: "us"}}
	if _, err := Restaurer(old); err != nil {
		t.Fatal(err)
	}
	if got := readTrimmed(filepath.Join(s.etc, "hostname")); got != "kvm-desk" {
		t.Errorf("hostname %q", got)
	}
	if got := readTrimmed(disposition.Fichier); got != "fr-mac" {
		t.Errorf("layout %q", got)
	}
	if got := readTrimmed(s.bootFile("usb.vid")); got != "0x1D6B" {
		t.Errorf("vid %q", got)
	}
}

// The time zone is applied only in manual mode: in automatic mode Rigel picks it.
func TestDeviceSettingsZoneOnlyInManualMode(t *testing.T) {
	s := newDeviceSandbox(t)
	save := Sauvegarde{Version: 5, Fuseau: "auto", ReglagesBoitier: ReglagesBoitier{Timezone: "Europe/Paris"}}
	if _, err := Restaurer(save); err != nil {
		t.Fatal(err)
	}
	if s.zone != "UTC" {
		t.Errorf("zone %q", s.zone)
	}
}

func TestDeviceSettingsRefused(t *testing.T) {
	long := strings.Repeat("x", 300)
	key := []proto.ShortcutKey{{Code: "KeyA", Label: "A"}}
	for name, bad := range map[string]ReglagesBoitier{
		"hostname with slash":    {Hostname: "a/b"},
		"hostname with newline":  {Hostname: "a\nb"},
		"long hostname":          {Hostname: strings.Repeat("a", 64)},
		"web title newline":      {WebTitle: "a\nb"},
		"long web title":         {WebTitle: long},
		"zone path":              {Timezone: "../../etc/passwd"},
		"unknown zone":           {Timezone: "Mars/Olympus"},
		"layout":                 {KeyboardLayout: "de"},
		"jiggler":                {MouseJiggler: "circle"},
		"leader key":             {LeaderKey: "a b"},
		"shortcut without keys":  {Shortcuts: []proto.Shortcut{{ID: "a"}}},
		"shortcut key code":      {Shortcuts: []proto.Shortcut{{ID: "a", Keys: []proto.ShortcutKey{{Code: "a;b"}}}}},
		"shortcut id":            {Shortcuts: []proto.Shortcut{{ID: "../a", Keys: key}}},
		"shortcut label":         {Shortcuts: []proto.Shortcut{{ID: "a", Keys: []proto.ShortcutKey{{Code: "KeyA", Label: long}}}}},
		"too many shortcuts":     {Shortcuts: make([]proto.Shortcut, 201)},
		"mac":                    {WakeOnLAN: []CibleReveil{{MAC: "nope"}}},
		"mac name newline":       {WakeOnLAN: []CibleReveil{{MAC: "AA:BB:CC:DD:EE:FF", Name: "a\n11:22:33:44:55:66"}}},
		"usb vid":                {USBIdentity: &IdentiteUSB{Vid: "0x12345"}},
		"usb string":             {USBIdentity: &IdentiteUSB{Product: "a\nb"}},
		"long usb string":        {USBIdentity: &IdentiteUSB{Manufacturer: strings.Repeat("a", 65)}},
		"disk inquiry":           {DiskInquiry: strings.Repeat("a", 29)},
		"disk inquiry not ascii": {DiskInquiryCdrom: "café"},
		"uac2 name":              {UAC2Name: strings.Repeat("a", 65)},
		"pointer mode":           {PointerMode: "relative"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newDeviceSandbox(t)
			s.configure(t)
			save := Sauvegarde{Version: 5, Confiance: "autonome", ReglagesBoitier: bad}
			if _, err := Restaurer(save); err == nil {
				t.Fatal("accepted")
			}
			if got := readTrimmed(FichierConfiance); got != "<absent>" {
				t.Errorf("a refused file wrote the trust level %q", got)
			}
			if got := readTrimmed(disposition.Fichier); got != "fr-mac" {
				t.Errorf("a refused file changed the layout: %q", got)
			}
		})
	}
}

// Values the firmware would not accept back are left out of the export, so that
// an export can always be restored.
func TestDeviceSettingsExportSkipsInvalidValues(t *testing.T) {
	s := newDeviceSandbox(t)
	s.write(t, filepath.Join(s.etc, "hostname"), "under_score")
	s.write(t, s.kvm("cache/wol"), "garbage\nAA:BB:CC:DD:EE:FF\n")
	s.write(t, s.bootFile("usb.vid"), "vendor\n")
	s.write(t, s.bootFile("usb.product"), "Keyboard\n")
	s.write(t, s.bootFile("usb.hid2_mode"), "absolute-android\n")
	s.write(t, s.kvm("mouse-jiggler"), "")
	save := Exporter()
	want := ReglagesBoitier{
		WakeOnLAN:    []CibleReveil{{MAC: "AA:BB:CC:DD:EE:FF"}},
		USBIdentity:  &IdentiteUSB{Product: "Keyboard"},
		PointerMode:  "digitizer-stylus",
		MouseJiggler: "relative",
	}
	if !reflect.DeepEqual(save.ReglagesBoitier, want) {
		t.Fatalf("exported %+v", save.ReglagesBoitier)
	}
	if _, err := Restaurer(save); err != nil {
		t.Fatal(err)
	}
}

func TestReadSettingsFile(t *testing.T) {
	ok := `{"rigel_settings":5,"hostname":"kvm","usb_identity":{"vid":"0x1D6B"},"challenge":"c1"}`
	save, challenge, err := lireSauvegarde(strings.NewReader(ok))
	if err != nil || challenge != "c1" || save.Hostname != "kvm" || save.USBIdentity == nil {
		t.Fatalf("%+v %q %v", save, challenge, err)
	}
	for name, body := range map[string]string{
		"unknown key":        `{"rigel_settings":5,"root_password":"x"}`,
		"unknown nested key": `{"rigel_settings":5,"usb_identity":{"path":"/etc/shadow"}}`,
		"trailing data":      `{"rigel_settings":5}{}`,
		"not json":           `hello`,
		"wrong type":         `{"rigel_settings":5,"https_only":"yes"}`,
	} {
		if _, _, err := lireSauvegarde(strings.NewReader(body)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	// Files written before version 5 keep restoring as they did.
	if _, _, err := lireSauvegarde(strings.NewReader(`{"rigel_settings":1,"something_old":true}`)); err != nil {
		t.Errorf("old file refused: %v", err)
	}
}

func TestRestoreNeedsConfirmation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	asked := 0
	confirm := func(_ *gin.Context, challenge string) error {
		asked++
		if challenge != "good" {
			return errors.New("refused")
		}
		return nil
	}
	post := func(t *testing.T, authorize func(*gin.Context, string) error, body string) string {
		t.Helper()
		r := gin.New()
		RoutesBoitier(r.Group("/api/rigel"), authorize)
		req := httptest.NewRequest(http.MethodPost, "/api/rigel/backup", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Body.String()
	}
	for name, c := range map[string]struct {
		authorize func(*gin.Context, string) error
		body      string
		written   bool
		asked     int
	}{
		"no challenge":    {confirm, `{"rigel_settings":5,"hostname":"new"}`, false, 1},
		"wrong challenge": {confirm, `{"rigel_settings":5,"hostname":"new","challenge":"bad"}`, false, 1},
		"good challenge":  {confirm, `{"rigel_settings":5,"hostname":"new","challenge":"good"}`, true, 1},
		"old file":        {confirm, `{"rigel_settings":4,"screen":{"theme":"2"}}`, false, 1},
		"no check wired":  {nil, `{"rigel_settings":5,"hostname":"new","challenge":"good"}`, false, 0},
		// A file that is refused anyway must not use up the confirmation.
		"invalid file": {confirm, `{"rigel_settings":5,"hostname":"a/b","challenge":"good"}`, false, 0},
	} {
		t.Run(name, func(t *testing.T) {
			s := newDeviceSandbox(t)
			asked = 0
			body := post(t, c.authorize, c.body)
			got := readTrimmed(filepath.Join(s.etc, "hostname"))
			if (got == "new") != c.written {
				t.Errorf("hostname %q, answer %s", got, body)
			}
			if readTrimmed(FichierReglagesEcran) != "<absent>" {
				t.Errorf("screen settings written: %s", body)
			}
			if asked != c.asked {
				t.Errorf("confirmation asked %d times, want %d", asked, c.asked)
			}
		})
	}
}
