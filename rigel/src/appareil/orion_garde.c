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
static int panique = 0; // --panique : avec --essai, va quand même jusqu'à la relance par panique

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

static void kmsg_systemd_court(void);

// Une commande dans un enfant, « secondes » au plus : si systemd lui même ne
// répond plus, on le dit au lieu d'attendre. Rend le code de sortie, ou -1
// si elle n'a pas fini à temps. La sortie (taille - 1 octets au plus) va
// dans « sortie ».
static int executer(char *const argv[], int secondes, char *sortie, size_t taille)
{
	sortie[0] = 0;
	int p[2];
	if (pipe(p) != 0)
		return -1;
	pid_t pid = fork();
	if (pid < 0) {
		close(p[0]);
		close(p[1]);
		return -1;
	}
	if (pid == 0) {
		dup2(p[1], 1);
		dup2(p[1], 2);
		close(p[0]);
		alarm((unsigned)secondes);
		execv(argv[0], argv);
		_exit(127);
	}
	close(p[1]);
	fcntl(p[0], F_SETFL, O_NONBLOCK);
	size_t n = 0;
	int fini = 0;
	// Pas de 100 ms, une seconde de plus que l'alarme de l'enfant.
	for (int i = 0; i < (secondes + 1) * 10 && !fini; ++i) {
		ssize_t r = read(p[0], sortie + n, taille - 1 - n);
		if (r > 0) {
			n += (size_t)r;
			if (n >= taille - 1)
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
		waitpid(pid, &st, 0);
		return -1;
	}
	return WIFEXITED(st) ? WEXITSTATUS(st) : -1;
}

// 8 Ko lus par commande : une ligne de journal fait 80 à 150 octets.
static void kmsg_commande(const char *titre, char *const argv[])
{
	static char sortie[8192];
	if (executer(argv, 5, sortie, sizeof sortie) < 0 && sortie[0] == 0) {
		kmsg("orion-garde: %s: no answer within 5 s", titre);
		return;
	}
	for (char *c = sortie; *c; ++c)
		if (*c == '\n')
			*c = ';';
	kmsg_liste(titre, sortie);
}

// 27/12 : à 120 s, systemd n'avait aucune tâche et n'avait lancé ni l'heure,
// ni le réseau, ni le serveur, ni l'écran. À mi-chemin (60 s, 3,5 fois un
// démarrage normal de 17 s), si systemd n'a plus rien à faire alors que la
// cible multi-user n'est pas atteinte, on lui redemande de l'atteindre : si
// cela suffit, le boîtier démarre sans redémarrer, et sa réponse dit
// pourquoi il s'était arrêté s'il refuse.
#define RELANCE_CIBLE_S 60
static void relancer_cible(void)
{
	static char sortie[4096];
	char *const actif[] = { "/bin/systemctl", "is-active", "multi-user.target", NULL };
	executer(actif, 5, sortie, sizeof sortie);
	if (!strncmp(sortie, "active", 6))
		return;
	char etat_cible[64];
	snprintf(etat_cible, sizeof etat_cible, "%.*s", (int)strcspn(sortie, "\n"), sortie);
	char *const taches[] = { "/bin/systemctl", "list-jobs", "--no-pager", "--no-legend", NULL };
	int r = executer(taches, 5, sortie, sizeof sortie);
	if (r < 0 || sortie[0]) {
		kmsg("orion-garde: %d s: multi-user.target %s, systemd still has jobs, left alone", RELANCE_CIBLE_S,
		     etat_cible);
		return;
	}
	kmsg("orion-garde: %d s: multi-user.target %s and systemd has no jobs, asking systemd to start it",
	     RELANCE_CIBLE_S, etat_cible);
	kmsg_systemd_court();
	char *const demarrer[] = { "/bin/systemctl", "start", "--no-block", "multi-user.target", NULL };
	r = executer(demarrer, 10, sortie, sizeof sortie);
	for (char *c = sortie; *c; ++c)
		if (*c == '\n')
			*c = ';';
	kmsg("orion-garde: systemctl start multi-user.target: exit %d %s", r, sortie);
}

// Commande « magique » du noyau (/proc/sys/kernel/sysrq vaut 1 sur le Go+).
static void ecrire_sysrq(char c)
{
	int fd = open("/proc/sysrq-trigger", O_WRONLY | O_CLOEXEC);
	if (fd < 0)
		return;
	if (write(fd, &c, 1) < 0) {
	}
	close(fd);
}

// 27/12 : le journal d'un démarrage bloqué reste en mémoire (/run), car le
// service qui le copie sur le disque n'est jamais lancé. On le copie avant de
// relancer : 3 démarrages bloqués gardés au plus (le journal en mémoire fait
// au plus 10 % de /run, soit environ 17 Mo).
#define DOSSIER_BLOQUES "/var/lib/rigel/orion/bloques"
static void garder_journal(void)
{
	static char sortie[2048];
	mkdir(DOSSIER_BLOQUES, 0755);
	char *const vieux[] = { "/bin/sh", "-c",
				"cd " DOSSIER_BLOQUES " && ls -1t | tail -n +3 | while read d; do rm -rf -- \"$d\"; done",
				NULL };
	executer(vieux, 10, sortie, sizeof sortie);
	char dest[256];
	snprintf(dest, sizeof dest, DOSSIER_BLOQUES "/%ld", (long)time(NULL));
	// Sans « -a » : les droits étendus du journal ne passent pas sur la carte
	// (« Operation not supported », essai du 27/12) et cp sortait en erreur.
	char *const copier[] = { "/bin/cp", "-R", "--preserve=timestamps", "/run/log/journal", dest, NULL };
	// 20 s : copier 17 Mo sur la carte prend moins de 2 s quand elle va bien.
	int r = executer(copier, 20, sortie, sizeof sortie);
	if (r == 0)
		kmsg("orion-garde: journal of this start saved to %s", dest);
	else
		kmsg("orion-garde: journal not saved (exit %d): %.300s", r, sortie);
	// 27/12 : le tout début du démarrage (avant journald, vers 3,7 s) n'est
	// gardé nulle part, systemd limite lui même ce qu'il écrit dans le noyau
	// (« Too many messages being logged to kmsg »). L'état complet de systemd
	// à cet instant le remplace : chaque unité, son état, ses tâches.
	mkdir(dest, 0755);
	char cmd[1400];
	snprintf(cmd, sizeof cmd,
		 "systemd-analyze dump > %s/systemd-dump.txt 2>&1; "
		 "systemctl list-units --all --no-pager > %s/units.txt 2>&1; "
		 "systemctl list-jobs --no-pager > %s/jobs.txt 2>&1; "
		 "systemctl list-dependencies --all --no-pager multi-user.target > %s/multi-user-deps.txt 2>&1",
		 dest, dest, dest, dest);
	char *const etat[] = { "/bin/sh", "-c", cmd, NULL };
	// 20 s : le vidage fait environ 1 Mo, écrit en moins de 2 s.
	r = executer(etat, 20, sortie, sizeof sortie);
	kmsg("orion-garde: systemd state saved next to it (exit %d)", r);
}

// 27/12 : à 120 s, systemd n'avait aucune tâche et seuls journald, udevd,
// resolved et ce gardien tournaient (rien sur le disque). Il manquait ce que
// systemd en disait : son état, les unités en échec ou en cours, et ses
// derniers messages, qui sont dans le journal en mémoire (/run) puisque le
// vidage vers le disque n'a jamais lieu sur un démarrage bloqué.
// Version courte, à mi-chemin : l'état et les derniers messages de systemd.
static void kmsg_systemd_court(void)
{
	char *const etat[] = { "/bin/systemctl", "is-system-running", NULL };
	kmsg_commande("systemd state", etat);
	char *const journal[] = { "/bin/journalctl", "-b", "--no-pager", "-o", "short-monotonic", "-q", "-n", "40", "-t",
				  "systemd", NULL };
	kmsg_commande("systemd log", journal);
}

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
	char *const journal[] = { "/bin/journalctl", "-b", "--no-pager", "-o", "short-monotonic", "-q", "-n", "40", "-t",
				  "systemd", NULL };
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

// Température de la puce (27/12 : Emm se demande si le blocage n'arrive
// qu'à froid ; mesurée à chaque démarrage, elle permet de le vérifier).
static const char *temperature(void)
{
	static char t[24];
	char b[32];
	if (lire_petit("/sys/class/thermal/thermal_zone0/temp", b, sizeof b) == 0)
		return "temperature unknown";
	snprintf(t, sizeof t, "chip %.1f C", atoi(b) / 1000.0);
	return t;
}

int main(int argc, char **argv)
{
	int delai = DELAI_S;
	for (int i = 1; i < argc; ++i) {
		if (!strcmp(argv[i], "--essai"))
			essai = 1;
		else if (!strcmp(argv[i], "--panique"))
			panique = 1;
		else if (!strncmp(argv[i], "--delai=", 8))
			delai = atoi(argv[i] + 8);
	}
	if (mlockall(MCL_CURRENT | MCL_FUTURE) != 0)
		kmsg("orion-garde: mlockall failed, the guard may stall with the disk");
	(void)compte(-1);
	const int relances = compte_lu < 0 ? 0 : compte_lu;
	kmsg("orion-garde: watching start-up (%d s limit, %d restarts in a row so far, %s)%s", delai, relances, temperature(),
	     essai ? " [test mode]" : "");

	// La limite compte depuis l'allumage. En essai, ou lancé tard (le
	// garde relancé à la main), depuis maintenant.
	const double debut = depuis_allumage();
	const double limite = (essai || debut >= delai) ? debut + delai : delai;
	int cible_relancee = 0;
	while (depuis_allumage() < limite) {
		if (pret()) {
			kmsg("orion-garde: start-up complete after %.1f s (%s)", depuis_allumage(), temperature());
			if (relances)
				(void)compte(0);
			// systemd note tout au démarrage (orion-journal.conf, niveau
			// debug) ; une fois démarré, le niveau normal suffit.
			if (!essai) {
				static char sortie[512];
				char *const niveau[] = { "/bin/systemctl", "log-level", "info", NULL };
				executer(niveau, 5, sortie, sizeof sortie);
				char *const cible[] = { "/bin/systemctl", "log-target", "journal-or-kmsg", NULL };
				executer(cible, 5, sortie, sizeof sortie);
			}
			return 0;
		}
		if (!cible_relancee && depuis_allumage() >= limite - delai + RELANCE_CIBLE_S * delai / DELAI_S) {
			cible_relancee = 1;
			relancer_cible();
		}
		sleep(1);
	}

	char bloques[600];
	ecran_lance(bloques, sizeof bloques);
	struct stat st;
	kmsg("orion-garde: start-up not complete after %d s: server %s, screen app %s (%s)", delai,
	     stat(PONT, &st) == 0 ? "ready" : "not ready", ecran_lance(NULL, 0) ? "running" : "not running", temperature());
	kmsg("orion-garde: waiting on disk (D state): %s", bloques[0] ? bloques : "none");
	// Essai du 27/12 : au niveau debug, chaque appel de systemctl ci-dessous
	// fait écrire à systemd des dizaines de lignes D-Bus, qui chassaient du
	// tampon du noyau (64 Ko) tout ce qui précédait. On repasse au niveau
	// « notice » d'abord : la fin du démarrage reste dans le tampon.
	{
		static char sortie[512];
		char *const niveau[] = { "/bin/systemctl", "log-level", "notice", NULL };
		executer(niveau, 5, sortie, sizeof sortie);
	}
	kmsg_disque();
	kmsg_programmes();
	kmsg_systemd();
	garder_journal();
	// Tâches bloquées (« w ») : leur pile part dans le tampon du noyau, que
	// la panique ci-dessous garde en entier.
	ecrire_sysrq('w');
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
	if (essai && !panique) {
		// L'essai a baissé le niveau de systemd à « notice » : on remet le
		// niveau normal d'un boîtier démarré.
		static char sortie_n[512];
		char *const niveau[] = { "/bin/systemctl", "log-level", "info", NULL };
		executer(niveau, 5, sortie_n, sizeof sortie_n);
		kmsg("orion-garde: [test mode] would restart now");
		return 2;
	}
	// 27/12 : un redémarrage normal ne garde que les lignes d'erreur de la
	// console (256 Ko). Une panique fait copier par le noyau tout son tampon
	// (64 Ko, tous niveaux : messages du noyau, tâches bloquées, lignes de ce
	// gardien) dans la mémoire de plantage (dmesg-ramoops), puis redémarre au
	// bout de 5 s (CONFIG_PANIC_TIMEOUT=5). Les décisions de systemd, elles,
	// sont dans le journal copié plus haut.
	kmsg("orion-garde: restarting the box (kernel panic on purpose: the whole kernel log is kept)");
	sleep(1);
	ecrire_sysrq('c');
	// Si la panique n'a pas eu lieu (sysrq coupé), redémarrage normal après
	// 15 s, trois fois le délai de redémarrage de la panique.
	sleep(15);
	kmsg("orion-garde: no panic, restarting normally");
	reboot(RB_AUTOBOOT);
	return 3;
}
