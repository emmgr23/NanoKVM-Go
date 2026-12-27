// orion_garde : gardien du démarrage (Orion, 24/12).
//
// Le 24/12 à 09:2x, le boîtier est resté figé sur le logo de Sipeed jusqu'à
// ce qu'Emm le débranche. Le journal de ce démarrage s'arrête à 12,4 s
// (fb_st7789p3 chargé, chronyd qui démarre) ; la trace rigel-demarrage n'a
// rien pu garder ; et le chien de garde matériel n'a pas relancé le boîtier :
// systemd, qui le nourrit, tournait donc encore. Le cœur du système vivait,
// le reste (écran, Wi-Fi, journal) attendait sans fin.
//
// Ce programme démarre vers 6 s, se verrouille en mémoire (mlockall : un
// disque bloqué ne l'empêche plus de tourner) et attend que le démarrage
// aboutisse : serveur prêt (/run/rigel/pont.sock, dans un tmpfs) et une
// interface d'écran lancée (rigel_ui, ou kvm_ui.sipeed quand le garde de
// l'écran est revenu à celle de Sipeed). Un démarrage normal y arrive en
// 17 s (traces 30 et 31 du 23 et 24/12).
//
// Au bout de DELAI_S sans y arriver : il écrit dans les messages du noyau ce
// qui bloque (processus en attente de disque, état D ; programmes absents),
// que la zone ramoops garde jusqu'au démarrage suivant (console-ramoops, lue
// par Rigel dans À propos), puis relance le boîtier lui-même, sans sync (un
// sync attendrait le disque bloqué).
//
// Garde-fou : au bout de MAX_RELANCES relances de suite sans démarrage
// réussi, il ne relance plus, pour ne pas faire boucler un boîtier qui ne
// peut pas démarrer (mise à jour cassée par exemple).

#define _GNU_SOURCE
#include <dirent.h>
#include <fcntl.h>
#include <pthread.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/reboot.h>
#include <signal.h>
#include <sys/stat.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

// 120 s : 7 fois les 17 s d'un démarrage normal, de la marge pour un premier
// démarrage après mise à jour ou un fsck. Réglable pour les essais.
#ifndef DELAI_S
#define DELAI_S 120
#endif
// 3 relances de suite au plus, puis le boîtier reste tel quel.
#define MAX_RELANCES 3
#ifndef PONT
#define PONT "/run/rigel/pont.sock"
#endif
#ifndef COMPTE
#define COMPTE "/var/lib/rigel/orion/garde_relances"
#endif

static int essai = 0; // --essai : tout sauf la relance

static void kmsg(const char *fmt, ...)
{
	char l[900];
	va_list ap;
	va_start(ap, fmt);
	int n = vsnprintf(l + 3, sizeof l - 4, fmt, ap);
	va_end(ap);
	if (n < 0)
		return;
	// <3> : niveau erreur, gardé même avec loglevel=4 sur la ligne de commande.
	memcpy(l, "<3>", 3);
	size_t len = strlen(l);
	int fd = open("/dev/kmsg", O_WRONLY | O_CLOEXEC);
	if (fd >= 0) {
		if (write(fd, l, len) < 0) {
		}
		close(fd);
	}
	fprintf(stderr, "%s\n", l + 3);
}

static double depuis_allumage(void)
{
	struct timespec t;
	clock_gettime(CLOCK_BOOTTIME, &t);
	return t.tv_sec + t.tv_nsec / 1e9;
}

// Nom court du processus pid (champ 2 de /proc/pid/stat) et son état.
static int lire_stat(const char *pid, char *nom, size_t taille, char *etat)
{
	char chemin[300], b[512];
	snprintf(chemin, sizeof chemin, "/proc/%s/stat", pid);
	int fd = open(chemin, O_RDONLY | O_CLOEXEC);
	if (fd < 0)
		return -1;
	ssize_t n = read(fd, b, sizeof b - 1);
	close(fd);
	if (n <= 0)
		return -1;
	b[n] = 0;
	char *a = strchr(b, '('), *z = strrchr(b, ')');
	if (!a || !z || z < a || z[1] != ' ')
		return -1;
	size_t l = (size_t)(z - a - 1);
	if (l >= taille)
		l = taille - 1;
	memcpy(nom, a + 1, l);
	nom[l] = 0;
	*etat = z[2];
	return 0;
}

