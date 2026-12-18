package rigel

// Webcam vers la cible (F9, 04/12) : la caméra du navigateur devient une
// webcam USB de l'ordinateur (classe UVC, MJPEG 1280x720 ou 640x480 à
// 30 i/s). Le navigateur envoie des images JPEG ; ce fichier les remet au
// pilote UVC du gadget USB et répond aux questions de l'ordinateur sur le
// format (contrôles « probe » et « commit » de la norme UVC).
//
// Désactivée par défaut : il faut l'activer dans les réglages, ce qui
// écrit /boot/rigel.uvc puis relance l'USB. usbdev.sh n'ajoute la fonction
// que si le noyau la connaît et si les points d'accès USB suffisent (7 en
// entrée, relevé par Kuroneko) ; sinon il écrit la raison dans
// /run/rigel-uvc.state et l'USB reste celui de Sipeed.
//
// Les codes ioctl et les tailles de structures sont ceux de l'ARM 32 bits
// avec time_t sur 32 bits, seule forme connue du noyau 4.19 de Sipeed (les
// ioctl V4L2 en temps 64 bits n'existent qu'à partir du 5.6) : v4l2_buffer
// 68 octets, v4l2_event 128, v4l2_format 204. Mesuré le 04/12 en compilant
// linux/videodev2.h et linux/usb/g_uvc.h pour armhf (-D_TIME_BITS=32) et en
// lançant le programme sous qemu-arm : mêmes tailles, mêmes décalages, mêmes
// codes. Sur un autre processeur, la webcam se dit indisponible.

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
	"golang.org/x/sys/unix"

	"NanoKVM-Server/proto"
)

var (
	FichierUVCBoot = "/boot/rigel.uvc"
	FichierUVCEtat = "/run/rigel-uvc.state"
	DossierV4L     = "/sys/class/video4linux"
)

const (
	vidiocSubscribeEvent = 0x4020565A
	vidiocDQEvent        = 0x80805659
	vidiocSFmt           = 0xC0CC5605
	vidiocReqBufs        = 0xC0145608
	vidiocQueryBuf       = 0xC0445609
	vidiocQBuf           = 0xC044560F
	vidiocDQBuf          = 0xC0445611
	vidiocStreamOn       = 0x40045612
	vidiocStreamOff      = 0x40045613
	uvciocSendResponse   = 0x40405501

	v4l2BufTypeVideoOutput = 2
	v4l2MemoryMmap         = 1
	v4l2FieldNone          = 1
	v4l2PixFmtMJPEG        = 0x47504A4D // 'MJPG'

	uvcEvConnect    = 0x08000000
	uvcEvDisconnect = 0x08000001
	uvcEvStreamOn   = 0x08000002
	uvcEvStreamOff  = 0x08000003
	uvcEvSetup      = 0x08000004
	uvcEvData       = 0x08000005

	tailleBufferV4L = 68
	tailleEventV4L  = 128
	tailleFormatV4L = 204
	nbTampons       = 3 // un affiché, un en file, un en écriture
)

// Formats annoncés par usbdev.sh (même ordre : index 1 puis 2).
var cadresUVC = []struct{ L, H int }{{1280, 720}, {640, 480}}

const intervalle30 = 333333 // 30 i/s, en unités de 100 ns

type EtatWebcam struct {
	Disponible bool   `json:"available"` // le gadget a la fonction UVC
	Active     bool   `json:"enabled"`   // demandée (/boot/rigel.uvc)
	Raison     string `json:"reason,omitempty"`
	// Impossible : le noyau n'a pas la fonction webcam (08/12, Go+ en
	// 4.19.125 : « mkdir functions/uvc.essai » refusé, aucun usb_f_uvc sur
	// le disque). La page retire alors l'interrupteur.
	Impossible bool   `json:"unsupported"`
	Diffuse    bool   `json:"streaming"` // l'ordinateur lit la webcam
	Format     string `json:"format,omitempty"`
	Images     int64  `json:"frames"`
}

type Webcam struct {
	mu            sync.Mutex
	image         []byte
	diffuse       bool
	format        int
	images        int64
	RedemarrerUSB func() error
}

