import { useEffect, useRef, useState } from 'react';
import { useAtom } from 'jotai';
import { XIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { LAYER_VIDEO_STATUS_MESSAGE } from '@/lib/layers.ts';
import {
  ConnectionFigures,
  ConnectionSample,
  figures,
  getActiveVideoConnection,
  sampleConnection
} from '@/lib/rtc-stats.ts';
import { rigelStatsOpenAtom } from '@/jotai/rigel-tools.ts';

// Qualité de la connexion, mise à jour chaque seconde (04/12) : images par
// seconde, débit, paquets perdus, gigue, aller-retour, temps de décodage.
// Les modes directs (sans WebRTC) ne donnent que les images de la vidéo.

export const ConnectionStats = () => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [open, setOpen] = useAtom(rigelStatsOpenAtom);
  const [fig, setFig] = useState<ConnectionFigures>({});
  const prev = useRef<ConnectionSample | null>(null);
  const prevFrames = useRef<{ at: number; n: number } | null>(null);

  useEffect(() => {
    if (!open) return;
    prev.current = null;
    prevFrames.current = null;
    const tick = async () => {
      const pc = getActiveVideoConnection();
      if (pc) {
        try {
          const cur = await sampleConnection(pc);
          setFig(figures(prev.current, cur));
          prev.current = cur;
          return;
        } catch {
          // Connexion fermée entre deux secondes : on retombe sur la vidéo.
        }
      }
      const video = document.getElementById('screen') as HTMLVideoElement | null;
      const q = video?.getVideoPlaybackQuality?.();
      if (!q) return;
      const now = performance.now();
      const p = prevFrames.current;
      if (p && now > p.at)
        setFig({ fps: Math.round(((q.totalVideoFrames - p.n) * 1000) / (now - p.at)) });
      prevFrames.current = { at: now, n: q.totalVideoFrames };
    };
    void tick();
    const id = window.setInterval(() => void tick(), 1000);
    return () => window.clearInterval(id);
  }, [open]);

  if (!open) return null;

  const rows: Array<[string, string | undefined]> = [
    [k('statsFps'), fig.fps !== undefined ? `${fig.fps}` : undefined],
    [
      k('statsBitrate'),
      fig.kbps !== undefined
        ? fig.kbps >= 1000
          ? `${(fig.kbps / 1000).toFixed(1)} Mbit/s`
          : `${fig.kbps} kbit/s`
        : undefined
    ],
    [k('statsLoss'), fig.lossPct !== undefined ? `${fig.lossPct} %` : undefined],
    [k('statsJitter'), fig.jitterMs !== undefined ? `${fig.jitterMs} ms` : undefined],
    [k('statsRtt'), fig.rttMs !== undefined ? `${fig.rttMs} ms` : undefined],
    [k('statsDecode'), fig.decodeMs !== undefined ? `${fig.decodeMs} ms` : undefined],
    [k('statsSize'), fig.size]
  ];

  return (
    <div
      className="fixed right-3 top-3 w-[210px] rounded-xl border border-neutral-700/60 bg-neutral-900/90 px-3 py-2.5 text-neutral-100 shadow-xl backdrop-blur"
      style={{ zIndex: LAYER_VIDEO_STATUS_MESSAGE }}
    >
      <div className="mb-1.5 flex items-center justify-between">
        <span className="text-[12px] font-semibold uppercase tracking-wide text-neutral-400">
          {k('stats')}
        </span>
        <button
          className="flex size-5 cursor-pointer items-center justify-center rounded border-0 bg-transparent font-[inherit] text-neutral-500 hover:text-white"
          aria-label="Close"
          onClick={() => setOpen(false)}
        >
          <XIcon size={14} />
        </button>
      </div>
      {rows.map(([label, value]) => (
        <div key={label} className="flex justify-between py-[3px] text-[12.5px]">
          <span className="text-neutral-400">{label}</span>
          <span className="font-mono tabular-nums">{value ?? '·'}</span>
        </div>
      ))}
    </div>
  );
};
