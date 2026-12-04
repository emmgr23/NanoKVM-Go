import { PointerEvent as ReactPointerEvent, useEffect, useRef, useState } from 'react';
import { useAtom, useAtomValue, useSetAtom } from 'jotai';
import {
  CopyIcon,
  EyeIcon,
  KeyboardIcon,
  LoaderCircleIcon,
  ScanSearchIcon,
  SendIcon,
  XIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { paste } from '@/api/hid.ts';
import * as api from '@/api/rigel.ts';
import type { ScreenText, ScreenZone } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { LAYER_OVERLAY } from '@/lib/layers.ts';
import { slugId } from '@/lib/rigel-scenario.ts';
import { getRenderedScreenRect, ScreenContentRect } from '@/lib/screen-crop.ts';
import { isKeyboardEnableAtom } from '@/jotai/keyboard.ts';
import { rigelTextSelectingAtom } from '@/jotai/rigel-tools.ts';
import { screenSourceSizeAtom } from '@/jotai/screen.ts';

// Lecture du texte d'une zone de l'écran (F1, 04/12) : on trace un cadre sur
// l'image, le boîtier lit la zone avec son NPU, puis on copie le texte, on le
// tape sur l'ordinateur, ou on surveille la zone (guetteur).

type Rect = ScreenContentRect;

// Cadre de moins de 12 pixels de côté : clic perdu, pas une zone.
const minimumSize = 12;

const actionClass =
  'inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-lg border-0 bg-neutral-800 px-3 font-[inherit] text-[12.5px] font-medium text-neutral-200 transition-colors hover:bg-neutral-700 hover:text-white disabled:cursor-default disabled:opacity-50';

export const TextSelectionOverlay = () => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [selecting, setSelecting] = useAtom(rigelTextSelectingAtom);
  const sourceSize = useAtomValue(screenSourceSizeAtom);
  const setKeyboardEnabled = useSetAtom(isKeyboardEnableAtom);
  const [frame, setFrame] = useState<Rect | null>(null);
  const [box, setBox] = useState<Rect | null>(null);
  const [zone, setZone] = useState<ScreenZone | null>(null);
  const [reading, setReading] = useState(false);
  const [result, setResult] = useState<ScreenText | null>(null);
  // Autres KVM de la flotte (04/12) : le texte lu ici peut être tapé chez eux.
  const [peers, setPeers] = useState<api.FleetPeer[]>([]);
  const startRef = useRef<{ x: number; y: number } | null>(null);

  useEffect(() => {
    if (!selecting) return;
    api
      .getFleet()
      .then((rsp: any) => rsp?.code === 0 && setPeers(rsp.data.peers ?? []))
      .catch(() => undefined);
  }, [selecting]);

  useEffect(() => {
    if (!selecting) return;
    setKeyboardEnabled(false);
    const update = () => {
      const screen = document.getElementById('screen');
      if (!screen) return;
      const w = sourceSize.width || screen.clientWidth;
      const h = sourceSize.height || screen.clientHeight;
      setFrame(getRenderedScreenRect(screen.getBoundingClientRect(), w, h));
    };
    update();
    window.addEventListener('resize', update);
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      e.preventDefault();
      e.stopPropagation();
      setSelecting(false);
    };
    document.addEventListener('keydown', onKey, true);
    return () => {
      window.removeEventListener('resize', update);
      document.removeEventListener('keydown', onKey, true);
      setKeyboardEnabled(true);
      setBox(null);
      setZone(null);
      setResult(null);
      setReading(false);
    };
  }, [selecting, setSelecting, setKeyboardEnabled, sourceSize]);

  if (!selecting || !frame) return null;

  const clamp = (x: number, y: number) => ({
    x: Math.min(frame.left + frame.width, Math.max(frame.left, x)),
    y: Math.min(frame.top + frame.height, Math.max(frame.top, y))
  });

  function onDown(e: ReactPointerEvent<HTMLDivElement>) {
    if (reading || e.target !== e.currentTarget) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    startRef.current = clamp(e.clientX, e.clientY);
    setResult(null);
    setBox({ left: startRef.current.x, top: startRef.current.y, width: 0, height: 0 });
  }

  function onMove(e: ReactPointerEvent<HTMLDivElement>) {
    const s = startRef.current;
    if (!s) return;
    const p = clamp(e.clientX, e.clientY);
    setBox({
      left: Math.min(s.x, p.x),
      top: Math.min(s.y, p.y),
      width: Math.abs(p.x - s.x),
      height: Math.abs(p.y - s.y)
    });
  }

  async function onUp() {
    const s = startRef.current;
    startRef.current = null;
    if (!s || !box || !frame) return;
    if (box.width < minimumSize || box.height < minimumSize) {
      setBox(null);
      return;
    }
    const z: ScreenZone = {
      x: (box.left - frame.left) / frame.width,
      y: (box.top - frame.top) / frame.height,
      w: box.width / frame.width,
      h: box.height / frame.height
    };
    setZone(z);
    setReading(true);
    try {
      const rsp = await api.readScreenText(z);
      if (rsp.code !== 0) {
        feedback.error(rsp.msg);
        return;
      }
      setResult(rsp.data as ScreenText);
    } catch {
      feedback.error(k('textNone'));
    } finally {
      setReading(false);
    }
  }

  async function copy() {
    if (!result?.text) return;
    try {
      await navigator.clipboard.writeText(result.text);
      feedback.success(k('copied'));
    } catch {
      feedback.error(k('textNone'));
    }
  }

  async function typeIt() {
    if (!result?.text) return;
    const rsp = await paste(result.text).catch(() => undefined);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
  }

  async function sendTo(peer: api.FleetPeer) {
    if (!result?.text) return;
    const rsp = await api.fleetType(peer.id, result.text).catch(() => undefined);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
    else feedback.success(k('fleetSent'));
  }

  async function watch(mode: 'text' | 'change') {
    if (!zone) return;
    const rsp = await api.getWatchers().catch(() => undefined);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    const list = (rsp.data ?? []) as api.RigelWatcher[];
    const first = (result?.text ?? '').split('\n')[0].slice(0, 60);
    const name = mode === 'text' && first ? first : k('watchZone');
    list.push({
      id: slugId(
        name,
        list.map((w) => w.id)
      ),
      name,
      zone,
      mode,
      text: mode === 'text' ? first : undefined,
      enabled: true
    });
    const save = await api.setWatchers(list).catch(() => undefined);
    if (!save || save.code !== 0) feedback.error(save?.msg ?? '');
    else feedback.success(k('watcherAdded'));
  }

  // Panneau du résultat : sous le cadre s'il reste la place, sinon au-dessus.
  const panelTop = box
    ? box.top + box.height + 220 < window.innerHeight
      ? box.top + box.height + 8
      : Math.max(8, box.top - 228)
    : 0;
  const panelLeft = box ? Math.min(Math.max(8, box.left), window.innerWidth - 368) : 0;

  return (
    <div
      className="fixed inset-0 cursor-crosshair select-none"
      style={{ zIndex: LAYER_OVERLAY, background: 'rgba(0,0,0,0.35)' }}
      onPointerDown={onDown}
      onPointerMove={onMove}
      onPointerUp={() => void onUp()}
    >
      {!box && (
        <div className="pointer-events-none absolute left-1/2 top-6 -translate-x-1/2 rounded-full bg-neutral-900/90 px-4 py-2 text-[13px] text-neutral-100 shadow-lg">
          <ScanSearchIcon size={15} className="mr-2 inline align-[-3px]" />
          {k('textSelect')}
        </div>
      )}
      {box && (
        <div
          className="pointer-events-none absolute rounded-[3px] border-2 border-solid border-sky-400"
          style={{
            left: box.left,
            top: box.top,
            width: box.width,
            height: box.height,
            boxShadow: '0 0 0 9999px rgba(0,0,0,0.25)'
          }}
        />
      )}
      {(reading || result) && box && (
        <div
          className="absolute w-[360px] cursor-default rounded-xl border border-neutral-700/70 bg-neutral-900/95 p-3 text-neutral-100 shadow-2xl"
          style={{ left: panelLeft, top: panelTop }}
          onPointerDown={(e) => e.stopPropagation()}
          onPointerUp={(e) => e.stopPropagation()}
        >
          <div className="mb-2 flex items-center justify-between">
            <span className="text-[12px] text-neutral-400">
              {reading ? k('textReading') : result ? `${result.ms} ms` : ''}
            </span>
            <button
              className="flex size-6 cursor-pointer items-center justify-center rounded border-0 bg-transparent font-[inherit] text-neutral-400 hover:text-white"
              aria-label="Close"
              onClick={() => setSelecting(false)}
            >
              <XIcon size={15} />
            </button>
          </div>
          {reading ? (
            <div className="flex h-16 items-center justify-center text-neutral-400">
              <LoaderCircleIcon size={20} className="animate-spin" />
            </div>
          ) : result?.text ? (
            <pre className="m-0 max-h-[120px] overflow-auto whitespace-pre-wrap break-words rounded-lg bg-neutral-950/70 p-2.5 font-[inherit] text-[13px] leading-[1.45]">
              {result.text}
            </pre>
          ) : (
            <div className="py-3 text-[13px] text-neutral-400">{k('textNone')}</div>
          )}
          {!reading && (
            <div className="mt-2.5 flex flex-wrap gap-1.5">
              <button className={actionClass} disabled={!result?.text} onClick={() => void copy()}>
                <CopyIcon size={14} />
                {k('copy')}
              </button>
              <button
                className={actionClass}
                disabled={!result?.text}
                onClick={() => void typeIt()}
              >
                <KeyboardIcon size={14} />
                {k('typeIt')}
              </button>
              <button
                className={actionClass}
                disabled={!result?.text}
                onClick={() => void watch('text')}
              >
                <EyeIcon size={14} />
                {k('watchText')}
              </button>
              <button className={actionClass} onClick={() => void watch('change')}>
                <EyeIcon size={14} />
                {k('watchZone')}
              </button>
              {peers.map((p) => (
                <button
                  key={p.id}
                  className={actionClass}
                  disabled={!result?.text}
                  onClick={() => void sendTo(p)}
                >
                  <SendIcon size={14} />
                  {p.name || p.address}
                </button>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
};
