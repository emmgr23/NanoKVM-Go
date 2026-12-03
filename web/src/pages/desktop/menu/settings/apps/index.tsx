import { useCallback, useEffect, useRef, useState } from 'react';
import { Button, Card, Checkbox, Empty, Input, Modal, Popconfirm, Spin, Tag } from 'antd';
import clsx from 'clsx';
import {
  CheckIcon,
  CopyIcon,
  DownloadIcon,
  PlusIcon,
  RefreshCwIcon,
  SearchIcon,
  ServerIcon,
  Settings2Icon,
  Trash2Icon,
  UploadIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/apps.ts';
import type { AppInfo, AppServer, CatalogApp } from '@/api/apps.ts';
import { getRigelApps, setAppService, type RigelApp } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import {
  AppPermissions,
  AppService,
  AppTypes,
  AppWebLink,
  typeIcons
} from '@/components/rigel/app-badges.tsx';
import { PageHeader } from '@/components/rigel/page.tsx';

import { requiresLargeAppUploadConfirmation } from './upload-confirmation.ts';

type PendingInstall = {
  source: 'upload' | 'remote' | 'edit';
  file?: File;
  serverID?: string;
  app: AppInfo;
};

const inputClass = 'bg-neutral-800';

export const Apps = () => {
  const { t } = useTranslation();
  const [modal, modalContextHolder] = Modal.useModal();
  const fileInput = useRef<HTMLInputElement>(null);
  const logEnd = useRef<HTMLDivElement>(null);
  const installAbort = useRef<AbortController | null>(null);
  const [installed, setInstalled] = useState<AppInfo[]>([]);
  const [servers, setServers] = useState<AppServer[]>([]);
  const [catalog, setCatalog] = useState<CatalogApp[]>([]);
  const [selectedServer, setSelectedServer] = useState('');
  const [loading, setLoading] = useState(false);
  const [storeLoading, setStoreLoading] = useState(false);
  const [pending, setPending] = useState<PendingInstall | null>(null);
  const [env, setEnv] = useState<Record<string, string>>({});
  const [serverModal, setServerModal] = useState(false);
  const [serverDrafts, setServerDrafts] = useState<AppServer[]>([]);
  const [logModal, setLogModal] = useState(false);
  const [installing, setInstalling] = useState(false);
  const [cancellingInstall, setCancellingInstall] = useState(false);
  const [installLog, setInstallLog] = useState('');
  // Applications vues par Rigel : types, permissions, service, page web.
  const [rigelApps, setRigelApps] = useState<Record<string, RigelApp>>({});
  const [serviceBusy, setServiceBusy] = useState('');
  // Refonte du 03/12 (Emm : « tout est écrasé à droite ») : la page prend
  // toute la largeur, Magasin et Installées en segments, recherche, filtre
  // par type, et des cartes en grille.
  const [view, setView] = useState<'store' | 'installed'>('store');
  const [query, setQuery] = useState('');
  const [typeFilter, setTypeFilter] = useState('');

  const refreshRigel = useCallback(async () => {
    try {
      const rsp = await getRigelApps();
      if (rsp.code !== 0) return;
      const map: Record<string, RigelApp> = {};
      for (const app of (rsp.data?.apps ?? []) as RigelApp[]) map[app.id] = app;
      setRigelApps(map);
    } catch {
      // ancien serveur sans /api/rigel/apps : la page reste celle de Sipeed
    }
  }, []);

  // Le superviseur relit la liste toutes les 5 s : l'état est relu après 6 s.
  const toggleService = async (id: string, enabled: boolean) => {
    setServiceBusy(id);
    try {
      const rsp = await setAppService(id, enabled);
      if (rsp.code !== 0) feedback.error(rsp.msg);
      await refreshRigel();
      window.setTimeout(() => void refreshRigel(), 6000);
    } finally {
      setServiceBusy('');
    }
  };

  const fail = useCallback(
    (rsp: any, fallback = t('settings.apps.operationFailed')) => {
      feedback.error(rsp?.msg || fallback);
    },
    [t]
  );

  const refreshInstalled = useCallback(async () => {
    const rsp = await api.listApps();
    if (rsp.code === 0) setInstalled(rsp.data ?? []);
    else fail(rsp);
    void refreshRigel();
  }, [fail, refreshRigel]);

  useEffect(() => {
    void refreshInstalled();
  }, [refreshInstalled]);

  // Le magasin est la vue d'ouverture : il se charge tout de suite.
  useEffect(() => {
    void refreshStores();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    logEnd.current?.scrollIntoView({ block: 'end' });
  }, [installLog]);

  const prepareInstall = (install: PendingInstall) => {
    const values: Record<string, string> = {};
    for (const [name, spec] of Object.entries(install.app.manifest.env ?? {})) {
      values[name] = spec.value || spec.default || '';
    }
    setEnv(values);
    setPending(install);
  };

  const inspectUpload = async (file?: File) => {
    if (!file) return;
    setLoading(true);
    try {
      const rsp = await api.inspectApp(file);
      if (rsp.code !== 0) return fail(rsp, t('settings.apps.inspectFailed'));
      prepareInstall({ source: 'upload', file, app: rsp.data });
    } catch {
      feedback.error(t('settings.apps.inspectFailed'));
    } finally {
      setLoading(false);
      if (fileInput.current) fileInput.current.value = '';
    }
  };

  const selectUpload = (file?: File) => {
    if (fileInput.current) fileInput.current.value = '';
    if (!file) return;

    if (!requiresLargeAppUploadConfirmation(file.size)) {
      void inspectUpload(file);
      return;
    }

    modal.confirm({
      title: t('settings.apps.largeUploadTitle'),
      content: t('settings.apps.largeUploadDesc', {
        name: file.name,
        size: (file.size / 1024 / 1024).toFixed(1)
      }),
      okText: t('settings.apps.largeUploadConfirm'),
      cancelText: t('settings.apps.largeUploadCancel'),
      autoFocusButton: 'cancel',
      centered: true,
      onOk: () => void inspectUpload(file)
    });
  };

  const install = async () => {
    if (!pending) return;
    for (const [name, spec] of Object.entries(pending.app.manifest.env ?? {})) {
      if (
        spec.required &&
        !env[name]?.trim() &&
        !(pending.source === 'edit' && spec.secret && spec.configured)
      ) {
        feedback.error(t('settings.apps.invalidRequired'));
        return;
      }
    }
    const target = pending;
    if (target.source === 'edit') {
      setLoading(true);
      try {
        const rsp = await api.updateAppEnv(target.app.directory, env);
        if (rsp.code !== 0) return fail(rsp);
        setPending(null);
        feedback.success(t('settings.apps.envSaved'));
        await refreshInstalled();
      } finally {
        setLoading(false);
      }
      return;
    }
    setInstallLog('');
    setLogModal(true);
    setInstalling(true);
    setCancellingInstall(false);
    setPending(null);
    const controller = new AbortController();
    installAbort.current = controller;
    const appendLog = (text: string) => setInstallLog((current) => current + text);
    try {
      const rsp =
        target.source === 'upload'
          ? await api.installApp(
              target.file!,
              target.app.directory,
              env,
              appendLog,
              controller.signal
            )
          : await api.installRemote(
              target.serverID!,
              target.app.manifest.app_id,
              env,
              appendLog,
              controller.signal
            );
      if (rsp.code !== 0) {
        appendLog(`\nERROR: ${rsp.msg || t('settings.apps.operationFailed')}\n`);
        return fail(rsp);
      }
      feedback.success(t('settings.apps.installSuccess'));
      await refreshInstalled();
    } catch (error) {
      if (controller.signal.aborted) {
        const detail = t('settings.apps.installCancelled');
        appendLog(`\n${detail}\n`);
        feedback.info(detail);
        return;
      }
      const detail = error instanceof Error ? error.message : t('settings.apps.operationFailed');
      appendLog(`\nERROR: ${detail}\n`);
      feedback.error(detail);
    } finally {
      if (installAbort.current === controller) installAbort.current = null;
      setInstalling(false);
      setCancellingInstall(false);
    }
  };

  const remove = async (id: string) => {
    const rsp = await api.removeApp(id);
    if (rsp.code === 0) await refreshInstalled();
    else fail(rsp);
  };

  const loadCatalog = useCallback(
    async (serverID: string) => {
      const rsp = await api.getCatalog(serverID);
      if (rsp.code === 0) {
        setCatalog(rsp.data?.apps ?? []);
        return;
      }
      setCatalog([]);
      fail(rsp);
    },
    [fail]
  );

  const browse = async (serverID = selectedServer) => {
    if (!serverID) return;
    setStoreLoading(true);
    setSelectedServer(serverID);
    try {
      await loadCatalog(serverID);
    } catch {
      setCatalog([]);
      feedback.error(t('settings.apps.storeLoadFailed'));
    } finally {
      setStoreLoading(false);
    }
  };

  const refreshStores = useCallback(async () => {
    setStoreLoading(true);
    try {
      const rsp = await api.getServers();
      if (rsp.code !== 0) {
        fail(rsp);
        return;
      }
      const values: AppServer[] = rsp.data ?? [];
      setServers(values);
      const selected = values.some((server) => server.id === selectedServer)
        ? selectedServer
        : values[0]?.id || '';
      setSelectedServer(selected);
      if (selected) await loadCatalog(selected);
      else setCatalog([]);
    } catch {
      setCatalog([]);
      feedback.error(t('settings.apps.storeLoadFailed'));
    } finally {
      setStoreLoading(false);
    }
  }, [fail, loadCatalog, selectedServer, t]);

  const saveServers = async () => {
    const rsp = await api.putServers(serverDrafts);
    if (rsp.code !== 0) return fail(rsp);
    setServerModal(false);
    await refreshStores();
  };

  // Versions installées, par identifiant : la carte du magasin dit
  // « Installée » ou « Mettre à jour » au lieu de proposer d'installer encore.
  const installedVersions: Record<string, string> = {};
  for (const app of installed) installedVersions[app.manifest.app_id] = app.manifest.version;

  // Pastille de l'application : l'initiale sur la couleur d'accent, en
  // attendant une vraie icône dans les manifestes.
  const appTile = (name: string) => (
    <div className="bg-[color-mix(in_srgb,var(--rigel-accent)_15%,transparent)] ring-[color-mix(in_srgb,var(--rigel-accent)_25%,transparent)] flex size-11 shrink-0 items-center justify-center rounded-xl text-[17px] font-semibold text-[var(--rigel-accent)] ring-1 ring-inset">
      {name.trim().charAt(0).toUpperCase() || '?'}
    </div>
  );

  const appCard = (app: AppInfo, remoteServer?: string) => {
    const installedVersion = installedVersions[app.manifest.app_id];
    const info = remoteServer ? undefined : rigelApps[app.directory];
    const types = info?.types ?? app.manifest.rigel?.types;
    const permissions = info?.permissions ?? app.manifest.rigel?.permissions;
    return (
      <div
        key={app.manifest.app_id}
        className="flex flex-col rounded-2xl border border-neutral-700/50 bg-neutral-800/40 p-4 transition-colors hover:border-neutral-600"
      >
        <div className="flex items-start gap-3">
          {appTile(app.manifest.name)}
          <div className="min-w-0 flex-1">
            <div className="truncate text-[15px] font-medium text-neutral-100">
              {app.manifest.name}
            </div>
            <div className="mt-0.5 truncate text-[12px] text-neutral-500">
              {app.manifest.creator} · {app.manifest.version}
            </div>
          </div>
        </div>
        {app.manifest.desc && (
          <p className="mt-3 line-clamp-3 text-[13px] leading-relaxed text-neutral-300">
            {app.manifest.desc}
          </p>
        )}
        {(types?.length ||
          permissions?.length ||
          app.manifest.pre_script ||
          app.manifest.post_script) && (
          <div className="mt-3 space-y-2.5">
            <AppTypes types={types} />
            <AppPermissions permissions={permissions} />
            {(app.manifest.pre_script || app.manifest.post_script) && (
              <Tag color="orange">{t('settings.apps.installScripts')}</Tag>
            )}
          </div>
        )}
        {info?.error && (
          <div className="mt-2 text-[12px] text-red-400">
            {t('settings.rigelApps.invalid')}: {info.error}
          </div>
        )}
        {info && (
          <div className="mt-3">
            <AppService
              app={info}
              busy={serviceBusy === info.id}
              onToggle={(enabled) => void toggleService(info.id, enabled)}
            />
          </div>
        )}
        <div className="mt-auto flex items-center justify-between gap-2 pt-4">
          <span className="truncate font-mono text-[11px] text-neutral-600">
            {app.manifest.app_id}
          </span>
          <div className="flex shrink-0 items-center gap-1.5">
            {remoteServer ? (
              installedVersion === app.manifest.version ? (
                <span className="inline-flex h-8 items-center gap-1.5 px-2 text-[13px] text-neutral-400">
                  <CheckIcon size={15} className="text-[var(--rigel-accent)]" />
                  {t('settings.rigelKvm.appsInstalledBadge')}
                </span>
              ) : (
                <Button
                  type="primary"
                  onClick={() => prepareInstall({ source: 'remote', serverID: remoteServer, app })}
                >
                  {installedVersion
                    ? t('settings.rigelKvm.appsUpdate')
                    : t('settings.apps.install')}
                </Button>
              )
            ) : (
              <>
                <AppWebLink href={info?.web} />
                {Object.keys(app.manifest.env ?? {}).length > 0 && (
                  <Button
                    icon={<Settings2Icon size={14} />}
                    aria-label={t('settings.apps.editEnv')}
                    title={t('settings.apps.editEnv')}
                    onClick={() => prepareInstall({ source: 'edit', app })}
                  />
                )}
                <Button
                  href={api.downloadURL(app.directory)}
                  icon={<DownloadIcon size={14} />}
                  aria-label={t('settings.apps.download')}
                  title={t('settings.apps.download')}
                />
                <Popconfirm
                  title={t('settings.apps.removeConfirm')}
                  onConfirm={() => remove(app.directory)}
                >
                  <Button
                    danger
                    icon={<Trash2Icon size={14} />}
                    aria-label={t('settings.apps.remove')}
                    title={t('settings.apps.remove')}
                  />
                </Popconfirm>
              </>
            )}
          </div>
        </div>
      </div>
    );
  };

  // Recherche (nom, description, identifiant) et filtre par type Rigel.
  const matches = (app: AppInfo) => {
    const q = query.trim().toLowerCase();
    if (
      q &&
      ![app.manifest.name, app.manifest.desc ?? '', app.manifest.app_id].some((v) =>
        v.toLowerCase().includes(q)
      )
    )
      return false;
    if (typeFilter) {
      const types = rigelApps[app.directory]?.types ?? app.manifest.rigel?.types ?? [];
      if (!(types as string[]).includes(typeFilter)) return false;
    }
    return true;
  };

  // Grille : 1 colonne étroite, 2 à partir de 720 px, 3 à partir de 1024 px
  // (cartes de 340 px environ dans la fenêtre de 1240 px des réglages).
  const grid = 'grid grid-cols-1 gap-3 md:grid-cols-2 lg:grid-cols-3';

  const visibleInstalled = installed.filter(matches);
  const visibleCatalog = catalog.filter(matches);
  const filterTypes = Object.keys(typeIcons);

  const installedPane = (
    <div>
      <div className="mb-4 flex items-center justify-between gap-3 rounded-xl border border-dashed border-neutral-700/60 px-4 py-3">
        <div className="text-[13px] text-neutral-400">{t('settings.apps.zipHint')}</div>
        <Button
          type="primary"
          icon={<UploadIcon size={15} />}
          onClick={() => fileInput.current?.click()}
        >
          {t('settings.apps.upload')}
        </Button>
        <input
          ref={fileInput}
          type="file"
          accept=".zip,application/zip"
          className="hidden"
          onChange={(event) => selectUpload(event.target.files?.[0])}
        />
      </div>
      {visibleInstalled.length ? (
        <div className={grid}>{visibleInstalled.map((app) => appCard(app))}</div>
      ) : (
        <Empty
          className="pt-16"
          description={
            installed.length ? t('settings.rigelKvm.appsNoMatch') : t('settings.apps.empty')
          }
        />
      )}
    </div>
  );

  const storePane = (
    <div>
      <div className="mb-4 flex flex-wrap items-center gap-2">
        {servers.map((server) => (
          <button
            key={server.id}
            type="button"
            disabled={storeLoading}
            onClick={() => void browse(server.id)}
            className={clsx(
              'inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border-0 px-3.5 font-[inherit] text-[13px] font-medium transition-colors disabled:opacity-60',
              selectedServer === server.id
                ? 'bg-[var(--rigel-accent)] text-[var(--rigel-on-accent)]'
                : 'bg-transparent text-neutral-300 ring-1 ring-inset ring-neutral-700/60 hover:text-neutral-100'
            )}
          >
            {server.name}
            {server.official && (
              <span
                className={clsx(
                  'rounded px-1.5 py-px text-[10.5px] font-semibold uppercase tracking-wide',
                  selectedServer === server.id
                    ? 'bg-black/15'
                    : 'bg-[color-mix(in_srgb,var(--rigel-accent)_15%,transparent)] text-[var(--rigel-accent)]'
                )}
              >
                {t('settings.apps.official')}
              </span>
            )}
          </button>
        ))}
        <div className="ml-auto flex items-center gap-1.5">
          <Button
            icon={<ServerIcon size={15} />}
            onClick={() => {
              setServerDrafts(servers);
              setServerModal(true);
            }}
          >
            {t('settings.apps.servers')}
          </Button>
          <Button
            icon={<RefreshCwIcon size={15} />}
            loading={storeLoading}
            aria-label={t('settings.rigelKvm.appsRefresh')}
            title={t('settings.rigelKvm.appsRefresh')}
            onClick={() => void refreshStores()}
          />
        </div>
      </div>
      <Spin spinning={storeLoading}>
        {!servers.length ? (
          <Empty className="pt-16" description={t('settings.apps.noServers')} />
        ) : visibleCatalog.length ? (
          <div className={grid}>{visibleCatalog.map((app) => appCard(app, selectedServer))}</div>
        ) : (
          <Empty
            className="pt-16"
            description={
              catalog.length ? t('settings.rigelKvm.appsNoMatch') : t('settings.apps.noCatalog')
            }
          />
        )}
      </Spin>
    </div>
  );

  const segment = (key: 'store' | 'installed', label: string, count?: number) => (
    <button
      type="button"
      onClick={() => {
        setView(key);
        if (key === 'store') void refreshStores();
      }}
      className={clsx(
        'inline-flex h-8 cursor-pointer items-center gap-2 rounded-md border-0 px-3.5 font-[inherit] text-[13px] font-medium transition-colors',
        view === key
          ? 'bg-neutral-700/70 text-neutral-50'
          : 'bg-transparent text-neutral-400 hover:text-neutral-200'
      )}
    >
      {label}
      {count !== undefined && (
        <span className="rounded bg-neutral-900/60 px-1.5 text-[11px] tabular-nums text-neutral-400">
          {count}
        </span>
      )}
    </button>
  );

  return (
    <Spin spinning={loading}>
      {modalContextHolder}
      <PageHeader tab="apps" />
      <div className="mb-4 flex flex-wrap items-center gap-3">
        <div className="inline-flex rounded-lg bg-neutral-800/60 p-1 ring-1 ring-inset ring-neutral-700/50">
          {segment('store', t('settings.apps.store'), catalog.length || undefined)}
          {segment('installed', t('settings.apps.installed'), installed.length)}
        </div>
        <Input
          allowClear
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          prefix={<SearchIcon size={15} className="text-neutral-500" />}
          placeholder={t('settings.rigelKvm.appsSearch')}
          className="h-10 max-w-[320px] flex-1"
        />
        <div className="flex flex-wrap items-center gap-1.5">
          {['', ...filterTypes].map((type) => {
            const item = type ? typeIcons[type] : undefined;
            const Icon = item?.icon;
            return (
              <button
                key={type || 'all'}
                type="button"
                onClick={() => setTypeFilter(type)}
                className={clsx(
                  'inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full border-0 px-3 font-[inherit] text-[12.5px] transition-colors',
                  typeFilter === type
                    ? 'bg-[color-mix(in_srgb,var(--rigel-accent)_15%,transparent)] ring-[color-mix(in_srgb,var(--rigel-accent)_40%,transparent)] text-[var(--rigel-accent)] ring-1 ring-inset'
                    : 'bg-transparent text-neutral-400 ring-1 ring-inset ring-neutral-700/50 hover:text-neutral-200'
                )}
              >
                {Icon && <Icon size={13} />}
                {item ? t(`settings.rigelApps.${item.key}`) : t('settings.rigelKvm.appsAll')}
              </button>
            );
          })}
        </div>
      </div>
      {view === 'store' ? storePane : installedPane}

      <Modal
        open={!!pending}
        title={pending?.app.manifest.name}
        okText={t(pending?.source === 'edit' ? 'settings.apps.saveEnv' : 'settings.apps.install')}
        onOk={() => void install()}
        onCancel={() => setPending(null)}
        confirmLoading={loading}
      >
        {pending && (
          <>
            <label className="mb-1 block text-xs text-neutral-500">
              {t('settings.apps.appId')}
            </label>
            <Input className={inputClass} value={pending.app.manifest.app_id} disabled />
            {pending.source !== 'edit' && pending.app.manifest.rigel?.types?.length ? (
              <div className="mt-4 space-y-2.5">
                <AppTypes types={pending.app.manifest.rigel.types} />
                <AppPermissions permissions={pending.app.manifest.rigel.permissions} />
              </div>
            ) : null}
            {Object.keys(pending.app.manifest.env ?? {}).length > 0 && (
              <div className="mt-4 text-sm font-medium">{t('settings.apps.environment')}</div>
            )}
            {Object.entries(pending.app.manifest.env ?? {}).map(([name, spec]) => (
              <div className="mt-3" key={name}>
                <label className="mb-1 flex gap-2 text-xs text-neutral-300">
                  <span>{spec.label || name}</span>
                  {spec.required && <Tag color="red">{t('settings.apps.required')}</Tag>}
                  {spec.secret && <Tag>{t('settings.apps.secret')}</Tag>}
                </label>
                {spec.secret ? (
                  <Input.Password
                    value={env[name] ?? ''}
                    placeholder={spec.configured ? '••••••••' : spec.default}
                    onChange={(event) =>
                      setEnv((values) => ({ ...values, [name]: event.target.value }))
                    }
                  />
                ) : (
                  <Input
                    value={env[name] ?? ''}
                    placeholder={spec.default}
                    onChange={(event) =>
                      setEnv((values) => ({ ...values, [name]: event.target.value }))
                    }
                  />
                )}
                {pending.source === 'edit' && spec.secret && spec.configured && !env[name] && (
                  <div className="mt-1 text-xs text-neutral-500">
                    {t('settings.apps.configured')}
                  </div>
                )}
                {spec.description && (
                  <div className="mt-1 text-xs text-neutral-500">{spec.description}</div>
                )}
              </div>
            ))}
          </>
        )}
      </Modal>

      <Modal
        open={serverModal}
        title={t('settings.apps.servers')}
        okText={t('settings.apps.saveServers')}
        onOk={() => void saveServers()}
        onCancel={() => setServerModal(false)}
      >
        <div className="space-y-3">
          {serverDrafts.map((server, index) => (
            <Card key={`${server.id}-${index}`} size="small">
              <div className="space-y-2">
                <Input
                  placeholder="official"
                  value={server.id}
                  disabled={server.builtin}
                  onChange={(event) =>
                    setServerDrafts((items) =>
                      items.map((item, i) =>
                        i === index ? { ...item, id: event.target.value } : item
                      )
                    )
                  }
                />
                <Input
                  placeholder={t('settings.apps.serverName')}
                  value={server.name}
                  disabled={server.builtin}
                  onChange={(event) =>
                    setServerDrafts((items) =>
                      items.map((item, i) =>
                        i === index ? { ...item, name: event.target.value } : item
                      )
                    )
                  }
                />
                <Input
                  placeholder={t('settings.apps.serverURL')}
                  value={server.url}
                  disabled={server.builtin}
                  onChange={(event) =>
                    setServerDrafts((items) =>
                      items.map((item, i) =>
                        i === index ? { ...item, url: event.target.value } : item
                      )
                    )
                  }
                />
                <div className="flex items-center justify-between">
                  <Checkbox
                    checked={server.official}
                    disabled={server.builtin}
                    onChange={(event) =>
                      setServerDrafts((items) =>
                        items.map((item, i) =>
                          i === index ? { ...item, official: event.target.checked } : item
                        )
                      )
                    }
                  >
                    {t('settings.apps.official')}
                  </Checkbox>
                  <Button
                    danger
                    size="small"
                    icon={<Trash2Icon size={14} />}
                    disabled={server.builtin}
                    onClick={() => setServerDrafts((items) => items.filter((_, i) => i !== index))}
                  />
                </div>
              </div>
            </Card>
          ))}
          <Button
            block
            icon={<PlusIcon size={15} />}
            onClick={() =>
              setServerDrafts((items) => [
                ...items,
                { id: '', name: '', url: '', official: false, builtin: false }
              ])
            }
          >
            {t('settings.apps.addServer')}
          </Button>
        </div>
      </Modal>

      <Modal
        open={logModal}
        width={760}
        title={t('settings.apps.installLog')}
        closable={!installing}
        maskClosable={false}
        keyboard={!installing}
        onCancel={() => !installing && setLogModal(false)}
        footer={[
          <Button
            key="copy"
            icon={<CopyIcon size={14} />}
            onClick={() => void navigator.clipboard.writeText(installLog)}
          >
            {t('settings.apps.copyLog')}
          </Button>,
          installing && (
            <Button
              key="cancel"
              danger
              loading={cancellingInstall}
              onClick={() => {
                setCancellingInstall(true);
                installAbort.current?.abort();
              }}
            >
              {t(
                cancellingInstall
                  ? 'settings.apps.cancellingInstall'
                  : 'settings.apps.cancelInstall'
              )}
            </Button>
          ),
          <Button
            key="close"
            type="primary"
            disabled={installing}
            onClick={() => setLogModal(false)}
          >
            {t('settings.apps.closeLog')}
          </Button>
        ]}
      >
        <div className="mb-2 text-xs text-neutral-500">
          {t(installing ? 'settings.apps.installing' : 'settings.apps.installFinished')}
        </div>
        <div className="max-h-[55vh] overflow-auto whitespace-pre-wrap break-all rounded bg-black p-3 font-mono text-xs leading-5 text-neutral-200">
          {installLog || t('settings.apps.installing')}
          <div ref={logEnd} />
        </div>
      </Modal>
    </Spin>
  );
};
