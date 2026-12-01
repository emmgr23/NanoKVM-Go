// Accès à iCloud pour la page Signaler (/report.html, 01/12) : les mêmes
// fiches « Rapport » que l'écran Signaler de l'app KVM Remote
// (KVMGo/Feature/ProblemReports.swift), dans la base publique du conteneur
// iCloud.com.emm.KVMGo, production.
//
// Droits du type (CloudKit/feature-kvm.ckdb) : un compte iCloud connecté
// CRÉE, l'auteur LIT et ÉCRIT sa fiche, l'Admin (Emm) lit tout. Personne
// d'autre ne lit : le journal porte des adresses et des noms de machine.
//
// Le fil est écrit exactement comme l'app : une liste JSON de messages
// {id, fromDev, text, date, log?, state?, fixedIn?} dont les dates sont en
// secondes depuis 1970 (dateEncodingStrategy = .secondsSince1970).

const CONTAINER = 'iCloud.com.emm.KVMGo';
// Jeton d'API web « Rigel web (signaler) », créé le 01/12 dans la console
// CloudKit : toute origine (l'adresse du boîtier change d'un réseau à
// l'autre), rappel de connexion par postMessage. Ce jeton est fait pour être
// public : il ne donne que les droits ci-dessus, et seulement après une
// connexion avec un compte Apple.
const API_TOKEN = '7b86d60278a97e8fc4581da6fb82ecc486695cfe22f65a0b3fbd00e060b6c569';
const SCRIPT = 'https://cdn.apple-cloudkit.com/ck/2/cloudkit.js';
const TYPE = 'Rapport';
// Trois essais quand deux personnes écrivent la même fiche à la même
// seconde, comme change() dans l'app.
const ESSAIS = 3;

export type ReportState = 'ouvert' | 'encours' | 'corrige' | 'ferme';

export type ReportMessage = {
  id: string;
  fromDev: boolean;
  text: string;
  date: number; // secondes depuis 1970
  log?: number;
  state?: string;
  fixedIn?: string;
  known?: string;
  knownTitle?: string;
};

export type Report = {
  id: string;
  title: string;
  state: ReportState;
  fixedIn: string;
  messages: ReportMessage[];
  last: number; // millisecondes
};

// CloudKit JS n'a pas de types publiés : on décrit seulement ce qu'on utilise.
type CKRecord = {
  recordName: string;
  recordChangeTag?: string;
  fields: Record<string, { value: unknown }>;
};
type CKResponse = {
  records?: CKRecord[];
  hasErrors?: boolean;
  errors?: Array<{ ckErrorCode?: string; serverErrorCode?: string }>;
};
type CKDatabase = {
  saveRecords(records: CKRecord | CKRecord[]): Promise<CKResponse>;
  fetchRecords(names: string | string[]): Promise<CKResponse>;
  performQuery(query: unknown): Promise<CKResponse>;
};
type CKUser = { userRecordName: string };
type CKContainer = {
  publicCloudDatabase: CKDatabase;
  setUpAuth(): Promise<CKUser | null>;
  whenUserSignsIn(): Promise<CKUser>;
  whenUserSignsOut(): Promise<void>;
};
type CloudKitGlobal = {
  configure(config: unknown): void;
  getDefaultContainer(): CKContainer;
};

declare global {
  interface Window {
    CloudKit?: CloudKitGlobal;
  }
}

let chargement: Promise<CKContainer> | null = null;

// Charge le script d'Apple une fois, puis configure le conteneur. Les
// boutons « Se connecter » et « Se déconnecter » sont dessinés par Apple
// dans les éléments #apple-sign-in-button et #apple-sign-out-button.
export function container(theme: 'black' | 'white'): Promise<CKContainer> {
  if (chargement) return chargement;
  chargement = new Promise<CKContainer>((resolve, reject) => {
    const pret = () => {
      const ck = window.CloudKit;
      if (!ck) {
        reject(new Error('CloudKit JS missing'));
        return;
      }
      ck.configure({
        containers: [
          {
            containerIdentifier: CONTAINER,
            environment: 'production',
            apiTokenAuth: {
              apiToken: API_TOKEN,
              persist: true,
              signInButton: { id: 'apple-sign-in-button', theme },
              signOutButton: { id: 'apple-sign-out-button', theme }
            }
          }
        ]
      });
      resolve(ck.getDefaultContainer());
    };
    if (window.CloudKit) {
      pret();
      return;
    }
    const s = document.createElement('script');
    s.src = SCRIPT;
    s.async = true;
    s.onload = pret;
    s.onerror = () => reject(new Error('CloudKit JS not loaded'));
    document.head.appendChild(s);
  });
  chargement.catch(() => {
    chargement = null;
  });
  return chargement;
}

function nouvelId() {
  return crypto.randomUUID().toUpperCase();
}

