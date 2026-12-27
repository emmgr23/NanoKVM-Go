package rigel

import (
	"bytes"
	"context"
	"crypto/md5"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
)

// Orion (17/12) : la base sous Rigel, posée par Rigel lui même (O13).
// Deux fichiers, tous deux dans le système principal (p2), donc toujours
// réparables par le bouton BOOT et Etcher (wiki Sipeed « Flash Image ») :
//   - /boot/dtb.img : arbre de Sipeed sans l'interruption du chien de garde 0
//     (le noyau ne le nourrit plus tout seul) et avec 1 Mo de mémoire
//     ramoops (messages du noyau gardés à travers un redémarrage à chaud) ;
//   - le réglage systemd qui nourrit le chien de garde toutes les 15 s.
// Jamais boot.bin ni uboot.bin : sans eux, plus de récupération sans ouvrir
// le boîtier. Rigel ne redémarre jamais le boîtier pour Orion : le nouvel
// arbre sert au démarrage suivant.

//go:embed orion/dtb_orion3.img
var dtbOrion []byte

//go:embed orion/orion-watchdog.conf
var confOrion []byte

//go:embed orion/orion-journal.conf
var confJournalOrion []byte

// FichierJournalOrion : niveau debug de systemd pendant le démarrage
// (orion/orion-journal.conf), lu au démarrage suivant.
var FichierJournalOrion = "/etc/systemd/system.conf.d/orion-journal.conf"

// Noyau Orion 1 (19/12) : le noyau 4.19.125 de Sipeed recompilé avec la
// configuration du Go (« sipeed_nanoagent », wiki Sipeed) et l'initramfs de
// Sipeed extrait octet pour octet de leur image (étape 0, démarrée le 19/12 :
// 26 modules, vidéo, clavier, Bluetooth), plus la garde de démarrage : si
// rien n'a ouvert le chien de garde 0 au bout de 60 s, le noyau cesse de le
// nourrir et le boîtier redémarre seul au lieu de rester figé sur le logo.
// Mesuré le 19/12 sans systemd au rendez vous : message à 90,4 s, boîtier
// relancé vers 100 s ; avec systemd, aucun déclenchement. Détails : 19_ORION.md.
//
// Orion 2 (22/12) : même noyau, initramfs de Sipeed durci. Chaque étape est
// écrite dans la mémoire de plantage ; un démarrage qui s'arrête redémarre
// seul au lieu d'ouvrir un shell sans fin ; /sbin/init est essayé avant de
// basculer, avec réparation du système de fichiers au besoin (le 20/12, un
// démarrage est mort là : « Attempted to kill init! exitcode=0x00007f00 ») ;
// le mode secours nourrit le chien de garde.
//
//go:embed orion/kernel_orion_2.img
var noyauOrion []byte

const (
	// Version d'Orion annoncée par l'écran et la page web : 1 = arbre et
	// chien de garde (17/12), 2 = noyau Orion 0, 3 = noyau Orion 1 et sa
	// garde de démarrage (19/12), 4 = noyau Orion 2, initramfs durci (22/12).
	VersionOrion          = "4"
	VersionOrionSansNoyau = "1"
	// 2 min après le lancement du serveur : le démarrage a fini de lire la
	// mémoire, comme pour la copie du firmware (90 s).
	orionDelai = 2 * time.Minute
)

// md5 mesurés le 17/12 : arbre de Sipeed de l'image v1.0.10, Orion 1 (sans
// interruption) et Orion 1 + ramoops (celui qu'on pose). Variables pour les
// tests.
var (
	md5DtbSipeed  = "77401d78eb334b190ea62195e374bb79"
	md5DtbOrion1  = "c14d62ea78cd1ef3c38a3777e6948c3f"
	md5DtbOrionV3 = "6b62b3adf289223ad931abd0e1d7cdb9"
	// Noyaux (kernel.img signé) : Sipeed v1.0.10, mesuré le 18/12, Orion 0
	// (posé à la main le 18/12) et Orion 1 (celui qu'on pose).
	md5NoyauSipeed = "52f193eef885fa1c72d07739b7a2bcb3"
	md5NoyauOrion0 = "bf0748cf081a1d36e0d6def94eb8e562"
	md5NoyauOrion1 = "ac407301ee82599949b21be3d33ede11"
	md5NoyauOrion2 = "87aa58114cda10ef12e0cf6b4ba1df70"
	// Dans /proc/version : « (orion@orion-1) » pour Orion 1 et les suivants,
	// la date de compilation pour Orion 0 (compilé sous root@vm).
	signatureNoyauOrion0 = "#2 SMP PREEMPT Fri Dec 18 12:50:32 WET 2026"
	signatureNoyauOrion  = "(orion@orion-"
)

