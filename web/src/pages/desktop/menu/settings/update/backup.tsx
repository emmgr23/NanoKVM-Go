import { ChangeEvent, useEffect, useRef, useState } from 'react';
import { DownloadIcon, HardDriveDownloadIcon, UploadIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { fetchCredentials } from '@/api/media.ts';
import * as api from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { useSensitiveConfirmation } from '@/hooks/useSensitiveConfirmation.tsx';
import { Card } from '@/components/rigel/surfaces.tsx';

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

const buttonClass =
  'box-border inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 hover:border-neutral-500 disabled:cursor-default disabled:opacity-50';

export const Backup = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const fileRef = useRef<HTMLInputElement>(null);
  const confirmation = useSensitiveConfirmation();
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
    const chosen = settings as Record<string, unknown>;
    await confirmation.ask({
      action: 'restore_settings',
      title: k('backupRestore'),
      description: k('backupConfirm', { file: file.name }),
      confirmText: k('backupRestore'),
      run: (challenge) => restore({ ...chosen, challenge })
    });
  }

  async function restore(settings: Record<string, unknown>) {
    const rsp = await api.restoreBackup(settings).catch(() => undefined);
    if (!rsp) {
      feedback.error(k('backupBad'));
      return;
    }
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
        <button
          className={buttonClass}
          disabled={confirmation.busy}
          onClick={() => fileRef.current?.click()}
        >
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
      {confirmation.modal}
    </Card>
  );
};
