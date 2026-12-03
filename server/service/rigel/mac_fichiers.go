package rigel

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Presse-papiers (C5), interface du Mac en texte (C3) et fichiers (C6), par
// le lien SSH du câble USB. Tout passe par Mac.Executer : rien à installer
// sur le Mac. Les contenus voyagent en base64 dans la commande (caractères
// sûrs entre apostrophes).

const (
	// Presse-papiers : 64 Ko de texte, assez pour un long message ou du code.
	pressePapiersMax = 64 << 10
	// Fichiers : morceaux de 90 Ko, 120 Ko une fois en base64, sous la
	// limite de 128 Ko pour un seul argument (MAX_ARG_STRLEN de Linux, où le
	// test l'a fait voir ; macOS accepte plus, 1 Mo au total). 10 Mo au plus
	// par fichier : 114 morceaux, une vingtaine de secondes à 150 ms par
	// appel SSH.
	morceauFichier = 90 << 10
	fichierMax     = 10 << 20
	// Interface en texte : 12 Ko rendus, environ 300 éléments.
	interfaceMax = 12 << 10
)

// UTF-8 imposé : sans session graphique, SSH arrive sans LANG et pbpaste
// rendrait les accents en « ? ».
const prefixeUTF8 = "export LANG=en_US.UTF-8; "

// guillemets : chaîne shell entre apostrophes, apostrophes échappées.
func guillemets(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// cheminMac : « ~ » et « ~/… » gardés pour le shell, le reste entre
// apostrophes ; pas de chemin vide.
func cheminMac(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", errors.New("path expected")
	}
	if p == "~" {
		return "~", nil
	}
	if strings.HasPrefix(p, "~/") {
		return "~/" + guillemets(p[2:]), nil
	}
	return guillemets(p), nil
}

func (m *Mac) lancer(ctx context.Context, cmd string, delai time.Duration) (string, error) {
	r, err := m.Executer(ctx, prefixeUTF8+cmd, delai)
	if err != nil {
		return "", err
	}
	if r.Code != 0 {
		return r.Sortie, fmt.Errorf("exit %d: %s", r.Code, tronquer(strings.TrimSpace(r.Sortie), 200))
	}
	return r.Sortie, nil
}

func (m *Mac) LirePressePapiers(ctx context.Context) (string, error) {
	s, err := m.lancer(ctx, "pbpaste", 10*time.Second)
	if len(s) > pressePapiersMax {
		s = s[:pressePapiersMax]
	}
	return s, err
}

func (m *Mac) EcrirePressePapiers(ctx context.Context, texte string) error {
	if len(texte) > pressePapiersMax {
		return fmt.Errorf("text too long: %d bytes, %d at most", len(texte), pressePapiersMax)
	}
	b64 := base64.StdEncoding.EncodeToString([]byte(texte))
	_, err := m.lancer(ctx, "printf %s "+guillemets(b64)+" | base64 -D | pbcopy", 10*time.Second)
	return err
}

// scriptInterface : JXA, l'application au premier plan, ses fenêtres et les
// éléments de la fenêtre de devant sur 4 niveaux (rôle, titre, valeur).
// Demande l'autorisation d'Accessibilité pour sshd-keygen-wrapper.
const scriptInterface = `function run(){var se=Application('System Events');var p=se.processes.whose({frontmost:true})[0];var out=['app: '+p.name()];var ws=p.windows();for(var i=0;i<ws.length;i++){out.push('window: '+ws[i].name());}
function ligne(e,n){if(n>4||out.length>400)return;var r='',t='',v='';try{r=e.role();}catch(x){}try{t=e.title()||e.name()||'';}catch(x){}try{v=e.value();}catch(x){}
if(v!==null&&typeof v!=='string'){v=String(v);}var s=r+(t?' "'+t+'"':'')+(v?' = '+String(v).slice(0,80):'');if(t||v)out.push(Array(n+1).join('  ')+s);var cs=[];try{cs=e.uiElements();}catch(x){}for(var j=0;j<cs.length;j++)ligne(cs[j],n+1);}
if(ws.length)ligne(ws[0],0);return out.join('\n');}`

func (m *Mac) Interface(ctx context.Context) (string, error) {
	s, err := m.lancer(ctx, "osascript -l JavaScript -e "+guillemets(scriptInterface), 30*time.Second)
	if err != nil && strings.Contains(err.Error(), "-1719") {
		return "", errors.New("macOS refused accessibility: allow sshd-keygen-wrapper in System Settings, Privacy & Security, Accessibility")
	}
	if len(s) > interfaceMax {
		s = s[:interfaceMax] + "\n…"
	}
	return s, err
}

type EntreeMac struct {
	Nom     string `json:"name"`
	Taille  int64  `json:"size"`
	Dossier bool   `json:"dir"`
}

