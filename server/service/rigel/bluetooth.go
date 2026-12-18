package rigel

// Bluetooth HID (F8) : le boîtier devient un clavier et une souris
// Bluetooth, pour une seconde cible sans câble (tablette, téléviseur,
// ordinateur d'à côté). Pile du noyau seulement (gestion « mgmt », L2CAP),
// sans BlueZ, comme la démo de Sipeed : kvm_ui/scripts/bt/bt_hid_demo.py
// (codes de commande vérifiés par Sipeed sur le noyau 4.19). Les clés
// d'appairage sont gardées dans /var/lib/rigel/bluetooth.json et rechargées
// au démarrage : l'appareil appairé revient sans nouvel appairage.
//
// Rien ne démarre tant que l'utilisateur n'a pas activé le Bluetooth dans les
// réglages : un contrôleur absent ou une commande refusée laisse l'USB
// intact, l'état dit seulement pourquoi.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
	"golang.org/x/sys/unix"

	"NanoKVM-Server/proto"
)

var (
	FichierBluetooth = "/var/lib/rigel/bluetooth.json"
	// Fenêtre d'appairage : 120 s, comme Kuroneko (deux minutes, puis
	// invisible ; les appareils déjà appairés se reconnectent toujours).
	FenetreAppairage = 120 * time.Second
	delaiCommandeBT  = 3 * time.Second
)

// Commandes et événements de gestion (include/net/bluetooth/mgmt.h du noyau
// 4.19, valeurs relues par Sipeed).
const (
	mgmtLireInfo         = 0x0004
	mgmtAllume           = 0x0005
	mgmtVisible          = 0x0006
	mgmtConnectable      = 0x0007
	mgmtAppairable       = 0x0009
	mgmtSSP              = 0x000B
	mgmtClasse           = 0x000E
	mgmtNom              = 0x000F
	mgmtChargerCles      = 0x0012
	mgmtReponsePIN       = 0x0016
	mgmtCapacites        = 0x0018
	mgmtDeconnecter      = 0x0014
	mgmtConfirmer        = 0x001C
	mgmtDesappairer      = 0x001B
	evCommandeFinie      = 0x0001
	evCommandeEtat       = 0x0002
	evNouvelleCle        = 0x0009
	evConnecte           = 0x000B
	evDeconnecte         = 0x000C
	evDemandePIN         = 0x000E
	evDemandeConfirm     = 0x000F
	evEchecAuth          = 0x0011
	hciDevUp             = 0x400448C9 // _IOW('H', 201, int)
	sansEntreeNiSortie   = 0x03       // appairage « Just Works »
	reglageAllume        = 0x0001
	reglageConnectable   = 0x0002
	reglageVisible       = 0x0008
	solBluetooth         = 274
	btSecurite           = 4
	transactionHandshake = 0x00
	transactionGetProto  = 0x60
	transactionSetProto  = 0x70
	transactionSetReport = 0x50
	transactionGetReport = 0x40
	transactionData      = 0xA0
	transactionControle  = 0x10
)

type EtatBluetooth struct {
	Present    bool     `json:"present"`     // /sys/class/bluetooth/hci0 existe
	Actif      bool     `json:"enabled"`     // réglage de l'utilisateur
	Pret       bool     `json:"ready"`       // contrôleur configuré, en écoute
	Visible    bool     `json:"pairing"`     // fenêtre d'appairage ouverte
	VisibleFin int64    `json:"pairing_end"` // ms Unix
	Adresse    string   `json:"address"`     // adresse du boîtier
	Connecte   string   `json:"connected"`   // adresse de l'appareil relié, vide sinon
	Sortie     string   `json:"output"`      // "usb" ou "bluetooth" : où vont le clavier et la souris
	Appaires   []string `json:"paired"`
	Erreur     string   `json:"error,omitempty"`
}

type reglagesBT struct {
	Actif   bool      `json:"enabled"`
	Sortie  string    `json:"output"`
	Nom     string    `json:"name"`
	Cles    []CleLien `json:"keys"`
	Dernier string    `json:"last"` // dernier appareil relié, pour se reconnecter à lui
}

