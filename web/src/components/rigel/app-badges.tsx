import { Switch, Tooltip } from 'antd';
import clsx from 'clsx';
import {
  BluetoothIcon,
  ExternalLinkIcon,
  GlobeIcon,
  HardDriveIcon,
  KeyboardIcon,
  MonitorIcon,
  MonitorSmartphoneIcon,
  PlugIcon,
  RefreshCwIcon,
  SparklesIcon,
  TerminalIcon,
  WifiIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import type { RigelApp } from '@/api/rigel.ts';
import { StatusDot } from '@/components/rigel/surfaces.tsx';

// Types et permissions des applications Rigel, en icônes avec leur nom :
// le même langage que les tuiles de l'écran du boîtier.

export const typeIcons: Record<string, { icon: typeof MonitorIcon; key: string }> = {
  ecran: { icon: MonitorSmartphoneIcon, key: 'typeScreen' },
  service: { icon: RefreshCwIcon, key: 'typeService' },
  outils_ia: { icon: SparklesIcon, key: 'typeTools' },
  web: { icon: GlobeIcon, key: 'typeWeb' }
};

const permissionIcons: Record<string, { icon: typeof MonitorIcon; key: string }> = {
  mac_ssh: { icon: TerminalIcon, key: 'permMac' },
  ecran_mac: { icon: MonitorIcon, key: 'permScreen' },
  clavier_souris: { icon: KeyboardIcon, key: 'permKeyboard' },
  reseau: { icon: WifiIcon, key: 'permNetwork' },
  extension: { icon: PlugIcon, key: 'permExpansion' },
  bluetooth: { icon: BluetoothIcon, key: 'permBluetooth' },
  stockage: { icon: HardDriveIcon, key: 'permStorage' }
};

// Permissions que le pont du boîtier fait respecter (applis.go,
// PermissionsAppliquees) ; les autres sont seulement déclarées.
const enforcedPermissions = new Set(['mac_ssh', 'ecran_mac', 'clavier_souris']);

const chip =
  'inline-flex h-6 items-center gap-1.5 rounded-md border border-neutral-700/50 bg-neutral-800/50 px-2 text-[12px] text-neutral-300';

export const AppTypes = ({ types }: { types?: string[] }) => {
  const { t } = useTranslation();
  if (!types?.length) return null;
  return (
    <div className="flex flex-wrap gap-1.5">
      {types.map((type) => {
        const item = typeIcons[type];
        if (!item) return null;
        const Icon = item.icon;
        return (
          <span key={type} className={chip}>
            <Icon size={13} className="text-[var(--rigel-accent)]" />
            {t(`settings.rigelApps.${item.key}`)}
          </span>
        );
      })}
    </div>
  );
};

export const AppPermissions = ({ permissions }: { permissions?: string[] }) => {
  const { t } = useTranslation();
  if (!permissions?.length) return null;
  return (
    <div>
      <div className="mb-1.5 text-[12px] text-neutral-500">{t('settings.rigelApps.asks')}</div>
      <div className="flex flex-wrap gap-1.5">
        {permissions.map((permission) => {
          const item = permissionIcons[permission];
          if (!item) return null;
          const Icon = item.icon;
          const enforced = enforcedPermissions.has(permission);
          const label = (
            <span key={permission} className={clsx(chip, !enforced && 'border-dashed')}>
              <Icon size={13} />
              {t(`settings.rigelApps.${item.key}`)}
            </span>
          );
          return enforced ? (
            label
          ) : (
            <Tooltip key={permission} title={t('settings.rigelApps.declaredOnly')}>
              {label}
            </Tooltip>
          );
        })}
      </div>
    </div>
  );
};

type ServiceRowProps = {
  app: RigelApp;
  busy: boolean;
  onToggle: (enabled: boolean) => void;
};

// Service en arrière-plan : interrupteur et état réel vu par le superviseur.
export const AppService = ({ app, busy, onToggle }: ServiceRowProps) => {
  const { t } = useTranslation();
  if (!app.service) return null;
  const state = app.service.state;
  const label =
    state === 'running'
      ? t('settings.rigelApps.running')
      : state === 'waiting'
        ? t('settings.rigelApps.waiting')
        : t('settings.rigelApps.stopped');
  return (
    <div className="flex items-center justify-between gap-3 rounded-lg bg-neutral-800/40 px-3 py-2">
      <div className="flex min-w-0 items-center gap-2 text-[13px] text-neutral-300">
        <RefreshCwIcon size={14} className="shrink-0 text-[var(--rigel-accent)]" />
        <span className="truncate">{t('settings.rigelApps.background')}</span>
      </div>
      <div className="flex shrink-0 items-center gap-2.5">
        {app.enabled && (
          <Tooltip title={app.service.error || undefined}>
            <span className="flex items-center gap-1.5 text-[12px] text-neutral-400">
              <StatusDot tone={state === 'running' ? 'green' : 'amber'} />
              {label}
            </span>
          </Tooltip>
        )}
        <Switch size="small" checked={app.enabled} loading={busy} onChange={onToggle} />
      </div>
    </div>
  );
};

export const AppWebLink = ({ href }: { href?: string }) => {
  const { t } = useTranslation();
  if (!href) return null;
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer"
      className="inline-flex items-center gap-1.5 text-[13px] text-neutral-300 hover:text-neutral-50"
    >
      <ExternalLinkIcon size={13} />
      {t('settings.rigelApps.openPage')}
    </a>
  );
};