const maintenant = () => Date.now() / 1000;

// Le titre : la première phrase, 70 signes au plus (même règle que l'app).
export function titreDe(texte: string) {
  const ligne = texte.split(/\r?\n/)[0] ?? texte;
  const phrase = (ligne.split('.')[0] ?? ligne).trim();
  return phrase.length > 70 ? phrase.slice(0, 69) + '…' : phrase;
}

function lireFil(valeur: unknown): ReportMessage[] {
  if (typeof valeur !== 'string') return [];
  try {
    const l = JSON.parse(valeur);
    return Array.isArray(l) ? (l as ReportMessage[]) : [];
  } catch {
    return [];
  }
}

function versRapport(r: CKRecord): Report {
  const f = r.fields;
  const messages = lireFil(f.fil?.value);
  const derniere = Number(f.derniere?.value ?? 0);
  return {
    id: r.recordName,
    title: String(f.titre?.value ?? ''),
    state: (String(f.etat?.value ?? 'ouvert') as ReportState) || 'ouvert',
    fixedIn: String(f.corrige?.value ?? ''),
    messages,
    last: derniere || (messages.length ? messages[messages.length - 1].date * 1000 : 0)
  };
}

function erreurDe(rep: CKResponse) {
  if (!rep.hasErrors) return null;
  const e = rep.errors?.[0];
  return e?.ckErrorCode ?? e?.serverErrorCode ?? 'UNKNOWN';
}

export type Journal = { text: string; lines: number; errors: number };

// Envoie un nouveau rapport avec le journal du boîtier. Rend son identifiant.
export async function envoyer(
  db: CKDatabase,
  texte: string,
  journal: Journal | null,
  appareil: string,
  contexte: string
): Promise<string> {
  const id = 'rapport-' + nouvelId();
  const date = maintenant();
  const premier: ReportMessage = { id: nouvelId(), fromDev: false, text: texte.trim(), date };
  if (journal) premier.log = 0;
  const fields: CKRecord['fields'] = {
    titre: { value: titreDe(texte) },
    fil: { value: JSON.stringify([premier]) },
    etat: { value: 'ouvert' },
    corrige: { value: '' },
    appareil: { value: appareil },
    contexte: { value: contexte },
    auteur: { value: '' },
    dernier: { value: 0 },
    derniere: { value: Math.round(date * 1000) },
    lignes: { value: journal?.lines ?? 0 },
    erreurs: { value: journal?.errors ?? 0 }
  };
  if (journal) {
    // Un champ Asset de CloudKit JS prend un Blob ; la liste « journaux »
    // en prend un par envoi, comme les CKAsset de l'app.
    fields.journaux = { value: [new Blob([journal.text], { type: 'text/plain' })] };
  }
  const rep = await db.saveRecords({ recordName: id, recordType: TYPE, fields } as CKRecord & {
    recordType: string;
  });
  const err = erreurDe(rep);
  if (err) throw new Error(err);
  return id;
}

// Les rapports de la personne connectée, du plus récent au plus ancien.
export async function mesRapports(db: CKDatabase, user: CKUser): Promise<Report[]> {
  const rep = await db.performQuery({
    recordType: TYPE,
    filterBy: [
      {
        systemFieldName: 'createdUserRecordName',
        comparator: 'EQUALS',
        fieldValue: { value: { recordName: user.userRecordName } }
      }
    ]
  });
  const err = erreurDe(rep);
  if (err) throw new Error(err);
  return (rep.records ?? []).map(versRapport).sort((a, b) => b.last - a.last);
}

// Ajoute une réponse au fil : relit la fiche, l'écrit si personne ne l'a
// changée entre temps (recordChangeTag), sinon relit et recommence.
export async function repondre(db: CKDatabase, id: string, texte: string): Promise<void> {
  for (let essai = 1; essai <= ESSAIS; essai++) {
    const lu = await db.fetchRecords(id);
    const errLu = erreurDe(lu);
    const fiche = lu.records?.[0];
    if (errLu || !fiche) throw new Error(errLu ?? 'NOT_FOUND');
    const fil = lireFil(fiche.fields.fil?.value);
    const date = maintenant();
    fil.push({ id: nouvelId(), fromDev: false, text: texte.trim(), date });
    const rep = await db.saveRecords({
      recordName: fiche.recordName,
      recordChangeTag: fiche.recordChangeTag,
      recordType: TYPE,
      fields: {
        fil: { value: JSON.stringify(fil) },
        dernier: { value: 0 },
        derniere: { value: Math.round(date * 1000) }
      }
    } as CKRecord & { recordType: string });
    const err = erreurDe(rep);
    if (!err) return;
    if (err !== 'CONFLICT' || essai === ESSAIS) throw new Error(err);
  }
}