type Bluetooth struct {
	mu       sync.Mutex
	reglages reglagesBT
	etat     EtatBluetooth
	mgmt     int
	attente  map[uint16]chan reponseMgmt
	serveurs []int
	// enfants : connexions SDP acceptées encore ouvertes. Le noyau garde le
	// PSM pris tant qu'elles vivent (08/12 : réactivation refusée par
	// « listen PSM 0x0001: address already in use », le Mac avait gardé sa
	// connexion SDP ouverte) ; eteindre les ferme avec les serveurs.
	enfants map[int]struct{}
	ctrl    int
	intr    int
	envoi   sync.Mutex
	arret   chan struct{}
	journal func(string)
}

type reponseMgmt struct {
	statut  byte
	donnees []byte
}

func NouveauBluetooth(journal func(string)) *Bluetooth {
	b := &Bluetooth{mgmt: -1, ctrl: -1, intr: -1, journal: journal}
	if d, err := os.ReadFile(FichierBluetooth); err == nil {
		_ = json.Unmarshal(d, &b.reglages)
	}
	if b.reglages.Sortie != "bluetooth" {
		b.reglages.Sortie = "usb"
	}
	if b.reglages.Nom == "" {
		b.reglages.Nom = "Rigel KVM"
	}
	b.reglages.Dernier = dernierCorrige(b.reglages.Dernier, b.reglages.Cles)
	return b
}

// adresseAcceptee : x/sys/unix rend l'adresse d'un Accept dans l'ordre du
// noyau (octet de poids faible d'abord) mais retourne celle d'un Connect.
// Mesuré le 18/12 : l'iPhone 5C:13:CC:EF:80:D7 apparaissait en
// D7:80:EF:CC:13:5C, et c'est cette adresse inversée que la reconnexion
// après redémarrage aurait appelée.
func adresseAcceptee(a [6]byte) string { return adresseTexte(a[:]) }

// dernierCorrige : répare une adresse « dernier appareil » gardée à l'envers
// par le build 48, quand l'adresse remise à l'endroit est celle d'une clé.
func dernierCorrige(dernier string, cles []CleLien) string {
	a, err := adresseOctets(dernier)
	if err != nil {
		return dernier
	}
	// a est dans l'ordre du noyau ; retourné, adresseTexte l'écrit à l'envers.
	var r [6]byte
	for i := range r {
		r[i] = a[5-i]
	}
	inverse := adresseTexte(r[:])
	for _, c := range cles {
		if c.Adresse == dernier {
			return dernier
		}
	}
	for _, c := range cles {
		if c.Adresse == inverse {
			return inverse
		}
	}
	return dernier
}

func (b *Bluetooth) noter(s string) {
	if b.journal != nil {
		b.journal(s)
	}
}

func (b *Bluetooth) sauver() {
	d, _ := json.MarshalIndent(b.reglages, "", "  ")
	_ = os.MkdirAll(filepath.Dir(FichierBluetooth), 0o755)
	_ = ecrireAtomique(FichierBluetooth, d)
}

func controleurPresent() bool {
	_, err := os.Stat(RacineSys + DossierBT + "/hci0")
	return err == nil
}

func (b *Bluetooth) Etat() EtatBluetooth {
	b.mu.Lock()
	defer b.mu.Unlock()
	e := b.etat
	e.Present = controleurPresent()
	e.Actif = b.reglages.Actif
	e.Sortie = b.reglages.Sortie
	e.Appaires = nil
	for _, c := range b.reglages.Cles {
		e.Appaires = append(e.Appaires, c.Adresse)
	}
	if e.Visible && time.Now().UnixMilli() > e.VisibleFin {
		e.Visible = false
	}
	return e
}

// SortieBluetooth : vrai quand le clavier et la souris doivent partir en
// Bluetooth (choisi ET un appareil relié). Sinon l'USB garde la main.
func (b *Bluetooth) SortieBluetooth() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.reglages.Sortie == "bluetooth" && b.intr >= 0
}

