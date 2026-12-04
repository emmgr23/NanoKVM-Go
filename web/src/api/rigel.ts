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

// Activité continue du boîtier (03/12) : requêtes HTTP, entrées clavier et
// souris comptées, état toutes les 6 s. En mémoire sur le boîtier (4000
// lignes) : since=0 rend les 200 dernières, puis next sert de point de reprise.
export function getActivity(since = 0, limit = 0) {
  return http.get('/api/rigel/activity', { since, limit });
}

// Tout le fichier d'activité d'un jour, gardé sur le boîtier (3 jours).
export function getActivityDay(day: string) {
  return http.get('/api/rigel/activity', { day });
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

// Réglage automatique (C2) : le boîtier tape la commande dans le Terminal.
export function autoSetupMac() {
  return http.post('/api/rigel/mac/auto-setup');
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

// Écran du boîtier (service/rigel/ecran.go) : réglages et code (Q8).
export type KvmScreenSettings = {
  language: string;
  brightness: number; // 20 à 100
  standby: number; // 0 : 1 min, 1 : 5 min, 2 : jamais
  orientation: number; // quarts de tour, 0 à 3
  theme: number; // 0 sombre, 1 clair, 2 cyberpunk, 3 néon
  home: number; // 0 complet, 1 horloge, 2 tableau de bord, 3 à tour de rôle
};

export function getKvmScreen() {
  return http.get('/api/rigel/screen');
}

export function setKvmScreen(settings: KvmScreenSettings) {
  return http.post('/api/rigel/screen', settings);
}

export function setKvmScreenPin(pin: string) {
  return http.post('/api/rigel/screen/pin', { pin });
}

export function switchToSipeed() {
  return http.post('/api/rigel/screen/sipeed');
}

// Alertes, mode Absence, captures (alertes.go, surveillance.go).
export type RigelAlert = {
  id: string;
  type: string;
  level: 'info' | 'warn' | 'error';
  message: string;
  detail?: string;
  source: string;
  t: number;
  read: boolean;
};

export function getAlerts() {
  return http.get('/api/rigel/alerts');
}

export function markAlertsRead(id?: string) {
  return http.post('/api/rigel/alerts/read', id ? { id } : {});
}

export function getAway() {
  return http.get('/api/rigel/away');
}

export function setAway(away: boolean) {
  return http.post('/api/rigel/away', { away });
}

export function getCaptures() {
  return http.get('/api/rigel/captures');
}

// Tâches planifiées (taches.go) et réveil (Q9).
export type RigelTaskAction = 'wake' | 'mac_run' | 'mac_restart' | 'app_call';
export type RigelTask = {
  id: string;
  name: string;
  time: string; // HH:MM, heure du boîtier
  days: number[]; // 0 dimanche à 6 samedi ; vide : tous les jours
  action: RigelTaskAction;
  command?: string;
  tool?: string;
  enabled: boolean;
};
export type RigelTaskState = { last_run: number; last_result: string; ok: boolean };

export function getTasks() {
  return http.get('/api/rigel/tasks');
}

export function setTasks(tasks: RigelTask[]) {
  return http.post('/api/rigel/tasks', { tasks });
}

export function runTask(id: string) {
  return http.post('/api/rigel/tasks/run', { id });
}

export function wakeMac() {
  return http.post('/api/rigel/wake');
}

// Niveau de confiance de l'IA sur le Mac (ia.go).
export type TrustLevel = 'lecture' | 'approuve' | 'autonome';

export function getTrust() {
  return http.get('/api/rigel/trust');
}

export function setTrust(level: TrustLevel) {
  return http.post('/api/rigel/trust', { level });
}

// Presse-papiers, interface en texte et fichiers du Mac (mac_fichiers.go).
export type MacEntry = { name: string; size: number; dir: boolean };

export function getMacClipboard() {
  return http.get('/api/rigel/mac/clipboard');
}

export function setMacClipboard(text: string) {
  return http.post('/api/rigel/mac/clipboard', { text });
}

export function getMacFiles(path = '~/Desktop') {
  return http.get('/api/rigel/mac/files', { path });
}

export function uploadToMac(file: File, path = '~/Desktop') {
  const form = new FormData();
  form.append('file', file);
  form.append('path', path);
  return http.post('/api/rigel/mac/upload', form);
}

export function macDownloadUrl(path: string) {
  return `/api/rigel/mac/download?path=${encodeURIComponent(path)}`;
}

// Texte de l'écran (F1, 04/12) : zone en fractions de l'image (0 à 1), lue
// par l'OCR du boîtier sur le NPU. Boîtes en pixels de l'écran entier.
export type ScreenZone = { x: number; y: number; w: number; h: number };
export type ScreenTextBlock = {
  text: string;
  box: [number, number, number, number];
  confidence: number;
};
export type ScreenText = { text: string; blocks: ScreenTextBlock[] | null; ms: number };

export function readScreenText(zone: ScreenZone) {
  return http.post('/api/rigel/screen-text', zone);
}

// Macros, scénarios et guetteurs (F2, A1, A2) : chaque liste est lue et
// écrite en entier.
export type RigelMacro = {
  id: string;
  name: string;
  keys?: string[][];
  text?: string;
  pause_ms?: number;
};
export type ScenarioStep = {
  type: string;
  keys?: string[];
  text?: string;
  x?: number;
  y?: number;
  ms?: number;
  zone?: ScreenZone;
  macro?: string;
};
export type RigelScenario = { id: string; name: string; steps: ScenarioStep[] };
export type WatcherMode = 'change' | 'stable' | 'text' | 'text_gone';
export type RigelWatcher = {
  id: string;
  name: string;
  zone: ScreenZone;
  mode: WatcherMode;
  text?: string;
  period_s?: number;
  cooldown_s?: number;
  enabled: boolean;
};
export type ScenarioRun = {
  id: string;
  name: string;
  step: number;
  steps: number;
  started: string;
  ended?: string;
  error?: string;
} | null;
export type WatcherState = {
  last_check: string;
  last_alert?: string;
  error?: string;
  text_seen: boolean;
};

export function getMacros() {
  return http.get('/api/rigel/macros');
}
export function setMacros(list: RigelMacro[]) {
  return http.request({ method: 'put', url: '/api/rigel/macros', data: list });
}
export function runMacro(id: string) {
  return http.post(`/api/rigel/macros/${encodeURIComponent(id)}/run`);
}
export function getScenarios() {
  return http.get('/api/rigel/scenarios');
}
export function setScenarios(list: RigelScenario[]) {
  return http.request({ method: 'put', url: '/api/rigel/scenarios', data: list });
}
export function runScenario(id: string) {
  return http.post(`/api/rigel/scenarios/${encodeURIComponent(id)}/run`);
}
export function stopScenario() {
  return http.post('/api/rigel/scenarios/stop');
}
export function getScenarioStatus() {
  return http.get('/api/rigel/scenarios/status');
}
export function getWatchers() {
  return http.get('/api/rigel/watchers');
}
export function setWatchers(list: RigelWatcher[]) {
  return http.request({ method: 'put', url: '/api/rigel/watchers', data: list });
}
export function getWatcherStatus() {
  return http.get('/api/rigel/watchers/status');
}

// Versions de Sipeed (04/12) : installer le paquet de Sipeed enlève Rigel.
export type Upstream = {
  base: string;
  latest: string;
  newer: boolean;
  checked_at: number;
  error?: string;
};
export function getUpstream() {
  return http.get('/api/rigel/upstream');
}

// Diagnostic, état et sauvegarde du boîtier (passés des apps au firmware, 04/12).
export type DiagnosticCheck = { name: string; ok: boolean; detail: string };
export function getDiagnostic() {
  return http.get('/api/rigel/diagnostic');
}
export function getKvmStatus() {
  return http.get('/api/rigel/status');
}
export function getBackup() {
  return http.get('/api/rigel/backup');
}
export function restoreBackup(settings: unknown) {
  return http.post('/api/rigel/backup', settings);
}
