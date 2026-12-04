import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react';
import { Badge, Modal, Tooltip } from 'antd';
import clsx from 'clsx';
import { useAtom, useSetAtom, useStore } from 'jotai';
import {
  ArrowLeftIcon,
  BadgeInfoIcon,
  BluetoothIcon,
  BookOpenIcon,
  BotIcon,
  CalendarClockIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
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
  SettingsIcon,
  SmartphoneIcon,
  TabletSmartphoneIcon,
  UsbIcon,
  UserRoundIcon,
  WorkflowIcon,
  XIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/application.ts';
import * as rigelApi from '@/api/rigel.ts';
import * as ls from '@/lib/localstorage.ts';
import { isMockedDevelopment } from '@/lib/runtime-mode.ts';
import { isNewerVersion } from '@/lib/version.ts';
import { isKeyboardEnableAtom } from '@/jotai/keyboard.ts';
import {
  isSettingsDetailOpenAtom,
  isSettingsOpenAtom,
  settingTabAtom,
  submenuOpenCountAtom,
  type SettingTab
} from '@/jotai/settings.ts';
import { useResponsiveDevice } from '@/hooks/useResponsiveDevice.ts';
import { SectionLabel, Tile } from '@/components/rigel/surfaces.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';
import { ScrollArea } from '@/components/ui/scroll-area.tsx';

import { About } from './about';
import { Account } from './account';
import { AI } from './ai';
import { Appearance } from './appearance';
import { Apps } from './apps';
import { Automations } from './automations';
import { Bluetooth } from './bluetooth';
import { Device } from './device';
import { Devices } from './devices';
import { Fleet } from './fleet';
import { Guide } from './guide';
import { Journal } from './journal';
import { KvmScreen } from './kvm-screen';
import { Mac } from './mac';
import { RemoteNetwork } from './remote-network';
import { Reports } from './reports';
import { Screen } from './screen';
import { Update } from './update';
import { Usb } from './usb';
import { Watch } from './watch';

const mobileIconButtonClass =
  'flex size-9 items-center justify-center rounded bg-transparent text-neutral-300 transition-colors enabled:hover:bg-neutral-700 enabled:hover:text-white enabled:active:bg-neutral-600/70';

type SettingsProps = {
  tooltipPlacement?: 'top' | 'bottom' | 'left' | 'right';
};

export const Settings = ({ tooltipPlacement = 'bottom' }: SettingsProps) => {
  const { t } = useTranslation();
  const responsiveDevice = useResponsiveDevice();
  const store = useStore();

  const [isSettingsOpen, setIsSettingsOpen] = useAtom(isSettingsOpenAtom);
  const [isMobileDetailOpen, setIsMobileDetailOpen] = useAtom(isSettingsDetailOpenAtom);
  const [settingTab, setSettingTab] = useAtom(settingTabAtom);
  const setIsKeyboardEnable = useSetAtom(isKeyboardEnableAtom);
  const setSubmenuOpenCount = useSetAtom(submenuOpenCountAtom);

  const [isLocked, setIsLocked] = useState(false);

  const [isUpdateAvailable, setIsUpdateAvailable] = useState(false);
  // Accueil des Réglages en tuiles (refonte du 01/12), comme l'écran du
  // boîtier ; une tuile ouvre sa page. Un lien direct vers un onglet (mode
  // démo, ou un autre écran qui choisit l'onglet) ouvre la page tout de suite.
  const [onHome, setOnHome] = useState(() => !window.location.hash.includes('mockTarget='));
  const previousTab = useRef(settingTab);
  useEffect(() => {
    if (previousTab.current !== settingTab) setOnHome(false);
    previousTab.current = settingTab;
  }, [settingTab]);
  // Point vert sur Appareils associés quand l'un d'eux est en ligne.
  const [deviceOnline, setDeviceOnline] = useState(false);
  useEffect(() => {
    if (!isSettingsOpen) return;
    rigelApi
      .getDevices()
      .then((rsp: any) => {
        const list: Array<{ online: boolean }> = rsp?.data?.devices ?? [];
        setDeviceOnline(rsp?.code === 0 && list.some((d) => d.online));
      })
      .catch(() => setDeviceOnline(false));
  }, [isSettingsOpen]);
  const tabs: Array<{ id: SettingTab; icon: ReactNode; component: ReactNode }> = [
    { id: 'about', icon: <BadgeInfoIcon size={22} strokeWidth={1.6} />, component: <About /> },
    {
      id: 'appearance',
      icon: <PaletteIcon size={22} strokeWidth={1.6} />,
      component: <Appearance />
    },
    { id: 'screen', icon: <MonitorIcon size={22} strokeWidth={1.6} />, component: <Screen /> },
    {
      id: 'kvmScreen',
      icon: <MonitorSmartphoneIcon size={22} strokeWidth={1.6} />,
      component: <KvmScreen />
    },
    { id: 'device', icon: <SmartphoneIcon size={22} strokeWidth={1.6} />, component: <Device /> },
    { id: 'ai', icon: <BotIcon size={22} strokeWidth={1.6} />, component: <AI /> },
    { id: 'apps', icon: <PackageIcon size={22} strokeWidth={1.6} />, component: <Apps /> },
    {
      id: 'remoteNetwork',
      icon: <NetworkIcon size={22} strokeWidth={1.6} />,
      component: <RemoteNetwork setIsLocked={setIsLocked} />
    },
    {
      id: 'update',
      icon: <CircleArrowUpIcon size={22} strokeWidth={1.6} />,
      component: <Update setIsLocked={setIsLocked} />
    },
    {
      id: 'devices',
      icon: <TabletSmartphoneIcon size={22} strokeWidth={1.6} />,
      component: <Devices />
    },
    { id: 'mac', icon: <LaptopIcon size={22} strokeWidth={1.6} />, component: <Mac /> },
    { id: 'watch', icon: <CalendarClockIcon size={22} strokeWidth={1.6} />, component: <Watch /> },
    {
      id: 'automations',
      icon: <WorkflowIcon size={22} strokeWidth={1.6} />,
      component: <Automations />
    },
    { id: 'guide', icon: <BookOpenIcon size={22} strokeWidth={1.6} />, component: <Guide /> },
    {
      id: 'bluetooth',
      icon: <BluetoothIcon size={22} strokeWidth={1.6} />,
      component: <Bluetooth />
    },
    { id: 'usb', icon: <UsbIcon size={22} strokeWidth={1.6} />, component: <Usb /> },
    { id: 'fleet', icon: <ServerIcon size={22} strokeWidth={1.6} />, component: <Fleet /> },
    {
      id: 'reports',
      icon: <ClipboardCheckIcon size={22} strokeWidth={1.6} />,
      component: <Reports />
    },
    {
      id: 'journal',
      icon: <ScrollTextIcon size={22} strokeWidth={1.6} />,
      component: <Journal />
    },
    { id: 'account', icon: <UserRoundIcon size={22} strokeWidth={1.6} />, component: <Account /> }
  ];

  useEffect(() => {
    if (import.meta.env.DEV && isMockedDevelopment(import.meta.env.MODE, import.meta.env.DEV)) {
      let cancelled = false;
      // The bootstrap pre-seeds Jotai before React renders. Reapply against the
      // mounted store as well because Settings is lazy-loaded with the menu tree.
      void import('@/mocks/target.ts').then(({ applyMockTarget }) => {
        if (!cancelled) applyMockTarget(window.location.hash, store);
      });
      return () => {
        cancelled = true;
      };
    }
  }, [store]);

  useEffect(() => {
    const skip = ls.getSkipUpdate();
    if (!skip) {
      checkForUpdates();
    }
  }, []);

  function checkForUpdates() {
    api.getVersion().then((rsp: any) => {
      if (rsp.code !== 0) {
        return;
      }

      if (isNewerVersion(rsp.data.latest, rsp.data.current)) {
        setIsUpdateAvailable(true);
      }
    });
  }

  function changeTab(tab: SettingTab) {
    if (isLocked) {
      return;
    }

    setSettingTab(tab);
    setOnHome(false);

    if (isUpdateAvailable && tab === 'update') {
      setIsUpdateAvailable(false);
      ls.setSkipUpdate(true);
    }
  }

  function openMobileDetail(tab: SettingTab) {
    changeTab(tab);

    if (!isLocked) {
      setIsMobileDetailOpen(true);
    }
  }

  function openModal() {
    setOnHome(true);
    setIsSettingsOpen(true);
    setIsMobileDetailOpen(false);
    setIsKeyboardEnable(false);
    setSubmenuOpenCount((count) => count + 1);
  }

  function closeModal() {
    if (isLocked) {
      return;
    }

    setIsKeyboardEnable(true);
    setIsSettingsOpen(false);
    setIsMobileDetailOpen(false);
    setSettingTab('about');
    setSubmenuOpenCount((count) => Math.max(0, count - 1));
  }

  const activeTab = tabs.find((tab) => tab.id === settingTab) ?? tabs[0];

  // Quatre groupes, dans l'ordre d'usage : réglages du boîtier, accès à
  // distance, outils, puis système. Un onglet oublié ici tombe dans Système
  // pour ne jamais disparaître du menu.
  const groupOrder: Array<{
    id: 'general' | 'connection' | 'tools' | 'system';
    ids: SettingTab[];
  }> = [
    {
      id: 'general',
      ids: ['guide', 'about', 'appearance', 'screen', 'kvmScreen', 'device', 'usb', 'bluetooth']
    },
    { id: 'connection', ids: ['remoteNetwork', 'devices', 'mac', 'watch', 'fleet'] },
    { id: 'tools', ids: ['ai', 'automations', 'reports', 'apps'] },
    { id: 'system', ids: ['update', 'journal', 'account'] }
  ];
  const placed = new Set(groupOrder.flatMap((g) => g.ids));
  const groupedTabs = groupOrder.map((g) => ({
    id: g.id,
    tabs: [
      ...g.ids.map((id) => tabs.find((tab) => tab.id === id)).filter((tab) => tab !== undefined),
      ...(g.id === 'system' ? tabs.filter((tab) => !placed.has(tab.id)) : [])
    ]
  }));
  const isMobileSettingsLayout = responsiveDevice.isMobilePortrait;

  const renderTabTitle = (tab: (typeof tabs)[number], className?: string) => {
    if (isUpdateAvailable && tab.id === 'update') {
      return (
        <Badge className="max-w-full" dot color="blue" offset={[6, 3]}>
          <span className={className}>{t(`settings.${tab.id}.title`)}</span>
        </Badge>
      );
    }

    return <span className={className}>{t(`settings.${tab.id}.title`)}</span>;
  };

  const renderDesktopModal = () => (
    <Modal
      open={isSettingsOpen}
      width={'94%'}
      centered={true}
      footer={null}
      destroyOnHidden={true}
      onCancel={closeModal}
      style={{ maxWidth: '1240px' }}
      styles={{ content: { padding: 0 } }}
    >
      {/* Refonte du 01/12 : accueil en tuiles à icône rangées en quatre
          groupes, comme les Réglages de l'écran du boîtier ; une tuile ouvre
          sa page, avec un retour en haut à gauche. Depuis le 03/12 (demande
          d'Emm : tout voir sans faire défiler) : cinq tuiles par ligne sur
          760 px ; la fenêtre prend 92 % de la hauteur et jusqu'à 1240 px de
          large, et une page trop haute passe sur deux colonnes (AutoColumns). L'accueil (titre et quatre
          groupes d'une ligne) mesure 673 px au rendu : il tient sans
          défilement dès que la fenêtre fait 732 px de haut (92 %). */}
      <div className="flex h-[92vh] flex-col overflow-hidden rounded-lg border border-neutral-700/60 bg-neutral-900">
        {onHome ? (
          <ScrollArea className="h-full min-h-0 flex-1">
            <div className="mx-auto box-border w-full max-w-[760px] px-8 pb-10 pt-8">
              <div className="mb-6 text-[19px] font-semibold tracking-tight text-neutral-50">
                {t('settings.title')}
              </div>
              {groupedTabs.map((group) => (
                <div key={group.id} className="[&:first-of-type>div:first-child]:mt-0">
                  <SectionLabel>{t(`settings.groups.${group.id}`)}</SectionLabel>
                  <div className="grid grid-cols-3 gap-2.5 md:grid-cols-5">
                    {group.tabs.map((tab) => (
                      <Tile
                        key={tab.id}
                        icon={tab.icon}
                        label={t(`settings.${tab.id}.title`)}
                        dot={
                          tab.id === 'update' && isUpdateAvailable
                            ? 'blue'
                            : tab.id === 'devices' && deviceOnline
                              ? 'green'
                              : undefined
                        }
                        onClick={() => changeTab(tab.id)}
                      />
                    ))}
                  </div>
                </div>
              ))}
            </div>
          </ScrollArea>
        ) : (
          <>
            <div className="flex h-12 shrink-0 items-center px-3">
              <ButtonBase
                className="flex h-8 items-center gap-1 rounded-md pl-1 pr-2.5 text-[13px] text-neutral-400 transition-colors hover:bg-neutral-800 hover:text-neutral-100"
                onClick={() => !isLocked && setOnHome(true)}
                disabled={isLocked}
              >
                <ChevronLeftIcon size={17} aria-hidden="true" />
                <span>{t('settings.title')}</span>
              </ButtonBase>
            </div>
            <AutoColumns
              key={activeTab.id}
              single={
                activeTab.id === 'journal' ||
                activeTab.id === 'apps' ||
                activeTab.id === 'automations' ||
                activeTab.id === 'guide' ||
                activeTab.id === 'fleet' ||
                activeTab.id === 'reports'
              }
            >
              {activeTab.component}
            </AutoColumns>
          </>
        )}
      </div>
    </Modal>
  );

  const renderMobileModal = () => (
    <Modal
      open={isSettingsOpen}
      width="100%"
      centered={false}
      footer={null}
      closable={false}
      destroyOnHidden={true}
      onCancel={closeModal}
      style={{ top: 8, maxWidth: '100vw', padding: '0 8px' }}
      styles={{
        content: { padding: 0, overflow: 'hidden' },
        body: { height: 'calc(100dvh - 16px)' }
      }}
    >
      <div className="flex h-full min-h-0 flex-col overflow-hidden rounded-lg bg-neutral-900 outline outline-1 outline-neutral-700">
        <div className="flex h-12 shrink-0 items-center justify-between border-b border-neutral-700/80 bg-neutral-800 px-3">
          {isMobileDetailOpen ? (
            <ButtonBase
              className={mobileIconButtonClass}
              onClick={() => setIsMobileDetailOpen(false)}
              disabled={isLocked}
              aria-label={t('settings.back')}
            >
              <ArrowLeftIcon size={19} aria-hidden="true" />
            </ButtonBase>
          ) : (
            <div className="size-9" />
          )}

          <div className="min-w-0 truncate px-2 text-base font-medium text-neutral-100">
            {isMobileDetailOpen ? t(`settings.${activeTab.id}.title`) : t('settings.title')}
          </div>

          <ButtonBase
            className={mobileIconButtonClass}
            onClick={closeModal}
            disabled={isLocked}
            aria-label={t('settings.close')}
          >
            <XIcon size={19} aria-hidden="true" />
          </ButtonBase>
        </div>

        {isMobileDetailOpen ? (
          <ScrollArea className="min-h-0 flex-1 bg-neutral-900 px-4">
            <div className="mx-auto w-full max-w-[620px] pb-10 pt-5">
              <>{activeTab.component}</>
            </div>
          </ScrollArea>
        ) : (
          <ScrollArea className="min-h-0 flex-1 bg-neutral-900 px-2 py-2">
            <div className="space-y-1 pb-3">
              {tabs.map((tab) => (
                <ButtonBase
                  key={tab.id}
                  aria-current={tab.id === settingTab ? 'page' : undefined}
                  className={clsx(
                    'flex h-12 w-full items-center rounded px-3 text-left transition-colors enabled:active:bg-neutral-700/70 enabled:active:text-white',
                    tab.id === settingTab
                      ? 'bg-neutral-800 text-white'
                      : 'bg-transparent text-neutral-200 enabled:hover:bg-neutral-800/80'
                  )}
                  onClick={() => openMobileDetail(tab.id)}
                  disabled={isLocked}
                >
                  <span
                    aria-hidden="true"
                    className="flex size-8 shrink-0 items-center justify-center text-neutral-300 [&_svg]:size-[18px]"
                  >
                    {tab.icon}
                  </span>
                  <span className="min-w-0 flex-1 overflow-hidden pl-2 text-sm">
                    {renderTabTitle(tab, 'block truncate')}
                  </span>
                  <ChevronRightIcon
                    size={18}
                    aria-hidden="true"
                    className="shrink-0 text-neutral-500"
                  />
                </ButtonBase>
              ))}
            </div>
          </ScrollArea>
        )}
      </div>
    </Modal>
  );

  return (
    <>
      <Tooltip
        title={isMobileSettingsLayout ? null : t('settings.title')}
        placement={tooltipPlacement}
        mouseEnterDelay={0.6}
      >
        <ButtonBase
          aria-label={
            isUpdateAvailable
              ? `${t('settings.title')}: ${t('settings.update.title')}`
              : t('settings.title')
          }
          className="group flex h-[30px] w-[30px] items-center justify-center rounded text-neutral-300 transition-colors enabled:hover:bg-neutral-700/80 enabled:hover:text-white enabled:active:bg-neutral-600/70"
          onClick={openModal}
        >
          <Badge dot={isUpdateAvailable} color="blue" offset={[0, 2]}>
            <div className="pt-[3px] text-neutral-300 transition-colors group-hover:text-white group-active:text-white">
              <SettingsIcon size={18} aria-hidden="true" />
            </div>
          </Badge>
        </ButtonBase>
      </Tooltip>

      {isMobileSettingsLayout ? renderMobileModal() : renderDesktopModal()}
    </>
  );
};

// Page de réglage sans défilement (03/12, Emm : « je veux que toutes les
// informations soient disponibles sans qu'on ait besoin de scroller »). La
// page s'affiche sur une colonne de 680 px ; si elle dépasse la hauteur de la
// fenêtre, ses cartes passent sur deux colonnes de 540 px environ (fenêtre de
// 1240 px au plus). On ne revient pas à une colonne pendant que la page est
// ouverte : sinon un contenu qui se charge pourrait la faire basculer sans fin.
// Si même deux colonnes ne suffisent pas (petit écran), la zone défile.
// single (le journal, les applications) : une colonne pleine largeur, ses lignes reviennent
// moins à la ligne et c'est sa liste qui défile.
function AutoColumns({ children, single }: { children: ReactNode; single?: boolean }) {
  const zone = useRef<HTMLDivElement>(null);
  const contenu = useRef<HTMLDivElement>(null);
  // 0 : une colonne ; 1 : deux colonnes, une ligne de réglage n'est jamais
  // coupée ; 2 : deux colonnes, coupure permise partout (une très grande ligne,
  // comme le panneau de test du Finger Robot, déséquilibrait les colonnes de
  // 100 px au rendu de démonstration du 03/12).
  const [niveau, setNiveau] = useState(0);
  useLayoutEffect(() => {
    if (single || niveau >= 2) return;
    const verifier = () => {
      const z = zone.current;
      if (z && z.scrollHeight > z.clientHeight + 2) setNiveau((n) => Math.min(n + 1, 2));
    };
    verifier();
    const obs = new ResizeObserver(verifier);
    if (contenu.current) obs.observe(contenu.current);
    if (zone.current) obs.observe(zone.current);
    return () => obs.disconnect();
  }, [single, niveau]);
  return (
    <div ref={zone} className="h-full min-h-0 flex-1 overflow-y-auto">
      <div
        ref={contenu}
        className={clsx(
          'mx-auto box-border w-full px-8 pb-8 pt-2',
          niveau === 0 && (single ? 'max-w-[1160px]' : 'max-w-[680px]'),
          niveau > 0 && 'max-w-[1200px] columns-2 gap-8 [&_.rigel-page-header]:[column-span:all]',
          niveau === 1 && '[&_.space-y-6>*]:break-inside-avoid'
        )}
      >
        {children}
      </div>
    </div>
  );
}
