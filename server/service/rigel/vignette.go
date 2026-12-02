package rigel

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
)

// Vignette de l'écran du Mac pour les applications de l'écran du boîtier
// (mini moniteur, comparaison) : pixels RGB565 petit-boutistes, le format du
// framebuffer du boîtier, prêts à copier sans décodeur JPEG côté Python.
// Taille bornée à 640 x 480 (614 400 octets) : au-delà de l'écran de 284 px,
// rien à gagner.
const (
	vignetteLargeurMax = 640
	vignetteHauteurMax = 480
)

// Vignette : moyenne de chaque case (réduction par boîtes), sans
// déformation si l'appelant garde le rapport de l'image.
func Vignette(jpg []byte, l, h int) ([]byte, error) {
	if l < 1 || h < 1 || l > vignetteLargeurMax || h > vignetteHauteurMax {
		return nil, fmt.Errorf("size 1x1 to %dx%d expected", vignetteLargeurMax, vignetteHauteurMax)
	}
	img, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		return nil, err
	}
	return vignetteImage(img, l, h), nil
}

func vignetteImage(img image.Image, l, h int) []byte {
	b := img.Bounds()
	somme := make([][3]uint64, l*h)
	n := make([]uint64, l*h)
	// Un pixel sur deux dans chaque sens : 4 fois moins de calcul ; une case
	// fait encore 24 x 18 pixels pour 1920 x 1080 réduit à 80 x 60.
	pas := 2
	if b.Dx() < 2*l || b.Dy() < 2*h {
		pas = 1
	}
	for y := b.Min.Y; y < b.Max.Y; y += pas {
		cy := (y - b.Min.Y) * h / b.Dy()
		for x := b.Min.X; x < b.Max.X; x += pas {
			cx := (x - b.Min.X) * l / b.Dx()
			r, g, bl, _ := img.At(x, y).RGBA()
			i := cy*l + cx
			somme[i][0] += uint64(r >> 8)
			somme[i][1] += uint64(g >> 8)
			somme[i][2] += uint64(bl >> 8)
			n[i]++
		}
	}
	out := make([]byte, 2*l*h)
	for i := range n {
		if n[i] == 0 {
			continue
		}
		r, g, bl := somme[i][0]/n[i], somme[i][1]/n[i], somme[i][2]/n[i]
		v := uint16(r>>3)<<11 | uint16(g>>2)<<5 | uint16(bl>>3)
		binary.LittleEndian.PutUint16(out[2*i:], v)
	}
	return out
}
