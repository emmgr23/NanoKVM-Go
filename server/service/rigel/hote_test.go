package rigel

import (
	"bytes"
	"encoding/binary"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// bailDeTest : une entrée de 36 octets au format de udhcpd (busybox).
func bailDeTest(ip net.IP, mac string, nom string) []byte {
	e := make([]byte, 36)
	binary.BigEndian.PutUint32(e[0:], 3600)
	copy(e[4:8], ip.To4())
	hw, _ := net.ParseMAC(mac)
	copy(e[8:14], hw)
	copy(e[14:34], nom)
	return e
}

func TestLireBaux(t *testing.T) {
	contenu := make([]byte, 8)
	contenu = append(contenu, bailDeTest(net.ParseIP("10.73.153.2"), "aa:bb:cc:dd:ee:01", "MacBook-Pro-de-Emm")...)
	contenu = append(contenu, make([]byte, 36)...) // entrée vide (0.0.0.0) ignorée
	contenu = append(contenu, 0, 1, 2)             // reste tronqué ignoré
	baux := LireBaux(contenu)
	if len(baux) != 1 {
		t.Fatalf("%d baux, want 1", len(baux))
	}
	if b := baux[0]; b.IP != "10.73.153.2" || b.MAC != "aa:bb:cc:dd:ee:01" || b.Nom != "MacBook-Pro-de-Emm" {
		t.Fatalf("bail %+v", b)
	}
	// Nom de 20 octets sans zéro final, et caractères de contrôle retirés.
	c2 := append(make([]byte, 8), bailDeTest(net.ParseIP("10.0.0.2"), "aa:bb:cc:dd:ee:02", "DESKTOP-4F2K\x07XXXXXXXXX")...)
	if b := LireBaux(c2); len(b) != 1 || b[0].Nom != "DESKTOP-4F2KXXXXXXX" {
		t.Fatalf("nom tronqué : %+v", b)
	}
}

func TestVoisinsARP(t *testing.T) {
	arp := "IP address       HW type     Flags       HW address            Mask     Device\n" +
		"192.168.8.1      0x1         0x2         11:22:33:44:55:66     *        wlan0\n" +
		"10.73.153.2      0x1         0x2         aa:bb:cc:dd:ee:01     *        usb0\n" +
		"10.73.153.9      0x1         0x0         00:00:00:00:00:00     *        usb0\n"
	if ips := voisinsARP(arp, "usb0"); len(ips) != 1 || ips[0] != "10.73.153.2" {
		t.Fatalf("voisins %v", ips)
	}
}

// reponseMac : réponse Bonjour comme celle d'un Mac (PTR puis TXT), avec
// compression des noms.
func reponseMac() []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, [6]uint16{0x5247, 0x8400, 0, 2, 0, 0})
	// 12 : « _device-info._tcp.local » (repris par pointeur ensuite)
	nomService := b.Len()
	for _, p := range []string{"_device-info", "_tcp", "local"} {
		b.WriteByte(byte(len(p)))
		b.WriteString(p)
	}
	b.WriteByte(0)
	// PTR vers « MacBook Pro de Emm._device-info._tcp.local »
	_ = binary.Write(&b, binary.BigEndian, [3]uint16{12, 1, 0})
	_ = binary.Write(&b, binary.BigEndian, uint16(4500))
	instance := "MacBook Pro de Emm"
	_ = binary.Write(&b, binary.BigEndian, uint16(1+len(instance)+2))
	debutInstance := b.Len()
	b.WriteByte(byte(len(instance)))
	b.WriteString(instance)
	_ = binary.Write(&b, binary.BigEndian, uint16(0xc000|nomService))
	// TXT de l'instance : « model=MacBookPro18,2 » et « osxvers=26 »
	_ = binary.Write(&b, binary.BigEndian, uint16(0xc000|debutInstance))
	_ = binary.Write(&b, binary.BigEndian, [3]uint16{16, 1, 0})
	_ = binary.Write(&b, binary.BigEndian, uint16(4500))
	txt := []string{"model=MacBookPro18,2", "osxvers=26"}
	lg := 0
	for _, s := range txt {
		lg += 1 + len(s)
	}
	_ = binary.Write(&b, binary.BigEndian, uint16(lg))
	for _, s := range txt {
		b.WriteByte(byte(len(s)))
		b.WriteString(s)
	}
	return b.Bytes()
}

