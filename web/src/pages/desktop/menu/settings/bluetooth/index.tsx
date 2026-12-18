import { useCallback, useState } from 'react';
import { Segmented, Switch } from 'antd';
import { BluetoothSearchingIcon, Trash2Icon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { BluetoothState } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { useVisibleInterval } from '@/hooks/useVisibleInterval.ts';
import { Dot, IconButton, Notice, RButton, Row } from '@/components/rigel/controls.tsx';
import { PageHeader, Section } from '@/components/rigel/page.tsx';

// Bluetooth HID (F8, 04/12) : le boîtier devient un clavier et une souris
// Bluetooth pour un second appareil. État relu toutes les 2 s tant que la
// page est ouverte (appairage, connexion).

export const Bluetooth = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const [s, setS] = useState<BluetoothState | null>(null);
  const [busy, setBusy] = useState(false);
  const [now, setNow] = useState(Date.now());

  const load = useCallback(() => {
    api
      .getBluetooth()
      .then((rsp: any) => rsp?.code === 0 && setS(rsp.data))
      .catch(() => undefined);
  }, []);

  // 2 s : le compte à rebours de la fenêtre d'appairage se lit à la seconde près.
  useVisibleInterval(() => {
    load();
    setNow(Date.now());
  }, 2000);

  async function act(p: Promise<any>) {
    setBusy(true);
    const rsp = await p.catch(() => undefined);
    setBusy(false);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
    if (rsp?.data) setS(rsp.data);
    else load();
  }

  const left = s?.pairing ? Math.max(0, Math.round((s.pairing_end - now) / 1000)) : 0;

  return (
    <>
      <PageHeader tab="bluetooth" />
      <Section>
        <Row label={k('btEnable')} hint={k('btHint')}>
          <Switch
            checked={!!s?.enabled}
            loading={busy}
            onChange={(v) => void act(api.setBluetooth({ enabled: v }))}
          />
        </Row>
        {s && !s.present && <Notice>{k('btNoController')}</Notice>}
        {s?.error && <Notice>{s.error}</Notice>}
        {s?.enabled && s.ready && (
          <>
            <Row
              label={
                <span className="flex items-center gap-2">
                  <Dot tone={s.connected ? 'ok' : 'off'} />
                  {s.connected ? k('btConnected', { address: s.connected }) : k('btNotConnected')}
                </span>
              }
              hint={k('btAddress', { address: s.address })}
            >
              <RButton disabled={busy || s.pairing} onClick={() => void act(api.pairBluetooth())}>
                <BluetoothSearchingIcon size={15} />
                {s.pairing ? k('btPairing', { s: left }) : k('btPair')}
              </RButton>
            </Row>
            <Row label={k('btOutput')} hint={k('btOutputHint')}>
              <Segmented
                value={s.output}
                options={[
                  { label: k('btUsb'), value: 'usb' },
                  { label: 'Bluetooth', value: 'bluetooth' }
                ]}
                onChange={(v) => void act(api.setBluetooth({ output: String(v) }))}
              />
            </Row>
          </>
        )}
      </Section>
      {!!s?.paired?.length && (
        <Section title={k('btPaired')}>
          {s.paired.map((a) => (
            <Row key={a} label={<span className="font-mono text-[13px]">{a}</span>}>
              <IconButton
                aria-label={k('btForget')}
                title={k('btForget')}
                onClick={() => void act(api.forgetBluetooth(a))}
              >
                <Trash2Icon size={15} />
              </IconButton>
            </Row>
          ))}
        </Section>
      )}
    </>
  );
};
