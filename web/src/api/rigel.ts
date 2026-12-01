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
