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
#include <sys/stat.h>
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
		}
	}
	__atomic_store_n(&fil_fini, 1, __ATOMIC_SEQ_CST);
	return NULL;
}
static void compte(int ecrire)
{
	pthread_t t;
	compte_a_ecrire = ecrire;
	__atomic_store_n(&fil_fini, 0, __ATOMIC_SEQ_CST);
	if (pthread_create(&t, NULL, fil_compte, NULL) != 0)
		return;
	pthread_detach(t);
	for (int i = 0; i < 30 && !__atomic_load_n(&fil_fini, __ATOMIC_SEQ_CST); ++i)
		usleep(100000);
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
	compte(-1);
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
				compte(0);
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
	if (relances >= MAX_RELANCES) {
		kmsg("orion-garde: %d restarts in a row already, not restarting again", relances);
		return 1;
	}
	compte(relances + 1);
	if (essai) {
		kmsg("orion-garde: [test mode] would restart now");
		return 2;
	}
	kmsg("orion-garde: restarting the box");
	sleep(1);
	reboot(RB_AUTOBOOT);
	return 3;
}
