package rigel

// Sonde de l'ordinateur branché (02/12) : ce qu'il dit de lui même sur le
// réseau USB entre le boîtier et lui (fonction ncm.usb0 du gadget, script
// usbdev.sh de Sipeed), sans rien installer dessus. Étape de MESURE : la
// sonde écrit ce qu'elle trouve dans le journal de Rigel (source « hote »)
// et dans /run/rigel/hote ; l'écran ne s'en sert pas encore.
//
// Deux sources, sur le seul lien USB (aucune confusion possible avec un
// autre ordinateur de la maison) :
//   - le bail DHCP : quand le boîtier sert les adresses (udhcpd), il garde
//     le nom que l'ordinateur donne en demandant la sienne ;
//   - Bonjour : une question « _device-info._tcp.local » envoyée à l'adresse
//     de l'ordinateur ; un Mac répond avec son identifiant de modèle
//     (« model=MacBookPro18,2 ») et le nom de l'ordinateur.

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

var (
	// FichierHote : « ip<TAB>nom DHCP<TAB>nom Bonjour<TAB>modèle<TAB>nom
	// affiché<TAB>système » (les deux derniers : famille.go, lus par l'écran).
	FichierHote = "/run/rigel/hote"
	// Interface du gadget : son nom est écrit par le noyau dans ifname.
	FichierIfnameNCM = "/sys/kernel/config/usb_gadget/g0/functions/ncm.usb0/ifname"
	// Baux de udhcpd (gen_udhcpd_conf de usbdev.sh) ; %s : l'interface.
	ModeleBaux = "/var/lib/misc/udhcpd.%s.leases"
	FichierARP = "/proc/net/arp"
	DossierNet = "/sys/class/net"
)

const (
	// Toutes les 30 s : un ordinateur branché est vu en moins d'une minute,
	// pour une requête de 60 octets et un fichier lu.
	periodeSonde = 30 * time.Second
	// Toutes les 5 s tant que personne n'est vu (04/12 : l'écran restait
	// « Ordinateur » environ 2 min selon Emm ; sans adresse, une sonde ne fait
	// que lire deux petits fichiers, sans requête Bonjour).
	periodeSondeVide = 5 * time.Second
	// Réponse Bonjour attendue 1,5 s : un Mac répond en quelques
	// millisecondes sur un lien direct ; au delà, il ne répondra pas.
	attenteMDNS = 1500 * time.Millisecond
)

// portMDNS : 5353, le port de Bonjour (variable pour les tests).
var portMDNS = 5353

// Hote : ce que l'ordinateur branché a dit de lui.
type Hote struct {
	IP, NomDHCP, NomBonjour, Modele string
	// MAC : adresse matérielle de l'appareil vu sur le câble (pas écrite dans
	// FichierHote) ; sert à ne garder un modèle que pour le même appareil.
	MAC string
}

func (h Hote) ligne() string {
	nom, systeme := AffichageHote(h)
	return strings.Join([]string{h.IP, h.NomDHCP, h.NomBonjour, h.Modele, nom, systeme}, "\t") + "\n"
}

// garderBonjour : une réponse Bonjour perdue (UDP, 1,5 s d'attente) ne doit
// pas effacer le modèle déjà lu pour la même adresse, sinon le nom clignote
// à l'écran toutes les 30 s.
func garderBonjour(avant, h Hote) Hote {
	// Même adresse ET même appareil (03/12) : udhcpd peut redonner l'adresse
	// du Mac à l'iPad branché ensuite, et l'iPad aurait hérité du modèle du Mac.
	if h.IP != "" && h.IP == avant.IP && h.MAC == avant.MAC && h.Modele == "" && h.NomBonjour == "" {
		h.NomBonjour, h.Modele = avant.NomBonjour, avant.Modele
	}
	return h
}

// interfaceUSB : nom de l'interface réseau du gadget (usb0 par défaut,
// comme usbdev.sh).
func interfaceUSB() string {
	if b, err := os.ReadFile(FichierIfnameNCM); err == nil {
		if n := strings.TrimSpace(string(b)); n != "" {
			return n
		}
	}
	return "usb0"
}

// Bail : une entrée du fichier de baux de udhcpd (busybox).
type Bail struct {
	IP  string
	MAC string
	Nom string
}

