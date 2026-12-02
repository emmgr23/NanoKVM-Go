package rigel

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

func TestVignette(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			c := color.RGBA{255, 0, 0, 255} // moitié gauche rouge
			if x >= 100 {
				c = color.RGBA{0, 0, 255, 255} // moitié droite bleue
			}
			img.Set(x, y, c)
		}
	}
	px := vignetteImage(img, 4, 2)
	if len(px) != 16 {
		t.Fatalf("%d octets", len(px))
	}
	if g := binary.LittleEndian.Uint16(px[0:]); g != 0xF800 {
		t.Fatalf("rouge : %04x", g)
	}
	if d := binary.LittleEndian.Uint16(px[6:]); d != 0x001F {
		t.Fatalf("bleu : %04x", d)
	}
	if _, err := Vignette(nil, 0, 10); err == nil {
		t.Fatal("taille nulle acceptée")
	}
	if _, err := Vignette(nil, 641, 10); err == nil {
		t.Fatal("taille trop grande acceptée")
	}
}