func (w *Webcam) Image(jpeg []byte) {
	if len(jpeg) < 4 || jpeg[0] != 0xFF || jpeg[1] != 0xD8 {
		return
	}
	w.mu.Lock()
	w.image = jpeg
	w.mu.Unlock()
}

// peripherique : /dev/videoN dont le nom dit « uvc » (pilote g_uvc).
func peripheriqueUVC() string {
	entrees, _ := os.ReadDir(DossierV4L)
	for _, e := range entrees {
		n := strings.ToLower(lireFichierTexte(filepath.Join(DossierV4L, e.Name(), "name")))
		if strings.Contains(n, "uvc") || strings.Contains(n, "gadget") {
			return "/dev/" + e.Name()
		}
	}
	return ""
}

func (w *Webcam) Etat() EtatWebcam {
	_, err := os.Stat(FichierUVCBoot)
	e := EtatWebcam{Active: err == nil, Raison: lireFichierTexte(FichierUVCEtat)}
	e.Impossible = webcamImpossible(e.Raison)
	if e.Impossible && e.Active && w.OublierSiImpossible() {
		e.Active = false
	}
	if runtime.GOARCH != "arm" {
		e.Raison = "webcam needs the KVM's 32-bit ARM processor"
		return e
	}
	e.Disponible = peripheriqueUVC() != ""
	w.mu.Lock()
	e.Diffuse, e.Images = w.diffuse, w.images
	if w.diffuse && w.format >= 1 && w.format <= len(cadresUVC) {
		c := cadresUVC[w.format-1]
		e.Format = itoa(c.L) + "x" + itoa(c.H)
	}
	w.mu.Unlock()
	return e
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func ioctl(fd int, req uintptr, p unsafe.Pointer) error {
	_, _, e := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), req, uintptr(p))
	if e != 0 {
		return e
	}
	return nil
}

// ControleSondage : structure probe/commit de UVC 1.1 (34 octets ; un hôte
// UVC 1.0 en lit 26).
func ControleSondage(format, cadre int) []byte {
	if format < 1 || format > 1 || cadre < 1 || cadre > len(cadresUVC) {
		cadre = 1
	}
	c := cadresUVC[cadre-1]
	b := make([]byte, 34)
	binary.LittleEndian.PutUint16(b[0:], 1) // bmHint : intervalle fixe
	b[2], b[3] = 1, byte(cadre)
	binary.LittleEndian.PutUint32(b[4:], intervalle30)
	binary.LittleEndian.PutUint32(b[18:], uint32(c.L*c.H*2)) // JPEG au plus 2 octets par pixel
	binary.LittleEndian.PutUint32(b[22:], 3072)              // 3 x 1024 octets par micro-trame (USB 2.0 haute vitesse)
	binary.LittleEndian.PutUint32(b[26:], 48000000)
	b[30], b[31], b[32], b[33] = 3, 1, 1, 1
	return b
}

// reponseUVC : uvc_request_data (longueur signée, 60 octets de données).
func reponseUVC(fd int, longueur int32, donnees []byte) error {
	var r [64]byte
	binary.LittleEndian.PutUint32(r[0:], uint32(longueur))
	copy(r[4:], donnees)
	return ioctl(fd, uvciocSendResponse, unsafe.Pointer(&r[0]))
}

// OublierSiImpossible : 18/12, l'interrupteur restait allumé sur un KVM
// dont le noyau n'a pas la fonction webcam (capture d'Emm). Le noyau a déjà
// refusé : on efface le réglage, sans relancer l'USB (rien n'avait démarré).
func (w *Webcam) OublierSiImpossible() bool {
	if _, err := os.Stat(FichierUVCBoot); err != nil {
		return false
	}
	if !webcamImpossible(lireFichierTexte(FichierUVCEtat)) {
		return false
	}
	return os.Remove(FichierUVCBoot) == nil
}

