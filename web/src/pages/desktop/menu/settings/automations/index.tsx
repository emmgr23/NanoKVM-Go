import { useCallback, useEffect, useState } from 'react';
import { Input, InputNumber, Select, Switch } from 'antd';
import clsx from 'clsx';
import { PlayIcon, PlusIcon, SquareIcon, Trash2Icon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type {
  RigelMacro,
  RigelScenario,
  RigelWatcher,
  ScenarioRun,
  WatcherMode,
  WatcherState
} from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import {
  formatCombos,
  formatScenario,
  parseCombos,
  parseScenario,
  slugId
} from '@/lib/rigel-scenario.ts';
import { useVisibleInterval } from '@/hooks/useVisibleInterval.ts';
import { PageHeader, Section } from '@/components/rigel/page.tsx';

// Macros, scénarios et guetteurs d'écran (F2, A1, A2, 04/12). Chaque liste
// est modifiée sur la page puis enregistrée en entier ; l'état des
// scénarios et des guetteurs est relu toutes les 2 s tant que la page est
// ouverte.

const buttonClass =
  'box-border inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 transition-colors hover:border-neutral-500 hover:text-neutral-50 disabled:cursor-default disabled:opacity-50';
const iconButtonClass =
  'inline-flex size-8 cursor-pointer items-center justify-center rounded-lg border-0 bg-transparent font-[inherit] text-neutral-400 transition-colors hover:bg-neutral-700/60 hover:text-neutral-100';
const cardClass = 'flex flex-col gap-2 rounded-xl border border-neutral-800 bg-neutral-900/50 p-3';

type MacroDraft = { id: string; name: string; kind: 'keys' | 'text'; keys: string; text: string };

const toDraft = (m: RigelMacro): MacroDraft => ({
  id: m.id,
  name: m.name,
  kind: m.text ? 'text' : 'keys',
  keys: formatCombos(m.keys),
  text: m.text ?? ''
});

const fromDraft = (d: MacroDraft): RigelMacro =>
  d.kind === 'text'
    ? { id: d.id, name: d.name, text: d.text }
    : { id: d.id, name: d.name, keys: parseCombos(d.keys) };

type ScenarioDraft = { id: string; name: string; source: string };

function zoneText(z: api.ScreenZone) {
  return [z.x, z.y, z.w, z.h].map((v) => Math.round(v * 1000) / 1000).join(' ');
}

function parseZone(s: string): api.ScreenZone | null {
  const n = s.trim().split(/\s+/).map(Number);
  if (n.length !== 4 || n.some((v) => !Number.isFinite(v) || v < 0 || v > 1)) return null;
  return { x: n[0], y: n[1], w: n[2], h: n[3] };
}

export const Automations = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) => t(`settings.rigelKvm.${key}`, o);

  const [macros, setMacrosState] = useState<MacroDraft[]>([]);
  const [macrosDirty, setMacrosDirty] = useState(false);
  const [scenarios, setScenariosState] = useState<ScenarioDraft[]>([]);
  const [scenariosDirty, setScenariosDirty] = useState(false);
  const [watchers, setWatchersState] = useState<RigelWatcher[]>([]);
  const [zones, setZones] = useState<string[]>([]);
  const [watchersDirty, setWatchersDirty] = useState(false);
  const [run, setRun] = useState<ScenarioRun>(null);
  const [states, setStates] = useState<Record<string, WatcherState>>({});
  // Autres KVM de la flotte : un guetteur peut jouer une macro chez eux.
  const [peers, setPeers] = useState<api.FleetPeer[]>([]);
  useEffect(() => {
    api
      .getFleet()
      .then((rsp: any) => rsp?.code === 0 && setPeers(rsp.data.peers ?? []))
      .catch(() => undefined);
  }, []);

  useEffect(() => {
    api
      .getMacros()
      .then(
        (rsp) => rsp.code === 0 && setMacrosState(((rsp.data ?? []) as RigelMacro[]).map(toDraft))
      )
      .catch(() => {});
    api
      .getScenarios()
      .then(
        (rsp) =>
          rsp.code === 0 &&
          setScenariosState(
            ((rsp.data ?? []) as RigelScenario[]).map((s) => ({
              id: s.id,
              name: s.name,
              source: formatScenario(s.steps)
            }))
          )
      )
      .catch(() => {});
    api
      .getWatchers()
      .then((rsp) => {
        if (rsp.code !== 0) return;
        const l = (rsp.data ?? []) as RigelWatcher[];
        setWatchersState(l);
        setZones(l.map((w) => zoneText(w.zone)));
      })
      .catch(() => {});
  }, []);

  const poll = useCallback(() => {
    api
      .getScenarioStatus()
      .then((rsp) => rsp.code === 0 && setRun(rsp.data as ScenarioRun))
      .catch(() => {});
    api
      .getWatcherStatus()
      .then((rsp) => rsp.code === 0 && setStates((rsp.data ?? {}) as Record<string, WatcherState>))
      .catch(() => {});
  }, []);

  useVisibleInterval(poll, 2000);

  // --- Macros ---
  const editMacro = (i: number, c: Partial<MacroDraft>) => {
    setMacrosState((l) => l.map((m, j) => (j === i ? { ...m, ...c } : m)));
    setMacrosDirty(true);
  };
  const addMacro = () => {
    setMacrosState((l) => [
      ...l,
      { id: '', name: '', kind: 'keys', keys: 'ControlLeft+AltLeft+Delete', text: '' }
    ]);
    setMacrosDirty(true);
  };
  const saveMacros = async () => {
    const taken: string[] = [];
    const list = macros.map((d) => {
      const id = d.id || slugId(d.name, [...taken, ...macros.map((m) => m.id)]);
      taken.push(id);
      return fromDraft({ ...d, id });
    });
    const rsp = await api.setMacros(list).catch(() => undefined);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    setMacrosState(list.map(toDraft));
    setMacrosDirty(false);
  };
  const playMacro = async (id: string) => {
    const rsp = await api.runMacro(id).catch(() => undefined);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
  };

  // --- Scénarios ---
  const editScenario = (i: number, c: Partial<ScenarioDraft>) => {
    setScenariosState((l) => l.map((s, j) => (j === i ? { ...s, ...c } : s)));
    setScenariosDirty(true);
  };
  const addScenario = () => {
    setScenariosState((l) => [
      ...l,
      { id: '', name: '', source: 'keys MetaLeft+Space\ntext Terminal\nkeys Enter\nwait_stable' }
    ]);
    setScenariosDirty(true);
  };
  const saveScenarios = async () => {
    const list: RigelScenario[] = [];
    for (const d of scenarios) {
      const { steps, error } = parseScenario(d.source);
      if (error) {
        feedback.error(`${d.name || '?'} ${error}`);
        return;
      }
      const id = d.id || slugId(d.name, [...list.map((s) => s.id), ...scenarios.map((s) => s.id)]);
      list.push({ id, name: d.name, steps });
    }
    const rsp = await api.setScenarios(list).catch(() => undefined);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    setScenariosState(
      list.map((s) => ({ id: s.id, name: s.name, source: formatScenario(s.steps) }))
    );
    setScenariosDirty(false);
  };
  const startScenario = async (id: string) => {
    const rsp = await api.runScenario(id).catch(() => undefined);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
    poll();
  };
  const stop = async () => {
    await api.stopScenario().catch(() => undefined);
    poll();
  };

  // --- Guetteurs ---
  const editWatcher = (i: number, c: Partial<RigelWatcher>) => {
    setWatchersState((l) => l.map((w, j) => (j === i ? { ...w, ...c } : w)));
    setWatchersDirty(true);
  };
  const addWatcher = () => {
    setWatchersState((l) => [
      ...l,
      { id: '', name: '', zone: { x: 0, y: 0, w: 1, h: 1 }, mode: 'change', enabled: true }
    ]);
    setZones((z) => [...z, '0 0 1 1']);
    setWatchersDirty(true);
  };
  const saveWatchers = async () => {
    const list: RigelWatcher[] = [];
    for (let i = 0; i < watchers.length; i++) {
      const zone = parseZone(zones[i] ?? '');
      if (!zone) {
        feedback.error(`${watchers[i].name || '?'}: ${k('zone')}`);
        return;
      }
      const id =
        watchers[i].id ||
        slugId(watchers[i].name, [...list.map((w) => w.id), ...watchers.map((w) => w.id)]);
      list.push({ ...watchers[i], id, zone });
    }
    const rsp = await api.setWatchers(list).catch(() => undefined);
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    setWatchersState(list);
    setWatchersDirty(false);
  };

  const modes: Array<{ value: WatcherMode; label: string }> = [
    { value: 'change', label: k('modeChange') },
    { value: 'stable', label: k('modeStable') },
    { value: 'text', label: k('modeText') },
    { value: 'text_gone', label: k('modeTextGone') }
  ];

  const running = run && !run.ended;

  return (
    <div className="flex flex-col gap-4">
      {/* Sa propre phrase d'aide suit : pas de ligne de description en plus. */}
      <PageHeader tab="automations" sansDescription />
      <div className="-mt-3 text-[13px] text-neutral-400">{k('autoHint')}</div>

      <Section title={k('macros')}>
        <div className="flex flex-col gap-2">
          {macros.length === 0 && (
            <div className="text-[13px] text-neutral-400">{k('noMacros')}</div>
          )}
          {macros.map((m, i) => (
            <div key={i} className={cardClass}>
              <div className="flex items-center gap-2">
                <Input
                  value={m.name}
                  placeholder={k('taskName')}
                  maxLength={60}
                  onChange={(e) => editMacro(i, { name: e.target.value })}
                />
                <Select
                  value={m.kind}
                  className="w-32 shrink-0"
                  options={[
                    { value: 'keys', label: k('macroKeys') },
                    { value: 'text', label: k('macroText') }
                  ]}
                  onChange={(v) => editMacro(i, { kind: v })}
                />
                <button
                  className={iconButtonClass}
                  aria-label={k('play')}
                  disabled={!m.id || macrosDirty}
                  onClick={() => void playMacro(m.id)}
                >
                  <PlayIcon size={16} />
                </button>
                <button
                  className={iconButtonClass}
                  aria-label={k('remove')}
                  onClick={() => {
                    setMacrosState((l) => l.filter((_, j) => j !== i));
                    setMacrosDirty(true);
                  }}
                >
                  <Trash2Icon size={16} />
                </button>
              </div>
              {m.kind === 'keys' ? (
                <Input
                  value={m.keys}
                  className="font-mono"
                  placeholder="ControlLeft+AltLeft+Delete, Enter"
                  onChange={(e) => editMacro(i, { keys: e.target.value })}
                />
              ) : (
                <Input.TextArea
                  value={m.text}
                  autoSize={{ minRows: 2, maxRows: 6 }}
                  maxLength={4000}
                  onChange={(e) => editMacro(i, { text: e.target.value })}
                />
              )}
            </div>
          ))}
          <div className="flex gap-2">
            <button className={buttonClass} onClick={addMacro}>
              <PlusIcon size={15} />
              {k('addMacro')}
            </button>
            {macrosDirty && (
              <button
                className={clsx(buttonClass, 'border-sky-500/60 text-sky-200')}
                onClick={() => void saveMacros()}
              >
                {k('save')}
              </button>
            )}
          </div>
        </div>
      </Section>

      <Section title={k('watchers')}>
        <div className="flex flex-col gap-2">
          {watchers.length === 0 && (
            <div className="text-[13px] text-neutral-400">{k('noWatchers')}</div>
          )}
          {watchers.map((w, i) => {
            const st = states[w.id];
            return (
              <div key={i} className={cardClass}>
                <div className="flex items-center gap-2">
                  <Switch
                    size="small"
                    checked={w.enabled}
                    onChange={(v) => editWatcher(i, { enabled: v })}
                  />
                  <Input
                    value={w.name}
                    placeholder={k('taskName')}
                    maxLength={60}
                    onChange={(e) => editWatcher(i, { name: e.target.value })}
                  />
                  <button
                    className={iconButtonClass}
                    aria-label={k('remove')}
                    onClick={() => {
                      setWatchersState((l) => l.filter((_, j) => j !== i));
                      setZones((z) => z.filter((_, j) => j !== i));
                      setWatchersDirty(true);
                    }}
                  >
                    <Trash2Icon size={16} />
                  </button>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Select
                    value={w.mode}
                    className="min-w-[230px]"
                    options={modes}
                    onChange={(v) => editWatcher(i, { mode: v })}
                  />
                  {(w.mode === 'text' || w.mode === 'text_gone') && (
                    <Input
                      value={w.text ?? ''}
                      className="w-48"
                      placeholder={k('macroText')}
                      onChange={(e) => editWatcher(i, { text: e.target.value })}
                    />
                  )}
                  <span className="text-[12.5px] text-neutral-400">{k('period')}</span>
                  <InputNumber
                    min={w.mode === 'text' || w.mode === 'text_gone' ? 10 : 2}
                    max={3600}
                    value={w.period_s || (w.mode === 'text' || w.mode === 'text_gone' ? 10 : 5)}
                    className="w-20"
                    onChange={(v) => editWatcher(i, { period_s: Number(v) || 0 })}
                  />
                </div>
                <div className="flex items-center gap-2">
                  <span className="shrink-0 text-[12.5px] text-neutral-400">{k('zone')}</span>
                  <Input
                    value={zones[i] ?? ''}
                    className="font-mono"
                    onChange={(e) => {
                      const v = e.target.value;
                      setZones((z) => z.map((x, j) => (j === i ? v : x)));
                      setWatchersDirty(true);
                    }}
                  />
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <span className="shrink-0 text-[12.5px] text-neutral-400">{k('then')}</span>
                  <Select
                    allowClear
                    className="w-44"
                    placeholder={k('actMacro')}
                    value={w.macro || undefined}
                    options={macros
                      .filter((m) => m.id)
                      .map((m) => ({ value: m.id, label: m.name }))}
                    onChange={(v) => editWatcher(i, { macro: v ?? '', peer: v ? w.peer : '' })}
                  />
                  {w.macro && peers.length > 0 && (
                    <Select
                      className="w-40"
                      value={w.peer || ''}
                      options={[
                        { value: '', label: k('fleetThis') },
                        ...peers.map((p) => ({ value: p.id, label: p.name || p.address }))
                      ]}
                      onChange={(v) => editWatcher(i, { peer: v })}
                    />
                  )}
                  <Select
                    allowClear
                    className="w-44"
                    placeholder={k('actScenario')}
                    value={w.scenario || undefined}
                    options={scenarios
                      .filter((s) => s.id)
                      .map((s) => ({ value: s.id, label: s.name }))}
                    onChange={(v) => editWatcher(i, { scenario: v ?? '' })}
                  />
                </div>
                {st && (
                  <div
                    className={clsx(
                      'text-[12px]',
                      st.error ? 'text-amber-300' : 'text-neutral-500'
                    )}
                  >
                    {st.error || (st.last_alert ? new Date(st.last_alert).toLocaleString() : '')}
                  </div>
                )}
              </div>
            );
          })}
          <div className="flex gap-2">
            <button className={buttonClass} onClick={addWatcher}>
              <PlusIcon size={15} />
              {k('addWatcher')}
            </button>
            {watchersDirty && (
              <button
                className={clsx(buttonClass, 'border-sky-500/60 text-sky-200')}
                onClick={() => void saveWatchers()}
              >
                {k('save')}
              </button>
            )}
          </div>
        </div>
      </Section>

      <Section title={k('scenarios')}>
        <div className="flex flex-col gap-2">
          <div className="text-[12.5px] leading-relaxed text-neutral-400">{k('scenarioHelp')}</div>
          <div className="text-[12.5px] leading-relaxed text-neutral-400">{k('scenarioHelp2')}</div>
          {run && (
            <div
              className={clsx(
                'flex items-center gap-2 rounded-lg px-3 py-2 text-[13px]',
                run.error ? 'bg-amber-500/10 text-amber-200' : 'bg-sky-500/10 text-sky-200'
              )}
            >
              <span className="font-medium">{run.name}</span>
              <span className="text-neutral-500">·</span>
              <span>
                {run.error
                  ? run.error
                  : running
                    ? k('running', { step: run.step, total: run.steps })
                    : k('finished')}
              </span>
              {running && (
                <button className={clsx(buttonClass, 'ml-auto h-7')} onClick={() => void stop()}>
                  <SquareIcon size={13} />
                  {k('stop')}
                </button>
              )}
            </div>
          )}
          {scenarios.length === 0 && (
            <div className="text-[13px] text-neutral-400">{k('noScenarios')}</div>
          )}
          {scenarios.map((s, i) => (
            <div key={i} className={cardClass}>
              <div className="flex items-center gap-2">
                <Input
                  value={s.name}
                  placeholder={k('taskName')}
                  maxLength={60}
                  onChange={(e) => editScenario(i, { name: e.target.value })}
                />
                <button
                  className={iconButtonClass}
                  aria-label={k('run')}
                  disabled={!s.id || scenariosDirty || !!running}
                  onClick={() => void startScenario(s.id)}
                >
                  <PlayIcon size={16} />
                </button>
                <button
                  className={iconButtonClass}
                  aria-label={k('remove')}
                  onClick={() => {
                    setScenariosState((l) => l.filter((_, j) => j !== i));
                    setScenariosDirty(true);
                  }}
                >
                  <Trash2Icon size={16} />
                </button>
              </div>
              <Input.TextArea
                value={s.source}
                className="font-mono text-[12.5px]"
                autoSize={{ minRows: 3, maxRows: 14 }}
                placeholder={k('scenarioSteps')}
                onChange={(e) => editScenario(i, { source: e.target.value })}
              />
              {parseScenario(s.source).error && (
                <div className="text-[12px] text-amber-300">{parseScenario(s.source).error}</div>
              )}
            </div>
          ))}
          <div className="flex gap-2">
            <button className={buttonClass} onClick={addScenario}>
              <PlusIcon size={15} />
              {k('addScenario')}
            </button>
            {scenariosDirty && (
              <button
                className={clsx(buttonClass, 'border-sky-500/60 text-sky-200')}
                onClick={() => void saveScenarios()}
              >
                {k('save')}
              </button>
            )}
          </div>
        </div>
      </Section>
    </div>
  );
};
