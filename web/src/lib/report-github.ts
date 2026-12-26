// Ticket GitHub prérempli (26/12, demande d'Emm) : depuis la page Journal,
// la personne décrit son problème et GitHub s'ouvre avec le ticket rempli.
// Rien ne part sans elle : envoyer directement demanderait un jeton GitHub
// rangé dans le firmware, lisible par n'importe qui et utilisable pour
// inonder le dépôt. Les tickets GitHub sont publics : le journal joint est
// expurgé des adresses IP et MAC.

export const DEPOT_ISSUES = 'https://github.com/emmgr23/NanoKVM-Go/issues/new';

// GitHub refuse les adresses trop longues (au delà de 8 192 caractères,
// mesuré par d'autres projets) ; 7 000 laisse de la marge au titre.
export const LONGUEUR_MAX_URL = 7000;

export type LigneJournal = { t: string; src: string; lvl: string; msg: string };

export type TicketEntree = {
  titre: string;
  description: string;
  version: string;
  build?: { build: number; commit: string } | null;
  navigateur?: string;
  lignes?: LigneJournal[];
};

const IPV4 = /\b(?:\d{1,3}\.){3}\d{1,3}\b/g;
const MAC = /\b[0-9a-f]{2}(?::[0-9a-f]{2}){5}\b/gi;
// IPv6 : huit groupes, ou une forme courte avec « :: ». Une heure
// (« 21:37:23 ») n'a ni l'un ni l'autre et reste intacte.
const IPV6 =
  /(?:[0-9a-f]{1,4}:){7}[0-9a-f]{1,4}|(?:[0-9a-f]{1,4}:)+:[0-9a-f]{1,4}(?::[0-9a-f]{1,4})*|::[0-9a-f]{1,4}(?::[0-9a-f]{1,4})*/gi;

export function masquer(texte: string): string {
  return texte.replace(MAC, '<mac>').replace(IPV4, '<ip>').replace(IPV6, '<ip>');
}

function corps(e: TicketEntree, lignes: LigneJournal[]): string {
  const b = e.build ? ` (build ${e.build.build}, ${e.build.commit})` : '';
  const parts = [e.description.trim(), '', '---', `Rigel ${e.version}${b}`];
  if (e.navigateur) parts.push(`Browser: ${e.navigateur}`);
  if (lignes.length) {
    parts.push(
      '',
      `<details><summary>Warnings and errors today (${lignes.length} lines, IP and MAC addresses removed)</summary>`,
      '',
      '```',
      ...lignes.map((l) => masquer(`${l.t} ${l.lvl.toUpperCase()} ${l.src}: ${l.msg}`)),
      '```',
      '</details>'
    );
  }
  return parts.join('\n');
}

export function adresseTicket(titre: string, texte: string): string {
  return `${DEPOT_ISSUES}?title=${encodeURIComponent(titre.trim())}&body=${encodeURIComponent(texte)}`;
}

// Le corps et l'adresse ; s'il le faut, les lignes les plus anciennes du
// journal sont retirées pour tenir dans LONGUEUR_MAX_URL.
export function construireTicket(e: TicketEntree): { corps: string; url: string; lignes: number } {
  const avertissements = (e.lignes ?? []).filter((l) => l.lvl === 'warn' || l.lvl === 'error');
  let garde = avertissements;
  for (;;) {
    const texte = corps(e, garde);
    const url = adresseTicket(e.titre, texte);
    if (url.length <= LONGUEUR_MAX_URL || garde.length === 0) {
      return { corps: texte, url, lignes: garde.length };
    }
    garde = garde.slice(Math.ceil(garde.length / 4));
  }
}
