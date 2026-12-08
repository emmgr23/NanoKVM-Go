import { useCallback, useEffect, useRef, useState } from 'react';
import { Select, Switch } from 'antd';
import { CameraIcon, CameraOffIcon, CircleXIcon, DiscIcon, RotateCwIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { DrivesState, WebcamState } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { onWebcam, startWebcam, stopWebcam, webcamActive } from '@/lib/rigel-webcam.ts';
import { Dot, IconButton, Notice, RButton, Row } from '@/components/rigel/controls.tsx';
import { PageHeader, Section } from '@/components/rigel/page.tsx';

// Lecteurs supplémentaires (F4) et webcam (F9), 04/12. Lun.0 reste au menu
// Stockage de Sipeed ; ici, jusqu'à 3 lecteurs de plus, chacun avec son
// image. La webcam reçoit la caméra de ce navigateur.

export const Usb = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const [d, setD] = useState<DrivesState | null>(null);
  const [w, setW] = useState<WebcamState | null>(null);
  const [busy, setBusy] = useState(false);
  const [sending, setSending] = useState(webcamActive());
  const preview = useRef<HTMLVideoElement>(null);

  const load = useCallback(() => {
    api
      .getDrives()
      .then((rsp: any) => rsp?.code === 0 && setD(rsp.data))
      .catch(() => undefined);
    api
      .getWebcam()
      .then((rsp: any) => rsp?.code === 0 && setW(rsp.data))
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    load();
    const id = window.setInterval(load, 3000);
    const off = onWebcam(setSending);
    return () => {
      window.clearInterval(id);
      off();
    };
  }, [load]);

  async function act(p: Promise<any>, after?: (data: any) => void) {
    setBusy(true);
    const rsp = await p.catch(() => undefined);
    setBusy(false);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      load();
      return;
    }
    after?.(rsp.data);
  }

  async function toggleSending() {
    if (sending) {
      stopWebcam();
      return;
    }
    try {
      const [lw, lh] = (w?.format ?? '1280x720').split('x').map(Number);
      const media = await startWebcam(lw || 1280, lh || 720);
      if (preview.current) {
        preview.current.srcObject = media;
        void preview.current.play();
      }
    } catch (e) {
      feedback.error(String((e as Error)?.message ?? e));
    }
  }

  const images = d?.images ?? [];

  return (
    <>
      <PageHeader tab="usb" />
      <Section title={k('drivesTitle')}>
        <Row label={k('drivesCount')} hint={k('drivesHint')}>
          <Select
            className="w-20"
            value={d?.count ?? 0}
            disabled={busy || !d?.available}
            options={[0, 1, 2, 3].map((n) => ({ label: String(n), value: n }))}
            onChange={(n) => void act(api.setDriveCount(n), setD)}
          />
        </Row>
        {/* 08/12 : le motif anglais du serveur ne disait pas où aller. */}
        {d && !d.available && <Notice>{k('drivesNeedMain')}</Notice>}
        {d?.available && (
          <Row
            label={
              <span className="flex items-center gap-2">
                <DiscIcon size={15} className="text-neutral-500" />
                {k('drivesMain')}
              </span>
            }
          >
            <span className="text-[13px] text-neutral-400">{d.main || k('drivesEmpty')}</span>
          </Row>
        )}
        {d?.drives.map((dr) => (
          <Row
            key={dr.index}
            label={
              <span className="flex items-center gap-2">
                <Dot tone={dr.present ? (dr.file ? 'ok' : 'off') : 'warn'} />
                {k('drivesN', { n: dr.index })}
              </span>
            }
            hint={dr.present ? (dr.read_only ? k('readOnly') : undefined) : k('drivesRestart')}
          >
            <Select
              className="w-56"
              allowClear
              placeholder={k('drivesEmpty')}
              value={dr.file || undefined}
              disabled={busy}
              options={images.map((i) => ({ label: i, value: i }))}
              onChange={(v) => {
                const img = (v as string | undefined) ?? '';
                const iso = img.toLowerCase().endsWith('.iso');
                void act(api.insertDrive(dr.index, img, iso, iso || dr.read_only), setD);
              }}
            />
            {dr.file && (
              <IconButton
                aria-label={k('drivesEject')}
                title={k('drivesEject')}
                onClick={() => void act(api.insertDrive(dr.index, '', false, false), setD)}
              >
                <CircleXIcon size={15} />
              </IconButton>
            )}
          </Row>
        ))}
        {d?.restart_needed && (
          <Row label={k('drivesRestart')}>
            <RButton disabled={busy} onClick={() => void act(api.setDriveCount(d.count), setD)}>
              <RotateCwIcon size={15} />
              {k('usbRestart')}
            </RButton>
          </Row>
        )}
      </Section>

      <Section title={k('webcamTitle')}>
        {w?.unsupported ? (
          // 08/12 : le noyau du Go+ n'a pas la fonction webcam, l'interrupteur
          // laissait croire que c'était un réglage.
          <>
            <Notice>{k('webcamNoKernel')}</Notice>
            {w.enabled && (
              <Row label={k('webcamEnable')}>
                <Switch
                  checked
                  loading={busy}
                  onChange={() => void act(api.setWebcam(false), setW)}
                />
              </Row>
            )}
          </>
        ) : (
          <>
            <Row label={k('webcamEnable')} hint={k('webcamHint')}>
              <Switch
                checked={!!w?.enabled}
                loading={busy}
                onChange={(v) => void act(api.setWebcam(v), setW)}
              />
            </Row>
            {w?.enabled && !w.available && <Notice>{w.reason || k('webcamUnavailable')}</Notice>}
          </>
        )}
        {w?.available && (
          <>
            <Row
              label={
                <span className="flex items-center gap-2">
                  <Dot tone={w.streaming ? 'ok' : 'off'} />
                  {w.streaming ? k('webcamStreaming', { format: w.format }) : k('webcamIdle')}
                </span>
              }
            >
              <RButton onClick={() => void toggleSending()}>
                {sending ? <CameraOffIcon size={15} /> : <CameraIcon size={15} />}
                {sending ? k('webcamStop') : k('webcamStart')}
              </RButton>
            </Row>
            <video
              ref={preview}
              muted
              playsInline
              className={sending ? 'w-full max-w-[360px] rounded-lg bg-black' : 'hidden'}
            />
          </>
        )}
      </Section>
    </>
  );
};
