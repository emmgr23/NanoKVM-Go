package rigel

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Gestionnaire d'applications de Rigel (B7, 17_APPLICATIONS.md). Une
// application Rigel est une application de Sipeed (app.json et main.py dans
// /kvmcomm/apps/<dossier>) avec une section « rigel » en plus, que Sipeed
// ignore (rigel_section_test.go). La section dit comment elle tourne :
//   - ecran : en plein écran sur le boîtier, lancée par la page Apps de l'écran ;
//   - service : en arrière-plan, supervisée par services.go ;
//   - outils_ia : des outils ajoutés au MCP du boîtier (outils.go) ;
//   - web : une page servie par le boîtier (dossier web/ de l'application).
// et ce qu'elle demande (permissions), montré avant l'installation.

var (
	// Dossier des applications de Sipeed (server/service/apps, defaultAppsRoot).
	DossierApplis = "/kvmcomm/apps"
	// Services activés par l'utilisateur : liste JSON d'identifiants de dossier.
	FichierServicesActifs = "/etc/kvm/rigel_services.json"
)

// Types et permissions connus ; un inconnu rend la section invalide, pour
// qu'une application écrite pour une version future ne tourne pas à moitié.
var (
	typesApplis = map[string]bool{"ecran": true, "service": true, "outils_ia": true, "web": true}
	// mac_ssh : commandes sur le Mac par le câble ; ecran_mac : voir l'image ;
	// clavier_souris : agir sur le Mac ; reseau, extension, bluetooth,
	// stockage : déclarées et montrées (le boîtier ne peut pas les cloisonner,
	// tout y tourne en root : voir PermissionsAppliquees).
	permissionsApplis = map[string]bool{
		"mac_ssh": true, "ecran_mac": true, "clavier_souris": true,
		"reseau": true, "extension": true, "bluetooth": true, "stockage": true,
	}
	// Permissions que le pont (pont.go) fait vraiment respecter : il ne rend
	// ces services qu'aux applications qui les déclarent.
	PermissionsAppliquees = map[string]bool{"mac_ssh": true, "ecran_mac": true, "clavier_souris": true}
	// Nom de dossier admis par Sipeed (appIDPattern) : minuscules, chiffres,
	// tirets et soulignés, 64 caractères au plus.
	reDossierAppli = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
)

// 128 octets : un chemin relatif dans le dossier de l'application.
const longueurCheminAppli = 128

type SectionRigel struct {
	MinRigel    string   `json:"min_rigel,omitempty"`
	Types       []string `json:"types"`
	Permissions []string `json:"permissions"`
	Service     string   `json:"service,omitempty"`   // script du service (« service.py »)
	OutilsIA    string   `json:"outils_ia,omitempty"` // description des outils (« outils.json »)
	Web         string   `json:"web,omitempty"`       // dossier de la page (« web »)
}

type specEnv struct {
	Required bool   `json:"required,omitempty"`
	Secret   bool   `json:"secret,omitempty"`
	Default  string `json:"default,omitempty"`
	Value    string `json:"value,omitempty"`
}

type manifesteRigel struct {
	AppID   string             `json:"app_id"`
	Name    string             `json:"name"`
	Version string             `json:"version"`
	Desc    string             `json:"desc,omitempty"`
	Env     map[string]specEnv `json:"env,omitempty"`
	Rigel   *SectionRigel      `json:"rigel,omitempty"`
}

// Appli : une application installée, vue par Rigel.
type Appli struct {
	Dossier string
	Chemin  string
	Manif   manifesteRigel
	Erreur  string // section rigel invalide : l'application reste une application Sipeed
}

func (a Appli) A(typ string) bool {
	if a.Manif.Rigel == nil || a.Erreur != "" {
		return false
	}
	for _, t := range a.Manif.Rigel.Types {
		if t == typ {
			return true
		}
	}
	return false
}

func (a Appli) Permet(p string) bool {
	if a.Manif.Rigel == nil || a.Erreur != "" {
		return false
	}
	for _, x := range a.Manif.Rigel.Permissions {
		if x == p {
			return true
		}
	}
	return false
}

// cheminPropre : relatif, sans « .. », sans barre oblique inverse.
func cheminPropre(p string) error {
	if p == "" {
		return errors.New("empty path")
	}
	if len(p) > longueurCheminAppli || strings.ContainsAny(p, "\\\x00") || strings.HasPrefix(p, "/") {
		return fmt.Errorf("invalid path %q", p)
	}
	if c := path.Clean(p); c != p || c == "." || c == ".." || strings.HasPrefix(c, "../") {
		return fmt.Errorf("invalid path %q", p)
	}
	return nil
}

