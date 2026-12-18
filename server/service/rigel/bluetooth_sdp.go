package rigel

// Partie protocole du Bluetooth HID (F8) : enregistrements SDP, rapports
// HID, événements de gestion. Rien ici n'ouvre de socket, tout se teste sur
// un ordinateur sans Bluetooth. Repris de kvm_ui/scripts/bt/bt_hid_demo.py
// de Sipeed (vérifié par eux sur le noyau 4.19 et la puce AIC8800), avec en
// plus : une souris absolue (rapport 3), un enregistrement PnP (0x1200, lu
// par macOS), le filtrage des attributs et l'état de continuation SDP.

import (
	"encoding/binary"
	"errors"
)

const (
	psmSDP          = 0x0001
	psmHIDControle  = 0x0011
	psmHIDInterrupt = 0x0013

	rapportClavier = 0x01
	rapportRelatif = 0x02
	rapportAbsolu  = 0x03

	poigneeHID = 0x00010001
	poigneePnP = 0x00010002
)

// descripteurBT : clavier (rapport 1, comme le clavier USB de Sipeed), souris
// relative (2) et souris absolue (3, X et Y de 0 à 32767 comme /dev/hidg2).
var descripteurBT = []byte{
	// Clavier
	0x05, 0x01, 0x09, 0x06, 0xA1, 0x01, 0x85, rapportClavier,
	0x05, 0x07, 0x19, 0xE0, 0x29, 0xE7, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x08, 0x81, 0x02,
	0x95, 0x01, 0x75, 0x08, 0x81, 0x03,
	0x95, 0x05, 0x75, 0x01, 0x05, 0x08, 0x19, 0x01, 0x29, 0x05, 0x91, 0x02,
	0x95, 0x01, 0x75, 0x03, 0x91, 0x03,
	0x95, 0x06, 0x75, 0x08, 0x15, 0x00, 0x25, 0xE7, 0x05, 0x07, 0x19, 0x00, 0x29, 0xE7, 0x81, 0x00,
	0xC0,
	// Souris relative
	0x05, 0x01, 0x09, 0x02, 0xA1, 0x01, 0x85, rapportRelatif, 0x09, 0x01, 0xA1, 0x00,
	0x05, 0x09, 0x19, 0x01, 0x29, 0x03, 0x15, 0x00, 0x25, 0x01, 0x95, 0x03, 0x75, 0x01, 0x81, 0x02,
	0x95, 0x01, 0x75, 0x05, 0x81, 0x03,
	0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x09, 0x38, 0x15, 0x81, 0x25, 0x7F, 0x75, 0x08, 0x95, 0x03, 0x81, 0x06,
	0xC0, 0xC0,
	// Souris absolue
	0x05, 0x01, 0x09, 0x02, 0xA1, 0x01, 0x85, rapportAbsolu, 0x09, 0x01, 0xA1, 0x00,
	0x05, 0x09, 0x19, 0x01, 0x29, 0x03, 0x15, 0x00, 0x25, 0x01, 0x95, 0x03, 0x75, 0x01, 0x81, 0x02,
	0x95, 0x01, 0x75, 0x05, 0x81, 0x03,
	0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x16, 0x00, 0x00, 0x26, 0xFF, 0x7F, 0x75, 0x10, 0x95, 0x02, 0x81, 0x02,
	0x09, 0x38, 0x15, 0x81, 0x25, 0x7F, 0x75, 0x08, 0x95, 0x01, 0x81, 0x06,
	0xC0, 0xC0,
}

// Rapports envoyés sur le canal d'interruption : 0xA1 = DATA | Input.

// RapportClavierBT : rapport clavier USB de 8 octets (modificateurs, réservé,
// 6 touches) vers le rapport Bluetooth 1.
func RapportClavierBT(usb []byte) ([]byte, error) {
	if len(usb) != 8 {
		return nil, errors.New("keyboard report must be 8 bytes")
	}
	return append([]byte{0xA1, rapportClavier}, usb...), nil
}

// RapportRelatifBT : rapport de /dev/hidg1 (boutons, dx, dy, molette).
func RapportRelatifBT(usb []byte) ([]byte, error) {
	if len(usb) != 4 {
		return nil, errors.New("relative mouse report must be 4 bytes")
	}
	return append([]byte{0xA1, rapportRelatif}, usb...), nil
}

// RapportAbsoluBT : rapport de /dev/hidg2 (identifiant, boutons, X et Y sur 2
// octets petit-boutistes, molette) vers le rapport Bluetooth 3. Le stylet
// (identifiant 2) a la même forme et devient une souris absolue.
func RapportAbsoluBT(usb []byte) ([]byte, error) {
	if len(usb) != 7 {
		return nil, errors.New("absolute report must be 7 bytes")
	}
	return append([]byte{0xA1, rapportAbsolu}, usb[1:]...), nil
}