// Active : interface hid.RigelRedirection.
func (b *Bluetooth) Active() bool { return b.SortieBluetooth() }

func (b *Bluetooth) envoyer(r []byte) error {
	b.mu.Lock()
	fd := b.intr
	b.mu.Unlock()
	if fd < 0 {
		return errors.New("no Bluetooth device connected")
	}
	b.envoi.Lock()
	defer b.envoi.Unlock()
	_, err := unix.Write(fd, r)
	return err
}

func (b *Bluetooth) Clavier(usb []byte) error {
	r, err := RapportClavierBT(usb)
	if err != nil {
		return err
	}
	return b.envoyer(r)
}

func (b *Bluetooth) Relatif(usb []byte) error {
	r, err := RapportRelatifBT(usb)
	if err != nil {
		return err
	}
	return b.envoyer(r)
}

func (b *Bluetooth) Absolu(usb []byte) error {
	r, err := RapportAbsoluBT(usb)
	if err != nil {
		return err
	}
	return b.envoyer(r)
}

// Demarrer : appelé au lancement du serveur ; ne fait rien si le Bluetooth
// n'est pas activé dans les réglages.
func (b *Bluetooth) Demarrer() {
	b.mu.Lock()
	actif := b.reglages.Actif
	b.mu.Unlock()
	if actif {
		if err := b.allumer(); err != nil {
			b.noter("bluetooth: " + err.Error())
		}
	}
}

func (b *Bluetooth) erreur(err error) error {
	b.mu.Lock()
	b.etat.Erreur = err.Error()
	b.mu.Unlock()
	b.noter("bluetooth: error: " + err.Error())
	return err
}

func (b *Bluetooth) allumer() error {
	b.mu.Lock()
	if b.mgmt >= 0 {
		b.mu.Unlock()
		return nil
	}
	b.etat.Erreur = ""
	b.mu.Unlock()
	if !controleurPresent() {
		return b.erreur(errors.New("no Bluetooth controller (hci0) seen by the kernel"))
	}
	// 1. Monter hci0 (EALREADY ou EBUSY : déjà monté).
	s, err := unix.Socket(unix.AF_BLUETOOTH, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.BTPROTO_HCI)
	if err != nil {
		return b.erreur(fmt.Errorf("Bluetooth socket: %w", err))
	}
	if err := unix.IoctlSetInt(s, hciDevUp, 0); err != nil && !errors.Is(err, unix.EALREADY) && !errors.Is(err, unix.EBUSY) {
		unix.Close(s)
		return b.erreur(fmt.Errorf("hci0 up: %w", err))
	}
	unix.Close(s)
	// 2. Canal de gestion.
	m, err := unix.Socket(unix.AF_BLUETOOTH, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.BTPROTO_HCI)
	if err != nil {
		return b.erreur(err)
	}
	if err := unix.Bind(m, &unix.SockaddrHCI{Dev: 0xFFFF, Channel: unix.HCI_CHANNEL_CONTROL}); err != nil {
		unix.Close(m)
		return b.erreur(fmt.Errorf("mgmt channel: %w", err))
	}
	b.mu.Lock()
	b.mgmt = m
	b.attente = map[uint16]chan reponseMgmt{}
	b.arret = make(chan struct{})
	arret := b.arret
	b.mu.Unlock()
	go b.lireGestion(m, arret)

	info, err := b.commande(mgmtLireInfo, nil)
	if err != nil {
		b.eteindre()
		return b.erreur(err)
	}
	if len(info) >= 6 {
		b.mu.Lock()
		b.etat.Adresse = adresseTexte(info[:6])
		b.mu.Unlock()
	}
	b.mu.Lock()
	cles := append([]CleLien(nil), b.reglages.Cles...)
	nom := b.reglages.Nom
	b.mu.Unlock()
	// L'ordre compte : allumer d'abord, sinon SSP, capacités et classe
	// répondent 0x0F (non allumé), noté par Sipeed.
	etapes := []struct {
		op     uint16
		params []byte
		nom    string
	}{
		{mgmtChargerCles, ParamsChargerCles(cles), "load keys"},
		{mgmtAllume, []byte{1}, "power"},
		{mgmtAppairable, []byte{1}, "bondable"},
		{mgmtSSP, []byte{1}, "ssp"},
		{mgmtCapacites, []byte{sansEntreeNiSortie}, "io capability"},
		{mgmtNom, nomParams(nom), "name"},
		{mgmtClasse, []byte{0x05, 0xC0}, "class"}, // périphérique, clavier et pointeur
		{mgmtConnectable, []byte{1}, "connectable"},
	}
	for _, e := range etapes {
		if _, err := b.commande(e.op, e.params); err != nil {
			b.eteindre()
			return b.erreur(fmt.Errorf("%s: %w", e.nom, err))
		}
	}
	// 3. Serveurs SDP et HID.
	sdp := ServeurSDP{Enregistrements: []enregistrementSDP{enregistrementHID(nom), enregistrementPnP()}}
	for _, psm := range []uint16{psmSDP, psmHIDControle, psmHIDInterrupt} {
		fd, err := ecouterL2CAP(psm)
		if err != nil {
			b.eteindre()
			return b.erreur(fmt.Errorf("listen PSM 0x%04x: %w", psm, err))
		}
		b.mu.Lock()
		b.serveurs = append(b.serveurs, fd)
		b.mu.Unlock()
		switch psm {
		case psmSDP:
			go b.accepterSDP(fd, sdp, arret)
		default:
			go b.accepterHID(fd, psm, arret)
		}
	}
	b.mu.Lock()
	b.etat.Pret = true
	dernier := b.reglages.Dernier
	b.mu.Unlock()
	b.noter("bluetooth: ready, address " + b.Etat().Adresse)
	if dernier != "" {
		go b.reconnecter(dernier, arret)
	}
	return nil
}

