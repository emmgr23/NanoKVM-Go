// Connexion vidéo en cours, pour le panneau de qualité (04/12). Les pages
// WebRTC H.264 et H.265 s'y inscrivent ; les modes directs n'ont pas de
// RTCPeerConnection et le panneau se contente alors de la vidéo.

let active: RTCPeerConnection | null = null;

export function setActiveVideoConnection(pc: RTCPeerConnection | null) {
  active = pc;
}

export function clearActiveVideoConnection(pc: RTCPeerConnection) {
  if (active === pc) active = null;
}

export function getActiveVideoConnection(): RTCPeerConnection | null {
  return active;
}

export type ConnectionSample = {
  at: number; // ms, performance.now()
  framesDecoded?: number;
  bytesReceived?: number;
  packetsLost?: number;
  packetsReceived?: number;
  jitter?: number; // s
  rtt?: number; // s
  decodeTime?: number; // s, cumulé
  width?: number;
  height?: number;
};

export type ConnectionFigures = {
  fps?: number;
  kbps?: number;
  lossPct?: number;
  jitterMs?: number;
  rttMs?: number;
  decodeMs?: number;
  size?: string;
};

// Échantillon des statistiques WebRTC : vidéo entrante et paire ICE choisie.
export async function sampleConnection(pc: RTCPeerConnection): Promise<ConnectionSample> {
  const s: ConnectionSample = { at: performance.now() };
  const report = await pc.getStats();
  report.forEach((r: any) => {
    if (r.type === 'inbound-rtp' && r.kind === 'video') {
      s.framesDecoded = r.framesDecoded;
      s.bytesReceived = r.bytesReceived;
      s.packetsLost = r.packetsLost;
      s.packetsReceived = r.packetsReceived;
      s.jitter = r.jitter;
      s.decodeTime = r.totalDecodeTime;
      s.width = r.frameWidth;
      s.height = r.frameHeight;
    } else if (
      r.type === 'candidate-pair' &&
      (r.nominated || r.selected) &&
      r.currentRoundTripTime !== undefined
    ) {
      s.rtt = r.currentRoundTripTime;
    }
  });
  return s;
}

// Chiffres d'une seconde à partir de deux échantillons.
export function figures(prev: ConnectionSample | null, cur: ConnectionSample): ConnectionFigures {
  const out: ConnectionFigures = {};
  if (cur.width && cur.height) out.size = `${cur.width}×${cur.height}`;
  if (cur.jitter !== undefined) out.jitterMs = Math.round(cur.jitter * 1000);
  if (cur.rtt !== undefined) out.rttMs = Math.round(cur.rtt * 1000);
  if (!prev) return out;
  const dt = (cur.at - prev.at) / 1000;
  if (dt <= 0) return out;
  const d = (a?: number, b?: number) => (a !== undefined && b !== undefined ? a - b : undefined);
  const frames = d(cur.framesDecoded, prev.framesDecoded);
  const bytes = d(cur.bytesReceived, prev.bytesReceived);
  const lost = d(cur.packetsLost, prev.packetsLost);
  const got = d(cur.packetsReceived, prev.packetsReceived);
  const decode = d(cur.decodeTime, prev.decodeTime);
  if (frames !== undefined) out.fps = Math.round(frames / dt);
  if (bytes !== undefined) out.kbps = Math.round((bytes * 8) / dt / 1000);
  if (lost !== undefined && got !== undefined && lost + got > 0) {
    out.lossPct = Math.round((Math.max(0, lost) / (Math.max(0, lost) + got)) * 1000) / 10;
  }
  if (decode !== undefined && frames) out.decodeMs = Math.round((decode / frames) * 10000) / 10;
  return out;
}
