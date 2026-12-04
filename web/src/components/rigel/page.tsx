import type { ReactNode } from 'react';
import clsx from 'clsx';
import {
  BadgeInfoIcon,
  BluetoothIcon,
  BookOpenIcon,
  BotIcon,
  CalendarClockIcon,
  CircleArrowUpIcon,
  ClipboardCheckIcon,
  LaptopIcon,
  MonitorIcon,
  MonitorSmartphoneIcon,
  NetworkIcon,
  PackageIcon,
  PaletteIcon,
  ScrollTextIcon,
  ServerIcon,
  SmartphoneIcon,
  TabletSmartphoneIcon,
  UsbIcon,
  UserRoundIcon,
  WorkflowIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { Card } from '@/components/rigel/surfaces.tsx';

// En-tête et sections des pages des Réglages (refonte du 02/12) : la même
// icône que la tuile de l'accueil, un titre net, puis des cartes au lieu des
// longues listes séparées par des traits.

const icons: Record<string, typeof MonitorIcon> = {
  about: BadgeInfoIcon,
  appearance: PaletteIcon,
  screen: MonitorIcon,
  kvmScreen: MonitorSmartphoneIcon,
  watch: CalendarClockIcon,
  automations: WorkflowIcon,
  guide: BookOpenIcon,
  bluetooth: BluetoothIcon,
  usb: UsbIcon,
  fleet: ServerIcon,
  reports: ClipboardCheckIcon,
  device: SmartphoneIcon,
  ai: BotIcon,
  apps: PackageIcon,
  remoteNetwork: NetworkIcon,
  update: CircleArrowUpIcon,
  devices: TabletSmartphoneIcon,
  mac: LaptopIcon,
  journal: ScrollTextIcon,
  account: UserRoundIcon
};

export const PageHeader = ({ tab, extra }: { tab: string; extra?: ReactNode }) => {
  const { t } = useTranslation();
  const Icon = icons[tab] ?? BadgeInfoIcon;
  return (
    <div className="rigel-page-header mb-5 flex items-center gap-3">
      <div className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-neutral-800/70 text-[var(--rigel-accent)]">
        <Icon size={22} strokeWidth={1.6} />
      </div>
      <div className="min-w-0 flex-1 truncate text-[19px] font-semibold tracking-tight text-neutral-50">
        {t(`settings.${tab}.title`)}
      </div>
      {extra}
    </div>
  );
};

// Section : petit titre facultatif, puis une carte qui garde les lignes de
// réglage existantes (24 px entre deux lignes).
export const Section = ({
  title,
  className,
  children
}: {
  title?: ReactNode;
  className?: string;
  children: ReactNode;
}) => (
  <div className="mt-2.5 first:mt-0">
    {title && (
      <div className="mb-2 mt-6 px-1 text-[12px] font-medium text-neutral-500">{title}</div>
    )}
    <Card className={clsx('flex flex-col space-y-6 p-4', className)}>{children}</Card>
  </div>
);
