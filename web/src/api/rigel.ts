import { http } from '@/lib/http.ts';

// Journal de Rigel (interface tactile de ce firmware) et des services de
// Sipeed, servis par /api/rigel (même jeton que le reste de l'API).

export type JournalEntry = {
  t: string; // heure ISO 8601 avec fuseau
  src: string;
  lvl: 'debug' | 'info' | 'warn' | 'error';
  msg: string;
  cursor?: string; // entrées journald seulement
};

export type JournalPage = {
  day: string;
  offset: number;
  size: number;
  reset: boolean;
  more: boolean;
  entries: JournalEntry[];
};

// Jours qui ont un journal, du plus récent au plus ancien.
export function getJournalDays() {
  return http.get('/api/rigel/journal/days');
}

// Un jour à partir d'un décalage en octets (le Live repart du dernier reçu).
export function getJournal(day: string, offset = 0, limit = 0) {
  return http.get('/api/rigel/journal', { day, offset, limit });
}

// Services de Sipeed (kvmcomm, nanokvm-go) pour un jour, ou après un curseur.
export function getSystemJournal(day: string, cursor = '', limit = 0) {
  return http.get('/api/rigel/journal/system', { day, cursor, limit });
}

// Appareils associés à KVM Remote par le QR code de l'écran (service/rigel/registre.go).
export type PairedDevice = {
  id: string;
  name: string;
  type: 'iphone' | 'ipad' | 'mac';
  paired: number; // secondes Unix
  seen: number; // dernier signal, secondes Unix
  online: boolean; // signal de moins de 150 s
};

export function getDevices() {
  return http.get('/api/rigel/devices');
}

// Oublier invalide aussi les jetons en cours : cette page redemande le mot de passe.
export function forgetDevice(id: string) {
  return http.post('/api/rigel/devices/forget', { id });
}

// Autorité du boîtier (service/rigel/certificat.go) : à installer une fois
// sur le Mac pour que le navigateur ne montre plus d'avertissement.
export type BoxCertificate = {
  pem: string;
  sha256: string; // hexadécimal, 64 signes
  name: string; // nom dans le trousseau du Mac
  file: string; // nom du fichier téléchargé
};

export function getCertificate() {
  return http.get('/api/rigel/certificate');
}

// Ordinateur branché en USB, vu par la sonde du boîtier (service/rigel/hote.go) :
// name « MacBook Pro », system « macOS » ; vides si rien de sûr.
export type UsbHost = { ip: string; model: string; name: string; system: string };

export function getHost() {
  return http.get('/api/rigel/host');
}

// Applications Rigel (service/rigel/applis_api.go) : types, permissions,
// service en arrière-plan, page web.
export type RigelAppType = 'ecran' | 'service' | 'outils_ia' | 'web';
export type RigelPermission =
  | 'mac_ssh'
  | 'ecran_mac'
  | 'clavier_souris'
  | 'reseau'
  | 'extension'
  | 'bluetooth'
  | 'stockage';

export type RigelServiceState = {
  state: 'off' | 'running' | 'waiting' | 'error';
  error?: string;
  restarts?: number;
  since?: number;
};

export type RigelApp = {
  id: string;
  app_id: string;
  name: string;
  version: string;
  desc?: string;
  rigel: boolean;
  types: RigelAppType[];
  permissions: RigelPermission[];
  enforced: RigelPermission[];
  error?: string;
  service?: RigelServiceState;
  enabled: boolean;
  tools: string[];
  web?: string;
};

export function getRigelApps() {
  return http.get('/api/rigel/apps');
}

export function setAppService(id: string, enabled: boolean) {
  return http.post('/api/rigel/apps/service', { id, enabled });
}

// Lien SSH vers le Mac par le câble (service/rigel/mac.go).
export type MacLink = {
  user: string;
  key: string; // ligne authorized_keys du boîtier
  install: string; // commande à coller dans le Terminal du Mac
  host_key: string; // empreinte retenue du Mac, vide avant la 1re connexion
  ip: string; // adresse du Mac sur le câble, vide si rien n'est branché
};

export type MacTestResult = { output: string; code: number; ms: number };

export function getMacLink() {
  return http.get('/api/rigel/mac');
}

export function setMacUser(user: string) {
  return http.post('/api/rigel/mac', { user });
}

export function testMacLink() {
  return http.post('/api/rigel/mac/test');
}

export function forgetMacHostKey() {
  return http.post('/api/rigel/mac/forget-host');
}

// Disposition du clavier de l'ordinateur (service/disposition) : le texte
// tapé par le boîtier sort juste seulement si elle correspond à celle du Mac.
export type KeyboardLayout = { layout: string; layouts: string[]; test: string };

export function getKeyboardLayout() {
  return http.get('/api/rigel/keyboard-layout');
}

export function setKeyboardLayout(layout: string) {
  return http.post('/api/rigel/keyboard-layout', { layout });
}

export function typeKeyboardTest() {
  return http.post('/api/rigel/keyboard-layout/test');
}
