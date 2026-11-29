#include "applis.hpp"

#include <algorithm>
#include <cctype>
#include <dirent.h>
#include <fstream>
#include <sstream>
#include <sys/stat.h>

namespace {

// app.json fait au plus 1 Mio côté serveur de Sipeed (readZipFile(file, 1<<20)) :
// au delà, on ne lit pas.
constexpr std::streamsize TAILLE_MAX_JSON = 1 << 20;

bool fichier(const std::string &chemin)
{
	struct stat st {};
	return ::stat(chemin.c_str(), &st) == 0 && S_ISREG(st.st_mode);
}

// ^[a-z0-9]+(-[a-z0-9]+)*$ : appIDPattern du serveur de Sipeed (service.go).
bool nom_dossier_valable(const std::string &d)
{
	if (d.empty() || d.front() == '-' || d.back() == '-')
		return false;
	char avant = 0;
	for (char c : d) {
		const bool ok = (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-';
		if (!ok || (c == '-' && avant == '-'))
			return false;
		avant = c;
	}
	return true;
}

// ^[a-z][a-z0-9]*(\.[a-z][a-z0-9_]*)+$ avec au moins 2 points, et dernier
// segment égal au dossier où « - » devient « _ » (parse_app_manifest de Sipeed).
bool app_id_valable(const std::string &id, std::string dossier)
{
	if (id.empty() || !(id[0] >= 'a' && id[0] <= 'z'))
		return false;
	int points = 0;
	bool debut_segment = false;
	for (size_t k = 1; k < id.size(); ++k) {
		const char c = id[k];
		if (c == '.') {
			if (debut_segment)
				return false; // segment vide
			++points;
			debut_segment = true;
			continue;
		}
		const bool lettre = c >= 'a' && c <= 'z';
		const bool chiffre = c >= '0' && c <= '9';
		// Premier segment : lettres et chiffres ; suivants : lettre, puis lettres, chiffres, « _ ».
		if (debut_segment ? !lettre : !(lettre || chiffre || (points > 0 && c == '_')))
			return false;
		debut_segment = false;
	}
	if (points < 2 || debut_segment)
		return false;
	std::replace(dossier.begin(), dossier.end(), '-', '_');
	return id.substr(id.rfind('.') + 1) == dossier;
}

// Espaces, tabulations et retours de ligne retirés aux deux bouts (" \t\r\n", comme Sipeed).
std::string rogner(const std::string &v)
{
	const auto debut = v.find_first_not_of(" \t\r\n");
	if (debut == std::string::npos)
		return {};
	return v.substr(debut, v.find_last_not_of(" \t\r\n") - debut + 1);
}

// Petit lecteur JSON : juste ce qu'il faut pour sauter une valeur et lire une
// chaîne. Toute erreur rend false ; l'appelant retombe sur le nom du dossier.
struct Lecteur {
	const std::string &s;
	size_t i = 0;

	void blancs()
	{
		while (i < s.size() && std::isspace(static_cast<unsigned char>(s[i])))
			++i;
	}

	static void utf8(std::string &out, unsigned cp)
	{
		if (cp < 0x80) {
			out += static_cast<char>(cp);
		} else if (cp < 0x800) {
			out += static_cast<char>(0xC0 | (cp >> 6));
			out += static_cast<char>(0x80 | (cp & 0x3F));
		} else if (cp < 0x10000) {
			out += static_cast<char>(0xE0 | (cp >> 12));
			out += static_cast<char>(0x80 | ((cp >> 6) & 0x3F));
			out += static_cast<char>(0x80 | (cp & 0x3F));
		} else {
			out += static_cast<char>(0xF0 | (cp >> 18));
			out += static_cast<char>(0x80 | ((cp >> 12) & 0x3F));
			out += static_cast<char>(0x80 | ((cp >> 6) & 0x3F));
			out += static_cast<char>(0x80 | (cp & 0x3F));
		}
	}

	bool hex4(unsigned &v)
	{
		if (i + 4 > s.size())
			return false;
		v = 0;
		for (int k = 0; k < 4; ++k) {
			const char c = s[i++];
			v <<= 4;
			if (c >= '0' && c <= '9')
				v |= static_cast<unsigned>(c - '0');
			else if (c >= 'a' && c <= 'f')
				v |= static_cast<unsigned>(c - 'a' + 10);
			else if (c >= 'A' && c <= 'F')
				v |= static_cast<unsigned>(c - 'A' + 10);
			else
				return false;
		}
		return true;
	}

	bool chaine(std::string &out)
	{
		out.clear();
		if (i >= s.size() || s[i] != '"')
			return false;
		++i;
		while (i < s.size()) {
			const char c = s[i++];
			if (c == '"')
				return true;
			if (c != '\\') {
				out += c;
				continue;
			}
			if (i >= s.size())
				return false;
			const char e = s[i++];
			switch (e) {
			case '"': out += '"'; break;
			case '\\': out += '\\'; break;
			case '/': out += '/'; break;
			case 'b': out += '\b'; break;
			case 'f': out += '\f'; break;
			case 'n': out += '\n'; break;
			case 'r': out += '\r'; break;
			case 't': out += '\t'; break;
			case 'u': {
				unsigned cp = 0;
				if (!hex4(cp))
					return false;
				// Paire de substitution UTF-16 (caractères hors du plan de base).
				if (cp >= 0xD800 && cp <= 0xDBFF && i + 6 <= s.size() && s[i] == '\\' && s[i + 1] == 'u') {
					i += 2;
					unsigned bas = 0;
					if (!hex4(bas) || bas < 0xDC00 || bas > 0xDFFF)
						return false;
					cp = 0x10000 + ((cp - 0xD800) << 10) + (bas - 0xDC00);
				}
				utf8(out, cp);
				break;
			}
			default: return false;
			}
		}
		return false;
	}

	// Saute une valeur quelconque ; profondeur bornée à 64 contre un fichier piégé.
	bool sauter(int profondeur = 0)
	{
		if (profondeur > 64)
			return false;
		blancs();
		if (i >= s.size())
			return false;
		const char c = s[i];
		if (c == '"') {
			std::string poubelle;
			return chaine(poubelle);
		}
		if (c == '{' || c == '[') {
			const char fin = c == '{' ? '}' : ']';
			++i;
			blancs();
			if (i < s.size() && s[i] == fin) {
				++i;
				return true;
			}
			while (i < s.size()) {
				if (c == '{') {
					std::string cle;
					blancs();
					if (!chaine(cle))
						return false;
					blancs();
					if (i >= s.size() || s[i++] != ':')
						return false;
				}
				if (!sauter(profondeur + 1))
					return false;
				blancs();
				if (i < s.size() && s[i] == ',') {
					++i;
					continue;
				}
				if (i < s.size() && s[i] == fin) {
					++i;
					return true;
				}
				return false;
			}
			return false;
		}
		// Nombre, true, false, null : jusqu'au prochain séparateur.
		const size_t debut = i;
		while (i < s.size() && s[i] != ',' && s[i] != '}' && s[i] != ']' &&
		       !std::isspace(static_cast<unsigned char>(s[i])))
			++i;
		return i > debut;
	}
};

} // namespace

std::string json_texte_racine(const std::string &json, const std::string &cle)
{
	Lecteur l{ json };
	l.blancs();
	if (l.i >= json.size() || json[l.i] != '{')
		return {};
	++l.i;
	while (true) {
		l.blancs();
		if (l.i >= json.size() || json[l.i] == '}')
			return {};
		std::string k;
		if (!l.chaine(k))
			return {};
		l.blancs();
		if (l.i >= json.size() || json[l.i++] != ':')
			return {};
		l.blancs();
		if (k == cle && l.i < json.size() && json[l.i] == '"') {
			std::string v;
			return l.chaine(v) ? v : std::string{};
		}
		if (!l.sauter())
			return {};
		l.blancs();
		if (l.i < json.size() && json[l.i] == ',')
			++l.i;
	}
}

std::vector<std::pair<std::string, std::string>> json_entrees(const std::string &objet)
{
	std::vector<std::pair<std::string, std::string>> entrees;
	Lecteur l{ objet };
	l.blancs();
	if (l.i >= objet.size() || objet[l.i] != '{')
		return entrees;
	++l.i;
	while (true) {
		l.blancs();
		if (l.i >= objet.size() || objet[l.i] == '}')
			return entrees;
		std::string k;
		if (!l.chaine(k))
			return {};
		l.blancs();
		if (l.i >= objet.size() || objet[l.i++] != ':')
			return {};
		l.blancs();
		const size_t debut = l.i;
		if (!l.sauter())
			return {};
		entrees.emplace_back(k, objet.substr(debut, l.i - debut));
		l.blancs();
		if (l.i < objet.size() && objet[l.i] == ',')
			++l.i;
	}
}

bool applis_env(const std::string &json, std::vector<std::pair<std::string, std::string>> &env, std::string &erreur)
{
	env.clear();
	std::string brut;
	for (const auto &[k, v] : json_entrees(json))
		if (k == "env")
			brut = v;
	if (brut.empty())
		return true; // pas d'env : rien à régler
	if (brut[0] != '{') {
		erreur = "the env field in app.json must contain an object";
		return false;
	}
	for (const auto &[nom, spec] : json_entrees(brut)) {
		// Nom de variable : ^[A-Za-z_][A-Za-z0-9_]*$ (envNamePattern de Sipeed).
		bool ok = !nom.empty() && !std::isdigit(static_cast<unsigned char>(nom[0]));
		for (char c : nom)
			ok = ok && (std::isalnum(static_cast<unsigned char>(c)) || c == '_');
		if (!ok || spec.empty() || spec[0] != '{') {
			erreur = "invalid env entry in app.json";
			return false;
		}
		std::string valeur = json_texte_racine(spec, "value");
		if (valeur.empty())
			valeur = json_texte_racine(spec, "default");
		bool requis = false;
		for (const auto &[k, v] : json_entrees(spec))
			if (k == "required")
				requis = v == "true";
		if (requis && valeur.empty()) {
			erreur = "required App environment is not configured: " + nom;
			return false;
		}
		if (!valeur.empty())
			env.emplace_back(nom, valeur);
	}
	return true;
}

std::vector<Appli> applis_lister(const std::string &racine)
{
	std::vector<Appli> applis;
	DIR *d = ::opendir(racine.c_str());
	if (!d)
		return applis;
	while (const dirent *e = ::readdir(d)) {
		const std::string dossier = e->d_name;
		if (dossier.empty() || dossier[0] == '_' || dossier[0] == '.' || !nom_dossier_valable(dossier))
			continue;
		const std::string base = racine + "/" + dossier;
		const std::string manifeste = base + "/app.json", script = base + "/main.py";
		if (!fichier(manifeste) || !fichier(script))
			continue;
		std::ifstream f(manifeste, std::ios::binary);
		std::string json(static_cast<size_t>(TAILLE_MAX_JSON) + 1, '\0');
		f.read(&json[0], TAILLE_MAX_JSON + 1);
		const std::streamsize lu = f.gcount();
		if (lu > TAILLE_MAX_JSON)
			continue;
		json.resize(static_cast<size_t>(lu));
		// Mêmes refus que parse_app_manifest de Sipeed (app_catalog.cpp) : app_id
		// valable et terminé par le nom du dossier, nom non vide une fois rogné.
		if (!app_id_valable(json_texte_racine(json, "app_id"), dossier))
			continue;
		const std::string nom = rogner(json_texte_racine(json, "name"));
		if (nom.empty())
			continue;
		applis.push_back({ dossier, nom, script });
	}
	::closedir(d);
	std::sort(applis.begin(), applis.end(), [](const Appli &a, const Appli &b) {
		return a.nom != b.nom ? a.nom < b.nom : a.dossier < b.dossier;
	});
	return applis;
}
