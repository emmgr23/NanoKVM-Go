// Package disposition : disposition du clavier de l'ordinateur piloté, pour
// taper du texte (coller depuis la page web, type_text du MCP, pont des
// applications Rigel). Le boîtier envoie des codes de touche HID, pas des
// caractères : l'ordinateur les lit avec SA disposition. Avec un Mac réglé en
// français (AZERTY), le texte tapé avec la table américaine de Sipeed sortait
// faux (« a » devenait « q », les chiffres sortaient en « &é" »).
//
// « us » (par défaut) laisse la table de Sipeed ; « fr-mac » suit la
// disposition « Français » de macOS sur un clavier ISO.
package disposition

import (
	"os"
	"strings"
)

// Fichier : le nom de la disposition choisie sur la page web.
var Fichier = "/etc/kvm/rigel_layout"

// Modificateurs HID (octet 0 du rapport clavier) : Ctrl 0x01, Maj 0x02,
// Alt/Option 0x04, Cmd 0x08 (côté gauche).
const (
	Maj = 0x02
	Alt = 0x04
)

// Frappe : un appui (modificateurs et code de touche HID), relâché ensuite.
type Frappe struct {
	Mod, Code byte
}

// Noms connus, montrés sur la page web.
var Noms = []string{"us", "fr-mac"}

// Courante : la disposition choisie ; « us » si le fichier manque ou est inconnu.
func Courante() string {
	b, err := os.ReadFile(Fichier)
	if err != nil {
		return "us"
	}
	n := strings.TrimSpace(string(b))
	for _, k := range Noms {
		if n == k {
			return n
		}
	}
	return "us"
}

// Choisir : écrit la disposition ; faux si le nom est inconnu.
func Choisir(nom string) bool {
	for _, k := range Noms {
		if nom == k {
			return os.WriteFile(Fichier, []byte(nom+"\n"), 0o644) == nil
		}
	}
	return false
}

// Frappes : les appuis qui donnent `r` dans la disposition `nom`. Faux pour
// « us » (l'appelant garde sa table) et pour un caractère absent de la table.
func Frappes(nom string, r rune) ([]Frappe, bool) {
	if nom != "fr-mac" {
		return nil, false
	}
	f, ok := frMac[r]
	return f, ok
}

// Codes HID par position (noms de la disposition américaine) : table 10 de
// « HID Usage Tables 1.5 ». Sur un clavier ISO, 0x64 est la touche à droite
// de Maj gauche et 0x35 celle à gauche de 1.
const (
	kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM = 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10
	kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ = 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d
	k1, k2, k3, k4, k5, k6, k7, k8, k9, k0             = 0x1e, 0x1f, 0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27
	kEntree, kTab, kEspace                             = 0x28, 0x2b, 0x2c
	kMoins, kEgal, kCrochetG, kCrochetD, kHashISO      = 0x2d, 0x2e, 0x2f, 0x30, 0x32
	kPointVirgule, kApostrophe, kGrave                 = 0x33, 0x34, 0x35
	kVirgule, kPoint, kBarre, kISO                     = 0x36, 0x37, 0x38, 0x64
)

func un(mod, code byte) []Frappe { return []Frappe{{mod, code}} }

// Touche morte puis la lettre : « ê » = ^ puis e.
func morte(mod, code byte, suite []Frappe) []Frappe {
	return append([]Frappe{{mod, code}}, suite...)
}

// frMac : disposition « Français » de macOS (ISO), relevée sur le clavier
// d'un Mac ; à confirmer sur le Mac d'Emm avec la ligne de test de la page
// Lien avec le Mac (les deux touches ISO, 0x35 et 0x64, sont échangées par
// macOS quand il prend le clavier du boîtier pour un clavier ANSI). Rangée des chiffres :
// & é " ' ( § è ! ç à ) - en minuscule, les chiffres avec Maj.
var frMac = func() map[rune][]Frappe {
	m := map[rune][]Frappe{}
	// Lettres : AZERTY, A et Q, Z et W échangés, M à la place de « ; ».
	lettres := map[rune]byte{
		'a': kQ, 'b': kB, 'c': kC, 'd': kD, 'e': kE, 'f': kF, 'g': kG, 'h': kH, 'i': kI,
		'j': kJ, 'k': kK, 'l': kL, 'm': kPointVirgule, 'n': kN, 'o': kO, 'p': kP, 'q': kA,
		'r': kR, 's': kS, 't': kT, 'u': kU, 'v': kV, 'w': kZ, 'x': kX, 'y': kY, 'z': kW,
	}
	for r, c := range lettres {
		m[r] = un(0, c)
		m[r-'a'+'A'] = un(Maj, c)
	}
	chiffres := []byte{k0, k1, k2, k3, k4, k5, k6, k7, k8, k9}
	for i, c := range chiffres {
		m[rune('0'+i)] = un(Maj, c)
	}
	simples := map[rune][]Frappe{
		'&': un(0, k1), 'é': un(0, k2), '"': un(0, k3), '\'': un(0, k4), '(': un(0, k5),
		'§': un(0, k6), 'è': un(0, k7), '!': un(0, k8), 'ç': un(0, k9), 'à': un(0, k0),
		')': un(0, kMoins), '°': un(Maj, kMoins), '-': un(0, kEgal), '_': un(Maj, kEgal),
		'$': un(0, kCrochetD), '*': un(Maj, kCrochetD),
		'ù': un(0, kApostrophe), '%': un(Maj, kApostrophe),
		'£': un(Maj, kHashISO),
		',': un(0, kM), '?': un(Maj, kM),
		';': un(0, kVirgule), '.': un(Maj, kVirgule),
		':': un(0, kPoint), '/': un(Maj, kPoint),
		'=': un(0, kBarre), '+': un(Maj, kBarre),
		'@': un(0, kGrave), '#': un(Maj, kGrave),
		'<': un(0, kISO), '>': un(Maj, kISO),
		// Avec Option (disposition Français de macOS).
		'{': un(Alt, k5), '}': un(Alt, kMoins),
		'[': un(Alt|Maj, k5), ']': un(Alt|Maj, kMoins),
		'|': un(Alt|Maj, kL), '\\': un(Alt|Maj, kPoint),
		'€': un(Alt, kCrochetD),
		' ': un(0, kEspace), '\n': un(0, kEntree), '\t': un(0, kTab),
		// Touches mortes : ^ et ` suivis d'une espace donnent le caractère seul.
		'^': morte(0, kCrochetG, un(0, kEspace)),
		'`': morte(0, kHashISO, un(0, kEspace)),
		'~': morte(Alt, kN, un(0, kEspace)),
	}
	for r, f := range simples {
		m[r] = f
	}
	// Voyelles accentuées par touche morte : ^ (circonflexe), ¨ (Maj+^), ` (grave).
	for _, v := range []struct {
		lettre rune
		circ   rune
		trema  rune
		grave  rune
	}{
		{'a', 'â', 'ä', 0}, {'e', 'ê', 'ë', 0}, {'i', 'î', 'ï', 'ì'}, {'o', 'ô', 'ö', 'ò'}, {'u', 'û', 'ü', 0},
	} {
		base := m[v.lettre]
		m[v.circ] = morte(0, kCrochetG, base)
		m[v.trema] = morte(Maj, kCrochetG, base)
		if v.grave != 0 {
			m[v.grave] = morte(0, kHashISO, base)
		}
		// Majuscules accentuées : en Latin-1, Â est â moins 0x20, comme A et a.
		baseMaj := m[v.lettre-'a'+'A']
		m[v.circ-'a'+'A'] = morte(0, kCrochetG, baseMaj)
	}
	return m
}()