func nomParams(nom string) []byte {
	p := make([]byte, 249+11)
	copy(p[:249], nom)
	copy(p[249:], nom)
	if len(nom) > 10 {
		p[249+10] = 0
	}
	return p
}

// mtuSortant : MTU sortant du canal L2CAP (struct l2cap_options du noyau :
// omtu, imtu, flush_to, mode, fcs, max_tx, txwin_size, 12 octets ; SOL_L2CAP
// = 6, L2CAP_OPTIONS = 1). 0 si illisible : pas de limite, comme avant.
func mtuSortant(fd int) int {
	var o [12]byte
	n := uint32(len(o))
	_, _, e := unix.Syscall6(unix.SYS_GETSOCKOPT, uintptr(fd), 6, 1,
		uintptr(unsafe.Pointer(&o[0])), uintptr(unsafe.Pointer(&n)), 0)
	if e != 0 || n < 2 {
		return 0
	}
	m := int(binary.LittleEndian.Uint16(o[:2]))
	// 48 octets : MTU minimal L2CAP ; en dessous, la lecture est fausse.
	if m < 48 {
		return 0
	}
	return m
}

func ecouterL2CAP(psm uint16) (int, error) {
	fd, err := unix.Socket(unix.AF_BLUETOOTH, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, unix.BTPROTO_L2CAP)
	if err != nil {
		return -1, err
	}
	_ = unix.SetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_REUSEADDR, 1)
	// Sécurité basse (1) comme Sipeed : l'appairage SSP chiffre déjà le lien.
	_ = unix.SetsockoptString(fd, solBluetooth, btSecurite, string([]byte{1, 0}))
	if err := unix.Bind(fd, &unix.SockaddrL2{PSM: psm}); err != nil {
		unix.Close(fd)
		return -1, err
	}
	if err := unix.Listen(fd, 1); err != nil {
		unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

func (b *Bluetooth) commande(op uint16, params []byte) ([]byte, error) {
	b.mu.Lock()
	m := b.mgmt
	if m < 0 {
		b.mu.Unlock()
		return nil, errors.New("Bluetooth is off")
	}
	ch := make(chan reponseMgmt, 1)
	b.attente[op] = ch
	b.mu.Unlock()
	pdu := make([]byte, 6, 6+len(params))
	binary.LittleEndian.PutUint16(pdu[0:], op)
	binary.LittleEndian.PutUint16(pdu[2:], 0) // hci0
	binary.LittleEndian.PutUint16(pdu[4:], uint16(len(params)))
	if _, err := unix.Write(m, append(pdu, params...)); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		if r.statut != 0 {
			return nil, fmt.Errorf("status 0x%02x", r.statut)
		}
		return r.donnees, nil
	case <-time.After(delaiCommandeBT):
		return nil, errors.New("no answer from the controller")
	}
}

