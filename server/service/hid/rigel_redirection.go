package hid

import "sync/atomic"

// Redirection Rigel (F8, 04/12) : quand le Bluetooth est choisi comme sortie
// et qu'un appareil est relié, les rapports clavier et souris partent en
// Bluetooth au lieu de /dev/hidg*. Le reste (état poussé à l'écran, verrous)
// ne change pas. Le toucher multipoint n'a pas d'équivalent Bluetooth ici et
// reste sur l'USB.
type RigelRedirection interface {
	Active() bool
	Clavier([]byte) error
	Relatif([]byte) error
	Absolu([]byte) error
}

type boiteRedirection struct{ r RigelRedirection }

var rigelRedirection atomic.Pointer[boiteRedirection]

// RigelRediriger : nil rend la main à l'USB.
func RigelRediriger(r RigelRedirection) {
	if r == nil {
		rigelRedirection.Store(nil)
		return
	}
	rigelRedirection.Store(&boiteRedirection{r})
}

func redirectionActive() RigelRedirection {
	b := rigelRedirection.Load()
	if b == nil || !b.r.Active() {
		return nil
	}
	return b.r
}