// Interface d'écran lancée, et liste des processus en état D.
static int ecran_lance(char *bloques, size_t taille)
{
	int ecran = 0;
	if (bloques)
		bloques[0] = 0;
	DIR *d = opendir("/proc");
	if (!d)
		return 0;
	struct dirent *e;
	while ((e = readdir(d))) {
		if (e->d_name[0] < '0' || e->d_name[0] > '9')
			continue;
		char nom[64], etat = 0;
		if (lire_stat(e->d_name, nom, sizeof nom, &etat) < 0)
			continue;
		if (!strcmp(nom, "rigel_ui") || !strcmp(nom, "kvm_ui.sipeed"))
			ecran = 1;
		if (bloques && etat == 'D' && strlen(bloques) + strlen(nom) + 2 < taille) {
			if (bloques[0])
				strcat(bloques, " ");
			strcat(bloques, nom);
		}
	}
	closedir(d);
	return ecran;
}

static int pret(void)
{
	struct stat st;
	return stat(PONT, &st) == 0 && ecran_lance(NULL, 0);
}

// Compteur de relances : lu et écrit dans un fil à part, attendu 3 s au
// plus, pour ne jamais rester bloqué sur le disque.
static int compte_lu = -1, compte_a_ecrire = -1, fil_fini = 0;
static void *fil_compte(void *arg)
{
	(void)arg;
	if (compte_a_ecrire < 0) {
		FILE *f = fopen(COMPTE, "re");
		// 26/12 : après la relance du matin, garde_relances.tmp contenait
		// « 1 » mais le renommage n'avait pas eu lieu avant le redémarrage ;
		// le démarrage suivant relisait 0. Le .tmp compte alors.
		if (!f)
			f = fopen(COMPTE ".tmp", "re");
		int v = 0;
		if (f) {
			if (fscanf(f, "%d", &v) != 1)
				v = 0;
			fclose(f);
		}
		compte_lu = v;
	} else {
		char tmp[256];
		snprintf(tmp, sizeof tmp, "%s.tmp", COMPTE);
		mkdir("/var/lib/rigel", 0755);
		mkdir("/var/lib/rigel/orion", 0755);
		FILE *f = fopen(tmp, "we");
		if (f) {
			fprintf(f, "%d\n", compte_a_ecrire);
			fflush(f);
			fsync(fileno(f));
			fclose(f);
			rename(tmp, COMPTE);
			// 27/12 : le démarrage bloqué a relu 1 alors que les démarrages
			// réussis de la veille devaient l'avoir remis à 0. Le renommage
			// n'est sûr sur le disque qu'après la synchro du dossier.
			int d = open("/var/lib/rigel/orion", O_RDONLY | O_DIRECTORY | O_CLOEXEC);
			if (d >= 0) {
				fsync(d);
				close(d);
			}
		}
	}
	__atomic_store_n(&fil_fini, 1, __ATOMIC_SEQ_CST);
	return NULL;
}
// Rend 1 si le fil a fini dans les 3 s.
static int compte(int ecrire)
{
	pthread_t t;
	compte_a_ecrire = ecrire;
	__atomic_store_n(&fil_fini, 0, __ATOMIC_SEQ_CST);
	if (pthread_create(&t, NULL, fil_compte, NULL) != 0)
		return 0;
	pthread_detach(t);
	for (int i = 0; i < 30 && !__atomic_load_n(&fil_fini, __ATOMIC_SEQ_CST); ++i)
		usleep(100000);
	return __atomic_load_n(&fil_fini, __ATOMIC_SEQ_CST);
}

// --- Ce que le démarrage attendait (26/12) ---
// Le 26/12 à 9:0x, un démarrage bloqué n'a rien laissé : ni journal, ni trace
// de démarrage, ni même le compteur de relances écrit par ce gardien (relu à
// 0 au démarrage suivant). Seules ses 4 lignes dans la mémoire de plantage
// ont survécu, et elles ne disaient pas quel programme attendait quoi. Avant
// de relancer, on écrit donc dans cette mémoire : les programmes en cours et
// ce que chacun attend (wchan), les tâches de systemd, l'état du disque, et
// on tente de vider les écritures en attente pour garder le journal.

// Lit un petit fichier de /proc ; 0 si absent.
static int lire_petit(const char *chemin, char *b, size_t taille)
{
	int fd = open(chemin, O_RDONLY | O_CLOEXEC);
	if (fd < 0)
		return 0;
	ssize_t n = read(fd, b, taille - 1);
	close(fd);
	if (n < 0)
		n = 0;
	b[n] = 0;
	return (int)n;
}

// Une ligne du noyau garde 900 octets : on découpe en lignes de 700 au plus.
static void kmsg_liste(const char *titre, const char *liste)
{
	size_t n = strlen(liste), i = 0;
	int part = 1;
	if (n == 0) {
		kmsg("orion-garde: %s: none", titre);
		return;
	}
	while (i < n) {
		size_t l = n - i > 700 ? 700 : n - i;
		if (i + l < n) // couper sur une espace
			while (l > 100 && liste[i + l] != ' ')
				--l;
		kmsg("orion-garde: %s (%d): %.*s", titre, part++, (int)l, liste + i);
		i += l;
		while (i < n && liste[i] == ' ')
			++i;
	}
}