// ValiderSection : types et permissions connus, sans doublon ; chaque type
// qui a besoin d'un fichier le déclare.
func ValiderSection(s *SectionRigel) error {
	if s == nil {
		return nil
	}
	if len(s.Types) == 0 {
		return errors.New("rigel.types is empty")
	}
	vus := map[string]bool{}
	for _, t := range s.Types {
		if !typesApplis[t] {
			return fmt.Errorf("unknown type %q", t)
		}
		if vus[t] {
			return fmt.Errorf("duplicate type %q", t)
		}
		vus[t] = true
	}
	vues := map[string]bool{}
	for _, p := range s.Permissions {
		if !permissionsApplis[p] {
			return fmt.Errorf("unknown permission %q", p)
		}
		if vues[p] {
			return fmt.Errorf("duplicate permission %q", p)
		}
		vues[p] = true
	}
	for typ, fichier := range map[string]string{"service": s.Service, "outils_ia": s.OutilsIA, "web": s.Web} {
		if vus[typ] {
			if err := cheminPropre(fichier); err != nil {
				return fmt.Errorf("rigel.%s: %w", typ, err)
			}
		} else if fichier != "" {
			return fmt.Errorf("rigel.%s set without the %s type", typ, typ)
		}
	}
	return nil
}

// LireAppli : app.json du dossier ; une section invalide est notée dans
// Erreur (l'application reste listée, ses fonctions Rigel sont coupées).
func LireAppli(racine, dossier string) (Appli, error) {
	a := Appli{Dossier: dossier, Chemin: filepath.Join(racine, dossier)}
	b, err := os.ReadFile(filepath.Join(a.Chemin, "app.json"))
	if err != nil {
		return a, err
	}
	if err := json.Unmarshal(b, &a.Manif); err != nil {
		return a, fmt.Errorf("invalid app.json: %w", err)
	}
	if err := ValiderSection(a.Manif.Rigel); err != nil {
		a.Erreur = err.Error()
	}
	return a, nil
}

// ListerApplis : applications installées, triées par dossier. Dossiers
// commençant par « _ » ignorés, comme chez Sipeed (dossiers temporaires).
func ListerApplis(racine string) []Appli {
	entrees, err := os.ReadDir(racine)
	if err != nil {
		return nil
	}
	var out []Appli
	for _, e := range entrees {
		if !e.IsDir() || strings.HasPrefix(e.Name(), "_") || !reDossierAppli.MatchString(e.Name()) {
			continue
		}
		if a, err := LireAppli(racine, e.Name()); err == nil {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Dossier < out[j].Dossier })
	return out
}

// EnvAppli : valeurs d'environnement de l'application (valeur réglée, sinon
// valeur par défaut), comme l'hôte de Sipeed ; erreur si une valeur
// obligatoire manque.
func EnvAppli(a Appli) ([]string, error) {
	noms := make([]string, 0, len(a.Manif.Env))
	for n := range a.Manif.Env {
		noms = append(noms, n)
	}
	sort.Strings(noms)
	var env []string
	for _, n := range noms {
		s := a.Manif.Env[n]
		v := s.Value
		if v == "" {
			v = s.Default
		}
		if v == "" && s.Required {
			return nil, fmt.Errorf("required App environment is not configured: %s", n)
		}
		if v != "" {
			env = append(env, n+"="+v)
		}
	}
	return env, nil
}

// Services activés : liste JSON ; fichier absent = aucun.
func LireServicesActifs(fichier string) map[string]bool {
	actifs := map[string]bool{}
	b, err := os.ReadFile(fichier)
	if err != nil {
		return actifs
	}
	var l []string
	if json.Unmarshal(b, &l) == nil {
		for _, id := range l {
			if reDossierAppli.MatchString(id) {
				actifs[id] = true
			}
		}
	}
	return actifs
}

func EcrireServiceActif(fichier, id string, actif bool) error {
	if !reDossierAppli.MatchString(id) {
		return errors.New("invalid app id")
	}
	actifs := LireServicesActifs(fichier)
	if actif {
		actifs[id] = true
	} else {
		delete(actifs, id)
	}
	l := make([]string, 0, len(actifs))
	for id := range actifs {
		l = append(l, id)
	}
	sort.Strings(l)
	b, _ := json.Marshal(l)
	_ = os.MkdirAll(filepath.Dir(fichier), 0o755)
	return ecrireAtomique(fichier, b)
}
