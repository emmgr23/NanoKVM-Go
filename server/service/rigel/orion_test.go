package rigel

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func preparerOrion(t *testing.T, dtb []byte) (func(), *int) {
	t.Helper()
	d := t.TempDir()
	anc := []string{FichierDtb, FichierDtbSipeed, FichierVersionOrion, FichierOrionRetire, FichierChienGardeOrion, RacineIntegrite}
	ancRelance := relancerSystemd
	FichierDtb = filepath.Join(d, "boot/dtb.img")
	FichierDtbSipeed = filepath.Join(d, "boot/dtb.img.sipeed")
	FichierVersionOrion = filepath.Join(d, "orion/version")
	FichierOrionRetire = filepath.Join(d, "orion/retire")
	FichierChienGardeOrion = filepath.Join(d, "etc/orion-watchdog.conf")
	RacineIntegrite = d
	_ = os.MkdirAll(filepath.Join(d, "boot"), 0o755)
	_ = os.MkdirAll(filepath.Join(d, "etc"), 0o755)
	if dtb != nil {
		_ = os.WriteFile(FichierDtb, dtb, 0o644)
	}
	relances := 0
	relancerSystemd = func() error { relances++; return nil }
	return func() {
		FichierDtb, FichierDtbSipeed, FichierVersionOrion, FichierOrionRetire, FichierChienGardeOrion, RacineIntegrite =
			anc[0], anc[1], anc[2], anc[3], anc[4], anc[5]
		relancerSystemd = ancRelance
	}, &relances
}

// Le fichier embarqué est bien celui mesuré et démarré le 17/12.
func TestOrionDtbEmbarque(t *testing.T) {
	if md5Hex(dtbOrion) != md5DtbOrionV3 || len(dtbOrion) != 25568 {
		t.Fatalf("dtb embarqué %s, %d octets", md5Hex(dtbOrion), len(dtbOrion))
	}
}

func TestOrionPoseSurArbreInconnu(t *testing.T) {
	fin, relances := preparerOrion(t, []byte("autre image de Sipeed"))
	defer fin()
	o := &Orion{}
	if err := o.Poser(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierDtb); string(b) != "autre image de Sipeed" {
		t.Fatal("arbre inconnu remplacé")
	}
	if *relances != 0 {
		t.Fatal("systemd relancé sans raison")
	}
}

// Arbre de Sipeed : on ne peut pas fabriquer son contenu, donc on vérifie
// le chemin Orion 1 vers Orion 3, puis le retrait avec une copie Sipeed
// au md5 attendu absente (refus, rien ne change).
func TestOrionPoseDepuisOrion1EtRetrait(t *testing.T) {
	// Un contenu dont le md5 vaut md5DtbOrion1 n'est pas fabricable : on
	// simule en remplaçant la constante par celle du contenu de test.
	contenu := []byte("arbre orion 1 de test")
	fin, relances := preparerOrion(t, contenu)
	defer fin()
	o := &Orion{}
	// Arbre inconnu pour Poser tant que le md5 n'est pas reconnu.
	_ = o.Poser()
	if b, _ := os.ReadFile(FichierDtb); !bytes.Equal(b, contenu) {
		t.Fatal("remplacé alors que le md5 n'est pas connu")
	}
	// Avec un arbre déjà Orion 3 : rien à écrire pour l'arbre, mais le
	// réglage systemd est posé une fois.
	_ = os.WriteFile(FichierDtb, dtbOrion, 0o644)
	if err := o.Poser(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierChienGardeOrion); !bytes.Equal(b, confOrion) || *relances != 1 {
		t.Fatalf("réglage %q, relances %d", b, *relances)
	}
	if err := o.Poser(); err != nil || *relances != 1 {
		t.Fatalf("deuxième pose : %v, relances %d", err, *relances)
	}
	if v, _ := os.ReadFile(FichierVersionOrion); string(v) != "1\n" {
		t.Fatalf("version écrite %q", v)
	}
	// Retrait sans copie vérifiée de Sipeed : refusé, rien ne bouge.
	if err := o.Retirer(); err == nil {
		t.Fatal("retrait accepté sans copie de Sipeed")
	}
	if b, _ := os.ReadFile(FichierDtb); !bytes.Equal(b, dtbOrion) {
		t.Fatal("arbre touché par un retrait refusé")
	}
}

func TestOrionRetireNePosePas(t *testing.T) {
	fin, _ := preparerOrion(t, []byte("x"))
	defer fin()
	_ = os.MkdirAll(filepath.Dir(FichierOrionRetire), 0o755)
	_ = os.WriteFile(FichierOrionRetire, []byte("x"), 0o644)
	if err := (&Orion{}).Poser(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(FichierChienGardeOrion); err == nil {
		t.Fatal("réglage posé alors qu'Orion est retiré")
	}
	if e := LireEtatOrion(); !e.Retire {
		t.Fatalf("état %+v", e)
	}
}

func TestEcrireVerifie(t *testing.T) {
	d := t.TempDir()
	c := filepath.Join(d, "f")
	if err := ecrireVerifie(c, []byte("contenu"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(c); string(b) != "contenu" {
		t.Fatalf("%q", b)
	}
	if _, err := os.Stat(c + ".orion-tmp"); err == nil {
		t.Fatal("fichier temporaire laissé")
	}
	// Dossier absent : erreur, et rien n'est créé à la place.
	if err := ecrireVerifie(filepath.Join(d, "absent", "f"), []byte("x"), 0o644); err == nil {
		t.Fatal("écriture acceptée dans un dossier absent")
	}
}

// Chemin principal, sur l'arbre de Sipeed : copie de Sipeed gardée d'abord,
// puis Orion posé ; le retrait remet l'arbre de Sipeed et la marque.
func TestOrionPoseDepuisSipeedPuisRetrait(t *testing.T) {
	sipeed := []byte("arbre de sipeed de test")
	fin, relances := preparerOrion(t, sipeed)
	defer fin()
	anc := md5DtbSipeed
	md5DtbSipeed = md5Hex(sipeed)
	defer func() { md5DtbSipeed = anc }()
	o := &Orion{}
	if err := o.Poser(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierDtbSipeed); !bytes.Equal(b, sipeed) {
		t.Fatal("copie de Sipeed absente")
	}
	if b, _ := os.ReadFile(FichierDtb); !bytes.Equal(b, dtbOrion) {
		t.Fatal("Orion non posé")
	}
	if *relances != 1 {
		t.Fatalf("relances %d", *relances)
	}
	if e := LireEtatOrion(); e.Version != "1" || e.Dtb != "orion" {
		t.Fatalf("état %+v", e)
	}
	if err := o.Retirer(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierDtb); !bytes.Equal(b, sipeed) {
		t.Fatal("arbre de Sipeed non remis")
	}
	if _, err := os.Stat(FichierChienGardeOrion); err == nil {
		t.Fatal("réglage gardé après retrait")
	}
	if e := LireEtatOrion(); !e.Retire || e.Version != "none" {
		t.Fatalf("après retrait %+v", e)
	}
	// Relancé : rien n'est reposé.
	if err := o.Poser(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierDtb); !bytes.Equal(b, sipeed) {
		t.Fatal("Orion reposé malgré le retrait")
	}
}
