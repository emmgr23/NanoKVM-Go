import { ChangeEvent, useRef, useState } from 'react';
import { DownloadIcon, UploadIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { Card } from '@/components/rigel/surfaces.tsx';

// Sauvegarde des réglages de Rigel (04/12, ancienne app « Settings
// Backup ») : écran, fuseau, services, utilisateur du Mac, confiance de
// l'IA, macros, scénarios, guetteurs, tâches. Ni mot de passe, ni clé.

const buttonClass =
  'box-border inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 hover:border-neutral-500 disabled:cursor-default disabled:opacity-50';

export const Backup = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const fileRef = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);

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

  async function restore(e: ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) return;
    setBusy(true);
    try {
      const settings = JSON.parse(await file.text());
      const rsp = await api.restoreBackup(settings);
      if (rsp.code !== 0) feedback.error(rsp.msg);
      else
        feedback.success(k('backupRestored', { list: (rsp.data.restored as string[]).join(', ') }));
    } catch {
      feedback.error(k('backupBad'));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card>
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
          onChange={(e) => void restore(e)}
        />
      </div>
    </Card>
  );
};