func TestLireDeviceInfo(t *testing.T) {
	nom, modele, err := LireDeviceInfo(reponseMac())
	if err != nil || nom != "MacBook Pro de Emm" || modele != "MacBookPro18,2" {
		t.Fatalf("nom %q modèle %q err %v", nom, modele, err)
	}
	// Paquets malformés : jamais de panique.
	p := reponseMac()
	for n := 0; n < len(p); n++ {
		_, _, _ = LireDeviceInfo(p[:n])
	}
	boucle := []byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0xc0, 12}
	if _, _, err := LireDeviceInfo(boucle); err == nil {
		t.Fatal("pointeur en boucle accepté")
	}
}

func TestRequeteDeviceInfo(t *testing.T) {
	q := requeteDeviceInfo(1)
	if n, fin, err := lireNom(q, 12); err != nil || n != "_device-info._tcp.local" || binary.BigEndian.Uint16(q[fin:]) != 12 {
		t.Fatalf("requête %q %v", n, err)
	}
}

// De bout en bout : un faux Mac sur la boucle locale répond à la question.
func TestSonderAvecFauxMac(t *testing.T) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	go func() {
		tampon := make([]byte, 512)
		n, de, err := conn.ReadFromUDP(tampon)
		if err != nil || n < 12 {
			return
		}
		_, _ = conn.WriteToUDP(reponseMac(), de)
	}()
	ancienPort, ancienBaux, ancienIf, ancienARP := portMDNS, ModeleBaux, FichierIfnameNCM, FichierARP
	t.Cleanup(func() {
		portMDNS, ModeleBaux, FichierIfnameNCM, FichierARP = ancienPort, ancienBaux, ancienIf, ancienARP
	})
	portMDNS = conn.LocalAddr().(*net.UDPAddr).Port
	d := t.TempDir()
	FichierIfnameNCM = filepath.Join(d, "ifname")
	_ = os.WriteFile(FichierIfnameNCM, []byte("usb0\n"), 0o644)
	ModeleBaux = filepath.Join(d, "udhcpd.%s.leases")
	_ = os.WriteFile(filepath.Join(d, "udhcpd.usb0.leases"),
		append(make([]byte, 8), bailDeTest(net.ParseIP("127.0.0.1"), "aa:bb:cc:dd:ee:01", "MacBook-Pro-de-Emm")...), 0o644)
	FichierARP = filepath.Join(d, "arp")
	// Le Mac répond sur le câble : son entrée ARP est complète (03/12, seul
	// le bail d'un appareil présent compte).
	_ = os.WriteFile(FichierARP, []byte("IP address       HW type     Flags       HW address            Mask     Device\n"+
		"127.0.0.1        0x1         0x2         aa:bb:cc:dd:ee:01     *        usb0\n"), 0o644)
	h, notes := Sonder()
	if h.IP != "127.0.0.1" || h.NomDHCP != "MacBook-Pro-de-Emm" || h.NomBonjour != "MacBook Pro de Emm" || h.Modele != "MacBookPro18,2" {
		t.Fatalf("hôte %+v (%s)", h, notes)
	}
	// Bail resté dans le fichier, mais l'appareil ne répond plus : personne.
	_ = os.Remove(FichierARP)
	if h, _ := Sonder(); h.IP != "" {
		t.Fatalf("ancien bail montré alors que rien ne répond : %+v", h)
	}
	// Sans bail ni ARP : personne.
	_ = os.Remove(filepath.Join(d, "udhcpd.usb0.leases"))
	if h, _ := Sonder(); h.IP != "" {
		t.Fatalf("hôte inventé %+v", h)
	}
}

// 03/12 : le bail gardé est celui de l'appareil qui répond sur le câble,
// pas le dernier du fichier (bail du Mac montré avec l'iPad branché).
func TestBailBranche(t *testing.T) {
	baux := []Bail{
		{IP: "10.47.127.100", MAC: "aa:bb:cc:dd:ee:01", Nom: "Emms-MBP"},
		{IP: "10.47.127.101", MAC: "aa:bb:cc:dd:ee:02", Nom: ""},
	}
	arp := "IP address       HW type     Flags       HW address            Mask     Device\n" +
		"10.47.127.100    0x1         0x2         AA:BB:CC:DD:EE:01     *        usb0\n"
	b, ok := bailBranche(baux, voisinsARPMac(arp, "usb0"))
	if !ok || b.Nom != "Emms-MBP" {
		t.Fatalf("Mac branché : %+v %v", b, ok)
	}
	arpIPad := "IP address       HW type     Flags       HW address            Mask     Device\n" +
		"10.47.127.101    0x1         0x2         aa:bb:cc:dd:ee:02     *        usb0\n"
	b, ok = bailBranche(baux, voisinsARPMac(arpIPad, "usb0"))
	if !ok || b.Nom != "" || b.IP != "10.47.127.101" {
		t.Fatalf("iPad branché : %+v %v", b, ok)
	}
	if _, ok := bailBranche(baux, voisinsARPMac("", "usb0")); ok {
		t.Fatal("aucun appareil branché : aucun bail attendu")
	}
}