// Servir : boucle du pilote UVC tant que ctx vit ; revient toutes les 5 s
// vérifier si le périphérique est apparu (USB relancée avec la webcam).
func (w *Webcam) Servir(ctx context.Context) {
	if runtime.GOARCH != "arm" {
		return
	}
	w.OublierSiImpossible()
	for {
		if dev := peripheriqueUVC(); dev != "" {
			_ = w.servirPeripherique(ctx, dev)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

type tamponMmap struct {
	octets []byte
}

func (w *Webcam) servirPeripherique(ctx context.Context, dev string) error {
	fd, err := unix.Open(dev, unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	for _, t := range []uint32{uvcEvConnect, uvcEvDisconnect, uvcEvStreamOn, uvcEvStreamOff, uvcEvSetup, uvcEvData} {
		var s [32]byte
		binary.LittleEndian.PutUint32(s[0:], t)
		if err := ioctl(fd, vidiocSubscribeEvent, unsafe.Pointer(&s[0])); err != nil {
			return err
		}
	}
	var (
		tampons   []tamponMmap
		enCours   bool
		sondage   = ControleSondage(1, 1)
		prochaine time.Time
	)
	arreterFlux := func() {
		if enCours {
			t := uint32(v4l2BufTypeVideoOutput)
			_ = ioctl(fd, vidiocStreamOff, unsafe.Pointer(&t))
		}
		for _, b := range tampons {
			_ = unix.Munmap(b.octets)
		}
		tampons, enCours = nil, false
		// Libère les tampons du pilote (REQBUFS à 0).
		var r [20]byte
		binary.LittleEndian.PutUint32(r[4:], v4l2BufTypeVideoOutput)
		binary.LittleEndian.PutUint32(r[8:], v4l2MemoryMmap)
		_ = ioctl(fd, vidiocReqBufs, unsafe.Pointer(&r[0]))
		w.mu.Lock()
		w.diffuse = false
		w.mu.Unlock()
	}
	defer arreterFlux()
	remplir := func(index uint32) error {
		w.mu.Lock()
		img := w.image
		w.mu.Unlock()
		if len(img) == 0 || len(img) > len(tampons[index].octets) {
			img = imageNoire
		}
		copy(tampons[index].octets, img)
		var b [tailleBufferV4L]byte
		binary.LittleEndian.PutUint32(b[0:], index)
		binary.LittleEndian.PutUint32(b[4:], v4l2BufTypeVideoOutput)
		binary.LittleEndian.PutUint32(b[8:], uint32(len(img)))
		binary.LittleEndian.PutUint32(b[16:], v4l2FieldNone)
		binary.LittleEndian.PutUint32(b[48:], v4l2MemoryMmap)
		if err := ioctl(fd, vidiocQBuf, unsafe.Pointer(&b[0])); err != nil {
			return err
		}
		w.mu.Lock()
		w.images++
		w.mu.Unlock()
		return nil
	}
	demarrerFlux := func() error {
		cadre := int(sondage[3])
		if cadre < 1 || cadre > len(cadresUVC) {
			cadre = 1
		}
		c := cadresUVC[cadre-1]
		var f [tailleFormatV4L]byte
		binary.LittleEndian.PutUint32(f[0:], v4l2BufTypeVideoOutput)
		binary.LittleEndian.PutUint32(f[4:], uint32(c.L))
		binary.LittleEndian.PutUint32(f[8:], uint32(c.H))
		binary.LittleEndian.PutUint32(f[12:], v4l2PixFmtMJPEG)
		binary.LittleEndian.PutUint32(f[16:], v4l2FieldNone)
		binary.LittleEndian.PutUint32(f[24:], uint32(c.L*c.H*2))
		if err := ioctl(fd, vidiocSFmt, unsafe.Pointer(&f[0])); err != nil {
			return err
		}
		var r [20]byte
		binary.LittleEndian.PutUint32(r[0:], nbTampons)
		binary.LittleEndian.PutUint32(r[4:], v4l2BufTypeVideoOutput)
		binary.LittleEndian.PutUint32(r[8:], v4l2MemoryMmap)
		if err := ioctl(fd, vidiocReqBufs, unsafe.Pointer(&r[0])); err != nil {
			return err
		}
		n := binary.LittleEndian.Uint32(r[0:])
		for i := uint32(0); i < n; i++ {
			var b [tailleBufferV4L]byte
			binary.LittleEndian.PutUint32(b[0:], i)
			binary.LittleEndian.PutUint32(b[4:], v4l2BufTypeVideoOutput)
			binary.LittleEndian.PutUint32(b[48:], v4l2MemoryMmap)
			if err := ioctl(fd, vidiocQueryBuf, unsafe.Pointer(&b[0])); err != nil {
				return err
			}
			decalage := binary.LittleEndian.Uint32(b[52:])
			longueur := binary.LittleEndian.Uint32(b[56:])
			m, err := unix.Mmap(fd, int64(decalage), int(longueur), unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
			if err != nil {
				return err
			}
			tampons = append(tampons, tamponMmap{m})
		}
		for i := range tampons {
			if err := remplir(uint32(i)); err != nil {
				return err
			}
		}
		t := uint32(v4l2BufTypeVideoOutput)
		if err := ioctl(fd, vidiocStreamOn, unsafe.Pointer(&t)); err != nil {
			return err
		}
		enCours = true
		w.mu.Lock()
		w.diffuse, w.format = true, cadre
		w.mu.Unlock()
		return nil
	}
	pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLPRI | unix.POLLOUT}}
	for {
		if ctx.Err() != nil {
			return nil
		}
		if !enCours {
			pfd[0].Events = unix.POLLPRI
		} else {
			pfd[0].Events = unix.POLLPRI | unix.POLLOUT
		}
		n, err := unix.Poll(pfd, 500)
		if err != nil && !errors.Is(err, unix.EINTR) {
			return err
		}
		if n <= 0 {
			continue
		}
		if pfd[0].Revents&unix.POLLPRI != 0 {
			var ev [tailleEventV4L]byte
			if err := ioctl(fd, vidiocDQEvent, unsafe.Pointer(&ev[0])); err != nil {
				continue
			}
			type_ := binary.LittleEndian.Uint32(ev[0:])
			u := ev[8:72]
			switch type_ {
			case uvcEvSetup:
				typeReq, req := u[0], u[1]
				valeur := binary.LittleEndian.Uint16(u[2:])
				longueur := int(binary.LittleEndian.Uint16(u[6:]))
				if longueur > 34 {
					longueur = 34
				}
				// Requêtes de classe (0x21 / 0xA1) vers l'interface de flux ;
				// celles du contrôle (caméra, unités) sont refusées par un STALL.
				selecteur := byte(valeur >> 8)
				if typeReq&0x60 != 0x20 || (selecteur != 1 && selecteur != 2) {
					_ = reponseUVC(fd, -int32(unix.EL2HLT), nil)
					continue
				}
				switch req {
				case 0x01: // SET_CUR : les données suivent dans un événement DATA
					_ = reponseUVC(fd, int32(longueur), nil)
				case 0x81, 0x87, 0x82, 0x83: // GET_CUR, GET_DEF, GET_MIN, GET_MAX
					d := sondage
					if req != 0x81 {
						d = ControleSondage(1, 1)
						if req == 0x83 {
							d = ControleSondage(1, len(cadresUVC))
						}
					}
					_ = reponseUVC(fd, int32(longueur), d[:longueur])
				case 0x84: // GET_RES
					_ = reponseUVC(fd, int32(longueur), make([]byte, longueur))
				case 0x85: // GET_LEN
					_ = reponseUVC(fd, 2, []byte{34, 0})
				case 0x86: // GET_INFO : lecture et écriture
					_ = reponseUVC(fd, 1, []byte{3})
				default:
					_ = reponseUVC(fd, -int32(unix.EL2HLT), nil)
				}
			case uvcEvData:
				l := int(int32(binary.LittleEndian.Uint32(u[0:])))
				if l < 4 || l > 60 {
					continue
				}
				d := append([]byte(nil), u[4:4+l]...)
				// On garde le format et le cadre demandés (bornés), le reste
				// reste le nôtre.
				c := int(d[3])
				if c < 1 || c > len(cadresUVC) {
					c = 1
				}
				sondage = ControleSondage(1, c)
			case uvcEvStreamOn:
				if err := demarrerFlux(); err != nil {
					arreterFlux()
				}
				prochaine = time.Now()
			case uvcEvStreamOff, uvcEvDisconnect:
				arreterFlux()
			}
		}
		if enCours && pfd[0].Revents&unix.POLLOUT != 0 {
			// 30 i/s au plus : on attend le créneau de l'image suivante.
			if d := time.Until(prochaine); d > 0 {
				time.Sleep(d)
			}
			prochaine = time.Now().Add(33 * time.Millisecond)
			var b [tailleBufferV4L]byte
			binary.LittleEndian.PutUint32(b[4:], v4l2BufTypeVideoOutput)
			binary.LittleEndian.PutUint32(b[48:], v4l2MemoryMmap)
			if err := ioctl(fd, vidiocDQBuf, unsafe.Pointer(&b[0])); err != nil {
				continue
			}
			_ = remplir(binary.LittleEndian.Uint32(b[0:]))
		}
	}
}

// imageNoire : JPEG 16x16 noir (631 octets, produit par Pillow), envoyé tant que
// le navigateur n'a rien donné.
var imageNoire = []byte{
	0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01, 0x01, 0x00, 0x00, 0x01,
	0x00, 0x01, 0x00, 0x00, 0xFF, 0xDB, 0x00, 0x43, 0x00, 0x10, 0x0B, 0x0C, 0x0E, 0x0C, 0x0A, 0x10,
	0x0E, 0x0D, 0x0E, 0x12, 0x11, 0x10, 0x13, 0x18, 0x28, 0x1A, 0x18, 0x16, 0x16, 0x18, 0x31, 0x23,
	0x25, 0x1D, 0x28, 0x3A, 0x33, 0x3D, 0x3C, 0x39, 0x33, 0x38, 0x37, 0x40, 0x48, 0x5C, 0x4E, 0x40,
	0x44, 0x57, 0x45, 0x37, 0x38, 0x50, 0x6D, 0x51, 0x57, 0x5F, 0x62, 0x67, 0x68, 0x67, 0x3E, 0x4D,
	0x71, 0x79, 0x70, 0x64, 0x78, 0x5C, 0x65, 0x67, 0x63, 0xFF, 0xDB, 0x00, 0x43, 0x01, 0x11, 0x12,
	0x12, 0x18, 0x15, 0x18, 0x2F, 0x1A, 0x1A, 0x2F, 0x63, 0x42, 0x38, 0x42, 0x63, 0x63, 0x63, 0x63,
	0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63,
	0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63,
	0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0x63, 0xFF, 0xC0,
	0x00, 0x11, 0x08, 0x00, 0x10, 0x00, 0x10, 0x03, 0x01, 0x22, 0x00, 0x02, 0x11, 0x01, 0x03, 0x11,
	0x01, 0xFF, 0xC4, 0x00, 0x1F, 0x00, 0x00, 0x01, 0x05, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09,
	0x0A, 0x0B, 0xFF, 0xC4, 0x00, 0xB5, 0x10, 0x00, 0x02, 0x01, 0x03, 0x03, 0x02, 0x04, 0x03, 0x05,
	0x05, 0x04, 0x04, 0x00, 0x00, 0x01, 0x7D, 0x01, 0x02, 0x03, 0x00, 0x04, 0x11, 0x05, 0x12, 0x21,
	0x31, 0x41, 0x06, 0x13, 0x51, 0x61, 0x07, 0x22, 0x71, 0x14, 0x32, 0x81, 0x91, 0xA1, 0x08, 0x23,
	0x42, 0xB1, 0xC1, 0x15, 0x52, 0xD1, 0xF0, 0x24, 0x33, 0x62, 0x72, 0x82, 0x09, 0x0A, 0x16, 0x17,
	0x18, 0x19, 0x1A, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2A, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3A,
	0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4A, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5A,
	0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6A, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7A,
	0x83, 0x84, 0x85, 0x86, 0x87, 0x88, 0x89, 0x8A, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99,
	0x9A, 0xA2, 0xA3, 0xA4, 0xA5, 0xA6, 0xA7, 0xA8, 0xA9, 0xAA, 0xB2, 0xB3, 0xB4, 0xB5, 0xB6, 0xB7,
	0xB8, 0xB9, 0xBA, 0xC2, 0xC3, 0xC4, 0xC5, 0xC6, 0xC7, 0xC8, 0xC9, 0xCA, 0xD2, 0xD3, 0xD4, 0xD5,
	0xD6, 0xD7, 0xD8, 0xD9, 0xDA, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7, 0xE8, 0xE9, 0xEA, 0xF1,
	0xF2, 0xF3, 0xF4, 0xF5, 0xF6, 0xF7, 0xF8, 0xF9, 0xFA, 0xFF, 0xC4, 0x00, 0x1F, 0x01, 0x00, 0x03,
	0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01,
	0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0A, 0x0B, 0xFF, 0xC4, 0x00, 0xB5, 0x11, 0x00,
	0x02, 0x01, 0x02, 0x04, 0x04, 0x03, 0x04, 0x07, 0x05, 0x04, 0x04, 0x00, 0x01, 0x02, 0x77, 0x00,
	0x01, 0x02, 0x03, 0x11, 0x04, 0x05, 0x21, 0x31, 0x06, 0x12, 0x41, 0x51, 0x07, 0x61, 0x71, 0x13,
	0x22, 0x32, 0x81, 0x08, 0x14, 0x42, 0x91, 0xA1, 0xB1, 0xC1, 0x09, 0x23, 0x33, 0x52, 0xF0, 0x15,
	0x62, 0x72, 0xD1, 0x0A, 0x16, 0x24, 0x34, 0xE1, 0x25, 0xF1, 0x17, 0x18, 0x19, 0x1A, 0x26, 0x27,
	0x28, 0x29, 0x2A, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3A, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49,
	0x4A, 0x53, 0x54, 0x55, 0x56, 0x57, 0x58, 0x59, 0x5A, 0x63, 0x64, 0x65, 0x66, 0x67, 0x68, 0x69,
	0x6A, 0x73, 0x74, 0x75, 0x76, 0x77, 0x78, 0x79, 0x7A, 0x82, 0x83, 0x84, 0x85, 0x86, 0x87, 0x88,
	0x89, 0x8A, 0x92, 0x93, 0x94, 0x95, 0x96, 0x97, 0x98, 0x99, 0x9A, 0xA2, 0xA3, 0xA4, 0xA5, 0xA6,
	0xA7, 0xA8, 0xA9, 0xAA, 0xB2, 0xB3, 0xB4, 0xB5, 0xB6, 0xB7, 0xB8, 0xB9, 0xBA, 0xC2, 0xC3, 0xC4,
	0xC5, 0xC6, 0xC7, 0xC8, 0xC9, 0xCA, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xD7, 0xD8, 0xD9, 0xDA, 0xE2,
	0xE3, 0xE4, 0xE5, 0xE6, 0xE7, 0xE8, 0xE9, 0xEA, 0xF2, 0xF3, 0xF4, 0xF5, 0xF6, 0xF7, 0xF8, 0xF9,
	0xFA, 0xFF, 0xDA, 0x00, 0x0C, 0x03, 0x01, 0x00, 0x02, 0x11, 0x03, 0x11, 0x00, 0x3F, 0x00, 0xF3,
	0xFA, 0x28, 0xA2, 0x80, 0x3F, 0xFF, 0xD9,
}

// webcamImpossible : la raison écrite par usbdev.sh quand le noyau n'a pas
// la fonction webcam (rigel_uvc_start).
func webcamImpossible(raison string) bool {
	return strings.Contains(raison, "no USB webcam function")
}

// Activer : écrit ou retire /boot/rigel.uvc et relance l'USB.
func (w *Webcam) Activer(oui bool) error {
	// Un essai déjà refusé par le noyau ne relance plus l'USB pour rien.
	if oui && webcamImpossible(lireFichierTexte(FichierUVCEtat)) {
		return errors.New("the webcam is not available on this KVM: its system has no USB webcam function")
	}
	if err := ecrireOuEffacer(FichierUVCBoot, oui, "1"); err != nil {
		return err
	}
	if w.RedemarrerUSB != nil {
		return w.RedemarrerUSB()
	}
	return nil
}

// Routes : GET /webcam ; POST /webcam {enabled}. Les images arrivent par
// /webcam/ws, branché par le routeur (WebSocket de gorilla).
func (w *Webcam) Routes(api gin.IRoutes) {
	api.GET("/webcam", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, w.Etat())
	})
	api.POST("/webcam", func(c *gin.Context) {
		var rsp proto.Response
		var r struct {
			Active bool `json:"enabled"`
		}
		if c.ShouldBindJSON(&r) != nil {
			rsp.ErrRsp(c, -1, "invalid arguments")
			return
		}
		if err := w.Activer(r.Active); err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, w.Etat())
	})
}