func (b *Bluetooth) lireGestion(m int, arret chan struct{}) {
	tampon := make([]byte, 4096)
	for {
		n, err := unix.Read(m, tampon)
		select {
		case <-arret:
			return
		default:
		}
		if err != nil {
			if errors.Is(err, unix.EINTR) {
				continue
			}
			return
		}
		if n < 6 {
			continue
		}
		code := binary.LittleEndian.Uint16(tampon[0:])
		long := int(binary.LittleEndian.Uint16(tampon[4:]))
		if 6+long > n {
			continue
		}
		b.evenement(code, append([]byte(nil), tampon[6:6+long]...))
	}
}

func (b *Bluetooth) evenement(code uint16, p []byte) {
	switch code {
	case evCommandeFinie, evCommandeEtat:
		if len(p) < 3 {
			return
		}
		op := binary.LittleEndian.Uint16(p)
		b.mu.Lock()
		ch := b.attente[op]
		delete(b.attente, op)
		b.mu.Unlock()
		if ch != nil {
			// La réponse « état » ne porte pas de données ; une commande qui
			// répond ainsi avec le statut 0 est en cours, on la tient pour faite.
			ch <- reponseMgmt{statut: p[2], donnees: p[3:]}
		}
	case evDemandeConfirm:
		// Just Works : sans écran ni clavier de notre côté, on confirme.
		if len(p) >= 7 {
			b.noter("bluetooth: pairing request from " + adresseTexte(p[:6]) + ", confirmed (Just Works)")
			b.envoiBrut(mgmtConfirmer, p[:7])
		}
	case evDemandePIN:
		if len(p) >= 7 {
			b.noter("bluetooth: PIN request from " + adresseTexte(p[:6]) + ", answered 0000")
			// Anciens appareils sans SSP : PIN 0000 (Sipeed).
			r := append(append([]byte(nil), p[:7]...), 4)
			pin := make([]byte, 16)
			copy(pin, "0000")
			b.envoiBrut(mgmtReponsePIN, append(r, pin...))
		}
	case evNouvelleCle:
		c, garder, err := LireNouvelleCle(p)
		if err != nil || !garder {
			return
		}
		b.mu.Lock()
		var cles []CleLien
		for _, k := range b.reglages.Cles {
			if k.Adresse != c.Adresse {
				cles = append(cles, k)
			}
		}
		b.reglages.Cles = append(cles, c)
		b.reglages.Dernier = c.Adresse
		b.sauver()
		b.mu.Unlock()
		b.noter("bluetooth: paired with " + c.Adresse)
	case evConnecte:
		if len(p) >= 6 {
			b.noter("bluetooth: link up " + adresseTexte(p[:6]))
		}
	case evDeconnecte:
		if len(p) >= 6 {
			b.noter("bluetooth: link down " + adresseTexte(p[:6]))
		}
	case evEchecAuth:
		if len(p) >= 8 {
			b.noter(fmt.Sprintf("bluetooth: pairing failed with %s (status 0x%02x)", adresseTexte(p[:6]), p[7]))
		}
	case 0x0006, 0x0007: // nouveaux réglages, classe changée : sans intérêt
	default:
		// 08/12 : tout autre événement est noté, pour voir l'appairage pas à
		// pas au prochain essai (le premier n'a laissé aucune trace).
		b.noter(fmt.Sprintf("bluetooth: kernel event 0x%04x, %d bytes", code, len(p)))
	}
}