// Même adresse redonnée à un autre appareil : le modèle n'est pas hérité.
func TestGarderBonjourMemeAppareil(t *testing.T) {
	mac := Hote{IP: "10.47.127.100", MAC: "aa:bb:cc:dd:ee:01", Modele: "MacBookPro18,2"}
	ipad := Hote{IP: "10.47.127.100", MAC: "aa:bb:cc:dd:ee:02"}
	if h := garderBonjour(mac, ipad); h.Modele != "" {
		t.Fatalf("modèle du Mac hérité par l'iPad : %+v", h)
	}
	memeMac := Hote{IP: "10.47.127.100", MAC: "aa:bb:cc:dd:ee:01"}
	if h := garderBonjour(mac, memeMac); h.Modele != "MacBookPro18,2" {
		t.Fatalf("modèle perdu pour le même Mac : %+v", h)
	}
}

// iPad (03/12) : pas de _device-info, le modèle vient du TXT « rpMd= » de
// _companion-link, le nom du PTR.
func TestLireCompanionLink(t *testing.T) {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.BigEndian, [6]uint16{0, 0x8400, 0, 2, 0, 0})
	nomService := b.Len()
	for _, p := range []string{"_companion-link", "_tcp", "local"} {
		b.WriteByte(byte(len(p)))
		b.WriteString(p)
	}
	b.WriteByte(0)
	_ = binary.Write(&b, binary.BigEndian, [3]uint16{12, 1, 0})
	_ = binary.Write(&b, binary.BigEndian, uint16(4500))
	instance := "iPad de Emm"
	_ = binary.Write(&b, binary.BigEndian, uint16(1+len(instance)+2))
	debutInstance := b.Len()
	b.WriteByte(byte(len(instance)))
	b.WriteString(instance)
	_ = binary.Write(&b, binary.BigEndian, uint16(0xc000|nomService))
	_ = binary.Write(&b, binary.BigEndian, uint16(0xc000|debutInstance))
	_ = binary.Write(&b, binary.BigEndian, [3]uint16{16, 1, 0})
	_ = binary.Write(&b, binary.BigEndian, uint16(4500))
	txt := []string{"rpFl=0x20000", "rpMd=iPad13,8"}
	lg := 0
	for _, s := range txt {
		lg += 1 + len(s)
	}
	_ = binary.Write(&b, binary.BigEndian, uint16(lg))
	for _, s := range txt {
		b.WriteByte(byte(len(s)))
		b.WriteString(s)
	}
	nom, modele, err := LireDeviceInfo(b.Bytes())
	if err != nil || nom != "iPad de Emm" || modele != "iPad13,8" {
		t.Fatalf("nom %q modèle %q err %v", nom, modele, err)
	}
	if n, s := AffichageHote(Hote{IP: "10.47.127.101", Modele: modele}); n != "iPad" || s != "iPadOS" {
		t.Fatalf("affichage %q %q", n, s)
	}
	// La requête porte les deux questions.
	q := requeteDeviceInfo(1)
	if binary.BigEndian.Uint16(q[4:]) != 2 || !bytes.Contains(q, []byte("_companion-link")) {
		t.Fatal("question _companion-link absente")
	}
}

// 25/12 : réseau USB coupé dans les réglages (pas de fonction ncm dans le
// gadget) ; la note le dit au lieu de « no host on usb0 (link ?) ».
func TestSonderReseauCoupe(t *testing.T) {
	d := t.TempDir()
	ancienBaux, ancienIf, ancienARP := ModeleBaux, FichierIfnameNCM, FichierARP
	defer func() { ModeleBaux, FichierIfnameNCM, FichierARP = ancienBaux, ancienIf, ancienARP }()
	ModeleBaux = filepath.Join(d, "baux.%s")
	FichierIfnameNCM = filepath.Join(d, "absent")
	FichierARP = filepath.Join(d, "arp")
	h, notes := Sonder()
	if h.IP != "" || !strings.Contains(notes, "USB network is off") {
		t.Fatalf("%+v, %q", h, notes)
	}
}
