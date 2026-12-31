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
	verifier(materiel::modele_depuis("", 349436) == "NanoKVM Go+", "sans efuse, MemTotal du Go+ d'Emm (01/12) : Go+");
	verifier(materiel::modele_depuis("", 0).empty(), "rien de lisible : inconnu");
	verifier(materiel::version_image("NanoKVM-Go-v1.0.10\n") == "v1.0.10", "version de l'image");
	verifier(materiel::version_image("").empty(), "/boot/ver absent");

	// Mises à jour : fichier écrit par service/rigel/maj.go.
	const std::string fmaj = dossier + "/maj";
	std::string cour, dispo;
	long long taille = 0;
	bool hl = false;
	verifier(!materiel::maj_fichier(fmaj.c_str(), cour, dispo, taille, hl), "fichier de mise à jour absent");
	f = std::fopen(fmaj.c_str(), "w");
	std::fprintf(f, "0.3.0\t0.3.1\t52428800\n");
	std::fclose(f);
	verifier(materiel::maj_fichier(fmaj.c_str(), cour, dispo, taille, hl) && cour == "0.3.0" && dispo == "0.3.1" &&
			 taille == 52428800 && !hl,
		 "mise à jour disponible lue");
	f = std::fopen(fmaj.c_str(), "w");
	std::fprintf(f, "0.3.0\t\t0\n");
	std::fclose(f);
	verifier(materiel::maj_fichier(fmaj.c_str(), cour, dispo, taille, hl) && dispo.empty() && hl,
		 "vérification impossible : hors ligne");
	f = std::fopen(fmaj.c_str(), "w");
	std::fprintf(f, "0.3.0\t\t-1\n");
	std::fclose(f);
	verifier(materiel::maj_fichier(fmaj.c_str(), cour, dispo, taille, hl) && dispo.empty() && !hl && taille < 0,
		 "automatic checks off: not offline");
	const std::string fetat = dossier + "/etat";
	MajRaison raison = MajRaison::SIGNATURE;
	verifier(materiel::maj_etat_fichier(fetat.c_str(), raison) == MajEtat::AUCUN && raison == MajRaison::AUTRE,
		 "pas d'installation");
	verifier(materiel::maj_demander(fetat.c_str()), "fichier de demande créé");
	f = std::fopen(fetat.c_str(), "w");
	std::fprintf(f, "installing\n");
	std::fclose(f);
	verifier(materiel::maj_etat_fichier(fetat.c_str(), raison) == MajEtat::EN_COURS, "installation en cours");
	const struct {
		const char *contenu;
		MajRaison raison;
	} echecs[] = {
		{ "error\n", MajRaison::AUTRE },
		{ "error signature_invalid\n", MajRaison::SIGNATURE },
		{ "error no_space\n", MajRaison::ESPACE },
		{ "error invalid_archive\n", MajRaison::PAQUET },
		{ "error unsupported_package\n", MajRaison::PAQUET },
		{ "error busy\n", MajRaison::OCCUPE },
		{ "error interrupted\n", MajRaison::INTERROMPUE },
		{ "error update_failed\n", MajRaison::HORS_LIGNE },
		{ "error no_release\n", MajRaison::AUTRE },
		{ "error install_failed\n", MajRaison::AUTRE },
		{ "error something_new\n", MajRaison::AUTRE },
	};
	for (const auto &c : echecs) {
		f = std::fopen(fetat.c_str(), "w");
		std::fputs(c.contenu, f);
		std::fclose(f);
		verifier(materiel::maj_etat_fichier(fetat.c_str(), raison) == MajEtat::ECHEC && raison == c.raison, c.contenu);
	}

	// HDMI : fichiers de /proc/lt7911_info.
	const std::string lt = dossier + "/lt7911";
	mkdir(lt.c_str(), 0700);
	auto poser = [&](const char *nom, const char *v) {
		FILE *g = std::fopen((lt + "/" + nom).c_str(), "w");
		std::fputs(v, g);
		std::fclose(g);
	};
	std::string st;
	verifier(!materiel::hdmi_lire(lt.c_str(), st).signal, "puce absente : pas de signal");
	poser("status", "stable\n");
	poser("width", "3456\n");
	poser("height", "2234\n");
	poser("fps", "60\n");
	Hdmi hd = materiel::hdmi_lire(lt.c_str(), st);
	verifier(hd.signal && hd.largeur == 3456 && hd.hauteur == 2234 && hd.ips == 60 && st == "stable", "signal 3456 x 2234 à 60");
	poser("status", "disappear\n");
	verifier(!materiel::hdmi_lire(lt.c_str(), st).signal, "« disappear » : plus de signal");
	poser("status", "stable\n");
	poser("fps", "0\n");
	verifier(!materiel::hdmi_lire(lt.c_str(), st).signal, "cadence nulle : pas de signal");

	// Gadget USB et Tailscale.
	const std::string g = dossier + "/g0", udc = dossier + "/udc";
	verifier(!materiel::usb_lire(g.c_str(), udc.c_str()).lu, "gadget absent");
	for (const char *d : { "/g0", "/g0/configs", "/g0/configs/c.1", "/g0/configs/c.1/ncm.usb0", "/g0/functions",
			       "/g0/functions/mass_storage.disk0", "/g0/functions/mass_storage.disk0/lun.0", "/udc",
			       "/udc/4340000.usb" })
		mkdir((dossier + d).c_str(), 0700);
	auto ecrire = [](const std::string &c, const char *v) {
		FILE *h = std::fopen(c.c_str(), "w");
		std::fputs(v, h);
		std::fclose(h);
	};
	ecrire(g + "/UDC", "4340000.usb\n");
	ecrire(udc + "/4340000.usb/state", "configured\n");
	ecrire(g + "/functions/mass_storage.disk0/lun.0/file", "/data/debian-12.iso\n");
	Usb us = materiel::usb_lire(g.c_str(), udc.c_str());
	verifier(us.lu && us.hote && us.reseau && !us.disque && !us.son && us.image == "debian-12.iso",
		 "gadget : relié, réseau USB, image debian-12.iso");
	ecrire(udc + "/4340000.usb/state", "not attached\n");
	verifier(!materiel::usb_lire(g.c_str(), udc.c_str()).hote, "UDC « not attached » : non relié");
	const std::string ts = dossier + "/tailscale";
	ecrire(ts, "Running\t100.87.54.46\tkvm-8fbf\n");
	Distance di = materiel::distance_lire(ts.c_str());
	verifier(di.etat == "Running" && di.ip == "100.87.54.46" && di.nom == "kvm-8fbf", "Tailscale lu");
	ecrire(ts, "\t\t\n");
	verifier(materiel::distance_lire(ts.c_str()).etat.empty(), "Tailscale absent : état vide");
	// Remote access: which VPNs the screen shows, and the one on the home row.
	{
		const Distance aucun, ts_ok { "Running", "100.87.54.46", "kvm" }, ts_login { "NeedsLogin", "", "kvm" },
			ts_stop { "Stopped", "", "kvm" }, nb_ok { "Running", "100.91.0.25", "kvm.netbird.cloud" },
			nb_stop { "Stopped", "", "" };
		Acces a[2];
		auto montre = [&](const Distance &t, const Distance &n) {
			std::string s;
			const int nb = acces_distants(t, n, a);
			for (int i = 0; i < nb; ++i)
				s += std::string(a[i].nom) + " ";
			return s + ": " + acces_principal(t, n).nom;
		};
		verifier(montre(aucun, aucun) == "Tailscale : Tailscale", "no VPN: Tailscale as before");
		verifier(montre(ts_login, aucun) == "Tailscale : Tailscale", "Tailscale alone, login needed");
		verifier(montre(ts_ok, aucun) == "Tailscale : Tailscale", "Tailscale alone");
		verifier(montre(aucun, nb_ok) == "NetBird : NetBird", "NetBird alone");
		verifier(montre(ts_login, nb_ok) == "NetBird : NetBird", "Tailscale never logged in: NetBird only");
		verifier(montre(ts_ok, nb_ok) == "Tailscale NetBird : Tailscale", "both connected: Tailscale first");
		verifier(montre(ts_stop, nb_ok) == "Tailscale NetBird : NetBird", "home row shows the connected one");
		verifier(montre(ts_ok, nb_stop) == "Tailscale NetBird : Tailscale", "NetBird down: still listed");
		verifier(montre(ts_stop, nb_stop) == "Tailscale NetBird : Tailscale", "both down: Tailscale first");
		const std::string nbf = dossier + "/netbird";
		const std::string long_nom = std::string(240, 'a') + ".netbird.cloud";
		ecrire(nbf, ("Running\t100.91.0.25\t" + long_nom + "\n").c_str());
		verifier(materiel::distance_lire(nbf.c_str()).nom == long_nom, "a full-length NetBird name is not cut");
	}

	// Numéro du build écrit par la CI (02/12).
	verifier(materiel::build_depuis("{\"build\":24,\"commit\":\"a1b2c3d\",\"version\":\"0.2.7\"}\n") == "24 · a1b2c3d",
		 "build : numéro et commit");
	verifier(materiel::build_depuis("{\"build\": 7}") == "7", "build sans commit");
	verifier(materiel::build_depuis("{\"commit\":\"a1b2c3d\"}").empty(), "sans numéro : vide");
	verifier(materiel::build_depuis("{\"build\":3,\"commit\":\"<script>\"}") == "3", "commit douteux ignoré");
	verifier(materiel::build_lire((dossier + "/absent.json").c_str()).empty(), "fichier absent : vide");
	{
		const std::string bj = dossier + "/rigel-build.json";
		ecrire(bj, "{\"build\":23,\"commit\":\"9e6edfc0123\",\"date\":\"2026-12-02T09:19Z\"}\n");
		verifier(materiel::build_lire(bj.c_str()) == "23 · 9e6edfc", "fichier lu, commit sur 7 signes");
	}

	// Ordinateur branché (02/12) : 5e et 6e champs de /run/rigel/hote.
	{
		std::string nom, sys;
		verifier(materiel::hote_depuis("10.47.127.100\tEmms-MacBook-Pro\tEmm\tMacBookPro18,2\tMacBook Pro\tmacOS\n", nom, sys)
				 && nom == "MacBook Pro" && sys == "macOS",
			 "hôte : nom et système");
		verifier(!materiel::hote_depuis("10.47.127.100\tx\ty\tMacBookPro18,2\n", nom, sys) && nom.empty(),
			 "hôte : ligne à 4 champs (build 25) ignorée");
		verifier(!materiel::hote_depuis("10.47.127.100\tubuntu\t\t\t\t\n", nom, sys), "hôte : rien de sûr");
		verifier(!materiel::hote_depuis("", nom, sys), "hôte : fichier vide");
		materiel::Etat e;
		e.machine = "MacBook Pro";
		e.machine_systeme = "macOS";
		e.usb.hote = false;
		verifier(std::string(materiel::donnees(e).machine).empty(), "hôte : câble non reconnu, nom caché");
		e.usb.hote = true;
		verifier(std::string(materiel::donnees(e).machine) == "MacBook Pro", "hôte : câble reconnu, nom montré");
	}

	// Demande d'accord (02/12).
	{
		Accord a;
		verifier(materiel::accord_depuis("9f3c\tKeychain\tGive the password?\t1796210000\n", a) && a.actif
				 && a.id == "9f3c" && a.appli == "Keychain" && a.question == "Give the password?" && a.expire == 1796210000,
			 "accord : ligne lue");
		verifier(!materiel::accord_depuis("../x\tA\tQ\t1\n", a), "accord : identifiant douteux refusé");
		verifier(!materiel::accord_depuis("9f3c\tA\tQ\n", a), "accord : échéance manquante refusée");
		verifier(!materiel::accord_depuis("", a), "accord : fichier vide");
	}

	// Thème par défaut (02/12) : cyberpunk quand le fichier de réglages n'a
	// pas de ligne « theme » (boîtiers d'avant le choix du thème) ; une ligne
	// présente l'emporte toujours.
	{
		const std::string reg = dossier + "/reglages";
		Langue lg = Langue::FR;
		Reglages r;
		verifier(r.theme == 2, "réglages par défaut : thème cyberpunk (2)");
		ecrire(reg, "langue=fr\nluminosite=80\n");
		materiel::reglages_lire(reg.c_str(), lg, r);
		verifier(r.theme == 2, "fichier sans ligne theme : cyberpunk");
		Reglages r2;
		ecrire(reg, "langue=fr\ntheme=0\n");
		materiel::reglages_lire(reg.c_str(), lg, r2);
		verifier(r2.theme == 0, "theme=0 dans le fichier : sombre gardé");
	}

	if (std::system(("rm -rf " + dossier).c_str()) != 0)
		std::printf("dossier temporaire non effacé : %s\n", dossier.c_str());
	std::printf("%s\n", g_echecs ? "ÉCHECS" : "tout est bon");
	return g_echecs ? 1 : 0;
}
