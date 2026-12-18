import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Badge, Modal, Tooltip } from 'antd';
import clsx from 'clsx';
import { useAtom, useSetAtom, useStore } from 'jotai';
import {
  ActivityIcon,
  BadgeInfoIcon,
  BluetoothIcon,
  BookOpenIcon,
  BotIcon,
  CableIcon,
  CalendarClockIcon,
  CircleArrowUpIcon,
  ClipboardCheckIcon,
  CpuIcon,
  LaptopIcon,
  MonitorIcon,
  MonitorSmartphoneIcon,
  NetworkIcon,
  PackageIcon,
  PaletteIcon,
  ScrollTextIcon,
  ServerIcon,
  SettingsIcon,
  SlidersHorizontalIcon,
  SmartphoneIcon,
  TabletSmartphoneIcon,
  UsbIcon,
  UserRoundIcon,
  WorkflowIcon,
  WrenchIcon,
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
  isSettingsOpenAtom,
  settingTabAtom,
  submenuOpenCountAtom,
  type SettingTab
} from '@/jotai/settings.ts';
import { useResponsiveDevice } from '@/hooks/useResponsiveDevice.ts';
import { ButtonBase } from '@/components/ui/button-base.tsx';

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

type Rubrique = 'general' | 'connection' | 'watch' | 'tools' | 'system';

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
  const [settingTab, setSettingTab] = useAtom(settingTabAtom);
  const setIsKeyboardEnable = useSetAtom(isKeyboardEnableAtom);
  const setSubmenuOpenCount = useSetAtom(submenuOpenCountAtom);

  const [isLocked, setIsLocked] = useState(false);

  const [isUpdateAvailable, setIsUpdateAvailable] = useState(false);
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

    if (isUpdateAvailable && tab === 'update') {
      setIsUpdateAvailable(false);
      ls.setSkipUpdate(true);
    }
  }

  function openModal() {
    // La roue ouvre toujours sur la première rubrique (Général).
    setSettingTab('appearance');
    setIsSettingsOpen(true);
    setIsKeyboardEnable(false);
    setSubmenuOpenCount((count) => count + 1);
  }

  function closeModal() {
    if (isLocked) {
      return;
    }

    setIsKeyboardEnable(true);
    setIsSettingsOpen(false);
    setSettingTab('appearance');
    setSubmenuOpenCount((count) => Math.max(0, count - 1));
  }

  // Refonte du 18/12 (Emm : « qu'on n'ait pas juste un truc et qu'après on
  // soit obligé de revenir en arrière ») : cinq rubriques dans une barre à
  // gauche ; une rubrique montre toutes ses pages l'une sous l'autre. Sous la
  // rubrique ouverte, ses pages sont listées : un clic descend jusqu'à elle.
  // 20 tuiles sur 4 groupes avant, soit 2 clics et un retour par réglage ;
  // maintenant 1 clic par rubrique, sans retour. Le guide reste à part, en
  // bas de la barre : c'est une lecture, pas un réglage.
  const rubriques: Array<{ id: Rubrique; label: string; icon: ReactNode; ids: SettingTab[] }> = [
    {
      id: 'general',
      label: t('settings.groups.general'),
      icon: <SlidersHorizontalIcon size={17} strokeWidth={1.7} />,
      ids: ['appearance', 'screen', 'kvmScreen', 'device']
    },
    {
      id: 'connection',
      label: t('settings.groups.connection'),
      icon: <CableIcon size={17} strokeWidth={1.7} />,
      ids: ['usb', 'bluetooth', 'devices', 'mac', 'remoteNetwork']
    },
    {
      id: 'watch',
      label: t('settings.watch.title'),
      icon: <ActivityIcon size={17} strokeWidth={1.7} />,
      ids: ['watch', 'fleet', 'reports', 'journal']
    },
    {
      id: 'tools',
      label: t('settings.groups.tools'),
      icon: <WrenchIcon size={17} strokeWidth={1.7} />,
      ids: ['ai', 'automations', 'apps']
    },
    {
      id: 'system',
      label: t('settings.groups.system'),
      icon: <CpuIcon size={17} strokeWidth={1.7} />,
      ids: ['about', 'update', 'account']
    }
  ];
  // Un onglet oublié dans les rubriques tombe dans Système, pour ne jamais
  // disparaître du menu (le guide a sa propre entrée).
  const ranges = new Set<SettingTab>([...rubriques.flatMap((r) => r.ids), 'guide']);
  rubriques[rubriques.length - 1].ids.push(
    ...tabs.map((x) => x.id).filter((id) => !ranges.has(id))
  );
  const rubriqueDe = (tab: SettingTab): Rubrique | 'guide' =>
    tab === 'guide' ? 'guide' : (rubriques.find((r) => r.ids.includes(tab))?.id ?? 'system');
  const vue = rubriqueDe(settingTab);
  const rubriqueOuverte = rubriques.find((r) => r.id === vue);
  const pagesOuvertes = rubriqueOuverte
    ? rubriqueOuverte.ids
        .map((id) => tabs.find((x) => x.id === id))
        .filter((x): x is (typeof tabs)[number] => x !== undefined)
    : tabs.filter((x) => x.id === 'guide');
  const pointDe = (id: SettingTab): 'blue' | 'green' | undefined =>
    id === 'update' && isUpdateAvailable
      ? 'blue'
      : id === 'devices' && deviceOnline
        ? 'green'
        : undefined;
  const pointRubrique = (r: (typeof rubriques)[number]) =>
    r.ids.map(pointDe).find((x) => x !== undefined);

  // Descendre jusqu'à une page de la rubrique ouverte (clic dans la barre,
  // ou un autre écran qui choisit l'onglet). La première page : en haut.
  const zone = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!isSettingsOpen) return;
    const z = zone.current;
    if (!z) return;
    const premiere = pagesOuvertes[0]?.id === settingTab;
    const cible = z.querySelector<HTMLElement>(`[data-page="${settingTab}"]`);
    if (premiere || !cible) z.scrollTo({ top: 0 });
    else z.scrollTo({ top: cible.offsetTop - 16, behavior: 'smooth' });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [settingTab, isSettingsOpen]);

  const ouvrirRubrique = (r: Rubrique | 'guide') => {
    if (r === 'guide') return changeTab('guide');
    const premiere = rubriques.find((x) => x.id === r)?.ids[0];
    if (premiere) changeTab(premiere);
  };

  // Pages d'une rubrique, l'une sous l'autre, séparées d'un filet. Une seule
  // colonne : les pages sont dessinées pour 680 px, et deux colonnes de
  // 430 px (essai du 18/12, fenêtre de 1280 px) cassaient leurs lignes. Les
  // pages longues (journal, applications…) prennent toute la largeur.
  const larges: SettingTab[] = ['journal', 'apps', 'automations', 'guide', 'fleet', 'reports'];
  const renderPages = (mobile: boolean) => (
    <div
      className={clsx(
        'mx-auto box-border w-full',
        mobile ? 'max-w-[620px] px-4 pb-10 pt-4' : 'max-w-[1000px] px-8 pb-12 pt-6'
      )}
    >
      {pagesOuvertes.map((page, i) => (
        <section
          key={page.id}
          data-page={page.id}
          className={clsx(
            'mx-auto',
            !mobile && !larges.includes(page.id) && 'max-w-[700px]',
            i > 0 && 'mt-10 border-t border-neutral-800 pt-8'
          )}
        >
          {page.component}
        </section>
      ))}
    </div>
  );

  const entreeClass = (active: boolean) =>
    clsx(
      'flex h-9 w-full items-center gap-2.5 rounded-md px-2.5 text-left text-[13px] transition-colors',
      active
        ? 'bg-neutral-800 text-neutral-50'
        : 'text-neutral-400 enabled:hover:bg-neutral-800/60 enabled:hover:text-neutral-100'
    );

  const isMobileSettingsLayout = responsiveDevice.isMobilePortrait;
  const titrePage = (id: SettingTab) => t(`settings.${id}.title`);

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
      <div className="flex h-[92vh] overflow-hidden rounded-lg border border-neutral-700/60 bg-neutral-900">
        <nav
          aria-label={t('settings.title')}
          className="flex w-[216px] shrink-0 flex-col border-r border-neutral-800 bg-neutral-950/40 px-3 pb-3 pt-5"
        >
          <div className="mb-4 px-2.5 text-[15px] font-semibold tracking-tight text-neutral-50">
            {t('settings.title')}
          </div>
          <div className="flex-1 space-y-0.5 overflow-y-auto">
            {rubriques.map((r) => {
              const ouverte = r.id === vue;
              return (
                <div key={r.id}>
                  <ButtonBase
                    className={entreeClass(ouverte)}
                    aria-current={ouverte ? 'page' : undefined}
                    disabled={isLocked}
                    onClick={() => ouvrirRubrique(r.id)}
                  >
                    <span className={ouverte ? 'text-primary' : 'text-neutral-500'}>{r.icon}</span>
                    <span className="min-w-0 flex-1 truncate">{r.label}</span>
                  </ButtonBase>
                  {/* 18/12 (Emm) : toutes les rubriques restent dépliées, la
                      place ne manque pas ; un clic sur une page y va
                      directement, quelle que soit la rubrique ouverte. */}
                  {
                    <div className="mb-1.5 ml-[22px] space-y-px border-l border-neutral-800 pl-2.5">
                      {r.ids.map((id) => (
                        <ButtonBase
                          key={id}
                          disabled={isLocked}
                          onClick={() => changeTab(id)}
                          className={clsx(
                            'flex h-[26px] w-full items-center gap-2 rounded px-2 text-left text-[12.5px] transition-colors',
                            id === settingTab && ouverte
                              ? 'text-neutral-100'
                              : 'text-neutral-500 enabled:hover:text-neutral-200'
                          )}
                        >
                          <span className="min-w-0 flex-1 truncate">
                            {t(`settings.${id}.title`)}
                          </span>
                          {pointDe(id) && <PointBarre couleur={pointDe(id)!} />}
                        </ButtonBase>
                      ))}
                    </div>
                  }
                </div>
              );
            })}
          </div>
          <div className="border-t border-neutral-800 pt-2">
            <ButtonBase
              className={entreeClass(vue === 'guide')}
              disabled={isLocked}
              onClick={() => ouvrirRubrique('guide')}
            >
              <span className={vue === 'guide' ? 'text-primary' : 'text-neutral-500'}>
                <BookOpenIcon size={17} strokeWidth={1.7} />
              </span>
              <span className="min-w-0 flex-1 truncate">{titrePage('guide')}</span>
            </ButtonBase>
          </div>
        </nav>
        <div ref={zone} className="relative min-h-0 min-w-0 flex-1 overflow-y-auto">
          {renderPages(false)}
        </div>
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
        <div className="flex h-12 shrink-0 items-center justify-between bg-neutral-800 px-3">
          <div className="size-9" />
          <div className="min-w-0 truncate px-2 text-base font-medium text-neutral-100">
            {t('settings.title')}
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
        {/* Sur téléphone, la barre devient une rangée d'onglets en haut. */}
        <div className="flex shrink-0 gap-1 overflow-x-auto border-b border-neutral-700/80 bg-neutral-800 px-2 pb-2">
          {[
            ...rubriques.map((r) => ({
              id: r.id as Rubrique | 'guide',
              label: r.label,
              icon: r.icon,
              point: pointRubrique(r)
            })),
            {
              id: 'guide' as const,
              label: titrePage('guide'),
              icon: <BookOpenIcon size={17} strokeWidth={1.7} />,
              point: undefined
            }
          ].map((r) => (
            <ButtonBase
              key={r.id}
              disabled={isLocked}
              onClick={() => ouvrirRubrique(r.id)}
              aria-current={r.id === vue ? 'page' : undefined}
              className={clsx(
                'relative flex h-9 shrink-0 items-center gap-1.5 rounded-md px-3 text-[13px] transition-colors',
                r.id === vue ? 'bg-neutral-700 text-white' : 'text-neutral-400'
              )}
            >
              {r.icon}
              <span>{r.label}</span>
              {r.point && r.id !== vue && <PointBarre couleur={r.point} />}
            </ButtonBase>
          ))}
        </div>
        <div ref={zone} className="min-h-0 flex-1 overflow-y-auto bg-neutral-900">
          {renderPages(true)}
        </div>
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

// Point de la barre : mise à jour disponible (bleu), appareil associé en
// ligne (vert). 6 px, comme les points des tuiles qu'il remplace.
function PointBarre({ couleur }: { couleur: 'blue' | 'green' }) {
  return (
    <span
      aria-hidden="true"
      className={clsx(
        'size-1.5 shrink-0 rounded-full',
        couleur === 'blue' ? 'bg-sky-400' : 'bg-emerald-400'
      )}
    />
  );
}