// LireBaux lit le fichier binaire de udhcpd (busybox networking/udhcp) :
// 8 octets d'horodatage, puis des entrées de 36 octets : expiration (4),
// adresse (4), MAC (6), nom (20, terminé par un zéro), bourrage (2).
func LireBaux(contenu []byte) []Bail {
	const entete, taille = 8, 36
	var baux []Bail
	for off := entete; off+taille <= len(contenu); off += taille {
		e := contenu[off : off+taille]
		ip := net.IPv4(e[4], e[5], e[6], e[7])
		if ip.Equal(net.IPv4zero) {
			continue
		}
		mac := net.HardwareAddr(e[8:14]).String()
		nom := e[14:34]
		if i := bytes.IndexByte(nom, 0); i >= 0 {
			nom = nom[:i]
		}
		baux = append(baux, Bail{IP: ip.String(), MAC: mac, Nom: imprimable(string(nom))})
	}
	return baux
}

// imprimable : garde les caractères affichables (un nom vient d'un autre
// appareil, rien ne garantit son contenu).
func imprimable(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 0x20 && r != 0x7f {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// voisinsARPMac : adresse matérielle -> IP des entrées complètes de
// l'interface. Le noyau ne les crée qu'après un échange réel sur le câble.
func voisinsARPMac(contenu, iface string) map[string]string {
	voisins := map[string]string{}
	for i, l := range strings.Split(contenu, "\n") {
		champs := strings.Fields(l)
		if i == 0 || len(champs) < 6 || champs[5] != iface || champs[2] == "0x0" {
			continue
		}
		voisins[strings.ToLower(champs[3])] = champs[0]
	}
	return voisins
}

// bailBranche (03/12) : le bail de l'appareil branché en ce moment. Le
// fichier de udhcpd garde les baux d'un démarrage à l'autre : prendre le
// dernier, comme avant, montrait « MacBook Pro » (ancien bail du Mac) avec
// l'iPad branché, puis « Computer » (bail de l'iPhone, sans nom) de retour
// sur le Mac. On garde le bail dont l'adresse matérielle répond sur le câble.
func bailBranche(baux []Bail, voisins map[string]string) (Bail, bool) {
	for i := len(baux) - 1; i >= 0; i-- {
		if _, ok := voisins[strings.ToLower(baux[i].MAC)]; ok {
			return baux[i], true
		}
	}
	return Bail{}, false
}

// voisinsARP : adresses vues sur l'interface (/proc/net/arp), quand
// l'ordinateur a donné l'adresse au boîtier plutôt que l'inverse.
func voisinsARP(contenu, iface string) []string {
	var ips []string
	for i, l := range strings.Split(contenu, "\n") {
		champs := strings.Fields(l)
		// En-tête, puis « IP type drapeaux MAC masque interface » ; drapeau
		// 0x2 : entrée complète.
		if i == 0 || len(champs) < 6 || champs[5] != iface || champs[2] == "0x0" {
			continue
		}
		ips = append(ips, champs[0])
	}
	sort.Strings(ips)
	return ips
}

// requeteDeviceInfo : deux questions DNS dans un paquet, « PTR
// _device-info._tcp.local » (un Mac y donne « model=MacBookPro18,2 ») et
// « PTR _companion-link._tcp.local » (03/12 : service de Continuité d'Apple,
// annoncé aussi par l'iPad et l'iPhone ; son TXT « rpMd= » porte le modèle,
// à confirmer sur l'iPad d'Emm par la ligne « hote » du journal).
func requeteDeviceInfo(id uint16) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, [6]uint16{id, 0, 2, 0, 0, 0})
	for _, service := range []string{"_device-info", "_companion-link"} {
		for _, part := range []string{service, "_tcp", "local"} {
			b.WriteByte(byte(len(part)))
			b.WriteString(part)
		}
		b.WriteByte(0)
		_ = binary.Write(&b, binary.BigEndian, [2]uint16{12, 1}) // PTR, IN
	}
	return b.Bytes()
}

// lireNom : nom DNS à partir de off, compression comprise (au plus 32
// sauts, contre une boucle dans un paquet malformé).
func lireNom(p []byte, off int) (string, int, error) {
	var parts []string
	fin := -1
	for sauts := 0; sauts < 32; sauts++ {
		if off >= len(p) {
			return "", 0, errors.New("name out of packet")
		}
		l := int(p[off])
		switch {
		case l == 0:
			if fin < 0 {
				fin = off + 1
			}
			return strings.Join(parts, "."), fin, nil
		case l&0xc0 == 0xc0:
			if off+1 >= len(p) {
				return "", 0, errors.New("bad pointer")
			}
			if fin < 0 {
				fin = off + 2
			}
			off = int(binary.BigEndian.Uint16(p[off:]) & 0x3fff)
		default:
			if off+1+l > len(p) {
				return "", 0, errors.New("label out of packet")
			}
			parts = append(parts, string(p[off+1:off+1+l]))
			off += 1 + l
		}
	}
	return "", 0, errors.New("too many pointers")
}

