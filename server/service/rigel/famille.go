package rigel

import (
	"regexp"
	"strconv"
	"strings"
)

// Nom à afficher pour l'ordinateur branché en USB (02/12, demande d'Emm :
// « MacBook Pro », « Mac mini », « PC Windows », rien de plus). Tiré de ce
// que la sonde a vu (hote.go) : le modèle Bonjour d'abord (« MacBookPro18,2 »,
// « Mac14,3 »), puis le nom DHCP (« Emms-MacBook-Pro », « DESKTOP-4F2K9QA »).
// Rien de sûr : chaîne vide, l'écran garde « Ordinateur ».

// Anciens identifiants Apple : la famille est dans le nom (« MacBookPro18,2 »).
// L'ordre compte : « MacBookPro » et « MacBookAir » avant « MacBook », « iMacPro »
// avant « iMac ».
var prefixesMac = []struct{ prefixe, nom string }{
	{"MacBookPro", "MacBook Pro"},
	{"MacBookAir", "MacBook Air"},
	{"MacBook", "MacBook"},
	{"Macmini", "Mac mini"},
	{"iMacPro", "iMac Pro"},
	{"iMac", "iMac"},
	{"MacPro", "Mac Pro"},
}

// Identifiants « MacN,M » (depuis 2022, Mac Studio M1 : Mac13,1) : la famille
// n'est plus dans le nom. Table relevée sur les fiches techniques d'Apple
// (support.apple.com, « Identify your Mac model ») ; un identifiant absent
// donne seulement « Mac ».
var identifiantsMac = map[string]string{
	"Mac13,1": "Mac Studio", "Mac13,2": "Mac Studio",
	"Mac14,2": "MacBook Air", "Mac14,15": "MacBook Air",
	"Mac14,3": "Mac mini", "Mac14,12": "Mac mini",
	"Mac14,5": "MacBook Pro", "Mac14,6": "MacBook Pro", "Mac14,7": "MacBook Pro",
	"Mac14,9": "MacBook Pro", "Mac14,10": "MacBook Pro",
	"Mac14,8":  "Mac Pro",
	"Mac14,13": "Mac Studio", "Mac14,14": "Mac Studio",
	"Mac15,3": "MacBook Pro", "Mac15,6": "MacBook Pro", "Mac15,7": "MacBook Pro",
	"Mac15,8": "MacBook Pro", "Mac15,9": "MacBook Pro", "Mac15,10": "MacBook Pro",
	"Mac15,11": "MacBook Pro",
	"Mac15,4":  "iMac", "Mac15,5": "iMac",
	"Mac15,12": "MacBook Air", "Mac15,13": "MacBook Air",
	"Mac15,14": "Mac Studio",
	"Mac16,1":  "MacBook Pro", "Mac16,5": "MacBook Pro", "Mac16,6": "MacBook Pro",
	"Mac16,7": "MacBook Pro", "Mac16,8": "MacBook Pro",
	"Mac16,2": "iMac", "Mac16,3": "iMac",
	"Mac16,9":  "Mac Studio",
	"Mac16,10": "Mac mini", "Mac16,11": "Mac mini",
	"Mac16,12": "MacBook Air", "Mac16,13": "MacBook Air",
}

var reIdentifiantMac = regexp.MustCompile(`^Mac\d+,\d+$`)

// Mots du nom DHCP que macOS donne par défaut (« Emms-MacBook-Pro »,
// « Mac-mini-de-Emm ») : séparés par des tirets, comparés sans casse.
var motsDHCP = []struct{ mots, nom string }{
	{"macbook-pro", "MacBook Pro"},
	{"macbook-air", "MacBook Air"},
	{"mac-mini", "Mac mini"},
	{"mac-studio", "Mac Studio"},
	{"mac-pro", "Mac Pro"},
	{"imac", "iMac"},
	{"macbook", "MacBook"},
}

