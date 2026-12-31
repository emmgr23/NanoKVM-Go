import { http } from '@/lib/http.ts';
import { getBaseUrl } from '@/lib/service.ts';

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

// The owner's own certificate (service/rigel/certificat_propre.go), served for
// the names it contains. The key never comes back.
export type OwnCertificate = {
  active: boolean;
  from_config: boolean; // files named in server.yaml, read only here
  cert_file: string;
  key_file: string;
  names: string[];
  issuer: string;
  sha256: string;
  not_before: number; // Unix seconds
  not_after: number;
  trusted: boolean; // complete chain to a public authority
  error: string; // why the files on the KVM cannot be used
  https: boolean; // this page was read over HTTPS
};

export function getOwnCertificate() {
  return http.get('/api/rigel/certificate/own');
}

export function installOwnCertificate(certificate: string, key: string, challenge: string) {
  return http.post('/api/rigel/certificate/own', { certificate, key, challenge });
}

export function removeOwnCertificate(challenge: string) {
  return http.post('/api/rigel/certificate/own/remove', { challenge });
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
  // Action après l'alerte (04/12) : macro ici ou sur un autre KVM (peer), ou
  // scénario de ce KVM.
  macro?: string;
  peer?: string;
  scenario?: string;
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
// fresh: a check started by hand. The server asks Sipeed for it only while the
// automatic checks are off.
export function getUpstream(fresh = false) {
  return http.get('/api/rigel/upstream', fresh ? { fresh: 1 } : undefined);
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

// Copie du firmware installé (bloc 079, 11/12) : faite 90 s après le
// démarrage d'une version, téléchargeable comme paquet hors ligne.
export type FirmwareBackup = { version: string; available: boolean; size: number; reason?: string };
export function getFirmwareBackup() {
  return http.get('/api/rigel/firmware-backup');
}
export function firmwareBackupUrl(): string {
  return `${getBaseUrl('http')}/api/rigel/firmware-backup/file`;
}

// Base Orion et vérification du stockage (17/12), voir integrite.go.
export type IntegrityProblem = {
  path: string;
  kind: 'corrupt' | 'unreadable' | 'reread';
  detail?: string;
};
export type IntegrityState = {
  running: boolean;
  started?: number;
  finished?: number;
  duration_s?: number;
  files: number;
  bytes: number;
  updated: number;
  added: number;
  removed: number;
  problems: IntegrityProblem[];
  problem_count: number;
  // Lus faux une fois, justes à la relecture du disque (24/12).
  reread_count?: number;
  error?: string;
  reference?: string;
  orion: OrionState;
};
export type OrionState = {
  dtb: string;
  dtb_md5: string;
  watchdog: boolean;
  version: string;
  removed?: boolean;
  pending?: boolean;
  // Noyau posé et noyau qui tourne (19/12) : orion, sipeed ou unknown.
  kernel?: string;
  kernel_running?: string;
};
export type OrionDiag = {
  boot: number;
  abort_raw: string;
  abort: boolean;
  crash_logs: string[];
  written_kb: number;
  written_boot_kb: number;
  avg_day_kb: number;
  error?: string;
  // 22/12 : cause du dernier arrêt du noyau, arrêt brutal avant ce
  // démarrage, étapes du démarrage d'Orion 2.
  crash_cause?: string;
  new_crash_logs?: number;
  power_cut?: boolean;
  boot_steps?: string[];
};
export function getOrionDiag() {
  return http.get('/api/rigel/orion/diag');
}
export function orionCrashLogUrl(): string {
  return `${getBaseUrl('http')}/api/rigel/orion/crash-log`;
}
export function setOrion(enabled: boolean) {
  return http.post('/api/rigel/orion', { enabled });
}
export function getIntegrity() {
  return http.get('/api/rigel/integrity');
}
export function startIntegrityCheck() {
  return http.post('/api/rigel/integrity/check');
}

// Bloc 075 (04/12) : Bluetooth HID, lecteurs supplémentaires, webcam, mises
// à jour à l'essai, rapports de test, flotte de KVM.
export type BluetoothState = {
  present: boolean;
  enabled: boolean;
  ready: boolean;
  pairing: boolean;
  pairing_end: number;
  address: string;
  connected: string;
  output: 'usb' | 'bluetooth';
  paired: string[] | null;
  error?: string;
};
export function getBluetooth() {
  return http.get('/api/rigel/bluetooth');
}
export function setBluetooth(data: { enabled?: boolean; output?: string; name?: string }) {
  return http.post('/api/rigel/bluetooth', data);
}
export function pairBluetooth() {
  return http.post('/api/rigel/bluetooth/pair', {});
}
export function forgetBluetooth(address: string) {
  return http.post('/api/rigel/bluetooth/forget', { address });
}

export type ExtraDrive = {
  index: number;
  file: string;
  cdrom: boolean;
  read_only: boolean;
  present: boolean;
};
export type DrivesState = {
  available: boolean;
  reason?: string;
  count: number;
  active: number;
  main?: string;
  drives: ExtraDrive[];
  images: string[] | null;
  restart_needed: boolean;
};
export function getDrives() {
  return http.get('/api/rigel/drives');
}
export function setDriveCount(count: number) {
  return http.post('/api/rigel/drives/count', { count });
}
export function insertDrive(index: number, image: string, cdrom: boolean, readOnly: boolean) {
  return http.post('/api/rigel/drives/insert', { index, image, cdrom, read_only: readOnly });
}

export type WebcamState = {
  available: boolean;
  enabled: boolean;
  reason?: string;
  unsupported?: boolean;
  streaming: boolean;
  format?: string;
  frames: number;
};
export function getWebcam() {
  return http.get('/api/rigel/webcam');
}
export function setWebcam(enabled: boolean) {
  return http.post('/api/rigel/webcam', { enabled });
}

export type UpdateTrial = {
  installed: string;
  confirmed: string;
  on_trial: boolean;
  previous_cached: boolean;
  last_rollback?: string;
  last_failed_rollback?: string;
  cached_versions: string[] | null;
};
export function getUpdateTrial() {
  return http.get('/api/rigel/update-trial');
}

export type TestStep = {
  n: number;
  at: number;
  action: string;
  expected?: string;
  observed?: string;
  result: 'pass' | 'fail' | 'info';
  screenshot: boolean;
};
export type TestReport = {
  id: string;
  title: string;
  target?: string;
  goal?: string;
  started: number;
  ended?: number;
  verdict?: 'pass' | 'fail' | 'blocked';
  summary?: string;
  steps: TestStep[] | null;
};
export function getReports() {
  return http.get('/api/rigel/reports');
}
export function getReport(id: string) {
  return http.get(`/api/rigel/reports/${encodeURIComponent(id)}`);
}
export function deleteReport(id: string) {
  return http.delete(`/api/rigel/reports/${encodeURIComponent(id)}`);
}
// Adresses relatives : le cookie de session suffit pour une image ou un lien.
export function reportShotUrl(id: string, n: number) {
  return `/api/rigel/reports/${encodeURIComponent(id)}/${String(n).padStart(2, '0')}.jpg`;
}
export function reportHtmlUrl(id: string) {
  return `/api/rigel/reports/${encodeURIComponent(id)}/html`;
}

export type FleetPeer = {
  id: string;
  name: string;
  address: string;
  fingerprint: string;
  computer?: string;
  version?: string;
  last_seen?: number;
  online: boolean;
};
export type FleetState = { key_set: boolean; name: string; peers: FleetPeer[] | null };
export function getFleet(refresh = false) {
  return http.get('/api/rigel/fleet', refresh ? { refresh: 1 } : undefined);
}
export function getFleetKey() {
  return http.get('/api/rigel/fleet/key');
}
export function setFleetKey(data: { generate?: boolean; key?: string; name?: string }) {
  return http.post('/api/rigel/fleet/key', data);
}
export function addFleetPeer(address: string) {
  return http.post('/api/rigel/fleet/peers', { address });
}
export function removeFleetPeer(id: string) {
  return http.delete(`/api/rigel/fleet/peers/${encodeURIComponent(id)}`);
}
export function fleetScreenUrl(id: string) {
  return `/api/rigel/fleet/peers/${encodeURIComponent(id)}/screen`;
}
export function fleetType(id: string, text: string) {
  return http.post(`/api/rigel/fleet/peers/${encodeURIComponent(id)}/type`, { text });
}
export function fleetTransfer(from: string, zone: ScreenZone, to: string) {
  return http.post('/api/rigel/fleet/transfer', { from, zone, to });
}