// --- Éléments de données SDP ---

func sdpU8(v uint8) []byte   { return []byte{0x08, v} }
func sdpU16(v uint16) []byte { return []byte{0x09, byte(v >> 8), byte(v)} }
func sdpU32(v uint32) []byte {
	return []byte{0x0A, byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
}
func sdpBool(v bool) []byte {
	if v {
		return []byte{0x28, 1}
	}
	return []byte{0x28, 0}
}
func sdpUUID(v uint16) []byte { return []byte{0x19, byte(v >> 8), byte(v)} }
func sdpTexte(b []byte) []byte {
	if len(b) < 256 {
		return append([]byte{0x25, byte(len(b))}, b...)
	}
	return append([]byte{0x26, byte(len(b) >> 8), byte(len(b))}, b...)
}
func sdpSeq(parts ...[]byte) []byte {
	var d []byte
	for _, p := range parts {
		d = append(d, p...)
	}
	if len(d) < 256 {
		return append([]byte{0x35, byte(len(d))}, d...)
	}
	return append([]byte{0x36, byte(len(d) >> 8), byte(len(d))}, d...)
}

type attributSDP struct {
	ID     uint16
	Valeur []byte
}

type enregistrementSDP struct {
	Poignee uint32
	UUIDs   []uint16 // UUID cherchables (classe, protocoles, groupe)
	Attrs   []attributSDP
}

// enregistrementHID : mêmes attributs que la démo de Sipeed.
func enregistrementHID(nom string) enregistrementSDP {
	return enregistrementSDP{
		Poignee: poigneeHID,
		UUIDs:   []uint16{0x1124, 0x0100, 0x0011, 0x1002},
		Attrs: []attributSDP{
			{0x0000, sdpU32(poigneeHID)},
			{0x0001, sdpSeq(sdpUUID(0x1124))},
			{0x0004, sdpSeq(sdpSeq(sdpUUID(0x0100), sdpU16(psmHIDControle)), sdpSeq(sdpUUID(0x0011)))},
			{0x0005, sdpSeq(sdpUUID(0x1002))},
			{0x0006, sdpSeq(sdpU16(0x656E), sdpU16(0x006A), sdpU16(0x0100))},
			{0x0009, sdpSeq(sdpSeq(sdpUUID(0x1124), sdpU16(0x0101)))},
			{0x000D, sdpSeq(sdpSeq(sdpSeq(sdpUUID(0x0100), sdpU16(psmHIDInterrupt)), sdpSeq(sdpUUID(0x0011))))},
			{0x0100, sdpTexte([]byte(nom))},
			{0x0101, sdpTexte([]byte("Keyboard and Mouse"))},
			{0x0102, sdpTexte([]byte("Rigel"))},
			{0x0200, sdpU16(0x0100)},
			{0x0201, sdpU16(0x0111)},
			{0x0202, sdpU8(0xC0)}, // clavier et pointeur combinés
			{0x0203, sdpU8(0x00)},
			{0x0204, sdpBool(true)},
			{0x0205, sdpBool(true)},
			{0x0206, sdpSeq(sdpSeq(sdpU8(0x22), sdpTexte(descripteurBT)))},
			{0x0207, sdpSeq(sdpSeq(sdpU16(0x0409), sdpU16(0x0100)))},
			{0x020B, sdpU16(0x0101)},
			{0x020C, sdpU16(0x0C80)}, // 3200 x 0,625 ms = 2 s de supervision
			{0x020D, sdpBool(true)},
			{0x020E, sdpBool(true)},
			{0x020F, sdpU16(0x0640)},
			{0x0210, sdpU16(0x0020)},
		},
	}
}

// enregistrementPnP : Device ID (0x1200). Identifiants USB de la Linux
// Foundation (0x1D6B), source 2 = USB.
func enregistrementPnP() enregistrementSDP {
	return enregistrementSDP{
		Poignee: poigneePnP,
		UUIDs:   []uint16{0x1200, 0x0100, 0x1002},
		Attrs: []attributSDP{
			{0x0000, sdpU32(poigneePnP)},
			{0x0001, sdpSeq(sdpUUID(0x1200))},
			{0x0005, sdpSeq(sdpUUID(0x1002))},
			{0x0200, sdpU16(0x0103)},
			{0x0201, sdpU16(0x1D6B)},
			{0x0202, sdpU16(0x0246)},
			{0x0203, sdpU16(0x0100)},
			{0x0204, sdpBool(true)},
			{0x0205, sdpU16(0x0002)},
		},
	}
}

// liste des attributs demandés : identifiants (uint16) ou plages (uint32).
type plageAttr struct{ De, A uint16 }

func (e enregistrementSDP) filtrer(plages []plageAttr) []byte {
	var parts [][]byte
	for _, a := range e.Attrs {
		for _, p := range plages {
			if a.ID >= p.De && a.ID <= p.A {
				parts = append(parts, sdpU16(a.ID), a.Valeur)
				break
			}
		}
	}
	return sdpSeq(parts...)
}

// tailleElement : en-tête et longueur totale de l'élément SDP en tête de b.
func tailleElement(b []byte) (entete, total int, err error) {
	if len(b) == 0 {
		return 0, 0, errors.New("empty element")
	}
	typ, taille := b[0]>>3, b[0]&7
	if typ == 0 { // nul
		return 1, 1, nil
	}
	switch taille {
	case 0, 1, 2, 3, 4:
		n := 1 << taille
		if typ == 4 || typ == 6 || typ == 7 || typ == 8 {
			return 0, 0, errors.New("bad size for variable element")
		}
		return 1, 1 + n, nil
	case 5, 6, 7:
		l := 1 << (taille - 5)
		if len(b) < 1+l {
			return 0, 0, errors.New("short element")
		}
		var n int
		for i := 0; i < l; i++ {
			n = n<<8 | int(b[1+i])
		}
		return 1 + l, 1 + l + n, nil
	}
	return 0, 0, errors.New("bad element")
}

// lireSequence : contenu d'une séquence en tête de b, et le reste après elle.
func lireSequence(b []byte) (contenu, reste []byte, err error) {
	if len(b) == 0 || b[0]>>3 != 6 {
		return nil, nil, errors.New("not a sequence")
	}
	e, t, err := tailleElement(b)
	if err != nil || t > len(b) {
		return nil, nil, errors.New("short sequence")
	}
	return b[e:t], b[t:], nil
}

// uuidsCherches : UUID 16 bits (ou 32/128 bits de la base Bluetooth) d'un
// motif de recherche.
func uuidsCherches(seq []byte) ([]uint16, error) {
	var out []uint16
	for len(seq) > 0 {
		e, t, err := tailleElement(seq)
		if err != nil || t > len(seq) {
			return nil, errors.New("bad uuid list")
		}
		if seq[0]>>3 != 3 {
			return nil, errors.New("not an uuid")
		}
		v := seq[e:t]
		switch len(v) {
		case 2:
			out = append(out, binary.BigEndian.Uint16(v))
		case 4:
			out = append(out, uint16(binary.BigEndian.Uint32(v)))
		case 16:
			out = append(out, binary.BigEndian.Uint16(v[2:4]))
		}
		seq = seq[t:]
	}
	return out, nil
}

func plagesDemandees(seq []byte) ([]plageAttr, error) {
	var out []plageAttr
	for len(seq) > 0 {
		e, t, err := tailleElement(seq)
		if err != nil || t > len(seq) {
			return nil, errors.New("bad attribute list")
		}
		v := seq[e:t]
		switch {
		case seq[0] == 0x09 && len(v) == 2:
			id := binary.BigEndian.Uint16(v)
			out = append(out, plageAttr{id, id})
		case seq[0] == 0x0A && len(v) == 4:
			out = append(out, plageAttr{binary.BigEndian.Uint16(v[:2]), binary.BigEndian.Uint16(v[2:])})
		default:
			return nil, errors.New("bad attribute id")
		}
		seq = seq[t:]
	}
	return out, nil
}

func (e enregistrementSDP) correspond(uuids []uint16) bool {
	// Toutes les UUID du motif doivent être dans l'enregistrement (norme SDP).
	for _, u := range uuids {
		trouve := false
		for _, v := range e.UUIDs {
			if u == v {
				trouve = true
				break
			}
		}
		if !trouve {
			return false
		}
	}
	return len(uuids) > 0
}

// ServeurSDP : répond aux trois requêtes SDP, avec continuation quand la
// réponse dépasse ce que l'hôte accepte en une fois.
type ServeurSDP struct {
	Enregistrements []enregistrementSDP
	// MTU : taille maximale d'une PDU vers l'hôte (MTU sortant L2CAP).
	// 18/12 : l'iPhone annonce 256 octets et demande 256 octets d'attributs ;
	// la réponse faisait 266 octets, le noyau refusait l'envoi et le canal
	// SDP tombait, d'où « Pairing took too long ». 0 = pas de limite (tests).
	MTU int
}

// enteteSDPMax : 5 octets d'en-tête PDU, 2 de compte, 3 de continuation.
const enteteSDPMax = 10

const (
	sdpErreur          = 0x01
	sdpRecherche       = 0x02
	sdpRechercheRep    = 0x03
	sdpAttributs       = 0x04
	sdpAttributsRep    = 0x05
	sdpRechercheAttr   = 0x06
	sdpRechercheAttrRe = 0x07
)

func sdpErreurPDU(txn uint16, code uint16) []byte {
	return []byte{sdpErreur, byte(txn >> 8), byte(txn), 0, 2, byte(code >> 8), byte(code)}
}

func (s ServeurSDP) parPoignee(h uint32) (enregistrementSDP, bool) {
	for _, e := range s.Enregistrements {
		if e.Poignee == h {
			return e, true
		}
	}
	return enregistrementSDP{}, false
}

// morceau : coupe la liste d'octets à partir de l'état de continuation
// (décalage sur 2 octets) et ajoute le nouvel état.
func morceau(donnees []byte, cont []byte, max int) ([]byte, error) {
	debut := 0
	if len(cont) == 2 {
		debut = int(binary.BigEndian.Uint16(cont))
	} else if len(cont) != 0 {
		return nil, errors.New("bad continuation")
	}
	if debut > len(donnees) {
		return nil, errors.New("bad continuation")
	}
	if max < 7 {
		max = 7
	}
	fin := debut + max
	var suite []byte
	if fin < len(donnees) {
		suite = []byte{2, byte(fin >> 8), byte(fin)}
	} else {
		fin = len(donnees)
		suite = []byte{0}
	}
	out := make([]byte, 2, 2+fin-debut+len(suite))
	binary.BigEndian.PutUint16(out, uint16(fin-debut))
	out = append(out, donnees[debut:fin]...)
	return append(out, suite...), nil
}

// plafond : octets d'attributs par réponse, pour que la PDU entière tienne
// dans le MTU de l'hôte ; le reste part en continuation.
func (s ServeurSDP) plafond(max int) int {
	if s.MTU > 0 && max > s.MTU-enteteSDPMax {
		return s.MTU - enteteSDPMax
	}
	return max
}

// Repondre : une PDU reçue, une PDU de réponse.
func (s ServeurSDP) Repondre(pdu []byte) []byte {
	if len(pdu) < 5 {
		return nil
	}
	id, txn := pdu[0], binary.BigEndian.Uint16(pdu[1:3])
	n := int(binary.BigEndian.Uint16(pdu[3:5]))
	if len(pdu) < 5+n {
		return sdpErreurPDU(txn, 0x0004) // taille de PDU invalide
	}
	p := pdu[5 : 5+n]
	entete := func(rep byte, params []byte) []byte {
		return append([]byte{rep, byte(txn >> 8), byte(txn), byte(len(params) >> 8), byte(len(params))}, params...)
	}
	lireCont := func(b []byte) ([]byte, bool) {
		if len(b) < 1 || len(b) < 1+int(b[0]) {
			return nil, false
		}
		return b[1 : 1+int(b[0])], true
	}
	switch id {
	case sdpRecherche:
		motif, reste, err := lireSequence(p)
		if err != nil || len(reste) < 2 {
			return sdpErreurPDU(txn, 0x0003)
		}
		uuids, err := uuidsCherches(motif)
		if err != nil {
			return sdpErreurPDU(txn, 0x0003)
		}
		max := int(binary.BigEndian.Uint16(reste))
		// 9 octets fixes (en-tête 5, deux comptes 4) plus 1 de continuation,
		// puis 4 octets par poignée.
		if s.MTU > 0 && max > (s.MTU-10)/4 {
			max = (s.MTU - 10) / 4
		}
		var poignees []byte
		nb := 0
		for _, e := range s.Enregistrements {
			if e.correspond(uuids) && nb < max {
				poignees = binary.BigEndian.AppendUint32(poignees, e.Poignee)
				nb++
			}
		}
		params := []byte{byte(nb >> 8), byte(nb), byte(nb >> 8), byte(nb)}
		params = append(params, poignees...)
		return entete(sdpRechercheRep, append(params, 0))
	case sdpAttributs:
		if len(p) < 6 {
			return sdpErreurPDU(txn, 0x0003)
		}
		e, ok := s.parPoignee(binary.BigEndian.Uint32(p[:4]))
		if !ok {
			return sdpErreurPDU(txn, 0x0002) // poignée inconnue
		}
		max := s.plafond(int(binary.BigEndian.Uint16(p[4:6])))
		liste, reste, err := lireSequence(p[6:])
		if err != nil {
			return sdpErreurPDU(txn, 0x0003)
		}
		plages, err := plagesDemandees(liste)
		cont, ok2 := lireCont(reste)
		if err != nil || !ok2 {
			return sdpErreurPDU(txn, 0x0003)
		}
		params, err := morceau(e.filtrer(plages), cont, max)
		if err != nil {
			return sdpErreurPDU(txn, 0x0005) // continuation invalide
		}
		return entete(sdpAttributsRep, params)
	case sdpRechercheAttr:
		motif, reste, err := lireSequence(p)
		if err != nil || len(reste) < 2 {
			return sdpErreurPDU(txn, 0x0003)
		}
		uuids, err := uuidsCherches(motif)
		if err != nil {
			return sdpErreurPDU(txn, 0x0003)
		}
		max := s.plafond(int(binary.BigEndian.Uint16(reste)))
		liste, reste2, err := lireSequence(reste[2:])
		if err != nil {
			return sdpErreurPDU(txn, 0x0003)
		}
		plages, err := plagesDemandees(liste)
		cont, ok := lireCont(reste2)
		if err != nil || !ok {
			return sdpErreurPDU(txn, 0x0003)
		}
		var listes [][]byte
		for _, e := range s.Enregistrements {
			if e.correspond(uuids) {
				listes = append(listes, e.filtrer(plages))
			}
		}
		params, err := morceau(sdpSeq(listes...), cont, max)
		if err != nil {
			return sdpErreurPDU(txn, 0x0005)
		}
		return entete(sdpRechercheAttrRe, params)
	}
	return sdpErreurPDU(txn, 0x0003)
}

// --- Événements de gestion (mgmt) utiles ---

// CleLien : clé gardée après appairage, rechargée au démarrage pour que
// l'ordinateur se reconnecte sans nouvel appairage.
type CleLien struct {
	Adresse string `json:"address"` // AA:BB:CC:DD:EE:FF
	Type    uint8  `json:"addr_type"`
	TypeCle uint8  `json:"key_type"`
	Valeur  []byte `json:"value"` // 16 octets
	LongPIN uint8  `json:"pin_len"`
}

// adresseTexte : 6 octets petit-boutistes du noyau vers « AA:BB:… ».
func adresseTexte(b []byte) string {
	const h = "0123456789ABCDEF"
	out := make([]byte, 0, 17)
	for i := 5; i >= 0; i-- {
		out = append(out, h[b[i]>>4], h[b[i]&15])
		if i > 0 {
			out = append(out, ':')
		}
	}
	return string(out)
}

func adresseOctets(s string) ([6]byte, error) {
	var a [6]byte
	if len(s) != 17 {
		return a, errors.New("bad address")
	}
	for i := 0; i < 6; i++ {
		var v byte
		for _, c := range s[i*3 : i*3+2] {
			v <<= 4
			switch {
			case c >= '0' && c <= '9':
				v |= byte(c - '0')
			case c >= 'a' && c <= 'f':
				v |= byte(c-'a') + 10
			case c >= 'A' && c <= 'F':
				v |= byte(c-'A') + 10
			default:
				return a, errors.New("bad address")
			}
		}
		a[5-i] = v // ordre du noyau : petit-boutiste
	}
	return a, nil
}

// LireNouvelleCle : événement NEW_LINK_KEY (0x0009) : indice de stockage (1),
// adresse (6), type d'adresse (1), type de clé (1), clé (16), longueur du PIN (1).
func LireNouvelleCle(p []byte) (CleLien, bool, error) {
	if len(p) < 26 {
		return CleLien{}, false, errors.New("short NEW_LINK_KEY")
	}
	return CleLien{
		Adresse: adresseTexte(p[1:7]),
		Type:    p[7],
		TypeCle: p[8],
		Valeur:  append([]byte(nil), p[9:25]...),
		LongPIN: p[25],
	}, p[0] != 0, nil
}

// ParamsChargerCles : LOAD_LINK_KEYS (0x0012) : clés de débogage (1), nombre
// (2), puis 25 octets par clé.
func ParamsChargerCles(cles []CleLien) []byte {
	out := []byte{0, byte(len(cles)), byte(len(cles) >> 8)}
	for _, c := range cles {
		a, err := adresseOctets(c.Adresse)
		if err != nil || len(c.Valeur) != 16 {
			continue
		}
		out = append(out, a[:]...)
		out = append(out, c.Type, c.TypeCle)
		out = append(out, c.Valeur...)
		out = append(out, c.LongPIN)
	}
	n := (len(out) - 3) / 25
	out[1], out[2] = byte(n), byte(n>>8)
	return out
}
