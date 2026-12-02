package rigel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// Outils IA des applications (type « outils_ia »). Le fichier déclaré par
// rigel.outils_ia (« outils.json ») décrit les outils et le script qui les
// exécute :
//   {"script": "outils.py", "tools": [{"name": "lire", "description": "…",
//    "inputSchema": {"type": "object", …}}]}
// Un appel lance le script, lui écrit {"name", "arguments"} sur l'entrée
// standard, et lit {"result": …} ou {"error": "…"} sur la sortie. Le même
// chemin sert la page web d'une application (AppelerOutil depuis l'API).

const (
	// 16 outils par application et 64 en tout : la liste reste lisible pour
	// le modèle (Memory Fabric en déclare au plus 16, memfab_bridge.go).
	outilsParAppli = 16
	outilsMax      = 64
	// 64 caractères de nom (memfabMaxToolNameBytes) et 4 Ko de description.
	nomOutilMax         = 64
	descriptionOutilMax = 4 << 10
	schemaOutilMax      = 64 << 10
	// 60 s par appel : une commande sur le Mac a 30 s par défaut.
	delaiOutil = 60 * time.Second
	// 1 Mo de réponse au plus.
	reponseOutilMax = 1 << 20
)

var reNomOutil = regexp.MustCompile(`^[a-z][a-z0-9_]{0,40}$`)

type descripteurOutil struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type fichierOutils struct {
	Script string             `json:"script"`
	Tools  []descripteurOutil `json:"tools"`
}

// OutilAppli : un outil prêt pour le MCP.
type OutilAppli struct {
	NomComplet, Dossier, Nom, Description string
	Schema                                json.RawMessage
	script                                string
}

// NomCompletOutil : « app_<dossier>_<outil> », tirets changés en soulignés.
func NomCompletOutil(dossier, nom string) string {
	return "app_" + strings.ReplaceAll(dossier, "-", "_") + "_" + nom
}

// LireOutils : les outils d'une application, validés.
func LireOutils(a Appli) ([]OutilAppli, error) {
	if !a.A("outils_ia") {
		return nil, nil
	}
	b, err := os.ReadFile(filepath.Join(a.Chemin, a.Manif.Rigel.OutilsIA))
	if err != nil {
		return nil, err
	}
	var f fichierOutils
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", a.Manif.Rigel.OutilsIA, err)
	}
	if err := cheminPropre(f.Script); err != nil {
		return nil, fmt.Errorf("script: %w", err)
	}
	if len(f.Tools) == 0 || len(f.Tools) > outilsParAppli {
		return nil, errors.New("1 to 16 tools expected")
	}
	vus := map[string]bool{}
	var out []OutilAppli
	for _, t := range f.Tools {
		if !reNomOutil.MatchString(t.Name) || vus[t.Name] {
			return nil, fmt.Errorf("invalid or duplicate tool name %q", t.Name)
		}
		vus[t.Name] = true
		complet := NomCompletOutil(a.Dossier, t.Name)
		if len(complet) > nomOutilMax {
			return nil, fmt.Errorf("tool name too long: %s", complet)
		}
		if t.Description == "" || len(t.Description) > descriptionOutilMax {
			return nil, fmt.Errorf("tool %s: description of 1 to 4096 bytes expected", t.Name)
		}
		if len(t.InputSchema) == 0 || len(t.InputSchema) > schemaOutilMax {
			return nil, fmt.Errorf("tool %s: inputSchema expected", t.Name)
		}
		var schema struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(t.InputSchema, &schema) != nil || schema.Type != "object" {
			return nil, fmt.Errorf("tool %s: inputSchema must describe an object", t.Name)
		}
		out = append(out, OutilAppli{NomComplet: complet, Dossier: a.Dossier, Nom: t.Name,
			Description: t.Description, Schema: t.InputSchema, script: f.Script})
	}
	return out, nil
}

// ListerOutils : les outils de toutes les applications installées ; une
// application au fichier invalide est sautée (et notée dans le journal par
// l'appelant si besoin).
func ListerOutils(racine string) []OutilAppli {
	var out []OutilAppli
	for _, a := range ListerApplis(racine) {
		l, err := LireOutils(a)
		if err != nil {
			continue
		}
		if len(out)+len(l) > outilsMax {
			break
		}
		out = append(out, l...)
	}
	return out
}

// AppelerOutil : exécute l'outil `nomComplet` avec ses arguments.
func AppelerOutil(ctx context.Context, racine string, pont *Pont, nomComplet string, arguments json.RawMessage) (json.RawMessage, error) {
	var outil *OutilAppli
	var appli Appli
	for _, a := range ListerApplis(racine) {
		l, err := LireOutils(a)
		if err != nil {
			continue
		}
		for i := range l {
			if l[i].NomComplet == nomComplet {
				outil, appli = &l[i], a
			}
		}
	}
	if outil == nil {
		return nil, errors.New("unknown app tool")
	}
	return lancerOutil(ctx, appli, pont, outil.script, outil.Nom, arguments)
}

// AppelerOutilAppli : même chose, par dossier et nom court (page web).
func AppelerOutilAppli(ctx context.Context, racine string, pont *Pont, dossier, nom string, arguments json.RawMessage) (json.RawMessage, error) {
	if !reDossierAppli.MatchString(dossier) {
		return nil, errors.New("invalid app id")
	}
	return AppelerOutil(ctx, racine, pont, NomCompletOutil(dossier, nom), arguments)
}

func lancerOutil(ctx context.Context, a Appli, pont *Pont, script, nom string, arguments json.RawMessage) (json.RawMessage, error) {
	if len(arguments) == 0 {
		arguments = json.RawMessage(`{}`)
	}
	entree, err := json.Marshal(map[string]any{"name": nom, "arguments": arguments})
	if err != nil {
		return nil, err
	}
	env, err := EnvAppli(a)
	if err != nil {
		return nil, err
	}
	ctx, annuler := context.WithTimeout(ctx, delaiOutil)
	defer annuler()
	cmd := exec.CommandContext(ctx, InterpreteService, filepath.Join(a.Chemin, script))
	cmd.Dir = a.Chemin
	cmd.Env = append(EnvBaseAppli(a, pont), env...)
	cmd.Stdin = bytes.NewReader(entree)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = attenteArret
	var sortie, erreurs tamponOutil
	cmd.Stdout, cmd.Stderr = &sortie, &erreurs
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("tool timed out after %s", delaiOutil)
		}
		msg := strings.TrimSpace(string(erreurs.b))
		if i := strings.LastIndexByte(msg, '\n'); i >= 0 {
			msg = msg[i+1:]
		}
		return nil, fmt.Errorf("tool failed: %s", tronquer(msg, 300))
	}
	if sortie.coupe {
		return nil, errors.New("tool answer larger than 1 MB")
	}
	var rep struct {
		Result json.RawMessage `json:"result"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(sortie.b), &rep); err != nil {
		return nil, errors.New("tool answer is not JSON")
	}
	if rep.Error != "" {
		return nil, errors.New(tronquer(rep.Error, 500))
	}
	if len(rep.Result) == 0 {
		return json.RawMessage(`null`), nil
	}
	return rep.Result, nil
}

type tamponOutil struct {
	b     []byte
	coupe bool
}

func (t *tamponOutil) Write(p []byte) (int, error) {
	if len(t.b)+len(p) > reponseOutilMax {
		t.coupe = true
		if r := reponseOutilMax - len(t.b); r > 0 {
			t.b = append(t.b, p[:r]...)
		}
		return len(p), nil
	}
	t.b = append(t.b, p...)
	return len(p), nil
}
