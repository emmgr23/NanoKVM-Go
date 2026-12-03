import { useCallback, useEffect, useState, type ReactNode } from 'react';
import { Input, Segmented } from 'antd';
import {
  CableIcon,
  CheckIcon,
  CopyIcon,
  KeyboardIcon,
  KeyRoundIcon,
  LaptopIcon,
  PlugZapIcon,
  ShieldCheckIcon,
  TerminalIcon,
  UserRoundIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { KeyboardLayout, MacLink, MacTestResult, TrustLevel } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { Card, StatusDot } from '@/components/rigel/surfaces.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';

import { ClipboardFiles } from './clipboard-files.tsx';

// Lien avec le Mac par le câble USB (B5) : trois étapes numérotées, une
// carte chacune, puis un test qui montre ce que le Mac répond vraiment.

const buttonClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg border border-neutral-700/60 bg-neutral-800/60 px-3.5 text-[13px] font-medium text-neutral-200 transition-colors hover:border-neutral-500 hover:text-neutral-50 disabled:cursor-default disabled:opacity-50';
const primaryClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg bg-[var(--rigel-accent)] px-4 text-[13px] font-semibold text-[var(--rigel-on-accent)] transition-opacity hover:opacity-90 disabled:cursor-default disabled:opacity-50';

const Step = ({
  n,
  icon,
  text,
  children
}: {
  n: number;
  icon: ReactNode;
  text: string;
  children?: ReactNode;
}) => (
  <Card className="p-4">
    <div className="flex items-start gap-3">
      <div className="flex size-7 shrink-0 items-center justify-center rounded-full bg-neutral-700/50 text-[13px] font-semibold text-neutral-200">
        {n}
      </div>
      <div className="min-w-0 flex-1">
        <div className="flex items-center gap-2 text-[14px] leading-5 text-neutral-200">
          <span className="shrink-0 text-[var(--rigel-accent)]">{icon}</span>
          <span>{text}</span>
        </div>
        {children && <div className="mt-3">{children}</div>}
      </div>
    </div>
  </Card>
);

export const Mac = () => {
  const { t } = useTranslation();
  const [link, setLink] = useState<MacLink>();
  const [user, setUser] = useState('');
  const [copied, setCopied] = useState(false);
  const [testing, setTesting] = useState(false);
  const [result, setResult] = useState<MacTestResult>();
  const [error, setError] = useState('');
  const [layout, setLayout] = useState<KeyboardLayout>();
  const [typed, setTyped] = useState(false);
  const [trust, setTrustState] = useState<TrustLevel>();

  // Relu toutes les 2 s (03/12) : un changement fait sur l'écran du boîtier
  // apparaît ici sans recharger, comme l'écran suit déjà la page web (il relit
  // son état une fois par seconde).
  useEffect(() => {
    const lire = () =>
      api
        .getTrust()
        .then((rsp) => rsp.code === 0 && setTrustState(rsp.data.level as TrustLevel))
        .catch(() => {});
    lire();
    const minuterie = window.setInterval(lire, 2000);
    return () => window.clearInterval(minuterie);
  }, []);

  const chooseTrust = async (value: TrustLevel) => {
    const before = trust;
    setTrustState(value);
    const rsp = await api.setTrust(value);
    if (rsp.code !== 0) {
      setTrustState(before);
      feedback.error(rsp.msg);
    }
  };

  useEffect(() => {
    api
      .getKeyboardLayout()
      .then((rsp) => rsp.code === 0 && setLayout(rsp.data as KeyboardLayout))
      .catch(() => {});
  }, []);

  const chooseLayout = async (value: string) => {
    const rsp = await api.setKeyboardLayout(value);
    if (rsp.code === 0 && layout) setLayout({ ...layout, layout: value });
    else feedback.error(rsp.msg);
  };

  // Avant de taper dans le Mac, le bouton perd le focus (03/12) : si la page
  // est ouverte sur ce même Mac, l'espace tapé le recliquait et le test
  // repartait en boucle (20 fois de suite dans le journal d'Emm).
  const [typing, setTyping] = useState(false);
  const typeTest = async () => {
    lacherFocus();
    if (typing) return;
    setTyping(true);
    try {
      const rsp = await api.typeKeyboardTest();
      if (rsp.code !== 0) {
        feedback.error(rsp.msg);
        return;
      }
      setTyped(true);
      window.setTimeout(() => setTyped(false), 2000);
    } finally {
      setTyping(false);
    }
  };

  const load = useCallback(async () => {
    const rsp = await api.getMacLink();
    if (rsp.code === 0) {
      setLink(rsp.data as MacLink);
      setUser((rsp.data as MacLink).user);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  // Presse-papiers : l'API moderne n'existe qu'en HTTPS ; en HTTP direct
  // (adresse tapée sans https://), copie par une zone de texte cachée.
  const copy = async () => {
    if (!link) return;
    let done = false;
    try {
      if (window.isSecureContext && navigator.clipboard) {
        await navigator.clipboard.writeText(link.install);
        done = true;
      }
    } catch {
      done = false;
    }
    if (!done) {
      const area = document.createElement('textarea');
      area.value = link.install;
      area.setAttribute('readonly', '');
      area.style.position = 'fixed';
      area.style.opacity = '0';
      document.body.appendChild(area);
      area.select();
      done = document.execCommand('copy');
      area.remove();
    }
    if (done) {
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    } else {
      feedback.error(t('settings.rigelApps.macCopy'));
    }
  };

  const test = async () => {
    setTesting(true);
    setError('');
    setResult(undefined);
    try {
      if (user.trim() && user.trim() !== link?.user) {
        const saved = await api.setMacUser(user.trim());
        if (saved.code !== 0) {
          setError(saved.msg);
          return;
        }
      }
      const rsp = await api.testMacLink();
      if (rsp.code === 0) setResult(rsp.data as MacTestResult);
      else setError(rsp.msg);
      await load();
    } finally {
      setTesting(false);
    }
  };

  // C2 : le boîtier tape la commande dans le Terminal du Mac (Spotlight),
  // puis lance le même test. Le nom d'utilisateur est enregistré avant.
  const autoSetup = async () => {
    lacherFocus();
    setTesting(true);
    setError('');
    setResult(undefined);
    try {
      if (user.trim() && user.trim() !== link?.user) {
        const saved = await api.setMacUser(user.trim());
        if (saved.code !== 0) {
          setError(saved.msg);
          return;
        }
      }
      const rsp = await api.autoSetupMac();
      if (rsp.code !== 0) setError(rsp.msg);
      else if (rsp.data.test) setResult(rsp.data.test as MacTestResult);
      else setError(rsp.data.error);
      await load();
    } finally {
      setTesting(false);
    }
  };

  const forget = async () => {
    await api.forgetMacHostKey();
    await load();
  };

  const lines = result?.output.trim().split('\n') ?? [];

  return (
    // « contents » : les cartes sont des enfants directs de la zone des
    // réglages, qui peut les ranger sur deux colonnes (03/12).
    <div className="contents [&>*]:mb-2.5 [&>*]:break-inside-avoid">
      <div className="rigel-page-header mb-5 flex items-center gap-3">
        <div className="flex size-11 items-center justify-center rounded-xl bg-neutral-800/70 text-[var(--rigel-accent)]">
          <LaptopIcon size={22} strokeWidth={1.6} />
        </div>
        <div className="min-w-0">
          <div className="text-[19px] font-semibold tracking-tight text-neutral-50">
            {t('settings.rigelApps.macTitle')}
          </div>
          <div className="text-[13px] text-neutral-500">{t('settings.rigelApps.macIntro')}</div>
        </div>
      </div>

      {link && !link.ip && (
        <div className="flex items-center gap-2 px-1 pb-1 text-[13px] text-amber-400">
          <CableIcon size={14} />
          {t('settings.rigelApps.macNoComputer')}
        </div>
      )}

      <Step n={1} icon={<PlugZapIcon size={16} />} text={t('settings.rigelApps.macStep1')} />

      <Step n={2} icon={<TerminalIcon size={16} />} text={t('settings.rigelApps.macStep2')}>
        <div className="relative">
          <pre className="m-0 box-border max-h-28 overflow-auto whitespace-pre-wrap break-all rounded-lg border border-neutral-700/50 bg-neutral-950/60 p-3 pr-24 font-mono text-[11.5px] leading-5 text-neutral-300">
            {link?.install ?? '…'}
          </pre>
          <ButtonBase className={`${buttonClass} absolute right-2 top-2 h-8`} onClick={copy}>
            {copied ? <CheckIcon size={14} /> : <CopyIcon size={14} />}
            {copied ? t('settings.rigelApps.macCopied') : t('settings.rigelApps.macCopy')}
          </ButtonBase>
        </div>
        <div className="mt-3 flex flex-wrap items-center gap-3">
          <ButtonBase
            className={buttonClass}
            onClick={autoSetup}
            disabled={testing || !(user.trim() || link?.user)}
          >
            <KeyboardIcon size={15} />
            {t('settings.rigelKvm.macAuto')}
          </ButtonBase>
          <span className="min-w-0 flex-1 text-[12px] text-neutral-500">
            {t('settings.rigelKvm.macAutoHint')}
          </span>
        </div>
      </Step>

      <Step n={3} icon={<UserRoundIcon size={16} />} text={t('settings.rigelApps.macStep3')}>
        <div className="flex flex-wrap items-center gap-2">
          <Input
            className="h-9 max-w-[240px] flex-1 bg-neutral-800"
            value={user}
            maxLength={64}
            placeholder="emm"
            onChange={(e) => setUser(e.target.value)}
            onPressEnter={() => void test()}
          />
          <ButtonBase className={primaryClass} onClick={test} disabled={testing || !user.trim()}>
            {t('settings.rigelApps.macTest')}
          </ButtonBase>
        </div>
      </Step>

      {(result || error) && (
        <Card className="p-4">
          {result ? (
            <div className="flex items-start gap-3">
              <StatusDot tone="green" />
              <div className="-mt-1 min-w-0">
                <div className="text-[14px] font-medium text-neutral-100">
                  {t('settings.rigelApps.macOk')} · {result.ms} ms
                </div>
                <div className="mt-0.5 text-[13px] text-neutral-400">{lines.join(' · ')}</div>
              </div>
            </div>
          ) : (
            <div className="text-[13px] text-red-400">{error}</div>
          )}
        </Card>
      )}

      <ClipboardFiles ready={!!link?.user} />

      {trust && (
        <Card className="mt-6 p-4">
          <div className="flex flex-col gap-3">
            <div className="flex items-center gap-2 text-[14px] text-neutral-200">
              <ShieldCheckIcon size={16} className="text-[var(--rigel-accent)]" />
              {t('settings.rigelKvm.trust')}
            </div>
            <Segmented<TrustLevel>
              block
              value={trust}
              onChange={chooseTrust}
              options={[
                { value: 'lecture', label: t('settings.rigelKvm.trustRead') },
                { value: 'approuve', label: t('settings.rigelKvm.trustApprove') },
                { value: 'autonome', label: t('settings.rigelKvm.trustAuto') }
              ]}
            />
          </div>
        </Card>
      )}

      {layout && (
        <Card className="mt-6 p-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2 text-[14px] text-neutral-200">
              <KeyboardIcon size={16} className="text-[var(--rigel-accent)]" />
              {t('settings.rigelApps.kbTitle')}
            </div>
            <Segmented
              value={layout.layout}
              onChange={(value) => void chooseLayout(String(value))}
              options={[
                { value: 'us', label: t('settings.rigelApps.kbUs') },
                { value: 'fr-mac', label: t('settings.rigelApps.kbFr') }
              ]}
            />
          </div>
          <div className="mt-3 text-[12px] leading-5 text-neutral-500">
            {t('settings.rigelApps.kbHint')}
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-2">
            <code className="box-border min-w-0 flex-1 break-all rounded-lg border border-neutral-700/50 bg-neutral-950/60 px-3 py-2 font-mono text-[12px] text-neutral-300">
              {layout.test}
            </code>
            <ButtonBase className={buttonClass} disabled={typing} onClick={typeTest}>
              {typed ? <CheckIcon size={14} /> : <KeyboardIcon size={14} />}
              {typed ? t('settings.rigelApps.kbSent') : t('settings.rigelApps.kbTest')}
            </ButtonBase>
          </div>
        </Card>
      )}

      {link?.host_key && (
        <div className="flex flex-wrap items-center justify-between gap-2 px-1 pt-3 text-[12px] text-neutral-500">
          <span className="flex min-w-0 items-center gap-1.5">
            <KeyRoundIcon size={13} className="shrink-0" />
            <span className="shrink-0">{t('settings.rigelApps.macHostKey')}</span>
            <span className="truncate font-mono">{link.host_key}</span>
          </span>
          <ButtonBase
            className="text-[12px] text-neutral-500 underline-offset-2 hover:text-neutral-200 hover:underline"
            onClick={forget}
          >
            {t('settings.rigelApps.macForget')}
          </ButtonBase>
        </div>
      )}
    </div>
  );
};

// Le focus quitte la page des réglages avant toute frappe dans le Mac.
function lacherFocus() {
  const actif = document.activeElement;
  if (actif instanceof HTMLElement) actif.blur();
}
