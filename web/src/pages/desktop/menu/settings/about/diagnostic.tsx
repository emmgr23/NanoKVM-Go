import { useState } from 'react';
import clsx from 'clsx';
import { LoaderCircleIcon, StethoscopeIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { DiagnosticCheck } from '@/api/rigel.ts';
import { Card, SectionLabel } from '@/components/rigel/surfaces.tsx';

// Diagnostic du boîtier (04/12, ancienne app « Diagnostic ») : réseau, box,
// DNS, Internet, entrée vidéo, lien USB, ordinateur branché, stockage,
// lecteur de texte, Bluetooth ; une ligne par vérification.

export const Diagnostic = () => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [checks, setChecks] = useState<DiagnosticCheck[] | null>(null);
  const [running, setRunning] = useState(false);

  async function run() {
    setRunning(true);
    const rsp = await api.getDiagnostic().catch(() => undefined);
    setRunning(false);
    if (rsp?.code === 0) setChecks(rsp.data as DiagnosticCheck[]);
  }

  // Une seule colonne pour la carte : sans cela, les résultats partaient dans
  // la colonne de droite (vu dans la maquette le 04/12).
  return (
    <div style={{ breakInside: 'avoid' }}>
      <SectionLabel>{k('diagTitle')}</SectionLabel>
      <Card className="p-4">
        <div className="flex items-center justify-between gap-3">
          <span className="text-[13px] text-neutral-400">{k('diagHint')}</span>
          <button
            className="box-border inline-flex h-9 shrink-0 cursor-pointer items-center gap-2 rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 hover:border-neutral-500 disabled:cursor-default disabled:opacity-50"
            disabled={running}
            onClick={() => void run()}
          >
            {running ? (
              <LoaderCircleIcon size={15} className="animate-spin" />
            ) : (
              <StethoscopeIcon size={15} />
            )}
            {k('diagRun')}
          </button>
        </div>
        {checks && (
          <div className="mt-3 flex flex-col">
            {checks.map((c) => (
              <div
                key={c.name}
                className="flex items-center gap-2.5 border-0 border-t border-solid border-neutral-800 py-2 text-[13px]"
              >
                <span
                  className={clsx(
                    'size-2 shrink-0 rounded-full',
                    c.ok ? 'bg-emerald-400' : 'bg-red-400'
                  )}
                />
                <span className="w-40 shrink-0 text-neutral-200">{c.name}</span>
                <span className="min-w-0 truncate text-neutral-400">{c.detail}</span>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
};
