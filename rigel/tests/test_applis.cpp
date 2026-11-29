// Test de la liste des applications (applis.cpp) : catalogue réel de Sipeed et
// cas limites. Usage : bash tests/test_applis.sh <dossier NanoKVM-Go-Apps>
#include "../src/applis.hpp"
#include <cstdio>
#include <cstdlib>
#include <fstream>
#include <string>
#include <sys/stat.h>

static int echecs = 0;
static void verifier(bool ok, const char *quoi)
{
	std::printf("%s %s\n", ok ? "ok   " : "ÉCHEC", quoi);
	if (!ok)
		++echecs;
}

static void ecrire(const std::string &chemin, const std::string &texte)
{
	std::ofstream(chemin) << texte;
}

int main(int argc, char **argv)
{
	// 1. Le vrai catalogue de Sipeed : 7 applications, « _utils » ignoré.
	if (argc > 1 && argv[1][0] != 0) {
		const auto a = applis_lister(argv[1]);
		std::string noms;
		for (const auto &x : a)
			noms += x.nom + "|";
		std::printf("      catalogue de Sipeed : %s\n", noms.c_str());
		verifier(a.size() == 7, "catalogue de Sipeed : 7 applications, _utils ignoré");
		verifier(!a.empty() && a.front().nom == "Bad Apple", "trié par nom (Bad Apple en premier)");
	}
	// 2. Cas limites dans un dossier temporaire.
	char modele[] = "/tmp/applisXXXXXX";
	const std::string r = mkdtemp(modele);
	auto appli = [&](const std::string &d, const std::string &json, bool main_py = true) {
		mkdir((r + "/" + d).c_str(), 0755);
		ecrire(r + "/" + d + "/app.json", json);
		if (main_py)
			ecrire(r + "/" + d + "/main.py", "print(1)\n");
	};
	appli("bonne-appli", R"({"app_id":"dev.rigel.bonne_appli","rigel":{"name":"piège"},"name":"  Été à \"Lisbonne\" 🍊 ","env":{}})");
	appli("sans-main", R"({"app_id":"dev.rigel.sans_main","name":"X"})", false);
	appli("mauvais-id", R"({"app_id":"dev.rigel.autre","name":"X"})");
	appli("nom-vide", R"({"app_id":"dev.rigel.nom_vide","name":"   "})");
	appli("_cachee", R"({"app_id":"dev.rigel._cachee","name":"X"})");
	appli("Majuscule", R"({"app_id":"dev.rigel.majuscule","name":"X"})");
	appli("casse", R"({"app_id":"dev.rigel.casse","name":)");
	appli("deux-points", R"({"app_id":"rigel.deux_points","name":"X"})");
	const auto a = applis_lister(r);
	verifier(a.size() == 1, "seule l'application valable est gardée (7 refus attendus)");
	verifier(!a.empty() && a[0].nom == "Été à \"Lisbonne\" 🍊", "nom de premier niveau, rogné, échappements et emoji décodés");
	verifier(!a.empty() && a[0].script == r + "/bonne-appli/main.py", "chemin de main.py");
	verifier(applis_lister("/dossier/absent").empty(), "dossier absent : liste vide, pas de plantage");
	verifier(json_texte_racine(R"({"env":{"name":"non"},"name":"oui"})", "name") == "oui", "clé imbriquée ignorée");
	// 3. Variables d'environnement, comme Voice Bridge (clé secrète requise).
	{
		std::vector<std::pair<std::string, std::string>> env;
		std::string err;
		const bool ok = applis_env(R"({"env":{"CLE":{"required":true,"secret":true,"value":"abc"},"REGION":{"required":true,"default":"cn-beijing"},"VIDE":{}}})", env, err);
		verifier(ok && env.size() == 2 && env[0].second == "abc" && env[1].second == "cn-beijing", "env : value, sinon default, vide ignoré");
		const bool refuse = !applis_env(R"({"env":{"CLE":{"required":true}}})", env, err);
		verifier(refuse && err.find("CLE") != std::string::npos, "env : requise sans valeur, lancement refusé avec la raison");
		verifier(!applis_env(R"({"env":{"1X":{}}})", env, err), "env : nom de variable invalide refusé");
		verifier(applis_env(R"({"name":"x"})", env, err) && env.empty(), "sans env : rien à régler");
	}
	if (std::system(("rm -rf " + r).c_str()) != 0)
		std::printf("      (dossier temporaire non supprimé : %s)\n", r.c_str());
	std::printf("%s\n", echecs ? "des échecs" : "tout est bon");
	return echecs ? 1 : 0;
}