func (b *Bluetooth) envoiBrut(op uint16, params []byte) {
	b.mu.Lock()
	m := b.mgmt
	b.mu.Unlock()
	if m < 0 {
		return
	}
	pdu := make([]byte, 6, 6+len(params))
	binary.LittleEndian.PutUint16(pdu[0:], op)
	binary.LittleEndian.PutUint16(pdu[4:], uint16(len(params)))
	_, _ = unix.Write(m, append(pdu, params...))
}

func (b *Bluetooth) accepterSDP(fd int, sdp ServeurSDP, arret chan struct{}) {
	for {
		c, _, err := unix.Accept(fd)
		if err != nil {
			select {
			case <-arret:
				return
			default:
			}
			if errors.Is(err, unix.EINTR) || errors.Is(err, unix.ECONNABORTED) {
				continue
			}
			return
		}
		b.mu.Lock()
		if b.enfants == nil {
			b.enfants = map[int]struct{}{}
		}
		b.enfants[c] = struct{}{}
		b.mu.Unlock()
		b.noter("bluetooth: SDP connection")
		go func() {
			defer func() {
				b.mu.Lock()
				_, encore := b.enfants[c]
				delete(b.enfants, c)
				b.mu.Unlock()
				if encore {
					unix.Close(c)
				}
			}()
			tampon := make([]byte, 1024)
			demandes := 0
			serveur := sdp
			serveur.MTU = mtuSortant(c)
			b.noter(fmt.Sprintf("bluetooth: SDP channel, host MTU %d", serveur.MTU))
			for {
				n, err := unix.Read(c, tampon)
				if err != nil || n == 0 {
					b.noter(fmt.Sprintf("bluetooth: SDP connection closed after %d request(s)", demandes))
					return
				}
				demandes++
				r := serveur.Repondre(tampon[:n])
				// Trace de l'appairage raté du 08/12 (« Pairing took too
				// long » sur le Mac) : quelle demande, et si on a répondu.
				b.noter(fmt.Sprintf("bluetooth: SDP request 0x%02x, %d bytes, answer %d bytes", tampon[0], n, len(r)))
				if r != nil {
					if _, err := unix.Write(c, r); err != nil {
						b.noter(fmt.Sprintf("bluetooth: SDP answer of %d bytes not sent (MTU %d): %v", len(r), serveur.MTU, err))
						return
					}
				}
			}
		}()
	}
}

func (b *Bluetooth) accepterHID(fd int, psm uint16, arret chan struct{}) {
	for {
		c, sa, err := unix.Accept(fd)
		if err != nil {
			select {
			case <-arret:
				return
			default:
			}
			if errors.Is(err, unix.EINTR) || errors.Is(err, unix.ECONNABORTED) {
				continue
			}
			return
		}
		adresse := ""
		if l2, ok := sa.(*unix.SockaddrL2); ok {
			adresse = adresseAcceptee(l2.Addr)
		}
		b.noter(fmt.Sprintf("bluetooth: HID channel 0x%04x opened by %s", psm, adresse))
		b.canalOuvert(psm, c, adresse)
	}
}

// canalOuvert : un canal HID (contrôle ou interruption) vient d'être relié,
// par l'appareil ou par nous.
func (b *Bluetooth) canalOuvert(psm uint16, c int, adresse string) {
	b.mu.Lock()
	if psm == psmHIDControle {
		if b.ctrl >= 0 {
			unix.Close(b.ctrl)
		}
		b.ctrl = c
	} else {
		if b.intr >= 0 {
			unix.Close(b.intr)
		}
		b.intr = c
		b.etat.Connecte = adresse
		if adresse != "" {
			b.reglages.Dernier = adresse
			b.sauver()
		}
	}
	b.mu.Unlock()
	if psm == psmHIDControle {
		go b.servirControle(c)
	} else {
		b.noter("bluetooth: HID connected " + adresse)
		go b.surveillerInterruption(c)
	}
}