// ListerMac : 500 entrées au plus, dossiers d'abord.
func (m *Mac) ListerMac(ctx context.Context, dossier string) ([]EntreeMac, error) {
	c, err := cheminMac(dossier)
	if err != nil {
		return nil, err
	}
	// stat -f : type (d ou -), taille, nom ; une ligne par entrée.
	s, err := m.lancer(ctx, "cd "+c+" && for f in * .[!.]*; do [ -e \"$f\" ] && stat -f '%HT|%z|%N' \"$f\"; done | head -n 500", 20*time.Second)
	if err != nil {
		return nil, err
	}
	var l []EntreeMac
	for _, ligne := range strings.Split(strings.TrimSpace(s), "\n") {
		parts := strings.SplitN(ligne, "|", 3)
		if len(parts) != 3 {
			continue
		}
		n, _ := strconv.ParseInt(parts[1], 10, 64)
		l = append(l, EntreeMac{Nom: parts[2], Taille: n, Dossier: parts[0] == "Directory"})
	}
	return l, nil
}

// EnvoyerFichier : écrit data dans dossier/nom par morceaux ; un nom déjà
// pris reçoit « (2) », « (3) »… comme le Finder.
func (m *Mac) EnvoyerFichier(ctx context.Context, dossier, nom string, data []byte) (string, error) {
	if len(data) > fichierMax {
		return "", fmt.Errorf("file too large: %d bytes, %d at most", len(data), fichierMax)
	}
	nom = path.Base(strings.ReplaceAll(nom, "\\", "/"))
	if nom == "" || nom == "." || nom == "/" {
		return "", errors.New("file name expected")
	}
	d, err := cheminMac(dossier)
	if err != nil {
		return "", err
	}
	// Nom libre choisi sur le Mac, puis fichier vide créé.
	choix := "cd " + d + " && n=" + guillemets(nom) + "; b=\"${n%.*}\"; e=\"${n##*.}\"; [ \"$b\" = \"$n\" ] && e=''; i=2; " +
		"while [ -e \"$n\" ]; do if [ -n \"$e\" ]; then n=\"$b ($i).$e\"; else n=\"$b ($i)\"; fi; i=$((i+1)); done; : > \"$n\" && printf %s \"$n\""
	final, err := m.lancer(ctx, choix, 15*time.Second)
	if err != nil {
		return "", err
	}
	final = strings.TrimSpace(final)
	cible := d + "/" + guillemets(final)
	for i := 0; i < len(data); i += morceauFichier {
		fin := i + morceauFichier
		if fin > len(data) {
			fin = len(data)
		}
		b64 := base64.StdEncoding.EncodeToString(data[i:fin])
		if _, err := m.lancer(ctx, "printf %s "+guillemets(b64)+" | base64 -D >> "+cible, 30*time.Second); err != nil {
			return "", err
		}
	}
	return final, nil
}

// LireFichier : contenu d'un fichier du Mac, par morceaux, fichierMax au plus.
func (m *Mac) LireFichier(ctx context.Context, chemin string) ([]byte, error) {
	c, err := cheminMac(chemin)
	if err != nil {
		return nil, err
	}
	s, err := m.lancer(ctx, "stat -f %z "+c, 10*time.Second)
	if err != nil {
		return nil, err
	}
	taille, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if taille > fichierMax {
		return nil, fmt.Errorf("file too large: %d bytes, %d at most", taille, fichierMax)
	}
	var out []byte
	for debut := int64(0); debut < taille; debut += morceauFichier {
		// dd par blocs de 90 Ko : skip compte en blocs.
		cmd := fmt.Sprintf("dd if=%s bs=%d skip=%d count=1 2>/dev/null | base64", c, morceauFichier, debut/morceauFichier)
		b64, err := m.lancer(ctx, cmd, 30*time.Second)
		if err != nil {
			return nil, err
		}
		b, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(b64), ""))
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

