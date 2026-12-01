import { useEffect, useState, type ReactNode } from 'react';
import { Badge, Modal, Tooltip } from 'antd';
import clsx from 'clsx';
import { useAtom, useSetAtom, useStore } from 'jotai';
import {
  ArrowLeftIcon,
  BadgeInfoIcon,
  BotIcon,
  ChevronRightIcon,
  CircleArrowUpIcon,
  MonitorIcon,
  NetworkIcon,
  PackageIcon,
  PaletteIcon,
  ScrollTextIcon,
  SettingsIcon,
  SmartphoneIcon,
  TabletSmartphoneIcon,
  UserRoundIcon,
  XIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/application.ts';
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
import { ButtonBase } from '@/components/ui/button-base.tsx';
import { ScrollArea } from '@/components/ui/scroll-area.tsx';

import { About } from './about';
import { Account } from './account';
import { AI } from './ai';
import { Appearance } from './appearance';
import { Apps } from './apps';
import { Device } from './device';
import { Devices } from './devices';
import { Journal } from './journal';
import { RemoteNetwork } from './remote-network';
import { Screen } from './screen';
import { Update } from './update';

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
  const tabs: Array<{ id: SettingTab; icon: ReactNode; component: ReactNode }> = [
    { id: 'about', icon: <BadgeInfoIcon size={15} strokeWidth={1.75} />, component: <About /> },
    {
      id: 'appearance',
      icon: <PaletteIcon size={15} strokeWidth={1.75} />,
      component: <Appearance />
    },
    { id: 'screen', icon: <MonitorIcon size={15} strokeWidth={1.75} />, component: <Screen /> },
    { id: 'device', icon: <SmartphoneIcon size={15} strokeWidth={1.75} />, component: <Device /> },
    { id: 'ai', icon: <BotIcon size={15} strokeWidth={1.75} />, component: <AI /> },
    { id: 'apps', icon: <PackageIcon size={15} strokeWidth={1.75} />, component: <Apps /> },
    {
      id: 'remoteNetwork',
      icon: <NetworkIcon size={15} strokeWidth={1.75} />,
      component: <RemoteNetwork setIsLocked={setIsLocked} />
    },
    {
      id: 'update',
      icon: <CircleArrowUpIcon size={15} strokeWidth={1.75} />,
      component: <Update setIsLocked={setIsLocked} />
    },
    {
      id: 'devices',
      icon: <TabletSmartphoneIcon size={15} strokeWidth={1.75} />,
      component: <Devices />
    },
    {
      id: 'journal',
      icon: <ScrollTextIcon size={15} strokeWidth={1.75} />,
      component: <Journal />
    },
    { id: 'account', icon: <UserRoundIcon size={15} strokeWidth={1.75} />, component: <Account /> }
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
    { id: 'general', ids: ['about', 'appearance', 'screen', 'device'] },
    { id: 'connection', ids: ['remoteNetwork', 'devices'] },
    { id: 'tools', ids: ['ai', 'apps'] },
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
      width={'80%'}
      centered={true}
      footer={null}
      destroyOnHidden={true}
      onCancel={closeModal}
      style={{ maxWidth: '1080px' }}
      styles={{ content: { padding: 0 } }}
    >
      {/* Refonte du 01/12 : menu rangé en quatre groupes, largeur fixe de
          232 px (le quart de la fenêtre écrasait les libellés à 1080 px), et
          contenu centré sur 640 px, la largeur de lecture confortable d'une
          ligne de réglage avec son contrôle à droite. */}
      <div className="flex h-[min(80vh,720px)] overflow-hidden rounded-lg border border-neutral-700/60 bg-neutral-900">
        <aside className="flex w-[232px] shrink-0 flex-col border-r border-neutral-700/50 bg-neutral-800/40">
          <div className="px-5 pb-3 pt-6 text-[15px] font-semibold tracking-tight text-neutral-100">
            {t('settings.title')}
          </div>
          <ScrollArea className="min-h-0 flex-1">
            <nav className="space-y-5 px-3 pb-6 pt-2" aria-label={t('settings.title')}>
              {groupedTabs.map((group) => (
                <div key={group.id}>
                  <div className="px-2 pb-1.5 text-[11px] font-medium text-neutral-500">
                    {t(`settings.groups.${group.id}`)}
                  </div>
                  <div className="space-y-px">
                    {group.tabs.map((tab) => {
                      const selected = tab.id === settingTab;
                      return (
                        <ButtonBase
                          key={tab.id}
                          aria-current={selected ? 'page' : undefined}
                          className={clsx(
                            'flex h-8 w-full items-center gap-2.5 rounded-md px-2 text-left text-[13px] transition-colors duration-100',
                            selected
                              ? 'bg-neutral-700/60 font-medium text-neutral-50'
                              : 'text-neutral-400 hover:bg-neutral-700/30 hover:text-neutral-200'
                          )}
                          onClick={() => changeTab(tab.id)}
                        >
                          <span
                            className={clsx(
                              'flex size-4 shrink-0 items-center justify-center',
                              selected ? 'text-neutral-200' : 'text-neutral-500'
                            )}
                          >
                            {tab.icon}
                          </span>
                          {renderTabTitle(tab, 'min-w-0 truncate')}
                        </ButtonBase>
                      );
                    })}
                  </div>
                </div>
              ))}
            </nav>
          </ScrollArea>
        </aside>

        <ScrollArea className="h-full min-w-0 flex-1">
          <div className="mx-auto w-full max-w-[640px] px-8 pb-12 pt-10">
            <>{activeTab.component}</>
          </div>
        </ScrollArea>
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
                    className="flex size-8 shrink-0 items-center justify-center text-neutral-300"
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
