package rigel

import (
	"errors"
	"net"
	"time"

	"golang.org/x/net/ipv4"
)

// Bonjour par le groupe multicast (02/12). Mesuré sur le Mac d'Emm : la
// question envoyée directement à son adresse (10.47.127.100:5353) restait
// sans réponse (« i/o timeout » dans le journal, source « hote »). macOS
// répond aux questions posées au groupe 224.0.0.251:5353 ; posée depuis un
// autre port que 5353, la réponse revient à ce port (RFC 6762, 6.7, « legacy
// unicast »). La question part par l'interface du câble USB, jamais par le
// Wi-Fi.

var groupeMDNS = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

func demanderBonjourGroupe(iface, ipHote string) (string, string, error) {
	ifi, err := net.InterfaceByName(iface)
	if err != nil {
		return "", "", err
	}
	adresses, err := ifi.Addrs()
	if err != nil {
		return "", "", err
	}
	var locale net.IP
	for _, a := range adresses {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
			locale = n.IP
			break
		}
	}
	if locale == nil {
		return "", "", errors.New("no IPv4 address on " + iface)
	}
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: locale})
	if err != nil {
		return "", "", err
	}
	defer c.Close()
	p := ipv4.NewPacketConn(c)
	if err := p.SetMulticastInterface(ifi); err != nil {
		return "", "", err
	}
	// TTL 255 : valeur exigée pour mDNS (RFC 6762, 11).
	_ = p.SetMulticastTTL(255)
	_ = c.SetDeadline(time.Now().Add(attenteMDNS))
	if _, err := c.WriteToUDP(requeteDeviceInfo(0x5248), groupeMDNS); err != nil {
		return "", "", err
	}
	tampon := make([]byte, 9000)
	cible := net.ParseIP(ipHote)
	var nom string
	for {
		n, src, err := c.ReadFromUDP(tampon)
		if err != nil {
			if nom != "" {
				return nom, "", nil
			}
			return "", "", err
		}
		// Seulement l'ordinateur du câble : un autre appareil Bonjour sur
		// le même lien ne doit pas donner son modèle.
		if cible != nil && !src.IP.Equal(cible) {
			continue
		}
		n2, modele, err := LireDeviceInfo(tampon[:n])
		if err != nil {
			continue
		}
		if modele != "" {
			return n2, modele, nil
		}
		if n2 != "" {
			nom = n2
		}
	}
}