var (
	FichierDtb          = "/boot/dtb.img"
	FichierDtbSipeed    = "/boot/dtb.img.sipeed"
	FichierNoyau        = "/boot/kernel.img"
	FichierNoyauSipeed  = "/boot/kernel.img.sipeed"
	FichierVersionNoyau = "/proc/version"
	FichierVersionOrion = "/var/lib/rigel/orion/version"
	// Réglages lus par U-Boot (sd_boot.c) ; Orion y met le niveau 4 des
	// messages du noyau sur la console, que ramoops garde (erreurs et
	// avertissements dès le début du démarrage). Copie de Sipeed à côté.
	FichierConfigsBoot       = "/boot/configs"
	FichierConfigsBootSipeed = "/boot/configs.sipeed"
	// Présent : Emm a retiré Orion, Rigel ne le repose pas.
	FichierOrionRetire = "/var/lib/rigel/orion/retire"
	// Relance de systemd pour relire son réglage ; variable pour les tests.
	relancerSystemd = func() error { return exec.Command("systemctl", "daemon-reexec").Run() }
)

func md5Hex(b []byte) string {
	s := md5.Sum(b)
	return hex.EncodeToString(s[:])
}

// ecrireVerifie : écrit à côté, force sur la mémoire, relit et compare, puis
// remplace. Le 17/12 un dtb.img vide (erreur de ma commande de copie) a fait
// démarrer le boîtier en récupération : on ne remplace jamais sans avoir relu
// le bon contenu.
func ecrireVerifie(chemin string, donnees []byte, mode os.FileMode) error {
	tmp := chemin + ".orion-tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := f.Write(donnees); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	relu, err := os.ReadFile(tmp)
	if err != nil || !bytes.Equal(relu, donnees) {
		os.Remove(tmp)
		if err == nil {
			err = fmt.Errorf("%s: read back %d bytes, %s instead of %s", tmp, len(relu), md5Hex(relu), md5Hex(donnees))
		}
		return err
	}
	if err := os.Rename(tmp, chemin); err != nil {
		os.Remove(tmp)
		return err
	}
	if d, err := os.Open(filepath.Dir(chemin)); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}

type Orion struct {
	Noter   func(niveau, msg string)
	Alertes *Alertes
}

func (o *Orion) noter(niveau, msg string) {
	if o.Noter != nil {
		o.Noter(niveau, msg)
	}
}

func ecrireVersionOrion() {
	e := LireEtatOrion()
	_ = os.MkdirAll(filepath.Dir(FichierVersionOrion), 0o755)
	_ = ecrireAtomique(FichierVersionOrion, []byte(e.Version+"\n"))
}

// Poser : met en place les deux fichiers s'il le faut. Ne fait rien si Emm a
// retiré Orion, ni si l'arbre en place n'est ni celui de Sipeed ni un Orion
// connu (autre image de Sipeed : son arbre peut être différent).
func (o *Orion) Poser() error {
	defer ecrireVersionOrion()
	if _, err := os.Stat(FichierOrionRetire); err == nil {
		o.noter("info", "orion: removed by the user, not installed")
		return nil
	}
	actuel, err := os.ReadFile(FichierDtb)
	if err != nil {
		return fmt.Errorf("orion: %s unreadable: %w", FichierDtb, err)
	}
	m := md5Hex(actuel)
	switch m {
	case md5DtbOrionV3:
		// déjà posé
	case md5DtbSipeed, md5DtbOrion1:
		if m == md5DtbSipeed {
			if _, err := os.Stat(FichierDtbSipeed); err != nil {
				if err := ecrireVerifie(FichierDtbSipeed, actuel, 0o644); err != nil {
					return fmt.Errorf("orion: copy of Sipeed's tree failed, nothing changed: %w", err)
				}
			}
		}
		if err := ecrireVerifie(FichierDtb, dtbOrion, 0o644); err != nil {
			return fmt.Errorf("orion: device tree not installed: %w", err)
		}
		o.noter("info", fmt.Sprintf("orion: device tree %s installed (was %s), used from the next start", md5DtbOrionV3, m))
	default:
		o.noter("warn", "orion: unknown device tree "+m+" (another Sipeed image?), Orion not installed")
		return nil
	}
	o.poserNiveauNoyau()
	if b, err := os.ReadFile(FichierChienGardeOrion); err != nil || !bytes.Equal(b, confOrion) {
		if err := ecrireVerifie(FichierChienGardeOrion, confOrion, 0o644); err != nil {
			return fmt.Errorf("orion: watchdog setting not installed: %w", err)
		}
		if err := relancerSystemd(); err != nil {
			o.noter("warn", "orion: systemd not re-executed: "+err.Error())
		} else {
			o.noter("info", "orion: watchdog fed by systemd every 15 s (30 s timeout)")
		}
	}
	// Le noyau en dernier, et seulement avec le réglage du chien de garde en
	// place : le noyau Orion 1 redémarre le boîtier si personne n'ouvre le
	// chien de garde en 60 s, et c'est ce réglage qui le fait ouvrir.
	if b, err := os.ReadFile(FichierChienGardeOrion); err == nil && bytes.Equal(b, confOrion) {
		o.poserNoyau()
	}
	o.poserMasques()
	o.poserHorloge()
	o.poserJournal()
	return nil
}

