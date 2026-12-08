package rigel

// Barre d'outils de la page web (08/12, demande d'Emm) : les boutons
// épinglés et leur ordre, gardés sur le KVM pour que le Mac et l'iPad voient
// la même barre. Le reste des outils est dans la palette « + ».

import (
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"sync"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
)

var FichierBarre = "/var/lib/rigel/toolbar.json"

// 32 boutons au plus : la barre en compte 22 aujourd'hui, la marge couvre
// les outils à venir sans laisser une page écrire un fichier sans fin.
const maxBoutonsBarre = 32

// Identifiant d'outil : lettres et chiffres, 1 à 32 caractères (« image »,
// « pictureInPicture »).
var reOutil = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,31}$`)

type ReglageBarre struct {
	// Epingles : nil tant que l'utilisateur n'a rien choisi, la page pose
	// alors son choix par défaut. Une liste vide est un vrai choix.
	Epingles []string `json:"pinned"`
}

type Barre struct{ mu sync.Mutex }

func (b *Barre) Lire() ReglageBarre {
	b.mu.Lock()
	defer b.mu.Unlock()
	var r ReglageBarre
	if d, err := os.ReadFile(FichierBarre); err == nil {
		_ = json.Unmarshal(d, &r)
	}
	return r
}

func (b *Barre) Ecrire(r ReglageBarre) error {
	if r.Epingles == nil {
		r.Epingles = []string{}
	}
	if len(r.Epingles) > maxBoutonsBarre {
		return errors.New("too many buttons")
	}
	vus := map[string]bool{}
	for _, id := range r.Epingles {
		if !reOutil.MatchString(id) || vus[id] {
			return errors.New("invalid button id")
		}
		vus[id] = true
	}
	d, err := json.Marshal(r)
	if err != nil {
		return err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return ecrireCertificat(FichierBarre, d, 0o644)
}

// Routes : GET /toolbar ; POST /toolbar {pinned}.
func (b *Barre) Routes(api gin.IRoutes) {
	api.GET("/toolbar", func(c *gin.Context) {
		var rsp proto.Response
		rsp.OkRspWithData(c, b.Lire())
	})
	api.POST("/toolbar", func(c *gin.Context) {
		var rsp proto.Response
		var r ReglageBarre
		if c.ShouldBindJSON(&r) != nil {
			rsp.ErrRsp(c, -1, "invalid arguments")
			return
		}
		if err := b.Ecrire(r); err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, b.Lire())
	})
}