// servirControle : répond aux demandes de l'hôte sur le canal de contrôle.
func (b *Bluetooth) servirControle(c int) {
	tampon := make([]byte, 256)
	protocole := byte(1) // 1 = rapport, 0 = démarrage
	for {
		n, err := unix.Read(c, tampon)
		if err != nil || n == 0 {
			b.fermerCanal(c)
			return
		}
		t := tampon[0] & 0xF0
		var r []byte
		switch t {
		case transactionSetProto:
			protocole = tampon[0] & 1
			r = []byte{transactionHandshake}
		case transactionGetProto:
			r = []byte{transactionData, protocole}
		case transactionSetReport:
			r = []byte{transactionHandshake} // voyants du clavier : acceptés
		case transactionGetReport:
			r = []byte{transactionHandshake | 0x03} // demande non prise en charge
		case transactionControle:
			if tampon[0]&0x0F == 0x05 { // VIRTUAL_CABLE_UNPLUG
				b.fermerCanal(c)
				return
			}
			continue
		default:
			r = []byte{transactionHandshake | 0x03}
		}
		_, _ = unix.Write(c, r)
	}
}

func (b *Bluetooth) surveillerInterruption(c int) {
	tampon := make([]byte, 64)
	for {
		// Rapports de sortie de l'hôte (voyants) : lus et ignorés ; une erreur
		// veut dire que le lien est tombé.
		n, err := unix.Read(c, tampon)
		if err != nil || n == 0 {
			b.fermerCanal(c)
			return
		}
	}
}

func (b *Bluetooth) fermerCanal(c int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ctrl == c {
		b.ctrl = -1
	}
	if b.intr == c {
		b.intr = -1
		b.etat.Connecte = ""
	}
	unix.Close(c)
}

// reconnecter : l'enregistrement SDP dit « l'appareil relance la connexion »
// (0x0205) ; on essaie donc le dernier appareil, 3 fois à 10 s d'écart, au
// démarrage. Il doit être allumé et à portée.
func (b *Bluetooth) reconnecter(adresse string, arret chan struct{}) {
	a, err := adresseOctets(adresse)
	if err != nil {
		return
	}
	var humain [6]byte
	for i := range humain {
		humain[i] = a[5-i]
	}
	for essai := 0; essai < 3; essai++ {
		select {
		case <-arret:
			return
		case <-time.After(10 * time.Second):
		}
		b.mu.Lock()
		deja := b.intr >= 0
		b.mu.Unlock()
		if deja {
			return
		}
		ctrl, err := connecterL2CAP(humain, psmHIDControle)
		if err != nil {
			continue
		}
		intr, err := connecterL2CAP(humain, psmHIDInterrupt)
		if err != nil {
			unix.Close(ctrl)
			continue
		}
		b.canalOuvert(psmHIDControle, ctrl, adresse)
		b.canalOuvert(psmHIDInterrupt, intr, adresse)
		return
	}
}

func connecterL2CAP(adresse [6]byte, psm uint16) (int, error) {
	fd, err := unix.Socket(unix.AF_BLUETOOTH, unix.SOCK_SEQPACKET|unix.SOCK_CLOEXEC, unix.BTPROTO_L2CAP)
	if err != nil {
		return -1, err
	}
	if err := unix.Connect(fd, &unix.SockaddrL2{PSM: psm, Addr: adresse}); err != nil {
		unix.Close(fd)
		return -1, err
	}
	return fd, nil
}

