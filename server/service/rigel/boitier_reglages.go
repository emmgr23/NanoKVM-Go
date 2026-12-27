package rigel

// Device settings in the settings backup (version 5): what has to be set by
// hand again after a reflash and is neither a secret, code nor a machine
// identity. Every value is checked on export and on import with the same rule,
// so that an export can always be restored, and every path is fixed here.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"NanoKVM-Server/proto"
	"NanoKVM-Server/service/disposition"
)

// DossierEtc is /etc; tests point it elsewhere. Files under /boot use
// DossierBoot.
var DossierEtc = "/etc"

var (
	zoneActuelle  = fuseauSysteme
	appliquerZone = reglerFuseauSysteme
)

const (
	maxShortcuts    = 200
	maxShortcutKeys = 16
	maxWakeTargets  = 100
)

var (
	reHostname   = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
	reZone       = regexp.MustCompile(`^[A-Za-z0-9_+-]+(/[A-Za-z0-9_+-]+){0,2}$`)
	reKeyCode    = regexp.MustCompile(`^[A-Za-z0-9]{1,32}$`)
	reShortcutID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	reMAC        = regexp.MustCompile(`^([0-9A-F]{2}:){5}[0-9A-F]{2}$`)
	reHexUSB     = regexp.MustCompile(`^0x[0-9A-Fa-f]{1,4}$`)
)

type CibleReveil struct {
	MAC  string `json:"mac"`
	Name string `json:"name,omitempty"`
}

