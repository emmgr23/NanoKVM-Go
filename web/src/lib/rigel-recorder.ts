import { getActiveVideoConnection } from '@/lib/rtc-stats.ts';

// Enregistreur de l'écran (A5, 04/12) : le navigateur enregistre l'image
// qu'il reçoit déjà, sans rien demander au boîtier (son processeur et sa
// carte mémoire ne sont pas sollicités). En WebRTC, la piste vidéo reçue
// (et le son s'il y en a) ; en mode direct, la toile #screen à 30 i/s. MP4
// quand le navigateur sait le faire (Safari, Chrome récents), sinon WebM.

type Etat = { recording: boolean; startedAt: number };
type Ecouteur = (e: Etat) => void;

let enregistreur: MediaRecorder | null = null;
let morceaux: Blob[] = [];
let debut = 0;
const ecouteurs = new Set<Ecouteur>();

function prevenir() {
  const e = { recording: enregistreur !== null, startedAt: debut };
  ecouteurs.forEach((f) => f(e));
}

export function onRecorder(f: Ecouteur) {
  ecouteurs.add(f);
  f({ recording: enregistreur !== null, startedAt: debut });
  return () => {
    ecouteurs.delete(f);
  };
}

export function recorderSupported() {
  return typeof MediaRecorder !== 'undefined';
}

function choisirType(): { mime: string; ext: string } {
  const choix = [
    { mime: 'video/mp4;codecs=avc1', ext: 'mp4' },
    { mime: 'video/mp4', ext: 'mp4' },
    { mime: 'video/webm;codecs=vp9', ext: 'webm' },
    { mime: 'video/webm', ext: 'webm' }
  ];
  return choix.find((c) => MediaRecorder.isTypeSupported(c.mime)) ?? { mime: '', ext: 'webm' };
}

function fluxEcran(): MediaStream | null {
  const pc = getActiveVideoConnection();
  if (pc) {
    const pistes = pc
      .getReceivers()
      .map((r) => r.track)
      .filter((t): t is MediaStreamTrack => !!t && t.readyState === 'live');
    if (pistes.some((t) => t.kind === 'video')) return new MediaStream(pistes);
  }
  const el = document.getElementById('screen') as
    | (HTMLCanvasElement & { captureStream?: (fps?: number) => MediaStream })
    | (HTMLVideoElement & { captureStream?: () => MediaStream })
    | null;
  if (el && 'captureStream' in el && typeof el.captureStream === 'function') {
    return el instanceof HTMLCanvasElement ? el.captureStream(30) : el.captureStream();
  }
  return null;
}

let extension = 'webm';

export function startRecording(): string | null {
  if (enregistreur) return null;
  if (!recorderSupported()) return 'MediaRecorder unavailable';
  const flux = fluxEcran();
  if (!flux) return 'no video';
  const type = choisirType();
  extension = type.ext;
  morceaux = [];
  // 8 Mbit/s : texte net en 1080p, environ 60 Mo par minute.
  const r = new MediaRecorder(flux, {
    mimeType: type.mime || undefined,
    videoBitsPerSecond: 8_000_000
  });
  r.ondataavailable = (e) => e.data.size && morceaux.push(e.data);
  r.onstop = () => {
    const blob = new Blob(morceaux, { type: r.mimeType || 'video/webm' });
    morceaux = [];
    const a = document.createElement('a');
    const d = new Date();
    const pad = (n: number) => String(n).padStart(2, '0');
    a.download = `rigel-${d.getFullYear()}${pad(d.getMonth() + 1)}${pad(d.getDate())}-${pad(d.getHours())}${pad(d.getMinutes())}${pad(d.getSeconds())}.${extension}`;
    a.href = URL.createObjectURL(blob);
    a.click();
    window.setTimeout(() => URL.revokeObjectURL(a.href), 10_000);
  };
  r.start(1000); // un morceau par seconde, gardé en mémoire jusqu'à l'arrêt
  enregistreur = r;
  debut = Date.now();
  prevenir();
  return null;
}

export function stopRecording() {
  if (!enregistreur) return;
  enregistreur.stop();
  enregistreur = null;
  debut = 0;
  prevenir();
}
