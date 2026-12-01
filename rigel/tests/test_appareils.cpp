// Liste des appareils associés lue par l'écran (materiel.cpp), et demande
// d'oubli. Format écrit par le serveur : service/rigel/registre.go.
#include "../src/appareil/materiel.hpp"

#include <cstdio>
#include <cstdlib>
#include <string>
#include <sys/stat.h>
#include <unistd.h>

static int g_echecs = 0;
static void verifier(bool ok, const char *quoi)
{
	std::printf("%s %s\n", ok ? "ok  " : "ÉCHEC", quoi);
	if (!ok)
		g_echecs++;
}

int main()
{
	char modele[] = "/tmp/appareilsXXXXXX";
	const std::string dossier = mkdtemp(modele);
	const std::string chemin = dossier + "/appareils";
	const long long maintenant = 1796054400;
	std::vector<Appareil> l;
	verifier(!materiel::appareils_fichier(chemin.c_str(), maintenant, l) && l.empty(), "fichier absent : aucun appareil");

	FILE *f = std::fopen(chemin.c_str(), "w");
	std::fprintf(f, "a1b2c3d4e5f60718\tiphone\t1796000000\t%lld\tiPhone d’Emm\n", maintenant - 3 * 3600);
	std::fprintf(f, "0011223344556677\tmac\t1796000000\t%lld\tMacBook Pro\n", maintenant - 30);
	std::fprintf(f, "ligne abîmée sans tabulation\n");
	std::fprintf(f, "8899aabbccddeeff\tipad\t1796000000\t%lld\tiPad\n", maintenant - 151);
	std::fclose(f);
	verifier(materiel::appareils_fichier(chemin.c_str(), maintenant, l), "fichier lu");
	verifier(l.size() == 3, "3 appareils, la ligne abîmée ignorée");
	verifier(l.size() == 3 && l[0].nom == "MacBook Pro" && l[0].en_ligne && l[0].type == "mac", "le plus récent d'abord, en ligne (30 s)");
	verifier(l.size() == 3 && l[1].nom == "iPad" && !l[1].en_ligne, "151 s sans signal : hors ligne");
	verifier(l.size() == 3 && l[2].nom == "iPhone d’Emm" && l[2].associe == 1796000000, "nom UTF-8 et date d'association");

	const std::string oublis = dossier + "/oublier";
	verifier(materiel::appareil_oublier(oublis.c_str(), "a1b2c3d4e5f60718"), "oubli demandé");
	verifier(access((oublis + "/a1b2c3d4e5f60718").c_str(), F_OK) == 0, "fichier de demande créé");
	verifier(!materiel::appareil_oublier(oublis.c_str(), "../../etc/passwd"), "id malformé refusé");
	verifier(!materiel::appareil_oublier(oublis.c_str(), "A1B2C3D4E5F60718"), "majuscules refusées (le serveur écrit en minuscules)");

	// Modèle : préfixe de l'efuse (format de server/config/hardware.go), sinon mémoire.
	verifier(materiel::modele_depuis("NanoKVM-Go-Plus[A]NibLA01B5", 0) == "NanoKVM Go+", "efuse Go+");
	verifier(materiel::modele_depuis("NanoKVM-Go[A]NibLA01B5", 999999) == "NanoKVM Go", "efuse Go, la mémoire ne compte pas");
	verifier(materiel::modele_depuis("[A]NibLA01B5", 480000) == "NanoKVM Go+", "sans préfixe, 480 Mo : Go+");
	verifier(materiel::modele_depuis("", 240000) == "NanoKVM Go", "sans efuse, 240 Mo : Go");
	verifier(materiel::modele_depuis("", 0).empty(), "rien de lisible : inconnu");
	verifier(materiel::version_image("NanoKVM-Go-v1.0.10\n") == "v1.0.10", "version de l'image");
	verifier(materiel::version_image("").empty(), "/boot/ver absent");

	if (std::system(("rm -rf " + dossier).c_str()) != 0)
		std::printf("dossier temporaire non effacé : %s\n", dossier.c_str());
	std::printf("%s\n", g_echecs ? "ÉCHECS" : "tout est bon");
	return g_echecs ? 1 : 0;
}