// Programmes (pas les fils du noyau, qui n'ont pas de ligne de commande) :
// « nom:état:attente », par exemple « systemd-udevd:S:ep_poll ».
static void kmsg_programmes(void)
{
	static char liste[8192];
	liste[0] = 0;
	DIR *d = opendir("/proc");
	if (!d)
		return;
	struct dirent *e;
	while ((e = readdir(d))) {
		if (e->d_name[0] < '0' || e->d_name[0] > '9')
			continue;
		char chemin[300], cmd[8], wchan[64], nom[64], etat = 0;
		snprintf(chemin, sizeof chemin, "/proc/%s/cmdline", e->d_name);
		if (lire_petit(chemin, cmd, sizeof cmd) == 0)
			continue;
		if (lire_stat(e->d_name, nom, sizeof nom, &etat) < 0)
			continue;
		snprintf(chemin, sizeof chemin, "/proc/%s/wchan", e->d_name);
		if (lire_petit(chemin, wchan, sizeof wchan) == 0 || !strcmp(wchan, "0"))
			strcpy(wchan, "-");
		char un[160];
		snprintf(un, sizeof un, "%s%s:%c:%s", liste[0] ? " " : "", nom, etat, wchan);
		if (strlen(liste) + strlen(un) + 1 < sizeof liste)
			strcat(liste, un);
	}
	closedir(d);
	kmsg_liste("programs", liste);
}

// Une commande dans un enfant, 5 s au plus : si systemd lui même ne répond
// plus, on le dit au lieu d'attendre. La sortie (8 Ko au plus, une ligne par
// élément) part dans la mémoire de plantage, lignes jointes par « ; ».
static void kmsg_commande(const char *titre, char *const argv[])
{
	int p[2];
	if (pipe(p) != 0)
		return;
	pid_t pid = fork();
	if (pid < 0) {
		close(p[0]);
		close(p[1]);
		return;
	}
	if (pid == 0) {
		dup2(p[1], 1);
		dup2(p[1], 2);
		close(p[0]);
		alarm(5);
		execv(argv[0], argv);
		_exit(127);
	}
	close(p[1]);
	fcntl(p[0], F_SETFL, O_NONBLOCK);
	static char sortie[8192];
	size_t n = 0;
	int fini = 0;
	// 60 x 100 ms = 6 s : un peu plus que l'alarme de l'enfant.
	for (int i = 0; i < 60 && !fini; ++i) {
		ssize_t r = read(p[0], sortie + n, sizeof sortie - 1 - n);
		if (r > 0) {
			n += (size_t)r;
			if (n >= sizeof sortie - 1)
				break;
			continue;
		}
		if (r == 0)
			fini = 1;
		else
			usleep(100000);
	}
	close(p[0]);
	sortie[n] = 0;
	int st = 0;
	pid_t w = 0;
	// La fin du tube précède de peu la fin de l'enfant : 10 x 10 ms.
	for (int i = 0; i < 10 && (w = waitpid(pid, &st, WNOHANG)) == 0; ++i)
		usleep(10000);
	if (w == 0) {
		kill(pid, SIGKILL);
		kmsg("orion-garde: %s: no answer within 5 s", titre);
		return;
	}
	for (char *c = sortie; *c; ++c)
		if (*c == '\n')
			*c = ';';
	kmsg_liste(titre, sortie);
}

// 27/12 : à 120 s, systemd n'avait aucune tâche et seuls journald, udevd,
// resolved et ce gardien tournaient (rien sur le disque). Il manquait ce que
// systemd en disait : son état, les unités en échec ou en cours, et ses
// derniers messages, qui sont dans le journal en mémoire (/run) puisque le
// vidage vers le disque n'a jamais lieu sur un démarrage bloqué.
static void kmsg_systemd(void)
{
	char *const taches[] = { "/bin/systemctl", "list-jobs", "--no-pager", "--no-legend", NULL };
	kmsg_commande("systemd jobs", taches);
	char *const etat[] = { "/bin/systemctl", "is-system-running", NULL };
	kmsg_commande("systemd state", etat);
	char *const unites[] = { "/bin/systemctl", "list-units", "--all", "--no-pager", "--no-legend", "--plain",
				 "--state=failed,activating,deactivating,reloading", NULL };
	kmsg_commande("systemd units failed or in progress", unites);
	// 40 lignes : de quoi voir la fin de la séquence de démarrage sans
	// dépasser les 8 Ko lus (une ligne fait 80 à 150 octets).
	char *const journal[] = { "/bin/journalctl", "-b", "--no-pager", "-o", "short-monotonic", "-q", "-n", "40", "_PID=1",
				  NULL };
	kmsg_commande("systemd log", journal);
	// Sans les messages du noyau : les lignes de ce gardien y passent aussi,
	// et le journal les renverrait en boucle (essai du 27/12).
	char *const alertes[] = { "/bin/journalctl", "-b", "--no-pager", "-o", "short-monotonic", "-q", "-n", "25", "-p",
				  "warning", "_TRANSPORT=syslog", "_TRANSPORT=journal", "_TRANSPORT=stdout", NULL };
	kmsg_commande("warnings", alertes);
}

