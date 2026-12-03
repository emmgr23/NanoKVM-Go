import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Input, Select } from 'antd';
import clsx from 'clsx';
import { CopyIcon, DownloadIcon, EraserIcon, SearchIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { JournalEntry } from '@/api/rigel.ts';
import { PageHeader } from '@/components/rigel/page.tsx';

// Journal du boîtier : Live (ce qui arrive depuis l'ouverture ou le dernier
// Effacer), Aujourd'hui, et les 5 jours d'avant gardés par Rigel. Effacer
// vide seulement le Live ; Copier copie le Live puis le vide (Aujourd'hui
// reste entier, pour ne pas renvoyer deux fois les mêmes lignes).

type View = 'live' | string; // 'live' ou une date AAAA-MM-JJ
type Source = 'all' | 'screen' | 'garde' | 'system';
type Level = 'all' | 'info' | 'warn' | 'error';

// Le Live interroge le fichier du jour et l'activité du serveur chaque
// seconde, et journald toutes les 2 s (journalctl coûte un processus) ; il
// garde au plus 5000 lignes. À l'ouverture, il montre les 200 dernières
// lignes d'activité (03/12, Emm : un Live vide ne sert à rien pour déboguer).
const LIVE_PERIOD_MS = 1000;
const SYSTEM_PERIOD_MS = 2000;
const LIVE_MAX = 5000;
const LEVEL_RANK: Record<string, number> = { debug: 0, info: 1, warn: 2, error: 3 };
// Services de Sipeed (journald), le fichier du serveur (nanokvm-server) et
// l'installateur des mises à jour (nanokvm-self-update).
const SYSTEM_SOURCES = new Set([
  'kvmcomm',
  'nanokvm-go',
  'nanokvm',
  'nanokvm-server',
  'nanokvm-self-update',
  'init.scope',
  // Activité continue du serveur (service/rigel/activite.go, 03/12).
  'http',
  'entrees',
  'etat',
  'video'
]);

function localDay(d = new Date()) {
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

function sourceKind(src: string): Source {
  if (src === 'garde') return 'garde';
  if (SYSTEM_SOURCES.has(src)) return 'system';
  return 'screen';
}

function lineText(e: JournalEntry) {
  return `${e.t} ${e.lvl.toUpperCase()} ${e.src}: ${e.msg}`;
}

// Couleurs claires sur fond sombre (thèmes sombre et cyberpunk, classe dark),
// foncées sur le fond clair du thème clair.
const levelClass: Record<string, string> = {
  debug: 'text-neutral-500',
  info: 'text-sky-700 dark:text-sky-300',
  warn: 'text-amber-700 dark:text-amber-300',
  error: 'text-red-600 dark:text-red-400'
};

export const Journal = () => {
  const { t, i18n } = useTranslation();
  const [view, setView] = useState<View>('live');
  const [days, setDays] = useState<string[]>([]);
  const [entries, setEntries] = useState<JournalEntry[]>([]);
  const [live, setLive] = useState<JournalEntry[]>([]);
  const [source, setSource] = useState<Source>('all');
  const [level, setLevel] = useState<Level>('all');
  const [query, setQuery] = useState('');
  const [error, setError] = useState(false);
  const [notice, setNotice] = useState('');
  const [follow, setFollow] = useState(true);
  const listRef = useRef<HTMLDivElement>(null);
  const offsetRef = useRef(0);
  const cursorRef = useRef('');
  const actRef = useRef(0); // numéro de la dernière ligne d'activité reçue
  const today = localDay();

  // Aujourd'hui et les 5 jours d'avant, même sans fichier (jour vide).
  const tabs = useMemo(() => {
    const list: { id: string; label: string }[] = [];
    for (let i = 0; i <= 5; i++) {
      const d = new Date();
      d.setDate(d.getDate() - i);
      const id = localDay(d);
      const label =
        i === 0
          ? t('settings.journal.today')
          : i === 1
            ? t('settings.journal.yesterday')
            : d.toLocaleDateString(i18n.language, { weekday: 'short', day: 'numeric' });
      list.push({ id, label });
    }
    return list;
  }, [t, i18n.language]);

  useEffect(() => {
    api.getJournalDays().then((rsp) => {
      if (rsp.code === 0) setDays(rsp.data.days ?? []);
    });
  }, []);

  // Un jour entier : le fichier de Rigel par tranches, journald et l'activité
  // du serveur, fusionnés.
  const loadDay = useCallback(async (day: string) => {
    setError(false);
    setEntries([]);
    try {
      const all: JournalEntry[] = [];
      let offset = 0;
      for (let guard = 0; guard < 20; guard++) {
        const rsp = await api.getJournal(day, offset, 5000);
        if (rsp.code !== 0) throw new Error(rsp.msg);
        all.push(...(rsp.data.entries as JournalEntry[]));
        offset = rsp.data.offset;
        if (!rsp.data.more) break;
      }
      const sys = await api.getSystemJournal(day, '', 5000);
      if (sys.code === 0) all.push(...(sys.data.entries as JournalEntry[]));
      // Activité du serveur gardée sur le boîtier (03/12) : requêtes, entrées,
      // état toutes les 6 s, y compris avant un redémarrage.
      const act = await api.getActivityDay(day).catch(() => null);
      if (act && act.code === 0) all.push(...(act.data.entries as JournalEntry[]));
      all.sort((a, b) => (a.t < b.t ? -1 : a.t > b.t ? 1 : 0));
      setEntries(all);
    } catch {
      setError(true);
    }
  }, []);

  // Live : on part de la fin actuelle du fichier du jour (seulement le nouveau).
  useEffect(() => {
    if (view !== 'live') return;
    let stopped = false;
    let sysTimer = 0;
    let liveTimer = 0;
    let actTimer = 0;
    const day = localDay();
    const start = async () => {
      const first = await api.getJournal(day, 0, 5000);
      let offset = first.code === 0 ? first.data.offset : 0;
      // Fichier plus long que 5000 lignes : on rejoint la fin.
      while (first.code === 0 && first.data.more && !stopped) {
        const next = await api.getJournal(day, offset, 5000);
        if (next.code !== 0) break;
        offset = next.data.offset;
        if (!next.data.more) break;
      }
      offsetRef.current = offset;
      const sys = await api.getSystemJournal(day, '', 5000);
      const sysEntries = sys.code === 0 ? (sys.data.entries as JournalEntry[]) : [];
      // « next » : d'où repartir même quand le jour n'a encore aucune ligne
      // (avant, le Live System ne démarrait jamais dans ce cas).
      cursorRef.current =
        (sys.code === 0 ? (sys.data.next as string | undefined) : undefined) ??
        (sysEntries.length ? (sysEntries[sysEntries.length - 1].cursor ?? '') : '');
      const add = (fresh: JournalEntry[]) => {
        if (!fresh.length) return;
        setLive((prev) => {
          const merged = [...prev, ...fresh].sort((a, b) => (a.t < b.t ? -1 : a.t > b.t ? 1 : 0));
          return merged.length > LIVE_MAX ? merged.slice(merged.length - LIVE_MAX) : merged;
        });
      };
      const pollFile = async () => {
        if (stopped) return;
        const rsp = await api.getJournal(day, offsetRef.current, 2000).catch(() => null);
        if (rsp && rsp.code === 0) {
          offsetRef.current = rsp.data.offset;
          add(rsp.data.entries as JournalEntry[]);
          setError(false);
        } else if (rsp === null) {
          setError(true);
        }
        liveTimer = window.setTimeout(pollFile, LIVE_PERIOD_MS);
      };
      // Activité : amorce des 200 dernières lignes, puis seulement les neuves.
      const firstAct = await api.getActivity(0, 0).catch(() => null);
      if (firstAct && firstAct.code === 0) {
        actRef.current = firstAct.data.next as number;
        add(firstAct.data.entries as JournalEntry[]);
      }
      const pollActivity = async () => {
        if (stopped) return;
        const rsp = await api.getActivity(actRef.current, 2000).catch(() => null);
        if (rsp && rsp.code === 0) {
          const next = rsp.data.next as number;
          // Serveur redémarré : son compteur repart de zéro.
          if (next < actRef.current) actRef.current = 0;
          else {
            actRef.current = next;
            add(rsp.data.entries as JournalEntry[]);
          }
        }
        actTimer = window.setTimeout(pollActivity, LIVE_PERIOD_MS);
      };
      const pollSystem = async () => {
        if (stopped) return;
        if (cursorRef.current) {
          const rsp = await api.getSystemJournal(day, cursorRef.current, 2000).catch(() => null);
          if (rsp && rsp.code === 0) {
            const fresh = rsp.data.entries as JournalEntry[];
            const next = rsp.data.next as string | undefined;
            if (next) cursorRef.current = next;
            else if (fresh.length)
              cursorRef.current = fresh[fresh.length - 1].cursor ?? cursorRef.current;
            add(fresh);
          }
        }
        sysTimer = window.setTimeout(pollSystem, SYSTEM_PERIOD_MS);
      };
      pollFile();
      pollSystem();
      pollActivity();
    };
    start();
    return () => {
      stopped = true;
      window.clearTimeout(liveTimer);
      window.clearTimeout(sysTimer);
      window.clearTimeout(actTimer);
    };
  }, [view]);

  useEffect(() => {
    if (view !== 'live') loadDay(view);
  }, [view, loadDay]);

  const shown = useMemo(() => {
    const base = view === 'live' ? live : entries;
    const q = query.trim().toLowerCase();
    return base.filter(
      (e) =>
        (source === 'all' || sourceKind(e.src) === source) &&
        (level === 'all' || (LEVEL_RANK[e.lvl] ?? 1) >= LEVEL_RANK[level]) &&
        (!q || e.msg.toLowerCase().includes(q) || e.src.toLowerCase().includes(q))
    );
  }, [view, live, entries, source, level, query]);

  // Défilement : le Live suit la fin tant qu'on ne remonte pas.
  useEffect(() => {
    if (view === 'live' && follow && listRef.current) {
      listRef.current.scrollTop = listRef.current.scrollHeight;
    }
  }, [shown, follow, view]);

  function onScroll() {
    const el = listRef.current;
    if (!el) return;
    setFollow(el.scrollHeight - el.scrollTop - el.clientHeight < 24);
  }

  function flash(text: string) {
    setNotice(text);
    window.setTimeout(() => setNotice(''), 2000);
  }

  async function copy() {
    const text = shown.map(lineText).join('\n');
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const area = document.createElement('textarea');
      area.value = text;
      document.body.appendChild(area);
      area.select();
      document.execCommand('copy');
      area.remove();
    }
    if (view === 'live') {
      setLive([]);
      flash(t('settings.journal.copied'));
    } else {
      flash(t('settings.journal.copy'));
    }
  }

  function download() {
    const name = view === 'live' ? `rigel-live-${localDay()}.jsonl` : `rigel-${view}.jsonl`;
    const blob = new Blob([shown.map((e) => JSON.stringify(e)).join('\n') + '\n'], {
      type: 'application/x-ndjson'
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = name;
    a.click();
    URL.revokeObjectURL(url);
  }

  const chip = (id: View, label: string, available = true) => (
    <button
      key={id}
      type="button"
      onClick={() => setView(id)}
      className={clsx(
        'h-8 shrink-0 cursor-pointer rounded-md border-0 px-3 font-[inherit] text-sm transition-colors',
        view === id
          ? 'bg-neutral-100 font-medium text-neutral-900'
          : 'bg-neutral-800 text-neutral-300 hover:bg-neutral-700',
        !available && view !== id && 'opacity-50'
      )}
    >
      {id === 'live' && (
        <span
          className={clsx(
            'mr-1.5 inline-block size-1.5 rounded-full align-middle',
            error ? 'bg-red-400' : 'bg-green-400'
          )}
        />
      )}
      {label}
    </button>
  );

  return (
    <>
      <PageHeader
        tab="journal"
        extra={
          <div className="shrink-0 text-xs text-neutral-500">
            {t('settings.journal.count', { count: shown.length })}
          </div>
        }
      />

      <div className="flex gap-1.5 overflow-x-auto pb-1">
        {chip('live', t('settings.journal.live'))}
        {tabs.map((d) => chip(d.id, d.label, d.id === today || days.includes(d.id)))}
      </div>

      <div className="mt-3 flex flex-wrap items-center gap-2">
        <Select
          size="small"
          className="w-48"
          value={source}
          onChange={setSource}
          options={[
            { value: 'all', label: t('settings.journal.sourceAll') },
            { value: 'screen', label: t('settings.journal.sourceScreen') },
            { value: 'garde', label: t('settings.journal.sourceGuard') },
            { value: 'system', label: t('settings.journal.sourceSystem') }
          ]}
        />
        <Select
          size="small"
          className="w-44"
          value={level}
          onChange={setLevel}
          options={[
            { value: 'all', label: t('settings.journal.levelAll') },
            { value: 'info', label: t('settings.journal.levelInfo') },
            { value: 'warn', label: t('settings.journal.levelWarn') },
            { value: 'error', label: t('settings.journal.levelError') }
          ]}
        />
        <Input
          size="small"
          allowClear
          className="w-44 grow"
          prefix={<SearchIcon size={14} className="text-neutral-500" />}
          placeholder={t('settings.journal.search')}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
        />
        <div className="flex gap-1">
          <button
            type="button"
            onClick={copy}
            title={t('settings.journal.copy')}
            className="flex h-7 cursor-pointer items-center gap-1 rounded border-0 bg-neutral-800 px-2 font-[inherit] text-xs text-neutral-200 hover:bg-neutral-700"
          >
            <CopyIcon size={13} />
            {t('settings.journal.copy')}
          </button>
          {view === 'live' && (
            <button
              type="button"
              onClick={() => setLive([])}
              title={t('settings.journal.clear')}
              className="flex h-7 cursor-pointer items-center gap-1 rounded border-0 bg-neutral-800 px-2 font-[inherit] text-xs text-neutral-200 hover:bg-neutral-700"
            >
              <EraserIcon size={13} />
              {t('settings.journal.clear')}
            </button>
          )}
          <button
            type="button"
            onClick={download}
            title={t('settings.journal.download')}
            className="flex h-7 cursor-pointer items-center justify-center rounded border-0 bg-neutral-800 px-2 font-[inherit] text-neutral-200 hover:bg-neutral-700"
          >
            <DownloadIcon size={13} />
          </button>
        </div>
      </div>

      <div
        ref={listRef}
        onScroll={onScroll}
        className="mt-3 h-[calc(92vh-330px)] min-h-32 overflow-y-auto rounded-lg bg-neutral-950 px-3 py-2 font-mono text-xs leading-5"
      >
        {shown.length === 0 ? (
          <div className="flex h-full items-center justify-center text-neutral-500">
            {error
              ? t('settings.journal.loadFailed')
              : view === 'live'
                ? t('settings.journal.liveEmpty')
                : t('settings.journal.empty')}
          </div>
        ) : (
          shown.map((e, i) => (
            <div key={i} className="flex gap-2 whitespace-pre-wrap [overflow-wrap:anywhere]">
              <span className="shrink-0 text-neutral-500">{e.t.slice(11, 23)}</span>
              <span
                className={clsx('w-11 shrink-0 uppercase', levelClass[e.lvl] ?? 'text-neutral-300')}
              >
                {e.lvl}
              </span>
              <span className="w-20 shrink-0 truncate text-neutral-400">{e.src}</span>
              <span className="text-neutral-200">{e.msg}</span>
            </div>
          ))
        )}
      </div>
      <div className="mt-1.5 h-4 text-xs text-neutral-500">
        {notice || (view === 'live' && !follow ? t('settings.journal.paused') : '')}
      </div>
    </>
  );
};