// LireDeviceInfo : nom de l'instance (PTR) et modèle (TXT « model= ») d'une
// réponse Bonjour.
func LireDeviceInfo(p []byte) (nom, modele string, err error) {
	// modeleMobile : « rpMd= » de _companion-link, pris si _device-info
	// n'a pas donné de modèle.
	var modeleMobile string
	defer func() {
		if modele == "" {
			modele = modeleMobile
		}
	}()
	if len(p) < 12 {
		return "", "", errors.New("short packet")
	}
	qd := int(binary.BigEndian.Uint16(p[4:]))
	total := int(binary.BigEndian.Uint16(p[6:])) + int(binary.BigEndian.Uint16(p[8:])) + int(binary.BigEndian.Uint16(p[10:]))
	off := 12
	for i := 0; i < qd; i++ {
		if _, off, err = lireNom(p, off); err != nil {
			return "", "", err
		}
		off += 4
	}
	for i := 0; i < total; i++ {
		var proprietaire string
		if proprietaire, off, err = lireNom(p, off); err != nil {
			return nom, modele, err
		}
		if off+10 > len(p) {
			return nom, modele, errors.New("record out of packet")
		}
		typ := binary.BigEndian.Uint16(p[off:])
		lg := int(binary.BigEndian.Uint16(p[off+8:]))
		donnees := off + 10
		if donnees+lg > len(p) {
			return nom, modele, errors.New("data out of packet")
		}
		switch typ {
		case 12: // PTR : « Nom de l'ordinateur._device-info._tcp.local »
			if cible, _, e := lireNom(p, donnees); e == nil {
				for _, suffixe := range []string{"._device-info._tcp.local", "._companion-link._tcp.local"} {
					if strings.HasSuffix(cible, suffixe) && (nom == "" || suffixe == "._device-info._tcp.local") {
						nom = imprimable(strings.TrimSuffix(cible, suffixe))
					}
				}
			}
		case 16: // TXT : chaînes « clé=valeur »
			if strings.HasSuffix(proprietaire, "_device-info._tcp.local") {
				for t := donnees; t < donnees+lg; {
					n := int(p[t])
					if t+1+n > donnees+lg {
						break
					}
					if kv := string(p[t+1 : t+1+n]); strings.HasPrefix(kv, "model=") {
						modele = imprimable(strings.TrimPrefix(kv, "model="))
					}
					t += 1 + n
				}
			} else if strings.HasSuffix(proprietaire, "_companion-link._tcp.local") && modeleMobile == "" {
				for t := donnees; t < donnees+lg; {
					n := int(p[t])
					if t+1+n > donnees+lg {
						break
					}
					if kv := string(p[t+1 : t+1+n]); strings.HasPrefix(kv, "rpMd=") {
						modeleMobile = imprimable(strings.TrimPrefix(kv, "rpMd="))
					}
					t += 1 + n
				}
			}
		}
		off = donnees + lg
	}
	return nom, modele, nil
}

// demanderBonjour : question envoyée directement à l'adresse de l'ordinateur
// sur le port 5353 ; il répond à l'adresse et au port d'où vient la question
// (RFC 6762, section 6.7).
func demanderBonjour(ip string) (string, string, error) {
	c, err := net.DialTimeout("udp4", net.JoinHostPort(ip, fmt.Sprint(portMDNS)), attenteMDNS)
	if err != nil {
		return "", "", err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(attenteMDNS))
	if _, err := c.Write(requeteDeviceInfo(0x5247)); err != nil {
		return "", "", err
	}
	tampon := make([]byte, 9000)
	n, err := c.Read(tampon)
	if err != nil {
		return "", "", err
	}
	return LireDeviceInfo(tampon[:n])
}

