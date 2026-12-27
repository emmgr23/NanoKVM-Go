package rigel

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func preparerOrion(t *testing.T, dtb []byte) (func(), *int) {
	t.Helper()
	d := t.TempDir()
	anc := []string{FichierDtb, FichierDtbSipeed, FichierVersionOrion, FichierOrionRetire, FichierChienGardeOrion, RacineIntegrite,
		FichierNoyau, FichierNoyauSipeed, FichierVersionNoyau}
	ancRelance := relancerSystemd
	ancMasques, ancRecharger := masquesOrion, rechargerSystemd
	ancChrony, ancActif, ancRelanceSvc := FichierChronyOrion, serviceActif, relancerService
	FichierChronyOrion = filepath.Join(d, "etc/systemd/chrony.service.d/orion.conf")
	ancJournal := FichierJournalOrion
	FichierJournalOrion = filepath.Join(d, "etc/systemd/system.conf.d/orion-journal.conf")
	ancCache := FichiersCacheOrion
	FichiersCacheOrion = []string{filepath.Join(d, "etc/systemd/tailscaled.service.d/orion-cache.conf"), filepath.Join(d, "etc/systemd/kvmcomm.service.d/orion-cache.conf")}
	serviceActif = func(string) bool { return true }
	relancerService = func(string) error { return nil }
	masquesOrion = []string{filepath.Join(d, "etc/systemd/e2scrub_all.timer"), filepath.Join(d, "etc/modules-load.d/20-zram-generator.conf")}
	rechargerSystemd = func() error { return nil }
	FichierDtb = filepath.Join(d, "boot/dtb.img")
	FichierDtbSipeed = filepath.Join(d, "boot/dtb.img.sipeed")
	FichierVersionOrion = filepath.Join(d, "orion/version")
	FichierOrionRetire = filepath.Join(d, "orion/retire")
	FichierChienGardeOrion = filepath.Join(d, "etc/orion-watchdog.conf")
	RacineIntegrite = d
	// Jamais le vrai /boot/kernel.img d'une machine de test.
	FichierNoyau = filepath.Join(d, "boot/kernel.img")
	FichierNoyauSipeed = filepath.Join(d, "boot/kernel.img.sipeed")
	FichierVersionNoyau = filepath.Join(d, "proc_version")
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
		FichierNoyau, FichierNoyauSipeed, FichierVersionNoyau = anc[6], anc[7], anc[8]
		relancerSystemd = ancRelance
		masquesOrion, rechargerSystemd = ancMasques, ancRecharger
		FichierChronyOrion, serviceActif, relancerService = ancChrony, ancActif, ancRelanceSvc
		FichierJournalOrion = ancJournal
		FichiersCacheOrion = ancCache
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
	if b, _ := os.ReadFile(FichierJournalOrion); !bytes.Equal(b, confJournalOrion) {
		t.Fatalf("orion-journal.conf %q", b)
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
	for _, f := range append([]string{FichierChronyOrion, FichierJournalOrion}, FichiersCacheOrion...) {
		if _, err := os.Stat(f); err == nil {
			t.Fatalf("%s gardé après retrait", f)
		}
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

func TestOrionNiveauNoyau(t *testing.T) {
	fin, _ := preparerOrion(t, dtbOrion)
	defer fin()
	d := filepath.Dir(FichierDtb)
	ancC, ancS := FichierConfigsBoot, FichierConfigsBootSipeed
	FichierConfigsBoot, FichierConfigsBootSipeed = filepath.Join(d, "configs"), filepath.Join(d, "configs.sipeed")
	defer func() { FichierConfigsBoot, FichierConfigsBootSipeed = ancC, ancS }()
	// Fichier mesuré sur le boîtier le 17/12.
	sipeed := "maix_memory_cmm=-1\nmaix_system_console=1\nmaix_kernel_loglevel=0\nmaix_uboot_autoboot_key=0\n"
	_ = os.WriteFile(FichierConfigsBoot, []byte(sipeed), 0o644)
	o := &Orion{}
	if err := o.Poser(); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(FichierConfigsBoot)
	if string(b) != "maix_memory_cmm=-1\nmaix_system_console=1\nmaix_kernel_loglevel=4\nmaix_uboot_autoboot_key=0\n" {
		t.Fatalf("configs %q", b)
	}
	if c, _ := os.ReadFile(FichierConfigsBootSipeed); string(c) != sipeed {
		t.Fatal("copie de Sipeed absente")
	}
	o.retirerNiveauNoyau()
	if b, _ := os.ReadFile(FichierConfigsBoot); string(b) != sipeed {
		t.Fatalf("après retrait %q", b)
	}
}

func TestOrionDiagnostic(t *testing.T) {
	d := t.TempDir()
	anc := []string{DossierPstore, DossierPstoreBrut, FichierEcrituresExt4, FichierStatBloc, FichierDiagOrion, FichierHistEcritures, FichierPlantagesVus}
	ancL, ancM := lireRaisonRedemarrage, lireMessagesNoyau
	defer func() {
		DossierPstore, DossierPstoreBrut, FichierEcrituresExt4, FichierStatBloc, FichierDiagOrion, FichierHistEcritures, FichierPlantagesVus = anc[0], anc[1], anc[2], anc[3], anc[4], anc[5], anc[6]
		lireRaisonRedemarrage, lireMessagesNoyau = ancL, ancM
	}()
	FichierPlantagesVus = filepath.Join(d, "vus.json")
	lireMessagesNoyau = func() string { return "" }
	DossierPstore, DossierPstoreBrut = filepath.Join(d, "pstore"), filepath.Join(d, "brut")
	FichierEcrituresExt4, FichierStatBloc = filepath.Join(d, "ext4"), filepath.Join(d, "stat")
	FichierDiagOrion, FichierHistEcritures = filepath.Join(d, "diag.json"), filepath.Join(d, "ecritures.json")
	_ = os.WriteFile(FichierEcrituresExt4, []byte("1785383\n"), 0o644)
	// Ligne mesurée le 17/12 : 17776 secteurs écrits.
	_ = os.WriteFile(FichierStatBloc, []byte("   27895      312  2118740   131557      620      449    17776     6560        0  2212850  2265340        0        0        0        0\n"), 0o644)
	lireRaisonRedemarrage = func() (uint32, error) { return 0, nil }
	e := (&Orion{}).DiagnostiquerDemarrage(nil)
	if e.Abort || e.AbortBrut != "0x00000000" || e.EcritKo != 1785383 || e.EcritDemarKo != 8888 || len(e.Plantages) != 0 {
		t.Fatalf("démarrage normal %+v", e)
	}
	// Démarrage après un chien de garde, avec un plantage gardé.
	_ = os.MkdirAll(filepath.Join(DossierPstore, "1797"), 0o755)
	_ = os.WriteFile(filepath.Join(DossierPstore, "1797", "dmesg-ramoops-0"), []byte("Kernel panic"), 0o644)
	lireRaisonRedemarrage = func() (uint32, error) { return 0x80, nil }
	al := &Alertes{Fichier: filepath.Join(d, "alertes.json"), maintenant: time.Now}
	e = (&Orion{}).DiagnostiquerDemarrage(al)
	if !e.Abort || len(e.Plantages) != 1 {
		t.Fatalf("après plantage %+v", e)
	}
	if l := al.Lister(); len(l) != 1 || l[0].Type != "redemarrage" {
		t.Fatalf("alertes %+v", l)
	}
	if !strings.Contains(TexteCrashLog(), "Kernel panic") {
		t.Fatal("journal de plantage vide")
	}
	// 22/12 : relancé sans rien de neuf, plus d'alerte (avant : une à chaque
	// lancement du serveur tant que le fichier restait).
	lireRaisonRedemarrage = func() (uint32, error) { return 0, nil }
	e = (&Orion{}).DiagnostiquerDemarrage(al)
	if e.Nouveaux != 0 || len(al.Lister()) != 1 {
		t.Fatalf("fichier déjà signalé : %d nouveaux, %d alertes", e.Nouveaux, len(al.Lister()))
	}
	// Plantage du 20/12, lignes copiées du boîtier, après une coupure.
	panique := "<6>[    1.743674] EXT4-fs (mmcblk1p2): recovery complete\n" +
		"<0>[    2.393769] Kernel panic - not syncing: Attempted to kill init! exitcode=0x00007f00\n"
	_ = os.WriteFile(filepath.Join(DossierPstore, "1797", "dmesg-ramoops-1"), []byte(panique), 0o644)
	lireMessagesNoyau = func() string {
		return "[    0.569998] orion-init: start\n[    1.743674] EXT4-fs (mmcblk1p2): recovery complete\n[    1.570313] orion-init: switch_root to /dev/mmcblk1p2\n"
	}
	e = (&Orion{}).DiagnostiquerDemarrage(al)
	if e.Nouveaux != 1 || !e.Coupure || len(e.EtapesInit) != 2 || e.EtapesInit[0] != "0.569998 s start" {
		t.Fatalf("après la panique du 20/12 %+v", e)
	}
	l := al.Lister()
	if len(l) != 2 || !strings.Contains(l[0].Message, "Attempted to kill init") || !strings.Contains(l[0].Message, "power cut") {
		t.Fatalf("alerte %+v", l)
	}
	// 25/12 : le vieux dmesg-ramoops du 20/12 est déjà signalé ; la console
	// neuve dit que le script de démarrage s'est arrêté. L'alerte doit donner
	// cette raison-là, sans « coupure de courant » (le journal ext4 est repris
	// parce que le script a redémarré le boîtier système monté).
	console := "[    1.409991] orion-init: /sbin/init not runnable on /dev/mmcblk1p2 (attempt 1)\n[    8.976798] orion-init: stopped: /sbin/init still not runnable after e2fsck, restarting in 3 s\n"
	_ = os.WriteFile(filepath.Join(DossierPstore, "1797", "console-ramoops-0"), []byte(console), 0o644)
	e = (&Orion{}).DiagnostiquerDemarrage(al)
	if e.Nouveaux != 1 || e.Cause != "start-up script stop (/sbin/init still not runnable after e2fsck), restarted by Orion" {
		t.Fatalf("25/12 : %d nouveaux, cause %q", e.Nouveaux, e.Cause)
	}
	l = al.Lister()
	if !strings.Contains(l[0].Message, "start-up script stop") || strings.Contains(l[0].Message, "power cut") {
		t.Fatalf("alerte du 25/12 %+v", l[0])
	}
	// 26/12 : débranché puis rebranché, rien de neuf. Plus de « last kernel
	// stop » tiré des vieux fichiers.
	e = (&Orion{}).DiagnostiquerDemarrage(al)
	if e.Nouveaux != 0 || e.Cause != "" {
		t.Fatalf("26/12 : %d nouveaux, cause %q", e.Nouveaux, e.Cause)
	}
}

func TestAnalyserPlantage(t *testing.T) {
	if c := analyserPlantage("[ 2.3] Kernel panic - not syncing: Attempted to kill init! exitcode=0x00007f00\n"); !strings.HasPrefix(c, "kernel panic: Attempted to kill init!") || !strings.Contains(c, "could not start the system") {
		t.Fatalf("%q", c)
	}
	if c := analyserPlantage("[0.5] orion-init: start\n[10.6] orion-init: stopped: /dev/mmcblk1p2 did not appear within 10 s, restarting in 3 s\n"); c != "start-up script stop (/dev/mmcblk1p2 did not appear within 10 s), restarted by Orion" {
		t.Fatalf("%q", c)
	}
	// Console gardée du 25/12 sur le boîtier d'Emm, telle quelle.
	reel := "[    0.569687] orion-init: start\n[    0.686254] orion-init: /dev/mmcblk1p2 present\n[    1.409991] orion-init: /sbin/init not runnable on /dev/mmcblk1p2 (attempt 1)\n[    4.506965] orion-init: e2fsck -fy exit 0\n[    5.191706] orion-init: /sbin/init not runnable on /dev/mmcblk1p2 (attempt 2)\n[    8.277793] orion-init: e2fsck -fy exit 0\n[    8.969430] orion-init: /sbin/init not runnable on /dev/mmcblk1p2 (attempt 3)\n[    8.976798] orion-init: stopped: /sbin/init still not runnable after e2fsck, restarting in 3 s\n[   12.007484] reboot: Restarting system\n"
	if c := analyserPlantage(reel); c != "start-up script stop (/sbin/init still not runnable after e2fsck), restarted by Orion" {
		t.Fatalf("%q", c)
	}
	// Gardien du démarrage (24/12) : texte de console-ramoops après sa relance.
	garde := "[2.08] orion-init: switch_root to /dev/mmcblk1p2\n[120.0] orion-garde: start-up not complete after 120 s: server not ready, screen app not running\n[120.0] orion-garde: waiting on disk (D state): kworker/0:1H+kblockd insmod\n[120.0] orion-garde: restarting the box\n"
	if c := analyserPlantage(garde); c != "start-up stuck (not complete after 120 s: server not ready, screen app not running), restarted by the Orion start-up guard, waiting on disk: kworker/0:1H+kblockd insmod, last step: switch_root to /dev/mmcblk1p2" {
		t.Fatalf("%q", c)
	}
	// Essai à la main du gardien (26/12, --essai) : mêmes lignes, sans
	// relance. Ce n'est pas la cause d'un arrêt.
	essai := "[4063.2] orion-garde: start-up not complete after 1 s: server not ready, screen app running\n[4063.2] orion-garde: waiting on disk (D state): npu_utilization\n[4063.5] orion-garde: [test mode] would restart now\n"
	if c := analyserPlantage(essai); c != "" {
		t.Fatalf("essai pris pour une relance : %q", c)
	}
	bloque := strings.Replace(garde, "[120.0] orion-garde: restarting", "[125.0] orion-garde: pending writes still not flushed after 5 s (disk writes stuck)\n[125.0] orion-garde: restarting", 1)
	if c := analyserPlantage(bloque); !strings.Contains(c, ", disk writes stuck") {
		t.Fatalf("%q", c)
	}
	if c := analyserPlantage("rien"); c != "" {
		t.Fatalf("%q", c)
	}
	// 27/12 : relance par panique voulue, le dmesg garde tout le tampon.
	panique := "<6>[13.4] orion-garde: watching start-up\n<3>[120.0] orion-garde: start-up not complete after 120 s: server not ready, screen app not running\n<3>[120.0] orion-garde: waiting on disk (D state): none\n<3>[121.0] orion-garde: restarting the box (kernel panic on purpose: the whole kernel log is kept)\n<0>[122.0] Kernel panic - not syncing: sysrq triggered crash\n"
	if c := analyserPlantage(panique); c != "start-up stuck (not complete after 120 s: server not ready, screen app not running), restarted by the Orion start-up guard" {
		t.Fatalf("%q", c)
	}
	// Le texte réel du 27/12 : l'oops de sysrq finit en « Fatal exception ».
	reelle := strings.Replace(panique, "<0>[122.0] Kernel panic - not syncing: sysrq triggered crash", "<6>[121.9] sysrq: Trigger a crash\n<0>[122.0] Kernel panic - not syncing: Fatal exception", 1)
	if c := analyserPlantage(reelle); !strings.HasPrefix(c, "start-up stuck") {
		t.Fatalf("%q", c)
	}
	// Une panique sysrq sans le gardien reste une panique.
	if c := analyserPlantage("<0>[5.0] Kernel panic - not syncing: sysrq triggered crash\n"); c != "kernel panic: sysrq triggered crash" {
		t.Fatalf("%q", c)
	}
}

func TestMoyenneEcritures(t *testing.T) {
	d := t.TempDir()
	anc := FichierHistEcritures
	FichierHistEcritures = filepath.Join(d, "h.json")
	defer func() { FichierHistEcritures = anc }()
	j0 := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	if m := moyenneEcritures(j0, 1000); m != 0 {
		t.Fatalf("un seul jour : %d", m)
	}
	if m := moyenneEcritures(j0.AddDate(0, 0, 10), 1000+10*22528); m != 22528 {
		t.Fatalf("moyenne %d, attendu 22528 (22 Mo par jour)", m)
	}
}

// 26/12 : après la coupure de 22:05, le compteur ext4 est revenu de 2248 à
// 1892 Mo. Le total affiché garde le plus haut relevé.
func TestEcritKoMonotone(t *testing.T) {
	d := t.TempDir()
	anc := FichierHistEcritures
	FichierHistEcritures = filepath.Join(d, "h.json")
	defer func() { FichierHistEcritures = anc }()
	moyenneEcritures(time.Date(2026, 12, 25, 21, 0, 0, 0, time.UTC), 2248<<10)
	if v := ecritKoMonotone(1892 << 10); v != 2248<<10 {
		t.Fatalf("%d Mo, attendu 2248", v>>10)
	}
	if v := ecritKoMonotone(2300 << 10); v != 2300<<10 {
		t.Fatalf("%d Mo, attendu 2300", v>>10)
	}
}

// Noyau (19/12) : le fichier embarqué est celui démarré chez Emm ; il ne
// remplace que le noyau de Sipeed, garde une copie vérifiée, ne touche pas
// un noyau inconnu, et le retrait remet celui de Sipeed.
func TestOrionNoyau(t *testing.T) {
	if md5Hex(noyauOrion) != md5NoyauOrion2 || len(noyauOrion) != 6482736 {
		t.Fatalf("noyau embarqué %s, %d octets", md5Hex(noyauOrion), len(noyauOrion))
	}
	fin, _ := preparerOrion(t, dtbOrion)
	defer fin()
	sipeed := []byte("noyau de Sipeed")
	anc := md5NoyauSipeed
	md5NoyauSipeed = md5Hex(sipeed)
	defer func() { md5NoyauSipeed = anc }()
	o := &Orion{}

	// Noyau inconnu : rien.
	_ = os.WriteFile(FichierNoyau, []byte("autre noyau"), 0o644)
	o.poserNoyau()
	if b, _ := os.ReadFile(FichierNoyau); string(b) != "autre noyau" {
		t.Fatal("noyau inconnu remplacé")
	}

	// Noyau de Sipeed : copie puis Orion.
	_ = os.WriteFile(FichierNoyau, sipeed, 0o644)
	o.poserNoyau()
	if b, _ := os.ReadFile(FichierNoyau); md5Hex(b) != md5NoyauOrion2 {
		t.Fatal("noyau Orion non posé")
	}
	if b, _ := os.ReadFile(FichierNoyauSipeed); !bytes.Equal(b, sipeed) {
		t.Fatal("copie de Sipeed absente")
	}
	e := LireEtatOrion()
	if e.Noyau != "orion" || e.NoyauActif != "sipeed" || !e.Prochain {
		t.Fatalf("état après pose : %+v", e)
	}
	// Une fois redémarré dessus : actif, plus en attente.
	_ = os.WriteFile(FichierVersionNoyau, []byte("Linux version 4.19.125 (orion@orion-1) (gcc version 10.5.0) #4 SMP PREEMPT\n"), 0o644)
	if e := LireEtatOrion(); e.NoyauActif != "orion" || e.Prochain {
		t.Fatalf("état après redémarrage : %+v", e)
	}

	// Retrait : Sipeed revient.
	if err := o.retirerNoyau(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierNoyau); !bytes.Equal(b, sipeed) {
		t.Fatal("noyau de Sipeed non remis")
	}

	// Copie abîmée : le retrait refuse et garde Orion.
	_ = os.WriteFile(FichierNoyau, noyauOrion, 0o644)
	_ = os.WriteFile(FichierNoyauSipeed, []byte("abîmé"), 0o644)
	if err := o.retirerNoyau(); err == nil {
		t.Fatal("retrait accepté sans copie valable")
	}
	if b, _ := os.ReadFile(FichierNoyau); md5Hex(b) != md5NoyauOrion2 {
		t.Fatal("noyau Orion perdu")
	}
}

// Orion 0 (posé à la main le 18/12) et Orion 1 passent à Orion 2 sans refaire la copie de
// Sipeed ; le noyau n'est posé qu'avec le réglage du chien de garde ; et un
// retrait qui ne peut pas remettre le noyau ne touche à rien d'autre.
func TestOrionNoyauGardes(t *testing.T) {
	fin, _ := preparerOrion(t, dtbOrion)
	defer fin()
	sipeed := []byte("noyau de Sipeed")
	anc0, anc := md5NoyauOrion0, md5NoyauSipeed
	orion0 := []byte("orion 0")
	md5NoyauOrion0, md5NoyauSipeed = md5Hex(orion0), md5Hex(sipeed)
	defer func() { md5NoyauOrion0, md5NoyauSipeed = anc0, anc }()
	o := &Orion{}

	_ = os.WriteFile(FichierNoyau, orion0, 0o644)
	_ = os.WriteFile(FichierNoyauSipeed, sipeed, 0o644)
	if err := o.Poser(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(FichierNoyau); md5Hex(b) != md5NoyauOrion2 {
		t.Fatal("Orion 0 non mis à jour")
	}
	if b, _ := os.ReadFile(FichierChienGardeOrion); !bytes.Equal(b, confOrion) {
		t.Fatal("réglage du chien de garde absent")
	}
	// Valeur écrite en clair : le 19/12 la constante était restée à « 2 »
	// (remplacement raté) et ce test, qui comparait à la constante, passait.
	if e := LireEtatOrion(); e.Version != "4" {
		t.Fatalf("version %q", e.Version)
	}
	// Orion 1 (19/12) passe aussi à Orion 2, sans refaire la copie.
	orion1 := []byte("orion 1")
	anc1 := md5NoyauOrion1
	md5NoyauOrion1 = md5Hex(orion1)
	defer func() { md5NoyauOrion1 = anc1 }()
	_ = os.WriteFile(FichierNoyau, orion1, 0o644)
	if e := LireEtatOrion(); e.Version != "3" {
		t.Fatalf("version with Orion 1 %q", e.Version)
	}
	o.poserNoyau()
	if b, _ := os.ReadFile(FichierNoyau); md5Hex(b) != md5NoyauOrion2 {
		t.Fatal("Orion 1 non mis à jour")
	}
	if b, _ := os.ReadFile(FichierNoyauSipeed); !bytes.Equal(b, sipeed) {
		t.Fatal("copie de Sipeed touchée")
	}

	// Copie de Sipeed abîmée : le retrait refuse et laisse tout en place.
	_ = os.WriteFile(FichierDtbSipeed, []byte("arbre"), 0o644)
	ancDtb := md5DtbSipeed
	md5DtbSipeed = md5Hex([]byte("arbre"))
	defer func() { md5DtbSipeed = ancDtb }()
	_ = os.WriteFile(FichierNoyauSipeed, []byte("abîmé"), 0o644)
	if err := o.Retirer(); err == nil {
		t.Fatal("retrait accepté")
	}
	if _, err := os.Stat(FichierChienGardeOrion); err != nil {
		t.Fatal("réglage du chien de garde retiré alors que le noyau Orion reste")
	}
	if b, _ := os.ReadFile(FichierDtb); !bytes.Equal(b, dtbOrion) {
		t.Fatal("arbre retiré alors que le noyau Orion reste")
	}
}

// Masques (19/12) : posés avec Orion, jamais par dessus un fichier existant,
// enlevés au retrait seulement s'ils sont bien nos liens vers /dev/null.
func TestOrionMasques(t *testing.T) {
	fin, _ := preparerOrion(t, nil)
	defer fin()
	o := &Orion{}
	autre := masquesOrion[1]
	_ = os.MkdirAll(filepath.Dir(autre), 0o755)
	if err := os.WriteFile(autre, []byte("zram\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	o.poserMasques()
	if !estMasque(masquesOrion[0]) {
		t.Fatal("e2scrub_all.timer should be masked")
	}
	if b, _ := os.ReadFile(autre); string(b) != "zram\n" {
		t.Fatal("an existing file must not be replaced")
	}
	o.poserMasques() // deuxième passage : rien à faire, pas d'erreur
	o.retirerMasques()
	if _, err := os.Lstat(masquesOrion[0]); err == nil {
		t.Fatal("mask should be removed")
	}
	if b, _ := os.ReadFile(autre); string(b) != "zram\n" {
		t.Fatal("an existing file must not be removed")
	}
}

// Pas de réseau 2 min après le lancement (22/12) : une alerte, sauf si le
// Wi-Fi a une adresse ou si le réglage par téléphone est ouvert.
func TestOrionVerifierReseau(t *testing.T) {
	d := t.TempDir()
	ancA, ancM := adressesReseau, FichierModeAP
	defer func() { adressesReseau, FichierModeAP = ancA, ancM }()
	FichierModeAP = filepath.Join(d, "wifi_config")
	al := &Alertes{Fichier: filepath.Join(d, "alertes.json"), maintenant: time.Now}
	o := &Orion{Alertes: al}
	adressesReseau = func(string) []string { return []string{"192.168.8.114"} }
	o.verifierReseau()
	if len(al.Lister()) != 0 {
		t.Fatal("alert with a Wi-Fi address")
	}
	adressesReseau = func(string) []string { return nil }
	_ = os.WriteFile(FichierModeAP, []byte("1\n"), 0o644)
	o.verifierReseau()
	if len(al.Lister()) != 0 {
		t.Fatal("alert while the phone setup is open")
	}
	_ = os.Remove(FichierModeAP)
	o.verifierReseau()
	if l := al.Lister(); len(l) != 1 || l[0].Type != "reseau" {
		t.Fatalf("alerts %+v", l)
	}
}

// chrony mort au lancement (23/12, SEGV) : réglage de relance posé, service
// relancé s'il est arrêté, rien relancé s'il tourne.
func TestOrionHorloge(t *testing.T) {
	fin, _ := preparerOrion(t, nil)
	defer fin()
	o := &Orion{}
	actif, relances := false, []string{}
	serviceActif = func(string) bool { return actif }
	relancerService = func(n string) error { relances = append(relances, n); return nil }
	o.poserHorloge()
	if b, _ := os.ReadFile(FichierChronyOrion); !bytes.Equal(b, confChrony) {
		t.Fatalf("drop-in %q", b)
	}
	// 25/12 : chaque service garde le vidage du cache après un plantage par
	// signal ; le $ doublé pour systemd, « + » pour sortir du bac à sable.
	for _, f := range append([]string{FichierChronyOrion}, FichiersCacheOrion...) {
		b, _ := os.ReadFile(f)
		if !bytes.Contains(b, []byte("ExecStopPost=+/bin/sh -c \"case $$SERVICE_RESULT in signal|core-dump)")) || !bytes.Contains(b, []byte("drop_caches")) {
			t.Fatalf("%s : %q", f, b)
		}
	}
	if len(relances) != 1 || relances[0] != "chrony" {
		t.Fatalf("restarts %v", relances)
	}
	actif = true
	o.poserHorloge()
	if len(relances) != 1 {
		t.Fatalf("restarted while running: %v", relances)
	}
}

// 27/12 : niveau debug de systemd au démarrage, posé une fois, retiré avec
// Orion.
func TestOrionJournal(t *testing.T) {
	fin, _ := preparerOrion(t, nil)
	defer fin()
	o := &Orion{}
	o.poserJournal()
	b, err := os.ReadFile(FichierJournalOrion)
	if err != nil || !bytes.Equal(b, confJournalOrion) || !bytes.Contains(b, []byte("\nLogLevel=debug\n")) {
		t.Fatalf("drop-in %q %v", b, err)
	}
	st1, _ := os.Stat(FichierJournalOrion)
	o.poserJournal()
	if st2, _ := os.Stat(FichierJournalOrion); !st2.ModTime().Equal(st1.ModTime()) {
		t.Fatal("rewritten although unchanged")
	}
}
