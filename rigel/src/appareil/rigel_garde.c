/* rigel_garde.c
 * Garde-fou de Rigel. Installé à la place de /kvmcomm/ui/kvm_ui ; l'interface
 * de Sipeed est gardée à côté sous le nom kvm_ui.sipeed.
 *
 * Pourquoi un programme et pas un script : kvmcomm.sh vérifie toutes les 2 s
 * que l'interface tourne avec pgrep -f "^/var/lib/nanokvm-runtime/kvmcomm/ui/kvm_ui$" ;
 * la ligne de commande doit être exactement ce chemin. Un script deviendrait
 * « /bin/sh .../kvm_ui » : kvmcomm le croirait mort, le relancerait, et au
 * 3e lancement il s'arrêterait en coupant aussi la capture vidéo (kvm_vin).
 *
 * Fonctionnement :
 *  1. Ce processus garde argv[0] (le chemin attendu) et lance Rigel comme
 *     processus enfant.
 *  2. Si Rigel s'arrête dans la minute qui suit son lancement, ce processus
 *     se remplace par l'interface de Sipeed (execv, même PID, même argv[0]) :
 *     pour kvmcomm, l'interface n'a jamais cessé de tourner. Le repli dure
 *     jusqu'au prochain redémarrage (marqueur dans /run, effacé au démarrage).
 *  3. Après une minute de bon fonctionnement, un arrêt de Rigel le relance,
 *     au plus 3 fois, puis repli sur Sipeed.
 *  4. Le fichier /var/lib/rigel/desactive force l'interface de Sipeed.
 *  5. Le fichier /run/rigel-sipeed (posé par le bouton de Rigel ou par
 *     basculer.sh) fait passer sur Sipeed dès que Rigel s'arrête, sans que le
 *     service soit redémarré : la vidéo ne s'interrompt pas.
 */
#include <errno.h>
#include <fcntl.h>
#include <linux/fb.h>
#include <signal.h>
#include <stdio.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/stat.h>
#include <sys/time.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>

/* Chemins remplaçables à la compilation (-DRIGEL=...) pour le test sur PC. */
#ifndef RIGEL
#define RIGEL "/var/lib/rigel/rigel_ui"
#endif
#ifndef SIPEED
#define SIPEED "/kvmcomm/ui/kvm_ui.sipeed"
#endif
#ifndef DESACTIVE
#define DESACTIVE "/var/lib/rigel/desactive"
#endif
#ifndef REPLI
#define REPLI "/run/rigel-repli"
#endif
/* Bascule demandée par l'utilisateur (Réglages, Plus, Interface Sipeed, ou
 * basculer.sh sipeed) : jusqu'au prochain redémarrage, /run étant vidé au
 * démarrage. Distincte de REPLI, qui note un plantage. */
#ifndef DEMANDE
#define DEMANDE "/run/rigel-sipeed"
#endif
/* Une minute : un plantage au démarrage (police, écran, configuration) se
 * produit dans les premières secondes ; au delà, c'est un incident isolé. */
#ifndef DEMARRAGE_S
#define DEMARRAGE_S 60
#endif
#define RELANCES_MAX 3

/* Chaîne cherchée par les scripts d'installation pour reconnaître le garde
 * (on ne lance jamais kvm_ui pour savoir ce qu'il est). */
__attribute__((used)) const char MARQUEUR[] = "RIGEL_GARDE_MARQUEUR_1";

static volatile pid_t enfant = 0;
static volatile sig_atomic_t arret = 0;

static void sur_signal(int s)
{
	arret = 1;
	if (enfant > 0)
		kill(enfant, s);
}

static int existe(const char *p)
{
	struct stat st;
	return stat(p, &st) == 0;
}

#ifndef JOURNAL
#define JOURNAL "/var/lib/rigel/journal"
#endif

/* Aussi dans le journal du jour de Rigel (une ligne JSON, source « garde ») :
 * le serveur le montre dans l'interface web et l'app iOS. Les messages sont
 * les nôtres, sans guillemet ni barre oblique inverse à échapper. */
static void journal(const char *m)
{
	fprintf(stderr, "rigel_garde: %s\n", m);
	fflush(stderr);
	struct timeval tv;
	gettimeofday(&tv, NULL);
	struct tm t;
	localtime_r(&tv.tv_sec, &t);
	char jour[16], quand[32], zone[8], chemin[256];
	strftime(jour, sizeof jour, "%Y-%m-%d", &t);
	strftime(quand, sizeof quand, "%Y-%m-%dT%H:%M:%S", &t);
	strftime(zone, sizeof zone, "%z", &t);
	mkdir(JOURNAL, 0755);
	snprintf(chemin, sizeof chemin, "%s/%s.jsonl", JOURNAL, jour);
	FILE *f = fopen(chemin, "ae");
	if (!f)
		return;
	fprintf(f, "{\"t\":\"%s.%03ld%.3s:%s\",\"src\":\"garde\",\"lvl\":\"info\",\"msg\":\"%s\"}\n", quand,
		(long)(tv.tv_usec / 1000), zone, zone + 3, m);
	fclose(f);
}