type IdentiteUSB struct {
	Vid          string `json:"vid,omitempty"`
	Pid          string `json:"pid,omitempty"`
	BcdDevice    string `json:"bcd_device,omitempty"`
	SerialNumber string `json:"serial_number,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	Product      string `json:"product,omitempty"`
}

// ReglagesBoitier is the version 5 part of a settings file. An absent setting
// means "default", except the host name and the time zone, which then stay.
type ReglagesBoitier struct {
	Hostname         string           `json:"hostname,omitempty"`
	WebTitle         string           `json:"web_title,omitempty"`
	Timezone         string           `json:"timezone,omitempty"`
	KeyboardLayout   string           `json:"keyboard_layout,omitempty"`
	HTTPSOnly        bool             `json:"https_only,omitempty"`
	MouseJiggler     string           `json:"mouse_jiggler,omitempty"`
	Shortcuts        []proto.Shortcut `json:"shortcuts,omitempty"`
	LeaderKey        string           `json:"leader_key,omitempty"`
	WakeOnLAN        []CibleReveil    `json:"wake_on_lan,omitempty"`
	USBIdentity      *IdentiteUSB     `json:"usb_identity,omitempty"`
	DiskInquiry      string           `json:"disk_inquiry,omitempty"`
	DiskInquiryCdrom string           `json:"disk_inquiry_cdrom,omitempty"`
	UAC2Name         string           `json:"uac2_name,omitempty"`
	PointerMode      string           `json:"pointer_mode,omitempty"`
}

func fichierKVM(nom string) string { return filepath.Join(DossierEtc, "kvm", nom) }

// texte accepts valid UTF-8 without control characters, up to max characters.
func texte(max int) func(string) bool {
	return func(v string) bool {
		return utf8.ValidString(v) && utf8.RuneCountInString(v) <= max && strings.IndexFunc(v, unicode.IsControl) < 0
	}
}

// inquiry is the SCSI inquiry string: up to 28 printable ASCII characters.
func inquiry(v string) bool {
	return len(v) <= 28 && strings.IndexFunc(v, func(r rune) bool { return r < 0x20 || r > 0x7e }) < 0
}

func parmi(valeurs ...string) func(string) bool {
	return func(v string) bool { return slices.Contains(valeurs, v) }
}

func nomHote(v string) bool { return reHostname.MatchString(v) }

func zoneAcceptee(v string) bool {
	if !reZone.MatchString(v) {
		return false
	}
	_, err := time.LoadLocation(v)
	return err == nil
}

// ligne is one setting kept as a single value in a file of its own.
type ligne struct {
	nom     string // name in the list of restored parts
	chemin  string
	valeur  *string
	accepte func(string) bool
	fin     string // what the firmware writes after the value
}

func (r *ReglagesBoitier) lignes(usb *IdentiteUSB) []ligne {
	boot := func(n string) string { return filepath.Join(DossierBoot, n) }
	hex := reHexUSB.MatchString
	return []ligne{
		{"web_title", fichierKVM("web-title"), &r.WebTitle, texte(256), ""},
		{"keyboard_layout", disposition.Fichier, &r.KeyboardLayout, parmi(disposition.Noms...), "\n"},
		{"mouse_jiggler", fichierKVM("mouse-jiggler"), &r.MouseJiggler, parmi("relative", "absolute"), ""},
		{"leader_key", fichierKVM("leader-key"), &r.LeaderKey, reKeyCode.MatchString, ""},
		{"usb", boot("usb.vid"), &usb.Vid, hex, "\n"},
		{"usb", boot("usb.pid"), &usb.Pid, hex, "\n"},
		{"usb", boot("usb.bcddevice"), &usb.BcdDevice, hex, "\n"},
		{"usb", boot("usb.serialnumber"), &usb.SerialNumber, texte(64), "\n"},
		{"usb", boot("usb.manufacturer"), &usb.Manufacturer, texte(64), "\n"},
		{"usb", boot("usb.product"), &usb.Product, texte(64), "\n"},
		{"usb", boot("disk.inquiry_string"), &r.DiskInquiry, inquiry, "\n"},
		{"usb", boot("disk.inquiry_string_cdrom"), &r.DiskInquiryCdrom, inquiry, "\n"},
		{"usb", boot("uac2.function_name"), &r.UAC2Name, texte(64), "\n"},
		{"pointer_mode", boot("usb.hid2_mode"), &r.PointerMode, parmi("absolute", "digitizer-stylus", "touch-screen"), "\n"},
	}
}

func raccourciAccepte(s proto.Shortcut) bool {
	if !reShortcutID.MatchString(s.ID) || len(s.Keys) == 0 || len(s.Keys) > maxShortcutKeys {
		return false
	}
	etiquette := texte(32)
	for _, k := range s.Keys {
		if !reKeyCode.MatchString(k.Code) || !etiquette(k.Label) {
			return false
		}
	}
	return true
}

func cibleAcceptee(c CibleReveil) bool {
	return reMAC.MatchString(c.MAC) && texte(128)(c.Name)
}

type fichierRaccourcis struct {
	Shortcuts []proto.Shortcut `json:"shortcuts"`
}

// lireReglagesBoitier reads the device settings, leaving out whatever an import
// would refuse. manual says whether the time zone was chosen by hand.
func lireReglagesBoitier(manual bool) ReglagesBoitier {
	var r ReglagesBoitier
	var usb IdentiteUSB
	for _, l := range r.lignes(&usb) {
		b, err := os.ReadFile(l.chemin)
		if err != nil {
			continue
		}
		v := strings.TrimSpace(string(b))
		switch {
		case l.valeur == &r.MouseJiggler && v == "":
			v = "relative" // an empty file enables the jiggler in its default mode
		case l.valeur == &r.PointerMode && v == "absolute-android":
			v = "digitizer-stylus" // former name of the mode
		}
		if v != "" && l.accepte(v) {
			*l.valeur = v
		}
	}
	if usb != (IdentiteUSB{}) {
		r.USBIdentity = &usb
	}
	if v := lireFichierTexte(filepath.Join(DossierEtc, "hostname")); nomHote(v) {
		r.Hostname = v
	}
	if v := zoneActuelle(); manual && zoneAcceptee(v) {
		r.Timezone = v
	}
	_, err := os.Stat(fichierKVM("rigel_https_only"))
	r.HTTPSOnly = err == nil

	var raccourcis fichierRaccourcis
	if b, err := os.ReadFile(fichierKVM("shortcuts.json")); err == nil && json.Unmarshal(b, &raccourcis) == nil {
		for _, s := range raccourcis.Shortcuts {
			if raccourciAccepte(s) && len(r.Shortcuts) < maxShortcuts {
				r.Shortcuts = append(r.Shortcuts, s)
			}
		}
	}
	// One "MAC name" per line.
	if b, err := os.ReadFile(fichierKVM("cache/wol")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			mac, nom, _ := strings.Cut(strings.TrimSpace(l), " ")
			c := CibleReveil{MAC: mac, Name: strings.TrimSpace(nom)}
			if cibleAcceptee(c) && len(r.WakeOnLAN) < maxWakeTargets {
				r.WakeOnLAN = append(r.WakeOnLAN, c)
			}
		}
	}
	return r
}

// valider refuses the whole file on the first value that is not accepted.
func (r *ReglagesBoitier) valider() error {
	refuse := func(nom string) error { return fmt.Errorf("%s not accepted", nom) }
	var usb IdentiteUSB
	if r.USBIdentity != nil {
		usb = *r.USBIdentity
	}
	for _, l := range r.lignes(&usb) {
		if *l.valeur != "" && !l.accepte(*l.valeur) {
			return refuse(filepath.Base(l.chemin))
		}
	}
	if r.Hostname != "" && !nomHote(r.Hostname) {
		return refuse("host name")
	}
	if r.Timezone != "" && !zoneAcceptee(r.Timezone) {
		return refuse("time zone")
	}
	if len(r.Shortcuts) > maxShortcuts || slices.ContainsFunc(r.Shortcuts, func(s proto.Shortcut) bool { return !raccourciAccepte(s) }) {
		return refuse("shortcuts")
	}
	if len(r.WakeOnLAN) > maxWakeTargets || slices.ContainsFunc(r.WakeOnLAN, func(c CibleReveil) bool { return !cibleAcceptee(c) }) {
		return refuse("wake on LAN list")
	}
	return nil
}

// ecrireReglage writes a setting with the permissions the firmware uses, or
// removes it.
func ecrireReglage(chemin string, present bool, contenu string) error {
	if present {
		if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
			return err
		}
	}
	return ecrireOuEffacer(chemin, present, contenu)
}

// restaurer writes validated settings and returns the names of the restored
// parts. manual says whether the file asks for a time zone chosen by hand.
// Most USB settings, HTTPS only and the jiggler are read at start-up.
func (r *ReglagesBoitier) restaurer(manual bool) ([]string, error) {
	var faits []string
	noter := func(nom string) {
		if !slices.Contains(faits, nom) {
			faits = append(faits, nom)
		}
	}
	if r.Hostname != "" {
		for _, chemin := range []string{filepath.Join(DossierBoot, "hostname"), filepath.Join(DossierEtc, "hostname")} {
			if err := ecrireReglage(chemin, true, r.Hostname); err != nil {
				return faits, err
			}
		}
		noter("hostname")
	}
	if r.Timezone != "" && manual {
		// The list already names the time zone, with its mode.
		if err := appliquerZone(r.Timezone); err != nil {
			return faits, err
		}
	}
	var usb IdentiteUSB
	if r.USBIdentity != nil {
		usb = *r.USBIdentity
	}
	for _, l := range r.lignes(&usb) {
		if err := ecrireReglage(l.chemin, *l.valeur != "", *l.valeur+l.fin); err != nil {
			return faits, err
		}
		noter(l.nom)
	}
	if err := ecrireReglage(fichierKVM("rigel_https_only"), r.HTTPSOnly, ""); err != nil {
		return faits, err
	}
	noter("https_only")

	var raccourcis []byte
	if len(r.Shortcuts) > 0 {
		var err error
		if raccourcis, err = json.Marshal(fichierRaccourcis{r.Shortcuts}); err != nil {
			return faits, err
		}
	}
	if err := ecrireReglage(fichierKVM("shortcuts.json"), len(r.Shortcuts) > 0, string(raccourcis)); err != nil {
		return faits, err
	}
	noter("shortcuts")

	var wol strings.Builder
	for _, c := range r.WakeOnLAN {
		wol.WriteString(strings.TrimSpace(c.MAC+" "+c.Name) + "\n")
	}
	if err := ecrireReglage(fichierKVM("cache/wol"), len(r.WakeOnLAN) > 0, wol.String()); err != nil {
		return faits, err
	}
	noter("wake_on_lan")
	return faits, nil
}