// Mots entiers du nom réseau abrégé par macOS.
var abreviationsMac = map[string]string{
	"mbp": "MacBook Pro", "mba": "MacBook Air", "macbookpro": "MacBook Pro", "macbookair": "MacBook Air",
	"macmini": "Mac mini", "macstudio": "Mac Studio", "macpro": "Mac Pro",
}

// Noms donnés par Windows à l'installation : « DESKTOP- » ou « LAPTOP- » suivi
// de 7 caractères (Windows 10 et 11), « WIN- » sur Windows Server.
var reWindows = regexp.MustCompile(`(?i)^(desktop|laptop|win)-[a-z0-9]{6,}$`)

// FamilleMac : « MacBook Pro » pour « MacBookPro18,2 » ; « Mac » pour un
// identifiant récent inconnu de la table ; vide si ce n'est pas un Mac.
func FamilleMac(modele string) string {
	m := strings.TrimSpace(modele)
	if m == "" {
		return ""
	}
	if n, ok := identifiantsMac[m]; ok {
		return n
	}
	if reIdentifiantMac.MatchString(m) {
		return "Mac"
	}
	for _, p := range prefixesMac {
		if strings.HasPrefix(m, p.prefixe) && len(m) > len(p.prefixe) {
			// Le reste est « 18,2 » : chiffres et une virgule seulement.
			reste := m[len(p.prefixe):]
			if i := strings.IndexByte(reste, ','); i > 0 {
				if _, e1 := strconv.Atoi(reste[:i]); e1 == nil {
					if _, e2 := strconv.Atoi(reste[i+1:]); e2 == nil {
						return p.nom
					}
				}
			}
		}
	}
	return ""
}

// Appareils mobiles d'Apple (03/12, l'iPad d'Emm affichait « HDMI ») :
// identifiant de modèle « iPad16,3 », « iPhone18,2 » (même forme que
// « MacBookPro18,2 »), ou nom donné par iOS (« iPad », « iPhone-de-Emm »).
var reIdentifiantMobile = regexp.MustCompile(`^(iPad|iPhone)\d+,\d+$`)

var mobilesApple = []struct{ mot, nom, systeme string }{
	{"ipad", "iPad", "iPadOS"},
	{"iphone", "iPhone", "iOS"},
}

// AffichageHote : nom court et système (« macOS », « iPadOS », « iOS »,
// « Windows », ou vide).
func AffichageHote(h Hote) (nom, systeme string) {
	if n := FamilleMac(h.Modele); n != "" {
		return n, "macOS"
	}
	if m := reIdentifiantMobile.FindStringSubmatch(strings.TrimSpace(h.Modele)); m != nil {
		for _, a := range mobilesApple {
			if strings.EqualFold(m[1], a.mot) {
				return a.nom, a.systeme
			}
		}
	}
	d := strings.ToLower(strings.TrimSpace(h.NomDHCP))
	if d == "" {
		d = strings.ToLower(strings.TrimSpace(h.NomBonjour))
		d = strings.ReplaceAll(d, " ", "-")
	}
	if d == "" {
		return "", ""
	}
	if reWindows.MatchString(d) {
		return "PC Windows", "Windows"
	}
	for _, a := range mobilesApple {
		if strings.Contains(d, a.mot) {
			return a.nom, a.systeme
		}
	}
	for _, m := range motsDHCP {
		if strings.Contains(d, m.mots) {
			return m.nom, "macOS"
		}
	}
	// Abréviations : macOS raccourcit le nom réseau quand le nom de
	// l'ordinateur est long ; mesuré le 02/12 sur le Mac d'Emm : « Emms-MBP ».
	for _, mot := range strings.FieldsFunc(d, func(r rune) bool { return r == '-' || r == '.' || r == '_' || r == ' ' }) {
		if n, ok := abreviationsMac[mot]; ok {
			return n, "macOS"
		}
	}
	return "", ""
}