// Outils pour l'IA (MCP).
func (ia *IA) outilsMac() []OutilNatif {
	mac := func() (*Mac, error) {
		if ia.Pont == nil || ia.Pont.Mac == nil {
			return nil, errors.New("Mac link not available")
		}
		return ia.Pont.Mac, nil
	}
	return []OutilNatif{
		{
			Nom:         "mac_clipboard_get",
			Description: "Read the text clipboard of the Mac connected to the KVM (64 KB at most). Needs the Mac link.",
			Schema:      json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
			Appel: func(ctx context.Context, _ json.RawMessage) (json.RawMessage, error) {
				m, err := mac()
				if err != nil {
					return nil, err
				}
				t, err := m.LirePressePapiers(ctx)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]string{"text": t})
			},
		},
		{
			Nom:         "mac_clipboard_set",
			Description: "Put text on the Mac clipboard (64 KB at most), then paste it with Command+V instead of typing it key by key. Needs the Mac link.",
			Schema:      json.RawMessage(`{"type":"object","properties":{"text":{"type":"string","maxLength":65536}},"required":["text"],"additionalProperties":false}`),
			Appel: func(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
				var a struct {
					Texte string `json:"text"`
				}
				if err := json.Unmarshal(args, &a); err != nil {
					return nil, errors.New("text expected")
				}
				m, err := mac()
				if err != nil {
					return nil, err
				}
				if err := m.EcrirePressePapiers(ctx, a.Texte); err != nil {
					return nil, err
				}
				ia.noterActivite("clipboard set")
				return json.Marshal(map[string]bool{"ok": true})
			},
		},
		{
			Nom: "mac_ui",
			Description: "Read the Mac user interface as text through macOS accessibility: frontmost app, its windows, and the elements of the front window (role, title, value). " +
				"Cheaper and more exact than a screenshot for finding buttons and fields. macOS must allow sshd-keygen-wrapper in Accessibility.",
			Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`),
			Appel: func(ctx context.Context, _ json.RawMessage) (json.RawMessage, error) {
				m, err := mac()
				if err != nil {
					return nil, err
				}
				t, err := m.Interface(ctx)
				if err != nil {
					return nil, err
				}
				return json.Marshal(map[string]string{"ui": t})
			},
		},
	}
}

// API : GET/POST /api/rigel/mac/clipboard, GET /api/rigel/mac/ui,
// GET /api/rigel/mac/files?path=, POST /api/rigel/mac/upload (fichier,
// dossier « path », Bureau par défaut), GET /api/rigel/mac/download?path=.
func (s *ServiceApplis) PressePapiers(c *gin.Context) {
	var rsp proto.Response
	t, err := s.Mac.LirePressePapiers(c.Request.Context())
	if err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	rsp.OkRspWithData(c, gin.H{"text": t})
}

func (s *ServiceApplis) ReglePressePapiers(c *gin.Context) {
	var rsp proto.Response
	var req struct {
		Texte string `json:"text"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		rsp.ErrRsp(c, -1, "text expected")
		return
	}
	if err := s.Mac.EcrirePressePapiers(c.Request.Context(), req.Texte); err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	NoterJournal(s.Journal, "mac", "info", fmt.Sprintf("clipboard sent to the Mac (%d bytes)", len(req.Texte)))
	rsp.OkRsp(c)
}

func (s *ServiceApplis) InterfaceMac(c *gin.Context) {
	var rsp proto.Response
	t, err := s.Mac.Interface(c.Request.Context())
	if err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	rsp.OkRspWithData(c, gin.H{"ui": t})
}

func (s *ServiceApplis) FichiersMac(c *gin.Context) {
	var rsp proto.Response
	dossier := c.DefaultQuery("path", "~/Desktop")
	l, err := s.Mac.ListerMac(c.Request.Context(), dossier)
	if err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	if l == nil {
		l = []EntreeMac{}
	}
	rsp.OkRspWithData(c, gin.H{"path": dossier, "entries": l})
}

func (s *ServiceApplis) EnvoiMac(c *gin.Context) {
	var rsp proto.Response
	fh, err := c.FormFile("file")
	if err != nil {
		rsp.ErrRsp(c, -1, "file expected")
		return
	}
	if fh.Size > fichierMax {
		rsp.ErrRsp(c, -1, "file too large (10 MB at most)")
		return
	}
	f, err := fh.Open()
	if err != nil {
		rsp.ErrRsp(c, -1, "cannot read the file")
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, fichierMax+1))
	if err != nil || len(data) > fichierMax {
		rsp.ErrRsp(c, -1, "cannot read the file")
		return
	}
	dossier := c.DefaultPostForm("path", "~/Desktop")
	nom, err := s.Mac.EnvoyerFichier(c.Request.Context(), dossier, fh.Filename, data)
	if err != nil {
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	NoterJournal(s.Journal, "mac", "info", fmt.Sprintf("file sent to the Mac: %s/%s (%d bytes)", dossier, nom, len(data)))
	rsp.OkRspWithData(c, gin.H{"name": nom, "path": dossier})
}

func (s *ServiceApplis) TelechargerMac(c *gin.Context) {
	chemin := c.Query("path")
	data, err := s.Mac.LireFichier(c.Request.Context(), chemin)
	if err != nil {
		var rsp proto.Response
		rsp.ErrRsp(c, -1, err.Error())
		return
	}
	nom := path.Base(chemin)
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+urlNom(nom))
	c.Data(200, "application/octet-stream", data)
}

// urlNom : nom de fichier encodé pour Content-Disposition (RFC 5987).
func urlNom(n string) string {
	var b strings.Builder
	for _, c := range []byte(n) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || strings.IndexByte("-._~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