// Sonder : ce que l'ordinateur branché dit de lui ; vide s'il n'y a pas de
// lien USB ou personne au bout.
func Sonder() (Hote, string) {
	iface := interfaceUSB()
	var h Hote
	var notes []string
	arp := ""
	if b, err := os.ReadFile(FichierARP); err == nil {
		arp = string(b)
	}
	voisins := voisinsARPMac(arp, iface)
	if b, err := os.ReadFile(fmt.Sprintf(ModeleBaux, iface)); err == nil {
		baux := LireBaux(b)
		notes = append(notes, fmt.Sprintf("leases %d", len(baux)))
		if bail, ok := bailBranche(baux, voisins); ok {
			h.IP, h.NomDHCP, h.MAC = bail.IP, bail.Nom, strings.ToLower(bail.MAC)
		} else if len(baux) > 0 {
			notes = append(notes, "no lease of a connected device")
		}
	} else {
		notes = append(notes, "no lease file")
	}
	if h.IP == "" {
		if ips := voisinsARP(arp, iface); len(ips) > 0 {
			h.IP = ips[0]
			for mac, ip := range voisins {
				if ip == h.IP {
					h.MAC = mac
				}
			}
			notes = append(notes, "arp")
		}
	}
	if h.IP == "" {
		// Réseau USB coupé dans les réglages : la fonction ncm n'existe pas
		// dans le gadget, aucun ordinateur ne peut être vu (25/12 : coupé
		// depuis la réinitialisation du 22/12, rien ne le disait).
		if _, err := os.Stat(FichierIfnameNCM); err != nil {
			return h, strings.Join(append(notes, "USB network is off (Settings, USB, virtual network card)"), ", ")
		}
		// État du lien (03/12) : distingue « l'appareil n'a pas ouvert le
		// réseau USB » (operstate down) de « ouvert mais sans adresse ».
		etat := "?"
		if b, err := os.ReadFile(filepath.Join(DossierNet, iface, "operstate")); err == nil {
			etat = strings.TrimSpace(string(b))
		}
		return h, strings.Join(append(notes, "no host on "+iface+" (link "+etat+")"), ", ")
	}
	// Groupe multicast d'abord (ce que macOS écoute), puis l'adresse directe.
	nom, modele, err := demanderBonjourGroupe(iface, h.IP)
	if err != nil || modele == "" {
		if n2, m2, err2 := demanderBonjour(h.IP); err2 == nil && (m2 != "" || nom == "") {
			nom, modele, err = n2, m2, nil
		}
	}
	if err != nil {
		notes = append(notes, "bonjour: "+err.Error())
	}
	h.NomBonjour, h.Modele = nom, modele
	return h, strings.Join(notes, ", ")
}

// SurveillerHote : sonde toutes les 30 s ; écrit FichierHote et le journal
// quand ce qui est vu change.
func SurveillerHote(ctx context.Context, journal string) {
	derniere := ""
	var precedent Hote
	t := time.NewTimer(periodeSonde)
	defer t.Stop()
	for {
		h, notes := Sonder()
		h = garderBonjour(precedent, h)
		precedent = h
		if ligne := h.ligne(); ligne != derniere {
			derniere = ligne
			_ = os.MkdirAll(filepath.Dir(FichierHote), 0o755)
			_ = ecrireCertificat(FichierHote, []byte(ligne), 0o644)
			msg := fmt.Sprintf("usb host: ip %q, dhcp name %q, bonjour name %q, model %q (%s)",
				h.IP, h.NomDHCP, h.NomBonjour, h.Modele, notes)
			// Par l'activité seulement (Live et fichier du jour) : avec
			// NoterJournal en plus, chaque ligne était écrite deux fois dans
			// le fichier (journal du 25/12, lignes 1 et 2, même milliseconde).
			DefaultActivite.Noter("hote", "info", msg)
		}
		// Sans adresse, ou adresse sans nom ni modèle : on resonde vite.
		attente := periodeSonde
		if h.IP == "" || (h.NomDHCP == "" && h.Modele == "" && h.NomBonjour == "") {
			attente = periodeSondeVide
		}
		t.Reset(attente)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// HoteAPI : GET /api/rigel/host -> {ip, name, system, model} d'après la
// dernière sonde ; champs vides si rien n'est branché ou rien de sûr.
func (s *Service) HoteAPI(c *gin.Context) {
	var rsp proto.Response
	b, _ := os.ReadFile(FichierHote)
	rsp.OkRspWithData(c, hotePublic(b))
}

// hotePublic : les champs de FichierHote pour la page web ; une ligne à 4
// champs (build 25) ou absente donne des champs vides.
func hotePublic(b []byte) gin.H {
	champs := strings.Split(strings.TrimRight(string(b), "\n"), "\t")
	for len(champs) < 6 {
		champs = append(champs, "")
	}
	return gin.H{"ip": champs[0], "model": champs[3], "name": champs[4], "system": champs[5]}
}

// MessageReseauUSBCoupe : la carte réseau virtuelle du câble USB est coupée.
const MessageReseauUSBCoupe = "USB network is off (Settings, USB, virtual network card)"

// ReseauUSBActif : la carte réseau virtuelle (ncm.usb0) existe dans le
// gadget USB. Sans elle, ni nom d'ordinateur ni lien Mac par le câble.
func ReseauUSBActif() bool {
	_, err := os.Stat(FichierIfnameNCM)
	return err == nil
}
