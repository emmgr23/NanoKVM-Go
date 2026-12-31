import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import { Badge, Modal, Tooltip } from 'antd';
import clsx from 'clsx';
import { useAtom, useSetAtom, useStore } from 'jotai';
import {
  ActivityIcon,
  BadgeInfoIcon,
  BluetoothIcon,
  BookOpenIcon,
  BotIcon,
  CalendarClockIcon,
  ChevronLeftIcon,
  CircleArrowUpIcon,
  ClipboardCheckIcon,
  KeyboardIcon,
  LaptopIcon,
  MonitorCogIcon,
  MonitorIcon,
  MonitorSmartphoneIcon,
  NetworkIcon,
  PackageIcon,
  PaletteIcon,
  ScrollTextIcon,
  SearchIcon,
  ServerIcon,
  Settings2Icon,
  SettingsIcon,
  SmartphoneIcon,
  TabletSmartphoneIcon,
  UsbIcon,
  UserRoundIcon,
  WifiIcon,
  WorkflowIcon,
  XIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/application.ts';
import * as rigelApi from '@/api/rigel.ts';
import { motsClesReglages } from '@/i18n/settings-groups.ts';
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
import { PageImbriquee } from '@/components/rigel/page-context.ts';
import { PageHeader, Section } from '@/components/rigel/page.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';

import { About } from './about';
import { Account } from './account';
import { AI } from './ai';
import { Appearance } from './appearance';
import { Apps } from './apps';
import { Automations } from './automations';
import { Bluetooth } from './bluetooth';
import { Device } from './device';
import { Advanced } from './device/advanced';
import { Datetime } from './device/datetime';
import { FingerRobot } from './device/finger-robot.tsx';
import { HdmiCapture } from './device/hdmi-capture.tsx';
import { Mdns } from './device/mdns.tsx';
import { MouseJiggler } from './device/mouse-jiggler.tsx';
import { OwnCertificate } from './device/own-certificate.tsx';
import { Reboot } from './device/reboot.tsx';
import { Ssh } from './device/ssh.tsx';
import { VirtualDevices } from './device/virtual-devices';
import { Wifi } from './device/wifi.tsx';
import { Devices } from './devices';
import { Fleet } from './fleet';
import { Guide } from './guide';
import { Journal } from './journal';
import { ReportGithub } from './report-github';
import { KvmScreen } from './kvm-screen';
import { Mac } from './mac';
import { RemoteNetwork } from './remote-network';
import { Reports } from './reports';
import { Screen } from './screen';
import { Update } from './update';
import { Usb } from './usb';
import { Watch } from './watch';

type Rubrique = 'thisKvm' | 'computer' | 'tools' | 'security' | 'system';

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
      component: (
        <>
          <Appearance />
          <Section>
            <Datetime />
          </Section>
        </>
      )
    },
    {
      id: 'screen',
      icon: <MonitorIcon size={22} strokeWidth={1.6} />,
      component: (
        <>
          <Screen />
          <Section>
            <HdmiCapture />
          </Section>
        </>
      )
    },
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
    {
      id: 'usb',
      icon: <UsbIcon size={22} strokeWidth={1.6} />,
      component: (
        <>
          <Usb />
          <Section>
            <VirtualDevices />
          </Section>
        </>
      )
    },
    { id: 'fleet', icon: <ServerIcon size={22} strokeWidth={1.6} />, component: <Fleet /> },
    {
      id: 'reports',
      icon: <ClipboardCheckIcon size={22} strokeWidth={1.6} />,
      component: <Reports />
    },
    {
      id: 'journal',
      icon: <ScrollTextIcon size={22} strokeWidth={1.6} />,
      component: (
        <>
          <Journal />
          <PageImbriquee.Provider value={true}>
            <ReportGithub />
            <Reports />
          </PageImbriquee.Provider>
        </>
      )
    },
    { id: 'account', icon: <UserRoundIcon size={22} strokeWidth={1.6} />, component: <Account /> },
    // Pages nées de l'ancienne page « Appareil » (24/12), qui mêlait Wi-Fi,
    // SSH, disques virtuels, robot doigt, heure et réglages avancés.
    {
      id: 'network',
      icon: <WifiIcon size={22} strokeWidth={1.6} />,
      component: (
        <>
          <PageHeader tab="network" />
          <Section>
            <Wifi />
          </Section>
          <Section>
            <Ssh />
            <Mdns />
          </Section>
          <OwnCertificate />
        </>
      )
    },
    {
      id: 'input',
      icon: <KeyboardIcon size={22} strokeWidth={1.6} />,
      component: (
        <>
          <PageHeader tab="input" />
          <Section>
            <MouseJiggler />
            <FingerRobot />
          </Section>
          <PageImbriquee.Provider value={true}>
            <Bluetooth />
          </PageImbriquee.Provider>
        </>
      )
    },
    {
      id: 'advanced',
      icon: <Settings2Icon size={22} strokeWidth={1.6} />,
      component: (
        <>
          <PageHeader tab="advanced" />
          <Section>
            <Advanced />
          </Section>
          <Section>
            <Reboot />
          </Section>
        </>
      )
    }
  ];
  // Anciennes pages, éclatées le 24/12 : un lien vers elles ouvre la page qui
  // a repris leur premier réglage.
  const alias: Partial<Record<SettingTab, SettingTab>> = {
    device: 'network',
    bluetooth: 'input',
    reports: 'journal'
  };
  const ongletVu: SettingTab = alias[settingTab] ?? settingTab;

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

  // Refonte du 24/12 (Emm : « bordélique, des fois je m'y perds »). Avant :
  // une rubrique empilait toutes ses pages dans un seul défilement (Connexion
  // faisait 2 900 px), la barre surlignait une page pendant qu'on en lisait
  // une autre, et la page « Appareil » mêlait Wi-Fi, SSH, disques virtuels,
  // robot doigt, heure et réglages avancés. Maintenant : une entrée = une
  // page, cinq groupes nommés par ce qu'on règle, une ligne qui dit ce que
  // contient chaque page, et une recherche. Toutes les entrées restent
  // visibles, sans rien à déplier (choix d'Emm du 18/12).
  const rubriques: Array<{ id: Rubrique; label: string; ids: SettingTab[] }> = [
    {
      id: 'thisKvm',
      label: t('settings.groups.thisKvm'),
      ids: ['appearance', 'screen', 'kvmScreen', 'network', 'remoteNetwork']
    },
    {
      id: 'computer',
      label: t('settings.groups.computer'),
      ids: ['input', 'usb', 'mac', 'watch']
    },
    {
      id: 'tools',
      label: t('settings.groups.tools'),
      ids: ['ai', 'automations', 'apps', 'fleet']
    },
    {
      id: 'security',
      label: t('settings.groups.security'),
      ids: ['devices', 'account']
    },
    {
      id: 'system',
      label: t('settings.groups.system'),
      ids: ['update', 'journal', 'advanced', 'about']
    }
  ];
  const iconeDe = (id: SettingTab, taille: number) => {
    const I =
      {
        appearance: PaletteIcon,
        screen: MonitorIcon,
        kvmScreen: MonitorSmartphoneIcon,
        network: WifiIcon,
        remoteNetwork: NetworkIcon,
        input: KeyboardIcon,
        usb: UsbIcon,
        mac: LaptopIcon,
        watch: ActivityIcon,
        ai: BotIcon,
        automations: WorkflowIcon,
        apps: PackageIcon,
        fleet: ServerIcon,
        devices: TabletSmartphoneIcon,
        account: UserRoundIcon,
        update: CircleArrowUpIcon,
        journal: ScrollTextIcon,
        advanced: Settings2Icon,
        about: BadgeInfoIcon,
        guide: BookOpenIcon
      }[id as string] ?? MonitorCogIcon;
    return <I size={taille} strokeWidth={1.7} />;
  };
  const page = tabs.find((x) => x.id === ongletVu) ?? tabs[0];
  const pointDe = (id: SettingTab): 'blue' | 'green' | undefined =>
    id === 'update' && isUpdateAvailable
      ? 'blue'
      : id === 'devices' && deviceOnline
        ? 'green'
        : undefined;

  // Recherche : le titre et la ligne de description de chaque page, dans la
  // langue choisie, sans tenir compte des accents ni de la casse.
  const [cherche, setCherche] = useState('');
  // « wifi » doit trouver « Wi-Fi » : accents, casse, tirets et espaces
  // ne comptent pas.
  const plier = (x: string) =>
    x
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9\u0080-\uffff]+/g, '');
  const trouvees = useMemo(() => {
    const q = plier(cherche.trim());
    if (!q) return null;
    return rubriques
      .flatMap((r) => r.ids)
      .filter((id) =>
        plier(
          `${t(`settings.${id}.title`)} ${t(`settings.groups.desc.${id}`, { defaultValue: '' })} ${motsClesReglages[id] ?? ''}`
        ).includes(q)
      );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [cherche, t]);

  // Changer de page : on repart du haut de la nouvelle page.
  const zone = useRef<HTMLDivElement>(null);
  useEffect(() => {
    zone.current?.scrollTo({ top: 0 });
  }, [ongletVu, isSettingsOpen]);

  // Pages longues (journal, applications…) : toute la largeur ; les autres
  // sont dessinées pour 700 px.
  const larges: SettingTab[] = ['journal', 'apps', 'automations', 'guide', 'fleet'];
  const renderPage = (mobile: boolean) => (
    <div
      className={clsx(
        'mx-auto box-border w-full',
        mobile ? 'max-w-[620px] px-4 pb-10 pt-4' : 'max-w-[1000px] px-10 pb-12 pt-8'
      )}
    >
      <section
        key={page.id}
        data-page={page.id}
        className={clsx('mx-auto', !mobile && !larges.includes(page.id) && 'max-w-[700px]')}
      >
        {page.component}
      </section>
    </div>
  );

  // Téléphone : la liste des entrées d'abord, la page ensuite, avec un retour.
  const [mobileListe, setMobileListe] = useState(true);
  const entree = (id: SettingTab) => {
    const active = id === ongletVu;
    return (
      <ButtonBase
        key={id}
        disabled={isLocked}
        aria-current={active ? 'page' : undefined}
        onClick={() => {
          changeTab(id);
          setCherche('');
          // Téléphone : la page remplace la liste (sans effet sur ordinateur).
          setMobileListe(false);
        }}
        className={clsx(
          'flex h-7 w-full items-center gap-2.5 rounded-md px-2.5 text-left text-[13px] transition-colors',
          active
            ? 'bg-neutral-800 text-neutral-50'
            : 'text-neutral-400 enabled:hover:bg-neutral-800/50 enabled:hover:text-neutral-100'
        )}
      >
        <span className={active ? 'text-primary' : 'text-neutral-500'}>{iconeDe(id, 16)}</span>
        <span className="min-w-0 flex-1 truncate">{t(`settings.${id}.title`)}</span>
        {pointDe(id) && <PointBarre couleur={pointDe(id)!} />}
      </ButtonBase>
    );
  };

  const champRecherche = (
    <label className="flex h-8 items-center gap-2 rounded-md border border-neutral-800 bg-neutral-900/80 px-2.5 text-neutral-500 focus-within:border-neutral-600">
      <SearchIcon size={14} strokeWidth={1.8} aria-hidden="true" />
      <input
        value={cherche}
        onChange={(e) => setCherche(e.target.value)}
        placeholder={t('settings.groups.search')}
        aria-label={t('settings.groups.search')}
        className="min-w-0 flex-1 appearance-none border-0 bg-transparent p-0 font-[inherit] text-[12.5px] text-neutral-100 shadow-none outline-none ring-0 placeholder:text-neutral-500 focus:outline-none focus:ring-0"
        style={{ outline: 'none', boxShadow: 'none', border: 0 }}
      />
    </label>
  );

  // Sur téléphone, c'est la page entière qui défile : pas de second
  // défilement dans la liste (il coupait les dernières entrées).
  const listeEntrees = (mobile: boolean) => (
    <div className={mobile ? '' : 'min-h-0 flex-1 overflow-y-auto'}>
      {trouvees ? (
        trouvees.length ? (
          <div className="space-y-px">{trouvees.map(entree)}</div>
        ) : (
          <div className="px-2.5 py-3 text-[12.5px] text-neutral-500">
            {t('settings.groups.noResult')}
          </div>
        )
      ) : (
        rubriques.map((r, i) => (
          <div key={r.id} className={i > 0 ? 'mt-2.5' : ''}>
            <div className="mb-1 px-2.5 text-[11px] font-medium uppercase tracking-wider text-neutral-600">
              {r.label}
            </div>
            <div className="space-y-px">{r.ids.map(entree)}</div>
          </div>
        ))
      )}
    </div>
  );

  const isMobileSettingsLayout = responsiveDevice.isMobilePortrait;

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
          className="flex w-[232px] shrink-0 flex-col gap-3 border-r border-neutral-800 bg-neutral-950/40 px-3 pb-3 pt-4"
        >
          {/* Pas de titre « Paramètres » ici (24/12) : la recherche le dit
              déjà, et ses 42 px font tenir les 19 entrées dans 900 px. */}
          {champRecherche}
          {listeEntrees(false)}
          <div className="border-t border-neutral-800 pt-2">{entree('guide')}</div>
        </nav>
        <div ref={zone} className="relative min-h-0 min-w-0 flex-1 overflow-y-auto">
          {renderPage(false)}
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
          {mobileListe ? (
            <div className="size-9" />
          ) : (
            <ButtonBase
              className={mobileIconButtonClass}
              onClick={() => setMobileListe(true)}
              disabled={isLocked}
              aria-label={t('settings.title')}
            >
              <ChevronLeftIcon size={20} aria-hidden="true" />
            </ButtonBase>
          )}
          <div className="min-w-0 truncate px-2 text-base font-medium text-neutral-100">
            {/* Le titre de la page est déjà dans son en-tête, juste dessous. */}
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
        {mobileListe ? (
          <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-3 pb-6 pt-3">
            {champRecherche}
            {listeEntrees(true)}
            <div className="border-t border-neutral-800 pt-2">{entree('guide')}</div>
          </div>
        ) : (
          <div ref={zone} className="min-h-0 flex-1 overflow-y-auto bg-neutral-900">
            {renderPage(true)}
          </div>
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