// poserJournal : sert au démarrage suivant, pas de relance de systemd.
func (o *Orion) poserJournal() {
	if b, err := os.ReadFile(FichierJournalOrion); err == nil && bytes.Equal(b, confJournalOrion) {
		return
	}
	_ = os.MkdirAll(filepath.Dir(FichierJournalOrion), 0o755)
	if err := ecrireVerifie(FichierJournalOrion, confJournalOrion, 0o644); err != nil {
		o.noter("warn", "orion: systemd start-up log level not set: "+err.Error())
		return
	}
	o.noter("info", "orion: systemd logs every start-up step from the next start")
}

// L'horloge (23/12) : le boîtier n'a pas de pile, il démarre chaque fois au
// 13 avril et c'est chrony qui le remet à l'heure par le réseau. Ce matin
// chronyd est mort à son lancement (« status=11/SEGV », journal du boot) et
// systemd ne le relance pas : le boîtier est resté au 13 avril (journal
// écrit dans 2026-04-13.jsonl, dates fausses partout). Relancé à la main,
// chrony a repris l'heure en moins de 40 s. On lui donne donc une relance
// automatique toutes les 10 s, sans limite de tentatives, et Rigel le
// relance lui même s'il le trouve arrêté 2 min après le démarrage.
var (
	FichierChronyOrion = "/etc/systemd/system/chrony.service.d/orion.conf"
	confChrony         = []byte("[Unit]\nStartLimitIntervalSec=0\n\n[Service]\nRestart=on-failure\nRestartSec=10\n" + ligneCache)
	// Plantage par un signal : on vide le cache des fichiers avant la relance.
	// Mesuré le 25/12 sur le boîtier d'Emm : chronyd tombait en SIGSEGV à
	// chaque relance, toutes les 10 s, l'horloge restait au 13 avril.
	// libgnutls avait 81 octets faux dans une page en mémoire et juste sur le
	// disque (empreinte de référence retrouvée après drop_caches) ; une fois
	// le cache vidé, chronyd a démarré. Sans ça, la relance relit la même
	// page fausse. « + » : hors du bac à sable du service (chrony a
	// ProtectKernelTunables, /proc/sys en lecture seule). « $$ » : le $
	// passe au shell au lieu d'être lu par systemd. Essayé sur le boîtier
	// avec kill -SEGV : cache 88 224 kB puis 78 296 kB, chrony relancé.
	ligneCache = "ExecStopPost=+/bin/sh -c \"case $$SERVICE_RESULT in signal|core-dump) sync; echo 1 > /proc/sys/vm/drop_caches; logger -t orion-cache \\\"$$SERVICE_RESULT: page cache dropped before restart\\\";; esac\"\n"
	// Les autres services dont dépend l'accès au boîtier : même règle, sans
	// toucher à leur façon de redémarrer.
	FichiersCacheOrion = []string{
		"/etc/systemd/system/tailscaled.service.d/orion-cache.conf",
		"/etc/systemd/system/kvmcomm.service.d/orion-cache.conf",
		"/etc/systemd/system/nanokvm-go.service.d/orion-cache.conf",
	}
	confCache       = []byte("[Service]\n" + ligneCache)
	serviceActif    = func(nom string) bool { return exec.Command("systemctl", "is-active", "--quiet", nom).Run() == nil }
	relancerService = func(nom string) error { return exec.Command("systemctl", "restart", nom).Run() }
)

