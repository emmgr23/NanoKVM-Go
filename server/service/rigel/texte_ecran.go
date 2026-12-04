package rigel

// Lecture du texte de l'écran (F1, 04/12) : la zone choisie est capturée par
// le service vidéo de Sipeed (découpe faite par kvm_vin), puis lue par le
// moteur OCR de Sipeed sur le NPU (nano_ocr_app, mode --image, modèles
// PP-OCRv3 détection et PP-OCRv4 reconnaissance). Kuroneko mesure environ
// 0,5 s par zone sur le même NPU avec PP-OCRv5 ; le temps réel avec les
// modèles de Sipeed est noté dans le journal à chaque lecture.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

// Zone : fractions de l'image (0 à 1). Une zone vide veut dire l'écran entier.
type Zone struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	L float64 `json:"w"`
	H float64 `json:"h"`
}

// Vide : pas de zone donnée (largeur ou hauteur nulle).
func (z Zone) Vide() bool { return z.L <= 0 || z.H <= 0 }

// Bornee : zone ramenée dans l'image ; une zone vide devient l'écran entier.
func (z Zone) Bornee() Zone {
	if z.Vide() {
		return Zone{0, 0, 1, 1}
	}
	b := func(v float64) float64 {
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	}
	z.X, z.Y = b(z.X), b(z.Y)
	z.L, z.H = b(z.L), b(z.H)
	if z.X+z.L > 1 {
		z.L = 1 - z.X
	}
	if z.Y+z.H > 1 {
		z.H = 1 - z.Y
	}
	return z
}

// Pixels : rectangle en pixels pour une image de l x h, comme l'encodeur
// l'accepte (service/ai/portal_area.go) : origine et taille paires, au moins
// 32 pixels de côté.
func (z Zone) Pixels(l, h int) (x, y, w, hh int) {
	z = z.Bornee()
	x, y = int(z.X*float64(l))&^1, int(z.Y*float64(h))&^1
	w, hh = int(z.L*float64(l))&^1, int(z.H*float64(h))&^1
	if w < 32 {
		w = 32
	}
	if hh < 32 {
		hh = 32
	}
	if x+w > l {
		x = max(0, (l-w)&^1)
	}
	if y+hh > h {
		y = max(0, (h-hh)&^1)
	}
	return
}

type BlocTexte struct {
	Texte     string  `json:"text"`
	Boite     [4]int  `json:"box"` // x1, y1, x2, y2 en pixels de l'écran entier
	Confiance float64 `json:"confidence"`
}

type ResultatTexte struct {
	Texte string      `json:"text"`
	Blocs []BlocTexte `json:"blocks"`
	Ms    int64       `json:"ms"`
}

// LecteurTexte lance nano_ocr_app, une lecture à la fois (le NPU n'a que
// 64 Mio réservés : deux modèles chargés deux fois ne tiendraient pas).
type LecteurTexte struct {
	Binaire string
	Dossier string
	// Délai maximal d'une lecture : 25 s, le chargement des deux modèles
	// compris (non mesuré sur le boîtier ; le journal donne le temps réel).
	Delai time.Duration
	mu    sync.Mutex
}

var LecteurDefaut = &LecteurTexte{
	Binaire: "/kvmcomm/ocr/nano_ocr_app",
	Dossier: "/tmp/rigel-ocr",
	Delai:   25 * time.Second,
}

var ErrPasDeLecteur = errors.New("text reader not installed on this KVM")

// Disponible : le moteur de Sipeed est installé.
func (l *LecteurTexte) Disponible() bool {
	st, err := os.Stat(l.Binaire)
	return err == nil && !st.IsDir()
}

