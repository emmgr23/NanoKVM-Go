#pragma once
// Applications installées sur le boîtier, au format de Sipeed : un dossier par
// application dans /kvmcomm/apps, avec app.json (nom affiché) et main.py
// (lancé en plein écran). Rigel les liste et les lance comme l'interface de
// Sipeed (kvm_ui/components/lvgl_main/src/app_catalog.cpp et
// lvgl_app_session.cpp), pour ne pas perdre ce que le firmware officiel sait
// faire (17_APPLICATIONS.md, A0).
#include <string>
#include <utility>
#include <vector>

struct Appli {
	std::string dossier; // nom du dossier, par exemple « pomodoro-timer »
	std::string nom;     // champ « name » d'app.json, rogné
	std::string script;  // chemin complet de main.py
};

// Dossier des applications sur le boîtier (defaultAppsRoot du serveur de Sipeed).
constexpr const char *RACINE_APPLIS = "/kvmcomm/apps";

// Applications valables sous racine, triées par nom. Mêmes règles que Sipeed :
// dossier en minuscules, chiffres et tirets, ne commençant pas par « _ »
// (« _utils » est une bibliothèque), avec app.json et main.py ; app_id terminé
// par le nom du dossier et nom non vide, comme parse_app_manifest de Sipeed.
std::vector<Appli> applis_lister(const std::string &racine);

// Valeur texte d'une clé de premier niveau d'un objet JSON (« name »), ou
// chaîne vide si absente ou pas une chaîne. Les clés imbriquées (env, rigel)
// sont ignorées : seul le premier niveau compte.
std::string json_texte_racine(const std::string &json, const std::string &cle);

// Entrées d'un objet JSON : clé et texte brut de la valeur.
std::vector<std::pair<std::string, std::string>> json_entrees(const std::string &objet);

// Variables d'environnement d'app.json (« env »), mêmes règles que
// parse_app_environment de Sipeed : « value », sinon « default » ; une variable
// « required » sans valeur empêche le lancement (faux, avec la raison).
bool applis_env(const std::string &json, std::vector<std::pair<std::string, std::string>> &env, std::string &erreur);