func (o *Orion) poserHorloge() {
	if b, err := os.ReadFile(FichierChronyOrion); err != nil || !bytes.Equal(b, confChrony) {
		_ = os.MkdirAll(filepath.Dir(FichierChronyOrion), 0o755) // chrony.service.d n'existe pas sur le boîtier
		if err := ecrireVerifie(FichierChronyOrion, confChrony, 0o644); err != nil {
			o.noter("warn", "orion: chrony restart setting not installed: "+err.Error())
		} else {
			_ = rechargerSystemd()
			o.noter("info", "orion: chrony restarted by systemd if it stops")
		}
	}
	n := 0
	for _, f := range FichiersCacheOrion {
		if b, err := os.ReadFile(f); err == nil && bytes.Equal(b, confCache) {
			continue
		}
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		if err := ecrireVerifie(f, confCache, 0o644); err != nil {
			o.noter("warn", "orion: "+f+" not installed: "+err.Error())
			continue
		}
		n++
	}
	if n > 0 {
		_ = rechargerSystemd()
		o.noter("info", "orion: page cache dropped when a service crashes, before it restarts")
	}
	if serviceActif("chrony") {
		return
	}
	if err := relancerService("chrony"); err != nil {
		o.noter("warn", "orion: chrony stopped, the clock is not set by the network, restart failed: "+err.Error())
		return
	}
	o.noter("warn", "orion: chrony was stopped (the clock was not set by the network), restarted")
}

// Ce que la base de Sipeed lance pour rien (audit du 19/12 sur le Go+
// d'Emm). Masqué par un lien vers /dev/null, la façon de systemd, effacé au
// retrait. Jamais par dessus un fichier qui existe déjà.
//   - e2scrub_all.timer et e2scrub_reap.service : vérifient des volumes LVM,
//     le boîtier n'en a aucun (842 ms au démarrage pour e2scrub_reap) ;
//   - dpkg-db-backup.timer : une copie par jour de la base des paquets,
//     écrite sur la mémoire, pour un système qu'on ne met jamais à jour
//     par apt ;
//   - 20-zram-generator.conf : demande le module zram, absent de ce noyau,
//     une erreur à chaque démarrage (« Failed to find module 'zram' ») ; RAM
//     utilisée à 23 % mesurée, la compression de mémoire ne servirait pas.
var (
	masquesOrion = []string{
		"/etc/systemd/system/e2scrub_all.timer",
		"/etc/systemd/system/e2scrub_reap.service",
		"/etc/systemd/system/dpkg-db-backup.timer",
		"/etc/modules-load.d/20-zram-generator.conf",
	}
	rechargerSystemd = func() error { return exec.Command("systemctl", "daemon-reload").Run() }
)

const cibleMasque = "/dev/null"

func estMasque(chemin string) bool {
	c, err := os.Readlink(chemin)
	return err == nil && c == cibleMasque
}

func (o *Orion) poserMasques() {
	poses := []string{}
	for _, m := range masquesOrion {
		if _, err := os.Lstat(m); err == nil {
			continue // déjà masqué, ou un fichier à quelqu'un d'autre
		}
		if err := os.MkdirAll(filepath.Dir(m), 0o755); err != nil {
			continue
		}
		if err := os.Symlink(cibleMasque, m); err != nil {
			o.noter("warn", "orion: "+filepath.Base(m)+" not masked: "+err.Error())
			continue
		}
		poses = append(poses, filepath.Base(m))
	}
	if len(poses) > 0 {
		_ = rechargerSystemd()
		o.noter("info", "orion: masked "+strings.Join(poses, ", ")+" (useless on this box), from the next start")
	}
}

func (o *Orion) retirerMasques() {
	n := 0
	for _, m := range masquesOrion {
		if estMasque(m) && os.Remove(m) == nil {
			n++
		}
	}
	if n > 0 {
		_ = rechargerSystemd()
	}
}

