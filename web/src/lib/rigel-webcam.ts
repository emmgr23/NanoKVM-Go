import { getBaseUrl } from '@/lib/service.ts';

// Envoi de la caméra du navigateur vers la webcam USB du boîtier (F9,
// 04/12). Une seule instance pour toute la page : l'envoi continue quand on
// ferme les Réglages, et s'arrête avec le bouton ou en quittant la page.
// 15 images par seconde : l'encodage JPEG d'une image 1280x720 prend
// quelques millisecondes dans le navigateur, et l'ordinateur reçoit le
// flux à 30 i/s (le boîtier répète l'image la plus récente).

const intervalleMs = 66; // 15 i/s
const qualite = 0.7; // JPEG : ~100 Ko par image en 1280x720

type Ecouteur = (actif: boolean) => void;

let flux: MediaStream | null = null;
let socket: WebSocket | null = null;
let minuterie: number | null = null;
const ecouteurs = new Set<Ecouteur>();

function prevenir() {
  ecouteurs.forEach((e) => e(flux !== null));
}

export function webcamActive() {
  return flux !== null;
}

export function onWebcam(e: Ecouteur) {
  ecouteurs.add(e);
  return () => {
    ecouteurs.delete(e);
  };
}

export async function startWebcam(largeur = 1280, hauteur = 720): Promise<MediaStream> {
  if (flux) return flux;
  const media = await navigator.mediaDevices.getUserMedia({
    video: { width: { ideal: largeur }, height: { ideal: hauteur } },
    audio: false
  });
  const video = document.createElement('video');
  video.muted = true;
  video.playsInline = true;
  video.srcObject = media;
  await video.play();
  const toile = document.createElement('canvas');
  toile.width = largeur;
  toile.height = hauteur;
  const ctx = toile.getContext('2d');
  const ws = new WebSocket(`${getBaseUrl('ws')}/api/rigel/webcam/ws`);
  ws.binaryType = 'arraybuffer';
  let enCours = false;
  minuterie = window.setInterval(() => {
    if (!ctx || enCours || ws.readyState !== WebSocket.OPEN || ws.bufferedAmount > 512 * 1024)
      return;
    // Image recadrée au format demandé (couvre, sans déformer).
    const vw = video.videoWidth || largeur;
    const vh = video.videoHeight || hauteur;
    const echelle = Math.max(largeur / vw, hauteur / vh);
    const w = vw * echelle;
    const h = vh * echelle;
    ctx.drawImage(video, (largeur - w) / 2, (hauteur - h) / 2, w, h);
    enCours = true;
    toile.toBlob(
      (b) => {
        enCours = false;
        if (b && ws.readyState === WebSocket.OPEN) void b.arrayBuffer().then((a) => ws.send(a));
      },
      'image/jpeg',
      qualite
    );
  }, intervalleMs);
  ws.onclose = () => stopWebcam();
  flux = media;
  socket = ws;
  prevenir();
  return media;
}

export function stopWebcam() {
  if (minuterie !== null) window.clearInterval(minuterie);
  minuterie = null;
  flux?.getTracks().forEach((t) => t.stop());
  flux = null;
  if (socket && socket.readyState <= WebSocket.OPEN) socket.close();
  socket = null;
  prevenir();
}
