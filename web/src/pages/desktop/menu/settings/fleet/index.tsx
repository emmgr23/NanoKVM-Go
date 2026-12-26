import { useCallback, useEffect, useState } from 'react';
import { Input } from 'antd';
import {
  CopyIcon,
  KeyRoundIcon,
  MonitorOffIcon,
  PlusIcon,
  RefreshCwIcon,
  SendIcon,
  Trash2Icon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { FleetState } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { Dot, IconButton, Notice, RButton, Row } from '@/components/rigel/controls.tsx';
import { PageHeader, Section } from '@/components/rigel/page.tsx';

// Flotte (04/12) : les autres KVM Rigel, chacun branché à son ordinateur.
// Même clé de flotte sur tous ; on ajoute un KVM par son adresse (réseau
// local, Tailscale ou NetBird), il nous ajoute en retour. Vignette de son écran
// relue toutes les 5 s et texte à taper chez lui ; le texte lu sur l'écran
// de ce KVM s'envoie à un autre depuis la sélection de texte de la page KVM.

const vignetteMs = 5000;

export const Fleet = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const [s, setS] = useState<FleetState | null>(null);
  const [busy, setBusy] = useState(false);
  const [name, setName] = useState('');
  const [keyInput, setKeyInput] = useState('');
  const [address, setAddress] = useState('');
  const [texts, setTexts] = useState<Record<string, string>>({});
  const [tick, setTick] = useState(0);
  // Vignettes en erreur (pair injoignable, pas de signal) : un pictogramme à la place.
  const [broken, setBroken] = useState<Record<string, boolean>>({});

  const load = useCallback((refresh = false) => {
    api
      .getFleet(refresh)
      .then((rsp: any) => {
        if (rsp?.code !== 0) return;
        setS(rsp.data);
        setName((n) => n || rsp.data.name);
      })
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    load(true);
    const id = window.setInterval(() => setTick((v) => v + 1), vignetteMs);
    return () => window.clearInterval(id);
  }, [load]);

  async function act(p: Promise<any>, ok?: string) {
    setBusy(true);
    const rsp = await p.catch(() => undefined);
    setBusy(false);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return false;
    }
    if (rsp.data?.peers !== undefined) setS(rsp.data);
    if (ok) feedback.success(ok);
    return true;
  }

  async function copyKey() {
    const rsp = await api.getFleetKey().catch(() => undefined);
    if (rsp?.code !== 0 || !rsp.data.key) return;
    await navigator.clipboard.writeText(rsp.data.key).catch(() => undefined);
    feedback.success(k('copied'));
  }

  const peers = s?.peers ?? [];

  return (
    <>
      <PageHeader
        tab="fleet"
        extra={
          <IconButton
            aria-label={k('fleetRefresh')}
            title={k('fleetRefresh')}
            onClick={() => load(true)}
          >
            <RefreshCwIcon size={16} />
          </IconButton>
        }
      />
      <Section>
        <div className="text-[12px] leading-relaxed text-neutral-500">{k('fleetHint')}</div>
        <Row label={k('fleetName')}>
          <Input
            className="w-48"
            value={name}
            maxLength={40}
            onChange={(e) => setName(e.target.value)}
            onBlur={() => name && name !== s?.name && void act(api.setFleetKey({ name }))}
          />
        </Row>
        <Row label={k('fleetKey')} hint={s?.key_set ? k('fleetKeySet') : k('fleetKeyNone')}>
          {s?.key_set ? (
            <RButton onClick={() => void copyKey()}>
              <CopyIcon size={15} />
              {k('fleetCopyKey')}
            </RButton>
          ) : (
            <RButton disabled={busy} onClick={() => void act(api.setFleetKey({ generate: true }))}>
              <KeyRoundIcon size={15} />
              {k('fleetNewKey')}
            </RButton>
          )}
        </Row>
        <div className="flex gap-2">
          <Input.Password
            placeholder={k('fleetPasteKey')}
            value={keyInput}
            onChange={(e) => setKeyInput(e.target.value)}
          />
          <RButton
            disabled={busy || keyInput.trim().length !== 64}
            onClick={() =>
              void act(api.setFleetKey({ key: keyInput.trim() })).then(
                (ok) => ok && setKeyInput('')
              )
            }
          >
            {k('save')}
          </RButton>
        </div>
      </Section>

      <Section title={k('fleetKvms')}>
        <div className="flex gap-2">
          <Input
            placeholder={k('fleetAddress')}
            value={address}
            disabled={!s?.key_set}
            onChange={(e) => setAddress(e.target.value)}
            onPressEnter={() =>
              address && void act(api.addFleetPeer(address)).then((ok) => ok && setAddress(''))
            }
          />
          <RButton
            disabled={busy || !address || !s?.key_set}
            onClick={() => void act(api.addFleetPeer(address)).then((ok) => ok && setAddress(''))}
          >
            <PlusIcon size={15} />
            {k('fleetAdd')}
          </RButton>
        </div>
        {!peers.length && <Notice>{k('fleetNone')}</Notice>}
        {peers.map((p) => (
          <div
            key={p.id}
            className="flex gap-3 border-0 border-t border-solid border-neutral-800 pt-4"
          >
            {p.online && !broken[p.id] ? (
              <img
                alt=""
                src={`${api.fleetScreenUrl(p.id)}?t=${tick}`}
                className="aspect-video w-40 shrink-0 rounded-md bg-neutral-800 object-contain"
                onError={() => setBroken((v) => ({ ...v, [p.id]: true }))}
              />
            ) : (
              <div className="flex aspect-video w-40 shrink-0 items-center justify-center rounded-md bg-neutral-800 text-neutral-600">
                <MonitorOffIcon size={20} />
              </div>
            )}
            <div className="flex min-w-0 flex-1 flex-col gap-2">
              <div className="flex items-center gap-2">
                <Dot tone={p.online ? 'ok' : 'bad'} />
                <span className="truncate text-[14px] text-neutral-100">{p.name || p.address}</span>
                <span className="ml-auto" />
                <IconButton
                  aria-label={k('remove')}
                  title={k('remove')}
                  onClick={() => void act(api.removeFleetPeer(p.id))}
                >
                  <Trash2Icon size={15} />
                </IconButton>
              </div>
              <div className="truncate text-[12px] text-neutral-500">
                {[p.computer, p.address, p.version].filter(Boolean).join(' · ')}
              </div>
              <div className="flex gap-2">
                <Input
                  size="small"
                  placeholder={k('fleetTypeHere')}
                  value={texts[p.id] ?? ''}
                  onChange={(e) => setTexts((v) => ({ ...v, [p.id]: e.target.value }))}
                />
                <IconButton
                  aria-label={k('typeIt')}
                  title={k('typeIt')}
                  disabled={!texts[p.id]}
                  onClick={() =>
                    void act(api.fleetType(p.id, texts[p.id] ?? '')).then(
                      (ok) => ok && setTexts((v) => ({ ...v, [p.id]: '' }))
                    )
                  }
                >
                  <SendIcon size={15} />
                </IconButton>
              </div>
            </div>
          </div>
        ))}
      </Section>
    </>
  );
};