// Retirer : remet l'arbre de Sipeed et enlève le réglage, et note le choix
// pour que Rigel ne repose pas Orion au lancement suivant.
func (o *Orion) Retirer() error {
	defer ecrireVersionOrion()
	sipeed, err := os.ReadFile(FichierDtbSipeed)
	if err != nil || md5Hex(sipeed) != md5DtbSipeed {
		return errors.New("orion: no verified copy of Sipeed's device tree, nothing changed")
	}
	// Le noyau d'abord : s'il ne peut pas revenir, on ne touche à rien (le
	// noyau Orion 1 sans le réglage du chien de garde redémarrerait le
	// boîtier toutes les 100 s).
	if err := o.retirerNoyau(); err != nil {
		return err
	}
	if err := ecrireVerifie(FichierDtb, sipeed, 0o644); err != nil {
		return err
	}
	_ = os.Remove(FichierJournalOrion)
	if err := os.Remove(FichierChienGardeOrion); err == nil {
		_ = relancerSystemd()
	}
	o.retirerNiveauNoyau()
	o.retirerMasques()
	recharger := os.Remove(FichierChronyOrion) == nil
	for _, f := range FichiersCacheOrion {
		if os.Remove(f) == nil {
			recharger = true
		}
	}
	if recharger {
		_ = rechargerSystemd()
	}
	_ = os.MkdirAll(filepath.Dir(FichierOrionRetire), 0o755)
	_ = ecrireAtomique(FichierOrionRetire, []byte(time.Now().Format(time.RFC3339)+"\n"))
	o.noter("info", "orion: removed, Sipeed's device tree is back from the next start")
	return nil
}

// Niveau des messages du noyau au démarrage : « maix_kernel_loglevel=0 »
// (Sipeed, avec « quiet ») devient 4 (erreurs et avertissements, sans quiet).
// Mesuré le 17/12 : après systemd-sysctl la console est déjà au niveau 4
// (/proc/sys/kernel/printk « 4 4 1 7 ») ; ceci couvre les 2 premières
// secondes, celles où un démarrage se bloque.
const (
	niveauNoyauSipeed = "maix_kernel_loglevel=0"
	niveauNoyauOrion  = "maix_kernel_loglevel=4"
)

func (o *Orion) poserNiveauNoyau() {
	b, err := os.ReadFile(FichierConfigsBoot)
	if err != nil || !bytes.Contains(b, []byte(niveauNoyauSipeed+"\n")) {
		return
	}
	if _, err := os.Stat(FichierConfigsBootSipeed); err != nil {
		if err := ecrireVerifie(FichierConfigsBootSipeed, b, 0o644); err != nil {
			o.noter("warn", "orion: boot configs not changed: "+err.Error())
			return
		}
	}
	nouveau := bytes.Replace(b, []byte(niveauNoyauSipeed+"\n"), []byte(niveauNoyauOrion+"\n"), 1)
	if err := ecrireVerifie(FichierConfigsBoot, nouveau, 0o644); err != nil {
		o.noter("warn", "orion: boot configs not changed: "+err.Error())
		return
	}
	o.noter("info", "orion: kernel console level 4 from the next start (errors kept by ramoops)")
}

func (o *Orion) retirerNiveauNoyau() {
	b, err := os.ReadFile(FichierConfigsBoot)
	if err != nil || !bytes.Contains(b, []byte(niveauNoyauOrion+"\n")) {
		return
	}
	_ = ecrireVerifie(FichierConfigsBoot, bytes.Replace(b, []byte(niveauNoyauOrion+"\n"), []byte(niveauNoyauSipeed+"\n"), 1), 0o644)
}

// poserNoyau : le noyau Orion remplace celui de Sipeed, et seulement lui
// (même empreinte que celui mesuré sur le Go+ d'Emm) : un autre noyau peut
// venir d'une autre image ou d'un autre modèle, on n'y touche pas. Copie
// vérifiée de celui de Sipeed avant tout. Sert au démarrage suivant : si le
// noyau ne démarrait pas, bouton de flash et orion/noyau/restaurer_noyau_sipeed.sh.
func (o *Orion) poserNoyau() {
	actuel, err := os.ReadFile(FichierNoyau)
	if err != nil {
		o.noter("warn", "orion: "+FichierNoyau+" unreadable, kernel not changed: "+err.Error())
		return
	}
	switch m := md5Hex(actuel); m {
	case md5NoyauOrion2:
		return
	case md5NoyauOrion0, md5NoyauOrion1:
		// Orion 0 ou 1 vers Orion 2 : la copie de Sipeed existe déjà (posée
		// avec le premier noyau Orion), on ne la refait pas à partir d'Orion.
		if err := ecrireVerifie(FichierNoyau, noyauOrion, 0o644); err != nil {
			o.noter("error", "orion: kernel not updated: "+err.Error())
			return
		}
		o.noter("info", "orion: kernel "+md5NoyauOrion2+" installed (was an older Orion kernel), used from the next start")
	case md5NoyauSipeed:
		if b, err := os.ReadFile(FichierNoyauSipeed); err != nil || md5Hex(b) != md5NoyauSipeed {
			if err := ecrireVerifie(FichierNoyauSipeed, actuel, 0o644); err != nil {
				o.noter("warn", "orion: copy of Sipeed's kernel failed, kernel not changed: "+err.Error())
				return
			}
		}
		if err := ecrireVerifie(FichierNoyau, noyauOrion, 0o644); err != nil {
			o.noter("error", "orion: kernel not installed: "+err.Error())
			return
		}
		o.noter("info", "orion: kernel "+md5NoyauOrion2+" installed (was Sipeed's), used from the next start")
	default:
		o.noter("warn", "orion: unknown kernel "+m+", left as it is")
	}
}

