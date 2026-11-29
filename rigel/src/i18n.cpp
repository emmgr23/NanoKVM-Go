// i18n.cpp
// Table des textes, générée depuis i18n/strings.json par tools/i18n_gen.py.
// L'heure et la date viennent de l'horloge du boîtier (ou d'un instant figé
// pour les rendus).
#include "i18n.hpp"

#include <cstdio>
#include <cstring>
#include <ctime>

namespace {

struct Texte {
	const char *t[NB_LANGUES];
};

// L'ordre des lignes suit exactement l'énumération T (vérifié par le générateur).
const Texte TABLE[static_cast<int>(T::NB_TEXTES)] = {
#include "i18n_table.inc"
};

Langue g_langue = Langue::FR;

} // namespace

void langue_choisir(Langue l) { g_langue = l; }
Langue langue_actuelle() { return g_langue; }

const char *tr(T cle)
{
	return TABLE[static_cast<int>(cle)].t[static_cast<int>(g_langue)];
}

const char *nom_langue(Langue l)
{
	return TABLE[static_cast<int>(T::NOM_DE_LA_LANGUE)].t[static_cast<int>(l)];
}

// ---- Heure et date ----
namespace {
time_t g_fixe = 0; // 0 = horloge réelle ; sinon instant figé (rendus, tests)

std::tm maintenant()
{
	const time_t t = g_fixe ? g_fixe : std::time(nullptr);
	std::tm m {};
	// localtime_r ne relit pas le fuseau ; tzset le relit (glibc vérifie si
	// /etc/localtime a changé). Sans lui, un fuseau choisi dans l'interface
	// web de Sipeed (Settings, Device) ne s'appliquerait qu'au redémarrage de
	// Rigel ; le boîtier sort d'usine en Asia/Shanghai (CST, UTC+8).
	if (!g_fixe)
		tzset();
	localtime_r(&t, &m);
	return m;
}

// n-ième élément d'une liste « a|b|c » (JOURS, MOIS), copié dans `sortie`.
void element(const char *liste, int n, char *sortie, size_t taille)
{
	const char *debut = liste;
	for (int i = 0; i < n && debut; ++i) {
		debut = std::strchr(debut, '|');
		if (debut)
			++debut;
	}
	if (!debut) {
		sortie[0] = '\0';
		return;
	}
	const char *fin = std::strchr(debut, '|');
	const size_t n_oct = fin ? static_cast<size_t>(fin - debut) : std::strlen(debut);
	const size_t k = n_oct < taille - 1 ? n_oct : taille - 1;
	std::memcpy(sortie, debut, k);
	sortie[k] = '\0';
}
} // namespace

void horloge_fixer(time_t instant) { g_fixe = instant; }

const char *heure_texte()
{
	// 24 heures dans toutes les langues : un boîtier technique, pas un réveil.
	static char b[8];
	const std::tm m = maintenant();
	std::snprintf(b, sizeof b, "%02d:%02d", m.tm_hour, m.tm_min);
	return b;
}

const char *date_texte()
{
	// 96 octets : le plus long jour plus le plus long mois en cyrillique
	// (« понедельник » 22 octets, « сентября » 16) avec leur motif.
	static char b[96];
	const std::tm m = maintenant();
	char jour[48], mois[48], num[4];
	element(tr(T::JOURS), m.tm_wday, jour, sizeof jour);
	element(tr(T::MOIS), m.tm_mon, mois, sizeof mois);
	std::snprintf(num, sizeof num, "%d", m.tm_mday);
	size_t o = 0;
	for (const char *p = tr(T::FORMAT_DATE); *p && o < sizeof b - 1; ++p) {
		const char *ajout = nullptr;
		if (p[0] == '%' && p[1] == 'W')
			ajout = jour;
		else if (p[0] == '%' && p[1] == 'M')
			ajout = mois;
		else if (p[0] == '%' && p[1] == 'D')
			ajout = num;
		if (ajout) {
			for (; *ajout && o < sizeof b - 1; ++ajout)
				b[o++] = *ajout;
			++p;
		} else {
			b[o++] = *p;
		}
	}
	b[o] = '\0';
	return b;
}
