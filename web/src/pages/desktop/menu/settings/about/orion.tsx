import { useEffect, useRef, useState } from 'react';
import clsx from 'clsx';
import { HardDriveIcon, LoaderCircleIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { IntegrityState, OrionDiag } from '@/api/rigel.ts';
import { Card, SectionLabel } from '@/components/rigel/surfaces.tsx';

// Base Orion et vérification du stockage (17/12). Orion : dtb sans
// l'interruption du chien de garde 0, nourri par systemd. Stockage : les
// empreintes de chaque fichier du système, recalculées chaque jour.

// Relecture toutes les 5 s pendant une passe (la passe dure quelques
// minutes) ; sinon une seule lecture à l'ouverture.
const RELECTURE_MS = 5000;

// Marque d'Orion (canevas « Logo Orion », 18/12) : l'anneau de la ceinture,
// bleu #038AFF du mot dessiné par Emm quand Orion est en place.
const MarqueOrion = ({ actif }: { actif: boolean }) => (
  <svg
    width="20"
    height="20"
    viewBox="0 0 200 200"
    aria-hidden="true"
    className={clsx('mt-0.5 shrink-0', actif ? 'text-[#038AFF]' : 'text-neutral-500')}
  >
    <circle cx="100" cy="100" r="78" fill="none" stroke="currentColor" strokeWidth="14" />
    <circle cx="70" cy="115" r="14" fill="currentColor" />
    <circle cx="100" cy="100" r="14" fill="currentColor" />
    <circle cx="130" cy="85" r="14" fill="currentColor" />
  </svg>
);

export const Orion = () => {
  const { t, i18n } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const [etat, setEtat] = useState<IntegrityState | null>(null);
  const [diag, setDiag] = useState<OrionDiag | null>(null);
  const minuterie = useRef<number>();

  async function lire() {
    const rsp = await api.getIntegrity().catch(() => undefined);
    if (rsp?.code !== 0) return;
    const e = rsp.data as IntegrityState;
    setEtat(e);
    window.clearTimeout(minuterie.current);
    if (e.running) minuterie.current = window.setTimeout(() => void lire(), RELECTURE_MS);
  }

  useEffect(() => {
    void lire();
    api
      .getOrionDiag()
      .then((rsp: any) => rsp?.code === 0 && setDiag(rsp.data as OrionDiag))
      .catch(() => undefined);
    return () => window.clearTimeout(minuterie.current);
  }, []);

  const [changement, setChangement] = useState(false);
  async function basculer(actif: boolean) {
    setChangement(true);
    await api.setOrion(actif).catch(() => undefined);
    setChangement(false);
    void lire();
  }

  async function verifier() {
    await api.startIntegrityCheck().catch(() => undefined);
    void lire();
  }

  if (!etat) return null;
  const o = etat.orion;
  const orionTexte = o.removed
    ? 'orionRemoved'
    : /^\d+$/.test(o.version)
      ? o.pending
        ? 'orionPending'
        : 'orionOn'
      : o.version === 'partial'
        ? 'orionPartial'
        : 'orionOff';
  // Version numérotée (1 : arbre et chien de garde, 2 : plus le noyau).
  const orionActif = /^\d+$/.test(o.version) && !o.removed;
  const date = etat.finished
    ? new Date(etat.finished * 1000).toLocaleString(i18n.language, {
        dateStyle: 'medium',
        timeStyle: 'short'
      })
    : '';

  return (
    <div style={{ breakInside: 'avoid' }}>
      <SectionLabel>{k('orionTitle')}</SectionLabel>
      <Card className="p-4">
        <div className="flex items-start gap-3">
          <MarqueOrion actif={orionActif} />
          <div className="min-w-0 flex-1">
            <div className="text-[13px] text-neutral-200">{k(orionTexte)}</div>
            <div className="mt-1 font-mono text-[11.5px] text-neutral-500">
              {orionActif && `v${o.version} · `}dtb {o.dtb} · watchdog{' '}
              {o.watchdog ? 'systemd' : 'off'}
              {o.kernel && ` · kernel ${o.kernel}`}
            </div>
            {diag && (
              <div className="mt-2 flex flex-col gap-1 text-[12px] text-neutral-400">
                <span className={diag.abort ? 'text-amber-300' : undefined}>
                  {k(diag.abort ? 'orionLastAbort' : 'orionLastNormal')}
                </span>
                {diag.power_cut && <span className="text-amber-300">{k('orionPowerCut')}</span>}
                {diag.crash_cause && (
                  <span className="text-amber-300">
                    {k('orionCrashCause', { cause: diag.crash_cause })}
                  </span>
                )}
                {diag.boot_steps && diag.boot_steps.length > 0 && (
                  <details>
                    <summary className="cursor-pointer select-none">{k('orionBootSteps')}</summary>
                    <ul className="mt-1 flex flex-col gap-0.5 font-mono text-[11.5px] text-neutral-500">
                      {diag.boot_steps.map((l) => (
                        <li key={l}>{l}</li>
                      ))}
                    </ul>
                  </details>
                )}
                {diag.crash_logs.length > 0 && (
                  <span className="text-amber-300">
                    {k('orionCrashLogs', { n: diag.crash_logs.length })} ·{' '}
                    <a
                      className="text-amber-200 underline"
                      href={api.orionCrashLogUrl()}
                      target="_blank"
                      rel="noreferrer"
                    >
                      {k('orionCrashOpen')}
                    </a>
                  </span>
                )}
                {diag.written_kb > 0 && (
                  <span>
                    {/* Go et Mo décimaux, comme le Finder. 18/12 : la moyenne
                        vaut 0 tant qu'il n'y a pas deux jours de relevés ;
                        on n'affiche alors que le total. */}
                    {k(diag.avg_day_kb > 0 ? 'orionWritten' : 'orionWrittenTotal', {
                      total: ((diag.written_kb * 1024) / 1e9).toLocaleString(i18n.language, {
                        maximumFractionDigits: 1
                      }),
                      day: Math.round((diag.avg_day_kb * 1024) / 1e6)
                    })}
                  </span>
                )}
              </div>
            )}
          </div>
          {(o.dtb === 'orion' || o.dtb === 'sipeed') && (
            <button
              className="box-border inline-flex h-9 shrink-0 cursor-pointer items-center rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 hover:border-neutral-500 disabled:cursor-default disabled:opacity-50"
              disabled={changement}
              onClick={() => void basculer(!orionActif)}
            >
              {k(orionActif ? 'orionRemove' : 'orionInstall')}
            </button>
          )}
        </div>
      </Card>

      <SectionLabel>{k('integTitle')}</SectionLabel>
      <Card className="p-4">
        <div className="flex items-center justify-between gap-3">
          <span className="text-[13px] text-neutral-400">{k('integHint')}</span>
          <button
            className="box-border inline-flex h-9 shrink-0 cursor-pointer items-center gap-2 rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 hover:border-neutral-500 disabled:cursor-default disabled:opacity-50"
            disabled={etat.running}
            onClick={() => void verifier()}
          >
            {etat.running ? (
              <LoaderCircleIcon size={15} className="animate-spin" />
            ) : (
              <HardDriveIcon size={15} />
            )}
            {k('integRun')}
          </button>
        </div>
        <div className="mt-3 border-0 border-t border-solid border-neutral-800 pt-3 text-[13px]">
          {etat.running ? (
            <span className="text-neutral-400">{k('integRunning')}</span>
          ) : !etat.finished ? (
            <span className="text-neutral-400">{k('integNever')}</span>
          ) : (
            <>
              <div className="flex items-center gap-2.5">
                <span
                  className={clsx(
                    'size-2 shrink-0 rounded-full',
                    etat.problem_count > 0
                      ? 'bg-red-400'
                      : (etat.reread_count ?? 0) > 0
                        ? 'bg-amber-400'
                        : 'bg-emerald-400'
                  )}
                />
                <span className="text-neutral-200">
                  {etat.problem_count > 0
                    ? k('integBad', { n: etat.problem_count })
                    : (etat.reread_count ?? 0) > 0
                      ? k('integReread', { n: etat.reread_count })
                      : k('integOk')}
                </span>
              </div>
              <div className="mt-1 text-[11.5px] text-neutral-500">
                {k('integLast', {
                  files: etat.files.toLocaleString(i18n.language),
                  // Mo décimaux, comme le Finder (942 560 327 octets : 943 Mo).
                  mb: Math.round(etat.bytes / 1e6),
                  s: etat.duration_s ?? 0,
                  date
                })}
              </div>
              {etat.problems.length > 0 && (
                <div className="mt-2 flex max-h-48 flex-col overflow-y-auto">
                  {etat.problems.map((p) => (
                    <div
                      key={p.path}
                      className={clsx(
                        'truncate font-mono text-[11.5px]',
                        p.kind === 'reread' ? 'text-amber-300' : 'text-red-300'
                      )}
                      title={p.detail}
                    >
                      {p.kind} · {p.path}
                    </div>
                  ))}
                </div>
              )}
            </>
          )}
        </div>
      </Card>
    </div>
  );
};