#ifndef ECRAN
#define ECRAN "/dev/fb0"
#endif

/* Met l'écran au noir avant de passer la main à Sipeed. Son interface ne
 * dessine que 270 colonnes sur 284 (14 « mortes » à gauche, pourtant visibles
 * à la mire) : sans cela, la bande gauche garde l'image de Rigel. Taille :
 * smem_len du framebuffer, ou la taille du fichier (test sur PC). */
static void effacer_ecran(void)
{
	int fd = open(ECRAN, O_WRONLY | O_CLOEXEC);
	if (fd < 0)
		return;
	size_t taille = 0;
	struct fb_fix_screeninfo fix;
	struct stat st;
	if (ioctl(fd, FBIOGET_FSCREENINFO, &fix) == 0)
		taille = fix.smem_len;
	else if (fstat(fd, &st) == 0 && S_ISREG(st.st_mode))
		taille = (size_t)st.st_size;
	/* 4 Mo au plus : la dalle du Go+ fait 240 x 284 x 2 = 136 320 octets par page. */
	if (taille > 4u << 20)
		taille = 4u << 20;
	static const char zero[4096];
	while (taille > 0) {
		size_t n = taille < sizeof zero ? taille : sizeof zero;
		ssize_t e = write(fd, zero, n);
		if (e <= 0)
			break;
		taille -= (size_t)e;
	}
	close(fd);
}

static void sipeed(char **argv)
{
	journal("switching to Sipeed's interface");
	effacer_ecran();
	signal(SIGTERM, SIG_DFL);
	signal(SIGINT, SIG_DFL);
	/* argv inchangé : argv[0] reste le chemin que kvmcomm surveille. */
	execv(SIPEED, argv);
	fprintf(stderr, "rigel_garde: execv %s failed: %s\n", SIPEED, strerror(errno));
	_exit(1);
}

int main(int argc, char **argv)
{
	(void)argc;
	(void)MARQUEUR[0];
	if (existe(DESACTIVE)) {
		journal("Rigel disabled (" DESACTIVE ")");
		sipeed(argv);
	}
	if (existe(DEMANDE)) {
		journal("Sipeed's interface requested (" DEMANDE ")");
		sipeed(argv);
	}
	if (existe(REPLI)) {
		journal("fallback already chosen since boot (" REPLI ")");
		sipeed(argv);
	}
	if (access(RIGEL, X_OK) != 0) {
		journal(RIGEL " missing or not executable");
		sipeed(argv);
	}

	signal(SIGTERM, sur_signal);
	signal(SIGINT, sur_signal);
	int relances = 0;
	for (;;) {
		const time_t debut = time(NULL);
		const pid_t p = fork();
		if (p < 0) {
			journal("fork failed");
			sipeed(argv);
		}
		if (p == 0) {
			signal(SIGTERM, SIG_DFL);
			signal(SIGINT, SIG_DFL);
			char *const args[] = { (char *)RIGEL, NULL };
			execv(RIGEL, args);
			_exit(127);
		}
		enfant = p;
		int etat = 0;
		while (waitpid(p, &etat, 0) < 0 && errno == EINTR)
			;
		enfant = 0;
		/* Un signal reçu par le garde vient toujours de l'arrêt du service
		 * (kvmcomm, systemd) : on s'arrête, même si une bascule est notée.
		 * basculer.sh n'arrête que rigel_ui, jamais le garde. */
		if (arret)
			return 0;
		if (existe(DEMANDE) || existe(DESACTIVE)) {
			journal("Rigel stopped to switch to Sipeed's interface");
			sipeed(argv);
		}
		const long duree = (long)(time(NULL) - debut);
		char m[128];
		if (WIFSIGNALED(etat))
			snprintf(m, sizeof m, "Rigel killed by signal %d after %ld s", WTERMSIG(etat), duree);
		else
			snprintf(m, sizeof m, "Rigel exited with code %d after %ld s", WEXITSTATUS(etat), duree);
		journal(m);
		if (duree < DEMARRAGE_S || ++relances >= RELANCES_MAX) {
			FILE *f = fopen(REPLI, "w");
			if (f) {
				fprintf(f, "%s\n", m);
				fclose(f);
			}
			sipeed(argv);
		}
	}
}
