import { ChangeEvent, useEffect, useRef, useState } from 'react';
import { Input } from 'antd';
import { DownloadIcon, HardDriveDownloadIcon, UploadIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as authApi from '@/api/auth.ts';
import { fetchCredentials } from '@/api/media.ts';
import * as api from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { useAuthRateLimit } from '@/hooks/useAuthRateLimit.ts';
import { Card } from '@/components/rigel/surfaces.tsx';

import { SensitiveActionModal } from '../account/sensitive-action-modal.tsx';

// Sauvegarde des réglages de Rigel (04/12, ancienne app « Settings
// Backup ») : écran, fuseau, services, utilisateur du Mac, confiance de
// l'IA, macros, scénarios, guetteurs, tâches, et depuis le 11/12 la barre
// d'outils et les lecteurs en plus. Ni mot de passe, ni clé.
//
// Bloc 079 (11/12) : la copie du firmware Rigel installé, à télécharger
// pour tout remettre si un autre firmware le remplace (demande d'Emm).
//
// A restore asks for the password, or the two-factor code when that is on: it
// changes security settings.

type Pending = { file: string; settings: Record<string, unknown>; twoFactor: boolean };

const buttonClass =
  'box-border inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 hover:border-neutral-500 disabled:cursor-default disabled:opacity-50';

export const Backup = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const fileRef = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);
  const [pending, setPending] = useState<Pending>();
  const [password, setPassword] = useState('');
  const [code, setCode] = useState('');
  const [error, setError] = useState('');
  const rateLimit = useAuthRateLimit();
  const [firmware, setFirmware] = useState<api.FirmwareBackup>();

  useEffect(() => {
    api
      .getFirmwareBackup()
      .then((rsp) => {
        if (rsp.code === 0) setFirmware(rsp.data as api.FirmwareBackup);
      })
      .catch(() => undefined);
  }, []);

  // Le statut d'abord (un refus rendrait sinon un fichier JSON nommé .tar.gz),
  // puis le navigateur télécharge lui même, sans tout garder en mémoire.
  async function saveFirmware() {
    const url = api.firmwareBackupUrl();
    const controller = new AbortController();
    try {
      const rsp = await fetch(url, { credentials: fetchCredentials(), signal: controller.signal });
      if (!rsp.ok || rsp.headers.get('content-type')?.includes('application/json')) {
        const data = await rsp.json().catch(() => null);
        feedback.error(data?.msg ?? `${rsp.status}`);
        return;
      }
    } catch {
      feedback.error('');
      return;
    } finally {
      controller.abort();
    }
    const a = document.createElement('a');
    a.href = url;
    a.download = '';
    document.body.appendChild(a);
    a.click();
    a.remove();
  }

  async function save() {
    const rsp = await api.getBackup().catch(() => undefined);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    const blob = new Blob([JSON.stringify(rsp.data, null, 2)], { type: 'application/json' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = `rigel-settings-${new Date().toISOString().slice(0, 10)}.json`;
    a.click();
    URL.revokeObjectURL(a.href);
  }

  function close() {
    setPending(undefined);
    setPassword('');
    setCode('');
    setError('');
    rateLimit.clear();
  }

  async function choose(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;
    let settings: unknown;
    try {
      settings = JSON.parse(await file.text());
    } catch {
      settings = undefined;
    }
    if (typeof settings !== 'object' || settings === null || Array.isArray(settings)) {
      feedback.error(k('backupBad'));
      return;
    }
    setBusy(true);
    try {
      // Which credential the server takes depends on 2FA, so ask it first.
      const rsp = await authApi.getTwoFactorStatus();
      const status = rsp.data as authApi.TwoFactorStatus | undefined;
      if (rsp.code !== 0 || typeof status?.enabled !== 'boolean') {
        feedback.error(rsp.msg);
        return;
      }
      close();
      setPending({
        file: file.name,
        settings: settings as Record<string, unknown>,
        twoFactor: status.enabled
      });
    } catch {
      feedback.error(t('auth.verificationFailed'));
    } finally {
      setBusy(false);
    }
  }

  async function restore() {
    if (!pending || busy || rateLimit.isLocked) return;
    const { settings, twoFactor } = pending;
    if (twoFactor ? !code.trim() : !password) return;
    setBusy(true);
    setError('');
    try {
      const verified = await authApi.verifySensitiveAction(
        'restore_settings',
        twoFactor ? undefined : password,
        twoFactor ? code.trim() : ''
      );
      const data = verified.data as authApi.SensitiveActionData | undefined;
      if (verified.code !== 0 || !data?.challenge) {
        setPassword('');
        setCode('');
        const limit = authApi.getAuthRateLimitData(verified);
        if (limit) rateLimit.lock(limit);
        setError(t('auth.verificationFailed'));
        return;
      }
      const rsp = await api.restoreBackup({ ...settings, challenge: data.challenge });
      close();
      if (rsp.code !== 0) {
        feedback.error(rsp.msg);
        return;
      }
      const list = (rsp.data.restored as string[]).join(', ');
      // Two sentences on two lines, and long enough to read the second one.
      feedback.success(
        <span>
          {k('backupRestored', { list })}
          <br />
          {k('backupRestart')}
        </span>,
        10
      );
    } catch {
      close();
      feedback.error(k('backupBad'));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card className="p-4">
      {firmware && (
        <div className="mb-4 border-x-0 border-b border-t-0 border-solid border-neutral-700/50 pb-4">
          <div className="mb-1 text-[13px] font-medium text-neutral-200">{k('fwTitle')}</div>
          <div className="mb-3 text-[13px] text-neutral-400">
            {firmware.available
              ? k('fwHint', { v: firmware.version })
              : k('fwWait', { v: firmware.version })}
          </div>
          <button
            className={buttonClass}
            disabled={!firmware.available}
            onClick={() => void saveFirmware()}
          >
            <HardDriveDownloadIcon size={15} />
            {k('fwSave', { size: Math.max(1, Math.round(firmware.size / 1048576)) })}
          </button>
        </div>
      )}
      <div className="mb-3 text-[13px] text-neutral-400">{k('backupHint')}</div>
      <div className="flex flex-wrap gap-2">
        <button className={buttonClass} onClick={() => void save()}>
          <DownloadIcon size={15} />
          {k('backupSave')}
        </button>
        <button className={buttonClass} disabled={busy} onClick={() => fileRef.current?.click()}>
          <UploadIcon size={15} />
          {k('backupRestore')}
        </button>
        <input
          ref={fileRef}
          type="file"
          accept="application/json,.json"
          className="hidden"
          onChange={(e) => void choose(e)}
        />
      </div>
      <SensitiveActionModal
        open={pending !== undefined}
        title={k('backupRestore')}
        description={k('backupConfirm', { file: pending?.file ?? '' })}
        confirmText={k('backupRestore')}
        requirePassword={!pending?.twoFactor}
        password={password}
        onPasswordChange={setPassword}
        error={
          rateLimit.isLocked
            ? t('settings.account.authRateLimited', { seconds: rateLimit.retryAfter })
            : error
        }
        isLoading={busy}
        isLocked={rateLimit.isLocked}
        onSubmit={() => void restore()}
        onCancel={() => {
          if (!busy) close();
        }}
        submitDisabled={pending?.twoFactor === true && !code.trim()}
        extra={
          pending?.twoFactor ? (
            <Input
              autoFocus
              value={code}
              autoComplete="one-time-code"
              placeholder={t('settings.account.authCodeOrRecoveryCode')}
              disabled={busy || rateLimit.isLocked}
              onChange={(event) => setCode(event.target.value)}
              onPressEnter={() => void restore()}
            />
          ) : undefined
        }
      />
    </Card>
  );
};
