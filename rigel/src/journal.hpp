// journal.hpp
// Journal de Rigel : une ligne JSON par événement, un fichier par jour
// (AAAA-MM-JJ.jsonl, date locale du boîtier) dans un dossier, lu par le
// serveur du boîtier pour l'interface web et l'app iOS. Aujourd'hui et les
// 5 jours d'avant sont gardés (demande d'Emm le 29/11), soit 6 fichiers ;
// chaque fichier est plafonné à 2 Mo pour ménager la mémoire flash.
#pragma once

#include <cstddef>

enum class Niveau { DEBUG, INFO, AVERT, ERREUR };

// Ouvre le journal dans `dossier` (créé au besoin) et efface les jours trop
// anciens. Sans appel, ou avec nullptr, le journal ne fait rien (rendus).
void journal_ouvrir(const char *dossier);
// Écrit un événement. `source` : « ecran », « toucher », « reglages »,
// « materiel »… Le message suit printf.
void journal(Niveau n, const char *source, const char *format, ...) __attribute__((format(printf, 3, 4)));

// Pour les tests : jours gardés et plafond d'un fichier.
constexpr int JOURNAL_JOURS = 6;
constexpr long JOURNAL_PLAFOND = 2L * 1024 * 1024;
// Échappe `s` pour une chaîne JSON dans `out` (taille n). Rend la longueur.
std::size_t journal_echapper(const char *s, char *out, std::size_t n);
