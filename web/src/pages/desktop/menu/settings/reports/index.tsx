import { useCallback, useEffect, useState } from 'react';
import clsx from 'clsx';
import { ChevronLeftIcon, DownloadIcon, Trash2Icon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { TestReport } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { IconButton, Notice } from '@/components/rigel/controls.tsx';
import { PageHeader, Section } from '@/components/rigel/page.tsx';

// Rapports de test (A3, 04/12) : l'IA branchée au MCP du boîtier teste une
// app sur l'iPhone, l'iPad ou l'ordinateur et remplit le rapport étape par
// étape (test_start, test_step, test_end). Ici on les relit, avec la capture
// de chaque étape, et on télécharge la page autonome.

const tone: Record<string, string> = {
  pass: 'bg-emerald-500/15 text-emerald-300',
  fail: 'bg-red-500/15 text-red-300',
  blocked: 'bg-amber-500/15 text-amber-300',
  info: 'bg-neutral-700/50 text-neutral-300'
};

function when(ms: number) {
  return new Date(ms).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

export const Reports = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);
  const [list, setList] = useState<TestReport[]>([]);
  const [open, setOpen] = useState<TestReport | null>(null);

  const load = useCallback(() => {
    api
      .getReports()
      .then((rsp: any) => rsp?.code === 0 && setList(rsp.data.reports ?? []))
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    load();
    const id = window.setInterval(load, 5000);
    return () => window.clearInterval(id);
  }, [load]);

  async function show(id: string) {
    const rsp = await api.getReport(id).catch(() => undefined);
    if (rsp?.code === 0) setOpen(rsp.data);
    else feedback.error(rsp?.msg ?? '');
  }

  async function remove(id: string) {
    const rsp = await api.deleteReport(id).catch(() => undefined);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    setOpen(null);
    load();
  }

  const verdict = (v?: string) =>
    v ? (
      <span className={clsx('rounded-full px-2 py-0.5 text-[11px] font-semibold', tone[v])}>
        {k(`verdict_${v}`)}
      </span>
    ) : (
      <span className={clsx('rounded-full px-2 py-0.5 text-[11px]', tone.info)}>
        {k('running')}
      </span>
    );

  if (open) {
    return (
      <>
        <PageHeader
          tab="reports"
          extra={
            <div className="flex gap-1">
              <a
                className="inline-flex size-8 items-center justify-center rounded-lg text-neutral-400 hover:bg-neutral-700/60 hover:text-neutral-100"
                href={api.reportHtmlUrl(open.id)}
                title={k('reportsDownload')}
                aria-label={k('reportsDownload')}
              >
                <DownloadIcon size={16} />
              </a>
              <IconButton
                aria-label={k('remove')}
                title={k('remove')}
                onClick={() => void remove(open.id)}
              >
                <Trash2Icon size={16} />
              </IconButton>
            </div>
          }
        />
        <button
          type="button"
          className="mb-3 inline-flex cursor-pointer items-center gap-1 border-0 bg-transparent p-0 font-[inherit] text-[13px] text-neutral-400 hover:text-neutral-100"
          onClick={() => setOpen(null)}
        >
          <ChevronLeftIcon size={15} />
          {k('reportsAll')}
        </button>
        <Section>
          <div className="flex items-center gap-2">
            <span className="text-[15px] font-semibold text-neutral-50">{open.title}</span>
            {verdict(open.verdict)}
          </div>
          <div className="text-[12px] text-neutral-500">
            {[when(open.started), open.target].filter(Boolean).join(' · ')}
          </div>
          {open.goal && <div className="text-[13px] text-neutral-300">{open.goal}</div>}
          {open.summary && (
            <div className="text-[13px] font-medium text-neutral-100">{open.summary}</div>
          )}
        </Section>
        {(open.steps ?? []).map((s) => (
          <Section key={s.n}>
            <div className="flex items-start gap-2">
              <span
                className={clsx(
                  'rounded-md px-1.5 py-0.5 text-[11px] font-semibold',
                  tone[s.result]
                )}
              >
                {s.n}
              </span>
              <span className="text-[14px] text-neutral-100">{s.action}</span>
            </div>
            {s.expected && (
              <div className="text-[12.5px] text-neutral-400">
                <div className="text-[11px] uppercase tracking-wide text-neutral-500">
                  {k('expected')}
                </div>
                {s.expected}
              </div>
            )}
            {s.observed && (
              <div className="text-[12.5px] text-neutral-300">
                <div className="text-[11px] uppercase tracking-wide text-neutral-500">
                  {k('observed')}
                </div>
                {s.observed}
              </div>
            )}
            {s.screenshot && (
              <img
                alt=""
                loading="lazy"
                src={api.reportShotUrl(open.id, s.n)}
                className="w-full rounded-lg border border-solid border-neutral-800"
              />
            )}
          </Section>
        ))}
      </>
    );
  }

  return (
    <>
      <PageHeader tab="reports" />
      <Section>
        <div className="text-[12px] leading-relaxed text-neutral-500">{k('reportsHint')}</div>
        {!list.length && <Notice>{k('reportsNone')}</Notice>}
        {list.map((r) => (
          <button
            key={r.id}
            type="button"
            className="flex cursor-pointer items-center gap-3 rounded-lg border-0 bg-transparent p-0 text-left font-[inherit]"
            onClick={() => void show(r.id)}
          >
            <div className="min-w-0 flex-1">
              <div className="truncate text-[14px] text-neutral-100">{r.title}</div>
              <div className="truncate text-[12px] text-neutral-500">
                {[when(r.started), r.target].filter(Boolean).join(' · ')}
              </div>
            </div>
            {verdict(r.verdict)}
          </button>
        ))}
      </Section>
    </>
  );
};