static void kmsg_disque(void)
{
	char m[4096], dirty[40] = "?", wb[40] = "?", racine[200] = "?";
	if (lire_petit("/proc/meminfo", m, sizeof m)) {
		char *a = strstr(m, "Dirty:"), *b = strstr(m, "Writeback:");
		if (a)
			sscanf(a, "Dirty: %39[^\n]", dirty);
		if (b)
			sscanf(b, "Writeback: %39[^\n]", wb);
	}
	static char mounts[8192];
	if (lire_petit("/proc/mounts", mounts, sizeof mounts)) {
		for (char *l = strtok(mounts, "\n"); l; l = strtok(NULL, "\n")) {
			char dev[100], pt[100], type[20], opts[100];
			if (sscanf(l, "%99s %99s %19s %99s", dev, pt, type, opts) == 4 && !strcmp(pt, "/"))
				snprintf(racine, sizeof racine, "%s %s %.40s", dev, type, opts);
		}
	}
	kmsg("orion-garde: disk: dirty %s, writeback %s, root %s", dirty, wb, racine);
}

// sync dans un fil, 5 s au plus.
static int sync_fini = 0;
static void *fil_sync(void *arg)
{
	(void)arg;
	sync();
	__atomic_store_n(&sync_fini, 1, __ATOMIC_SEQ_CST);
	return NULL;
}
static void sync_borne(void)
{
	pthread_t t;
	if (pthread_create(&t, NULL, fil_sync, NULL) != 0)
		return;
	pthread_detach(t);
	const double t0 = depuis_allumage();
	// 50 x 100 ms = 5 s.
	for (int i = 0; i < 50 && !__atomic_load_n(&sync_fini, __ATOMIC_SEQ_CST); ++i)
		usleep(100000);
	if (__atomic_load_n(&sync_fini, __ATOMIC_SEQ_CST))
		kmsg("orion-garde: pending writes flushed in %.1f s", depuis_allumage() - t0);
	else
		kmsg("orion-garde: pending writes still not flushed after 5 s (disk writes stuck)");
}

int main(int argc, char **argv)
{
	int delai = DELAI_S;
	for (int i = 1; i < argc; ++i) {
		if (!strcmp(argv[i], "--essai"))
			essai = 1;
		else if (!strncmp(argv[i], "--delai=", 8))
			delai = atoi(argv[i] + 8);
	}
	if (mlockall(MCL_CURRENT | MCL_FUTURE) != 0)
		kmsg("orion-garde: mlockall failed, the guard may stall with the disk");
	(void)compte(-1);
	const int relances = compte_lu < 0 ? 0 : compte_lu;
	kmsg("orion-garde: watching start-up (%d s limit, %d restarts in a row so far)%s", delai, relances,
	     essai ? " [test mode]" : "");

	// La limite compte depuis l'allumage. En essai, ou lancé tard (le
	// garde relancé à la main), depuis maintenant.
	const double debut = depuis_allumage();
	const double limite = (essai || debut >= delai) ? debut + delai : delai;
	while (depuis_allumage() < limite) {
		if (pret()) {
			kmsg("orion-garde: start-up complete after %.1f s", depuis_allumage());
			if (relances)
				(void)compte(0);
			return 0;
		}
		sleep(1);
	}

	char bloques[600];
	ecran_lance(bloques, sizeof bloques);
	struct stat st;
	kmsg("orion-garde: start-up not complete after %d s: server %s, screen app %s", delai,
	     stat(PONT, &st) == 0 ? "ready" : "not ready", ecran_lance(NULL, 0) ? "running" : "not running");
	kmsg("orion-garde: waiting on disk (D state): %s", bloques[0] ? bloques : "none");
	kmsg_disque();
	kmsg_programmes();
	kmsg_systemd();
	if (relances >= MAX_RELANCES) {
		kmsg("orion-garde: %d restarts in a row already, not restarting again", relances);
		return 1;
	}
	if (!compte(relances + 1))
		kmsg("orion-garde: restart count not saved within 3 s");
	sync_borne();
	ecran_lance(bloques, sizeof bloques);
	if (bloques[0])
		kmsg("orion-garde: waiting on disk after the flush: %s", bloques);
	if (essai) {
		kmsg("orion-garde: [test mode] would restart now");
		return 2;
	}
	kmsg("orion-garde: restarting the box");
	sleep(1);
	reboot(RB_AUTOBOOT);
	return 3;
}
