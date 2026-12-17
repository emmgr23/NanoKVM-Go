import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { UpdateTrial } from '@/api/rigel.ts';
import { Dot } from '@/components/rigel/controls.tsx';
import { Card } from '@/components/rigel/surfaces.tsx';

// Mise à jour à l'essai (F7, 04/12) : la version installée est confirmée
// après 90 s de bon fonctionnement ; sinon le boîtier revient seul à la
// version confirmée d'avant au bout de 5 minutes (si Sipeed l'a gardée en
// cache).

export const Trial = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const [s, setS] = useState<UpdateTrial | null>(null);

  useEffect(() => {
    api
      .getUpdateTrial()
      .then((rsp: any) => rsp?.code === 0 && setS(rsp.data))
      .catch(() => undefined);
  }, []);

  if (!s || !s.installed) return null;
  // Titre et carte ensemble dans une colonne (sinon coupés entre deux
  // colonnes, vu dans la maquette le 04/12).
  return (
    <div style={{ breakInside: 'avoid' }}>
      <div className="mb-2 mt-5 text-[12px] font-medium text-neutral-500">{k('trialTitle')}</div>
      <Card className="p-4">
        <div className="mb-2 text-[13px] text-neutral-400">{k('trialHint')}</div>
        <div className="flex flex-col gap-1.5 text-[13px] text-neutral-200">
          <div className="flex items-center gap-2">
            <Dot tone={s.on_trial ? 'warn' : 'ok'} />
            {s.on_trial
              ? k('trialOn', { version: s.installed, previous: s.confirmed })
              : k('trialConfirmed', { version: s.installed })}
          </div>
          <div className="flex items-center gap-2">
            <Dot tone={s.previous_cached ? 'ok' : 'off'} />
            {s.previous_cached ? k('trialBackReady') : k('trialBackNone')}
          </div>
          {s.last_rollback && (
            <div className="text-[12px] text-amber-300">
              {k('trialRolledBack', { what: s.last_rollback })}
            </div>
          )}
        </div>
      </Card>
    </div>
  );
};