// Lire : texte d'une image (JPEG) dont le coin haut gauche est en (ox, oy)
// dans l'écran entier.
func (l *LecteurTexte) Lire(ctx context.Context, jpeg []byte, ox, oy int) (ResultatTexte, error) {
	if !l.Disponible() {
		return ResultatTexte{}, ErrPasDeLecteur
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	debut := time.Now()
	if err := os.MkdirAll(l.Dossier, 0o700); err != nil {
		return ResultatTexte{}, err
	}
	image := filepath.Join(l.Dossier, "zone.jpg")
	// nano_ocr_app écrit « <image sans extension>_output_result.json ».
	sortie := filepath.Join(l.Dossier, "zone_output_result.json")
	_ = os.Remove(sortie)
	if err := os.WriteFile(image, jpeg, 0o600); err != nil {
		return ResultatTexte{}, err
	}
	delai := l.Delai
	if delai <= 0 {
		delai = 25 * time.Second
	}
	cctx, annuler := context.WithTimeout(ctx, delai)
	defer annuler()
	cmd := exec.CommandContext(cctx, l.Binaire, "--image", image, "--log", "error")
	cmd.Dir = l.Dossier
	sortieCmd, err := cmd.CombinedOutput()
	if cctx.Err() != nil {
		return ResultatTexte{}, fmt.Errorf("text reader timed out after %s", delai)
	}
	contenu, errLecture := os.ReadFile(sortie)
	if errLecture != nil {
		if err != nil {
			return ResultatTexte{}, fmt.Errorf("text reader failed: %v: %s", err, tronquer(strings.TrimSpace(string(sortieCmd)), 300))
		}
		return ResultatTexte{}, fmt.Errorf("text reader wrote no result")
	}
	res, err := LireResultatOCR(contenu, ox, oy)
	if err != nil {
		return ResultatTexte{}, err
	}
	res.Ms = time.Since(debut).Milliseconds()
	return res, nil
}

// LireResultatOCR : JSON de nano_ocr_app (ocr.blocks[].text, bbox,
// confidence) ; les boîtes sont décalées de (ox, oy) et le texte est remis en
// lignes, de haut en bas puis de gauche à droite (nano_ocr_app joint tous
// les blocs par une espace).
func LireResultatOCR(contenu []byte, ox, oy int) (ResultatTexte, error) {
	var brut struct {
		OCR struct {
			Blocs []struct {
				Texte     string    `json:"text"`
				Boite     []float64 `json:"bbox"`
				Confiance float64   `json:"confidence"`
			} `json:"blocks"`
		} `json:"ocr"`
	}
	if err := json.Unmarshal(contenu, &brut); err != nil {
		return ResultatTexte{}, fmt.Errorf("text reader result: %w", err)
	}
	var res ResultatTexte
	for _, b := range brut.OCR.Blocs {
		t := strings.TrimSpace(b.Texte)
		if t == "" || len(b.Boite) != 4 {
			continue
		}
		res.Blocs = append(res.Blocs, BlocTexte{
			Texte:     t,
			Boite:     [4]int{int(b.Boite[0]) + ox, int(b.Boite[1]) + oy, int(b.Boite[2]) + ox, int(b.Boite[3]) + oy},
			Confiance: b.Confiance,
		})
	}
	res.Texte = enLignes(res.Blocs)
	return res, nil
}

// enLignes : deux blocs sont sur la même ligne si leurs hauteurs se
// recouvrent de plus de la moitié de la plus petite.
func enLignes(blocs []BlocTexte) string {
	if len(blocs) == 0 {
		return ""
	}
	tries := append([]BlocTexte(nil), blocs...)
	sort.SliceStable(tries, func(i, j int) bool { return tries[i].Boite[1] < tries[j].Boite[1] })
	var lignes [][]BlocTexte
	for _, b := range tries {
		placee := false
		for i := range lignes {
			ref := lignes[i][0]
			haut := max(ref.Boite[1], b.Boite[1])
			bas := min(ref.Boite[3], b.Boite[3])
			petite := min(ref.Boite[3]-ref.Boite[1], b.Boite[3]-b.Boite[1])
			if petite > 0 && bas-haut > petite/2 {
				lignes[i] = append(lignes[i], b)
				placee = true
				break
			}
		}
		if !placee {
			lignes = append(lignes, []BlocTexte{b})
		}
	}
	out := make([]string, 0, len(lignes))
	for _, l := range lignes {
		sort.SliceStable(l, func(i, j int) bool { return l[i].Boite[0] < l[j].Boite[0] })
		mots := make([]string, len(l))
		for i, b := range l {
			mots[i] = b.Texte
		}
		out = append(out, strings.Join(mots, " "))
	}
	return strings.Join(out, "\n")
}

// ContientTexte : le motif apparaît dans le texte lu, sans tenir compte des
// majuscules ni des espaces en trop.
func ContientTexte(texte, motif string) bool {
	norm := func(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }
	m := norm(motif)
	return m != "" && strings.Contains(norm(texte), m)
}

// LireZone : capture de la zone puis lecture.
func (p *Pont) LireZone(ctx context.Context, z Zone) (ResultatTexte, error) {
	if p == nil || p.CaptureZone == nil {
		return ResultatTexte{}, errors.New("screen capture unavailable")
	}
	img, ox, oy, err := p.CaptureZone(ctx, z.Bornee())
	if err != nil {
		return ResultatTexte{}, err
	}
	res, err := LecteurDefaut.Lire(ctx, img, ox, oy)
	if err == nil {
		DefaultActivite.Noter("texte", "info", fmt.Sprintf("screen text read: %d blocks in %d ms", len(res.Blocs), res.Ms))
	}
	return res, err
}

// HandlerTexteEcran : POST /api/rigel/screen-text {x, y, w, h} en fractions.
func (p *Pont) HandlerTexteEcran(c *gin.Context) {
	var rsp proto.Response
	var z Zone
	_ = c.ShouldBindJSON(&z)
	res, err := p.LireZone(c.Request.Context(), z)
	if err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	rsp.OkRspWithData(c, res)
}

// outilTexteEcran : outil IA « read_screen_text ».
func (ia *IA) outilTexteEcran() OutilNatif {
	return OutilNatif{
		Nom: "read_screen_text",
		Description: "Read the text shown on the remote screen with the KVM's own OCR (NPU, nothing leaves the KVM). " +
			"Optional zone as fractions of the picture (x, y, w, h from 0 to 1); without a zone the whole screen is read. " +
			"Returns the text in lines and each block with its box in screen pixels. Cheaper than a screenshot to check a message or find a word.",
		Schema: json.RawMessage(`{"type":"object","properties":{"x":{"type":"number","minimum":0,"maximum":1},"y":{"type":"number","minimum":0,"maximum":1},"w":{"type":"number","minimum":0,"maximum":1},"h":{"type":"number","minimum":0,"maximum":1}},"additionalProperties":false}`),
		Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
			var z Zone
			if len(args) > 0 {
				if err := json.Unmarshal(args, &z); err != nil {
					return nil, err
				}
			}
			ia.noterActivite("reads the screen text")
			res, err := ia.Pont.LireZone(ctx, z)
			if err != nil {
				return nil, err
			}
			return json.Marshal(res)
		},
	}
}
