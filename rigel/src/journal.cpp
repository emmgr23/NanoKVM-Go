// journal.cpp
#include "journal.hpp"

#include <dirent.h>
#include <sys/stat.h>
#include <sys/time.h>

#include <algorithm>
#include <cstdarg>
#include <cstdio>
#include <cstring>
#include <ctime>
#include <string>
#include <vector>

namespace {
std::string g_dossier;
std::FILE *g_f = nullptr;
char g_jour[16] = ""; // jour du fichier ouvert, AAAA-MM-JJ
long g_taille = 0;
bool g_plein = false;

const char *nom_niveau(Niveau n)
{
	switch (n) {
	case Niveau::DEBUG: return "debug";
	case Niveau::INFO: return "info";
	case Niveau::AVERT: return "warn";
	case Niveau::ERREUR: return "error";
	}
	return "info";
}

// Garde les JOURNAL_JOURS fichiers les plus récents (les noms AAAA-MM-JJ
// se trient comme les dates).
void purger()
{
	DIR *d = opendir(g_dossier.c_str());
	if (!d)
		return;
	std::vector<std::string> jours;
	while (dirent *e = readdir(d)) {
		const size_t l = std::strlen(e->d_name);
		if (l == 16 && std::strcmp(e->d_name + 10, ".jsonl") == 0)
			jours.emplace_back(e->d_name);
	}
	closedir(d);
	std::sort(jours.begin(), jours.end());
	for (size_t i = 0; i + JOURNAL_JOURS < jours.size(); ++i)
		std::remove((g_dossier + "/" + jours[i]).c_str());
}

// Ouvre le fichier du jour (au premier événement et au passage de minuit).
void fichier_du_jour(const std::tm &m)
{
	char jour[16];
	std::strftime(jour, sizeof jour, "%Y-%m-%d", &m);
	if (g_f && std::strcmp(jour, g_jour) == 0)
		return;
	if (g_f)
		std::fclose(g_f);
	std::strcpy(g_jour, jour);
	const std::string chemin = g_dossier + "/" + jour + ".jsonl";
	g_f = std::fopen(chemin.c_str(), "ae");
	g_taille = 0;
	g_plein = false;
	struct stat st;
	if (stat(chemin.c_str(), &st) == 0)
		g_taille = st.st_size;
	purger();
}
} // namespace

std::size_t journal_echapper(const char *s, char *out, std::size_t n)
{
	std::size_t k = 0;
	auto mettre = [&](char c) {
		if (k + 1 < n)
			out[k++] = c;
	};
	for (; *s; ++s) {
		const unsigned char c = static_cast<unsigned char>(*s);
		if (c == '"' || c == '\\') {
			mettre('\\');
			mettre(static_cast<char>(c));
		} else if (c == '\n') {
			mettre('\\');
			mettre('n');
		} else if (c == '\t') {
			mettre('\\');
			mettre('t');
		} else if (c < 0x20) {
			char u[8];
			std::snprintf(u, sizeof u, "\\u%04x", c);
			for (const char *p = u; *p; ++p)
				mettre(*p);
		} else {
			mettre(static_cast<char>(c));
		}
	}
	if (n)
		out[k] = 0;
	return k;
}

void journal_ouvrir(const char *dossier)
{
	if (g_f) {
		std::fclose(g_f);
		g_f = nullptr;
	}
	g_jour[0] = 0;
	g_dossier = dossier ? dossier : "";
	if (g_dossier.empty())
		return;
	mkdir(g_dossier.c_str(), 0755);
	purger();
}

void journal(Niveau n, const char *source, const char *format, ...)
{
	char msg[512];
	va_list ap;
	va_start(ap, format);
	std::vsnprintf(msg, sizeof msg, format, ap);
	va_end(ap);
	if (g_dossier.empty())
		return; // rendus et tests : aucun journal
	// Aussi sur stderr : visible dans le Terminal pendant un essai.
	std::fprintf(stderr, "rigel [%s] %s: %s\n", nom_niveau(n), source, msg);

	timeval tv;
	gettimeofday(&tv, nullptr);
	// Horloge remise à l'heure après le démarrage (03/12 : lignes datées
	// 12:08 avant la synchronisation, 13:41 après, dans le désordre) : écart
	// entre l'heure murale et l'horloge monotone. S'il change de plus de 60 s,
	// une ligne le signale avant celle-ci.
	timespec mono {};
	clock_gettime(CLOCK_MONOTONIC, &mono);
	static long long ecart_horloge = 0;
	static bool ecart_connu = false;
	const long long ecart = static_cast<long long>(tv.tv_sec) - static_cast<long long>(mono.tv_sec);
	long long saut = 0;
	if (ecart_connu && (ecart - ecart_horloge > 60 || ecart_horloge - ecart > 60))
		saut = ecart - ecart_horloge;
	ecart_horloge = ecart;
	ecart_connu = true;
	std::tm m {};
	localtime_r(&tv.tv_sec, &m);
	fichier_du_jour(m);
	if (!g_f || g_plein)
		return;
	char quand[40], zone[8];
	std::strftime(quand, sizeof quand, "%Y-%m-%dT%H:%M:%S", &m);
	std::strftime(zone, sizeof zone, "%z", &m); // +0800 : on écrit +08:00
	char esc[1100];
	journal_echapper(msg, esc, sizeof esc);
	char ligne[1300];
	int l = std::snprintf(ligne, sizeof ligne,
			      "{\"t\":\"%s.%03ld%.3s:%s\",\"src\":\"%s\",\"lvl\":\"%s\",\"msg\":\"%s\"}\n", quand,
			      static_cast<long>(tv.tv_usec / 1000), zone, zone + 3, source, nom_niveau(n), esc);
	if (l <= 0)
		return;
	l = std::min<int>(l, sizeof ligne - 1);
	if (g_taille + l > JOURNAL_PLAFOND) {
		// Une dernière ligne le dit, puis plus rien jusqu'à minuit.
		std::fprintf(g_f, "{\"t\":\"%s\",\"src\":\"journal\",\"lvl\":\"warn\",\"msg\":\"daily log full (%ld bytes)\"}\n",
			     quand, JOURNAL_PLAFOND);
		std::fflush(g_f);
		g_plein = true;
		return;
	}
	if (saut != 0) {
		char note[220];
		const int ln = std::snprintf(note, sizeof note,
					     "{\"t\":\"%s.%03ld%.3s:%s\",\"src\":\"horloge\",\"lvl\":\"info\",\"msg\":\"clock changed by %+lld s: earlier lines carry the old time\"}\n",
					     quand, static_cast<long>(tv.tv_usec / 1000), zone, zone + 3, saut);
		if (ln > 0) {
			std::fwrite(note, 1, static_cast<size_t>(std::min<int>(ln, sizeof note - 1)), g_f);
			g_taille += ln;
		}
	}
	std::fwrite(ligne, 1, static_cast<size_t>(l), g_f);
	std::fflush(g_f);
	g_taille += l;
}
