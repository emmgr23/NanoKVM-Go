import { useState, type ReactNode } from 'react';
import { Tooltip } from 'antd';
import clsx from 'clsx';
import { useAtom, useSetAtom } from 'jotai';
import { ActivityIcon, PlayIcon, ScanTextIcon, ZapIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { RigelMacro } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { rigelStatsOpenAtom, rigelTextSelectingAtom } from '@/jotai/rigel-tools.ts';
import { isSettingsOpenAtom, settingTabAtom } from '@/jotai/settings.ts';
import { MenuItem } from '@/components/menu-item.tsx';

// Outils Rigel du menu de la page KVM (04/12) : lire le texte d'une zone,
// jouer une macro, qualité de la connexion.

const toggleClass =
  'flex h-[30px] w-[30px] cursor-pointer items-center justify-center rounded text-neutral-300 hover:bg-neutral-700/80 hover:text-white';

function Toggle({
  title,
  active,
  onClick,
  children
}: {
  title: string;
  active: boolean;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <Tooltip title={title} placement="bottom" mouseEnterDelay={0.6}>
      <div
        role="button"
        tabIndex={0}
        aria-pressed={active}
        aria-label={title}
        className={clsx(toggleClass, active && 'bg-neutral-700/80 text-white')}
        onClick={onClick}
        onKeyDown={(e) => {
          if (e.key !== 'Enter' && e.key !== ' ') return;
          e.preventDefault();
          onClick();
        }}
      >
        {children}
      </div>
    </Tooltip>
  );
}

export const ScreenText = () => {
  const { t } = useTranslation();
  const [selecting, setSelecting] = useAtom(rigelTextSelectingAtom);
  return (
    <Toggle
      title={t('settings.rigelKvm.textMenu')}
      active={selecting}
      onClick={() => setSelecting((v) => !v)}
    >
      <ScanTextIcon size={18} />
    </Toggle>
  );
};

export const ConnectionStatsToggle = () => {
  const { t } = useTranslation();
  const [open, setOpen] = useAtom(rigelStatsOpenAtom);
  return (
    <Toggle title={t('settings.rigelKvm.stats')} active={open} onClick={() => setOpen((v) => !v)}>
      <ActivityIcon size={18} />
    </Toggle>
  );
};

export const Macros = () => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [macros, setMacrosState] = useState<RigelMacro[]>([]);
  const [busy, setBusy] = useState('');
  const setSettingsOpen = useSetAtom(isSettingsOpenAtom);
  const setSettingTab = useSetAtom(settingTabAtom);

  function load(open: boolean) {
    if (!open) return;
    api
      .getMacros()
      .then((rsp) => rsp.code === 0 && setMacrosState((rsp.data ?? []) as RigelMacro[]))
      .catch(() => {});
  }

  async function play(m: RigelMacro) {
    setBusy(m.id);
    const rsp = await api.runMacro(m.id).catch(() => undefined);
    setBusy('');
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
  }

  const content = (
    <div className="flex w-[240px] flex-col gap-1 p-1">
      <div className="px-2 pb-1 pt-0.5 text-[12px] font-semibold uppercase tracking-wide text-neutral-400">
        {k('macros')}
      </div>
      {macros.length === 0 && (
        <div className="px-2 py-1.5 text-[13px] text-neutral-400">{k('macroMenuEmpty')}</div>
      )}
      {macros.map((m) => (
        <button
          key={m.id}
          disabled={busy !== ''}
          className="flex h-9 cursor-pointer items-center gap-2 rounded-lg border-0 bg-transparent px-2 text-left font-[inherit] text-[13.5px] text-neutral-200 hover:bg-neutral-700/60 disabled:cursor-default disabled:opacity-60"
          onClick={() => void play(m)}
        >
          <PlayIcon size={14} className="shrink-0 text-sky-400" />
          <span className="truncate">{m.name}</span>
        </button>
      ))}
      <button
        className="mt-1 h-8 cursor-pointer rounded-lg border-0 bg-neutral-800 px-2 font-[inherit] text-[12.5px] text-neutral-300 hover:bg-neutral-700 hover:text-white"
        onClick={() => {
          setSettingTab('automations');
          setSettingsOpen(true);
        }}
      >
        {k('autoTitle')}
      </button>
    </div>
  );

  return (
    <MenuItem
      title={k('macros')}
      icon={<ZapIcon size={18} />}
      content={content}
      onOpenChange={load}
    />
  );
};