func (b *Bluetooth) eteindre() {
	b.mu.Lock()
	m := b.mgmt
	b.mu.Unlock()
	if m >= 0 {
		_, _ = b.commande(mgmtVisible, []byte{0, 0, 0})
		_, _ = b.commande(mgmtConnectable, []byte{0})
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.arret != nil {
		close(b.arret)
		b.arret = nil
	}
	fds := append(b.serveurs, b.ctrl, b.intr, b.mgmt)
	for c := range b.enfants {
		fds = append(fds, c)
	}
	b.enfants = nil
	for _, fd := range fds {
		if fd >= 0 {
			// shutdown réveille un accept ou un read bloqué dans un autre fil ;
			// close seul ne le fait pas sous Linux.
			_ = unix.Shutdown(fd, unix.SHUT_RDWR)
			unix.Close(fd)
		}
	}
	b.serveurs, b.ctrl, b.intr, b.mgmt = nil, -1, -1, -1
	b.etat.Pret, b.etat.Visible, b.etat.Connecte = false, false, ""
}

// OuvrirAppairage : visible pendant FenetreAppairage (le noyau referme seul
// la fenêtre à la fin du délai).
func (b *Bluetooth) OuvrirAppairage() error {
	if err := b.allumer(); err != nil {
		return err
	}
	s := uint16(FenetreAppairage / time.Second)
	if _, err := b.commande(mgmtVisible, []byte{1, byte(s), byte(s >> 8)}); err != nil {
		return b.erreur(fmt.Errorf("discoverable: %w", err))
	}
	b.mu.Lock()
	b.etat.Visible = true
	b.etat.VisibleFin = time.Now().Add(FenetreAppairage).UnixMilli()
	b.mu.Unlock()
	return nil
}

// Oublier : retire la clé gardée et désappaire dans le noyau
// (UNPAIR_DEVICE : adresse, type 0 = BR/EDR, déconnecter 1).
func (b *Bluetooth) Oublier(adresse string) error {
	a, err := adresseOctets(adresse)
	if err != nil {
		return err
	}
	b.mu.Lock()
	var cles []CleLien
	for _, k := range b.reglages.Cles {
		if k.Adresse != adresse {
			cles = append(cles, k)
		}
	}
	b.reglages.Cles = cles
	if b.reglages.Dernier == adresse {
		b.reglages.Dernier = ""
	}
	b.sauver()
	actif := b.mgmt >= 0
	b.mu.Unlock()
	if actif {
		_, _ = b.commande(mgmtDesappairer, append(a[:], 0, 1))
	}
	return nil
}

func (b *Bluetooth) Regler(actif *bool, sortie string, nom string) error {
	b.mu.Lock()
	if sortie == "usb" || sortie == "bluetooth" {
		b.reglages.Sortie = sortie
	}
	if nom != "" {
		if len(nom) > 32 {
			nom = nom[:32]
		}
		b.reglages.Nom = nom
	}
	change := actif != nil && *actif != b.reglages.Actif
	if actif != nil {
		b.reglages.Actif = *actif
	}
	b.sauver()
	b.mu.Unlock()
	if change {
		if *actif {
			return b.allumer()
		}
		b.eteindre()
	}
	return nil
}

// Routes : GET /bluetooth, POST /bluetooth {enabled?, output?, name?},
// POST /bluetooth/pair, POST /bluetooth/forget {address}.
func (b *Bluetooth) Routes(api gin.IRoutes) {
	api.GET("/bluetooth", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, b.Etat())
	})
	api.POST("/bluetooth", func(c *gin.Context) {
		var rsp proto.Response
		var req struct {
			Actif  *bool  `json:"enabled"`
			Sortie string `json:"output"`
			Nom    string `json:"name"`
		}
		if c.ShouldBindJSON(&req) != nil {
			rsp.ErrRsp(c, -1, "invalid arguments")
			return
		}
		if err := b.Regler(req.Actif, req.Sortie, req.Nom); err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, b.Etat())
	})
	api.POST("/bluetooth/pair", func(c *gin.Context) {
		var rsp proto.Response
		if err := b.OuvrirAppairage(); err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, b.Etat())
	})
	api.POST("/bluetooth/forget", func(c *gin.Context) {
		var rsp proto.Response
		var req struct {
			Adresse string `json:"address"`
		}
		if c.ShouldBindJSON(&req) != nil {
			rsp.ErrRsp(c, -1, "invalid arguments")
			return
		}
		if err := b.Oublier(req.Adresse); err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, b.Etat())
	})
}

// Arreter : fermeture propre (contexte du serveur).
func (b *Bluetooth) Arreter(ctx context.Context) {
	<-ctx.Done()
	b.eteindre()
}