// retirerNoyau : remet le noyau de Sipeed depuis sa copie vérifiée, si c'est
// le noyau Orion qui est posé.
func (o *Orion) retirerNoyau() error {
	actuel, err := os.ReadFile(FichierNoyau)
	if err != nil {
		return nil
	}
	if m := md5Hex(actuel); m != md5NoyauOrion0 && m != md5NoyauOrion1 && m != md5NoyauOrion2 {
		return nil
	}
	b, err := os.ReadFile(FichierNoyauSipeed)
	if err != nil || md5Hex(b) != md5NoyauSipeed {
		return errors.New("orion: no verified copy of Sipeed's kernel, Orion kernel kept")
	}
	if err := ecrireVerifie(FichierNoyau, b, 0o644); err != nil {
		return fmt.Errorf("orion: Sipeed's kernel not put back: %w", err)
	}
	o.noter("info", "orion: Sipeed's kernel is back from the next start")
	return nil
}

func (o *Orion) Boucle(ctx context.Context) {
	o.DiagnostiquerDemarrage(o.Alertes)
	select {
	case <-ctx.Done():
		return
	case <-time.After(orionDelai):
	}
	if err := o.Poser(); err != nil {
		o.noter("error", err.Error())
	}
	o.verifierReseau()
}

// Fichiers et interface lus pour savoir si le boîtier a un réseau ; variables
// pour les tests.
var (
	interfaceWifi  = "wlan0"
	FichierModeAP  = "/tmp/wifi_config" // posé tant que le réglage par téléphone est ouvert
	adressesReseau = func(nom string) []string {
		i, err := net.InterfaceByName(nom)
		if err != nil {
			return nil
		}
		as, _ := i.Addrs()
		var l []string
		for _, a := range as {
			if ip, _, err := net.ParseCIDR(a.String()); err == nil && ip.To4() != nil {
				l = append(l, ip.String())
			}
		}
		return l
	}
)

// verifierReseau (22/12) : après la réinitialisation du 19/12, le boîtier
// était sans Wi-Fi et rien sur son écran ne disait quoi faire. 2 min après le
// lancement (même instant que la pose d'Orion), pas d'adresse IPv4 sur le
// Wi-Fi et pas de réglage par téléphone ouvert : alerte sur l'écran, qui dit
// où régler le réseau.
func (o *Orion) verifierReseau() {
	if o.Alertes == nil {
		return
	}
	if _, err := os.Stat(FichierModeAP); err == nil {
		return
	}
	if len(adressesReseau(interfaceWifi)) > 0 {
		return
	}
	o.noter("warn", "orion: no Wi-Fi address 2 minutes after start-up")
	o.Alertes.Lever("reseau", "warn", "No Wi-Fi network 2 minutes after start-up: on the KVM screen, Settings, Wi-Fi, Set up from a phone", "", "orion")
}

// Routes : POST /orion {"enabled": bool}. Remettre Orion efface la marque de
// retrait puis le pose.
func (o *Orion) Routes(api gin.IRoutes) {
	api.POST("/orion", func(c *gin.Context) {
		var rsp proto.Response
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			rsp.ErrRsp(c, -1, "invalid request")
			return
		}
		var err error
		if req.Enabled {
			_ = os.Remove(FichierOrionRetire)
			err = o.Poser()
		} else {
			err = o.Retirer()
		}
		if err != nil {
			rsp.ErrRsp(c, -2, err.Error())
			return
		}
		rsp.OkRspWithData(c, LireEtatOrion())
	})
}
