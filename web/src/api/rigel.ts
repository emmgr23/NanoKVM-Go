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
