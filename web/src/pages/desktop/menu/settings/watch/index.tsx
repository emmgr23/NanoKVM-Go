import { useCallback, useEffect, useState } from 'react';
import { Input, Select, Switch, TimePicker } from 'antd';
import clsx from 'clsx';
import dayjs from 'dayjs';
import { AlarmClockIcon, PlayIcon, PlusIcon, PowerIcon, Trash2Icon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { RigelAlert, RigelTask, RigelTaskAction, RigelTaskState } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { PageHeader, Section } from '@/components/rigel/page.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';

import { SettingRow } from '../screen/setting-row.tsx';

// Surveillance du Mac (V1, V2, V6), alertes, tâches planifiées (V5) et
// réveil (Q9). Les alertes sont relues toutes les 10 s tant que la page est
// ouverte.

const buttonClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg border border-neutral-700/60 bg-neutral-800/60 px-3.5 text-[13px] font-medium text-neutral-200 transition-colors hover:border-neutral-500 hover:text-neutral-50 disabled:cursor-default disabled:opacity-50';
const iconButtonClass =
  'inline-flex size-8 items-center justify-center rounded-lg text-neutral-400 transition-colors hover:bg-neutral-700/60 hover:text-neutral-100';

const levelColor: Record<string, string> = {
  info: 'bg-emerald-400',
  warn: 'bg-amber-400',
  error: 'bg-red-400'
};

const label = (text: string) => <span className="text-[14px] text-neutral-200">{text}</span>;

function when(t: number, lang: string) {
  return new Intl.DateTimeFormat(lang, {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit'
  }).format(new Date(t * 1000));
}

export const Watch = () => {
  const { t, i18n } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const lang = i18n.language.replace('_', '-');
  const [away, setAwayState] = useState(false);
  const [alerts, setAlerts] = useState<RigelAlert[]>([]);
  const [captures, setCaptures] = useState<string[]>([]);
  const [tasks, setTasksState] = useState<RigelTask[]>([]);
  const [states, setStates] = useState<Record<string, RigelTaskState>>({});
  const [dirty, setDirty] = useState(false);
  const [waking, setWaking] = useState(false);

  // Jours courts dans la langue de la page, dimanche en premier (comme
  // time.Weekday côté serveur) : le 6/12/2026 est un dimanche.
  const dayNames = [0, 1, 2, 3, 4, 5, 6].map((d) =>
    new Intl.DateTimeFormat(lang, { weekday: 'short' }).format(new Date(2026, 11, 6 + d))
  );

  const loadAlerts = useCallback(() => {
    api
      .getAlerts()
      .then((rsp) => rsp.code === 0 && setAlerts(rsp.data.alerts))
      .catch(() => {});
    api
      .getCaptures()
      .then((rsp) => rsp.code === 0 && setCaptures(rsp.data.captures))
      .catch(() => {});
  }, []);

  useEffect(() => {
    api
      .getAway()
      .then((rsp) => rsp.code === 0 && setAwayState(rsp.data.away))
      .catch(() => {});
    api
      .getTasks()
      .then((rsp) => {
        if (rsp.code !== 0) return;
        setTasksState(rsp.data.tasks);
        setStates(rsp.data.state ?? {});
      })
      .catch(() => {});
    loadAlerts();
    const id = window.setInterval(loadAlerts, 10000);
    return () => window.clearInterval(id);
  }, [loadAlerts]);

  const toggleAway = async (v: boolean) => {
    setAwayState(v);
    const rsp = await api.setAway(v);
    if (rsp.code !== 0) {
      setAwayState(!v);
      feedback.error(rsp.msg);
    }
  };

  const wake = async () => {
    setWaking(true);
    const rsp = await api.wakeMac().catch(() => undefined);
    setWaking(false);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
    else feedback.success((rsp.data.done as string[]).join(' · '));
  };

  const markAll = async () => {
    await api.markAlertsRead();
    loadAlerts();
  };

  const editTask = (i: number, change: Partial<RigelTask>) => {
    setTasksState((l) => l.map((task, j) => (j === i ? { ...task, ...change } : task)));
    setDirty(true);
  };

  const addTask = () => {
    setTasksState((l) => [
      ...l,
      { id: '', name: k('actWake'), time: '08:00', days: [], action: 'wake', enabled: true }
    ]);
    setDirty(true);
  };

  const saveTasks = async () => {
    const rsp = await api.setTasks(tasks);
    if (rsp.code !== 0) {
      feedback.error(rsp.msg);
      return;
    }
    setTasksState(rsp.data.tasks);
    setDirty(false);
  };

  const run = async (id: string) => {
    const rsp = await api.runTask(id);
    if (rsp.code !== 0) {
      feedback.error(rsp.msg);
      return;
    }
    setStates((s) => ({ ...s, [id]: rsp.data.state }));
  };

  const unread = alerts.filter((a) => !a.read).length;

  return (
    <>
      {/* Sa propre phrase d'aide suit : pas de ligne de description en plus. */}
      <PageHeader tab="watch" sansDescription />
      <div className="mb-4 px-1 text-[13px] text-neutral-500">{k('watchHint')}</div>

      <Section>
        <SettingRow
          label={label(k('away'))}
          description={k('awayHint')}
          desktopControlWidth={60}
          control={<Switch checked={away} onChange={toggleAway} />}
        />
        <SettingRow
          label={label(k('wake'))}
          description={k('wakeHint')}
          desktopControlWidth={170}
          control={
            <ButtonBase className={buttonClass} disabled={waking} onClick={wake}>
              <PowerIcon size={15} />
              {k('actWake')}
            </ButtonBase>
          }
        />
      </Section>

      <Section
        title={
          <div className="flex items-center justify-between">
            <span>
              {k('alerts')}
              {unread > 0 && <span className="ml-2 text-amber-400">{unread}</span>}
            </span>
            {unread > 0 && (
              <ButtonBase
                className="text-[12px] text-neutral-400 hover:text-neutral-100"
                onClick={markAll}
              >
                {k('markRead')}
              </ButtonBase>
            )}
          </div>
        }
        className="!space-y-0 !p-0"
      >
        {alerts.length === 0 ? (
          <div className="p-4 text-[13px] text-neutral-500">{k('noAlerts')}</div>
        ) : (
          <div className="max-h-72 divide-y divide-neutral-800 overflow-y-auto">
            {alerts.map((a) => (
              <div key={a.id} className="flex items-start gap-3 px-4 py-3">
                <span
                  className={clsx('mt-1.5 size-2 shrink-0 rounded-full', levelColor[a.level])}
                />
                <div className="min-w-0 flex-1">
                  <div
                    className={clsx(
                      'text-[13px] leading-5',
                      a.read ? 'text-neutral-400' : 'text-neutral-100'
                    )}
                  >
                    {a.message}
                  </div>
                  <div className="text-[12px] text-neutral-500">
                    {when(a.t, lang)} · {a.source}
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </Section>

      {captures.length > 0 && (
        <Section title={k('captures')}>
          <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
            {captures.slice(0, 12).map((c) => (
              <a key={c} href={`/api/rigel/captures/${c}`} target="_blank" rel="noreferrer">
                <img
                  src={`/api/rigel/captures/${c}`}
                  alt={c}
                  loading="lazy"
                  className="aspect-video w-full rounded-lg border border-neutral-800 object-cover"
                />
              </a>
            ))}
          </div>
        </Section>
      )}

      <Section
        title={
          <div className="flex items-center justify-between">
            <span>{k('tasks')}</span>
            <ButtonBase
              className="inline-flex items-center gap-1 text-[12px] text-neutral-400 hover:text-neutral-100"
              onClick={addTask}
            >
              <PlusIcon size={13} />
              {k('addTask')}
            </ButtonBase>
          </div>
        }
      >
        {tasks.length === 0 && <div className="text-[13px] text-neutral-500">{k('noTasks')}</div>}
        {tasks.map((task, i) => {
          const state = task.id ? states[task.id] : undefined;
          return (
            <div key={task.id || `new-${i}`} className="flex flex-col gap-2.5">
              <div className="flex items-center gap-2">
                <AlarmClockIcon size={16} className="shrink-0 text-[var(--rigel-accent)]" />
                <Input
                  className="flex-1"
                  value={task.name}
                  maxLength={60}
                  placeholder={k('taskName')}
                  onChange={(e) => editTask(i, { name: e.target.value })}
                />
                <TimePicker
                  format="HH:mm"
                  allowClear={false}
                  needConfirm={false}
                  value={dayjs(task.time, 'HH:mm')}
                  onChange={(v) => v && editTask(i, { time: v.format('HH:mm') })}
                />
                <Switch checked={task.enabled} onChange={(v) => editTask(i, { enabled: v })} />
              </div>
              <div className="flex flex-wrap items-center gap-1.5 pl-6">
                {dayNames.map((d, j) => {
                  const on = task.days.includes(j);
                  return (
                    <ButtonBase
                      key={j}
                      className={clsx(
                        'h-7 min-w-9 rounded-md px-2 text-[12px] transition-colors',
                        on
                          ? 'bg-[var(--rigel-accent)] font-semibold text-[var(--rigel-on-accent)]'
                          : 'bg-neutral-800/70 text-neutral-400 hover:text-neutral-100'
                      )}
                      onClick={() =>
                        editTask(i, {
                          days: on ? task.days.filter((x) => x !== j) : [...task.days, j].sort()
                        })
                      }
                    >
                      {d}
                    </ButtonBase>
                  );
                })}
                {task.days.length === 0 && (
                  <span className="ml-1 text-[12px] text-neutral-500">{k('everyDay')}</span>
                )}
              </div>
              <div className="flex items-center gap-2 pl-6">
                <Select<RigelTaskAction>
                  className="w-52"
                  value={task.action}
                  onChange={(v) => editTask(i, { action: v })}
                  options={[
                    { value: 'wake', label: k('actWake') },
                    { value: 'mac_run', label: k('actRun') },
                    { value: 'mac_restart', label: k('actRestart') }
                  ]}
                />
                {task.action === 'mac_run' && (
                  <Input
                    className="flex-1 font-mono text-[12px]"
                    value={task.command}
                    placeholder={k('command')}
                    onChange={(e) => editTask(i, { command: e.target.value })}
                  />
                )}
                <div className="ml-auto flex items-center">
                  {task.id && (
                    <ButtonBase
                      className={iconButtonClass}
                      title={k('runNow')}
                      onClick={() => run(task.id)}
                    >
                      <PlayIcon size={15} />
                    </ButtonBase>
                  )}
                  <ButtonBase
                    className={iconButtonClass}
                    title={k('remove')}
                    onClick={() => {
                      setTasksState((l) => l.filter((_, j) => j !== i));
                      setDirty(true);
                    }}
                  >
                    <Trash2Icon size={15} />
                  </ButtonBase>
                </div>
              </div>
              {state && (
                <div
                  className={clsx(
                    'truncate pl-6 text-[12px]',
                    state.ok ? 'text-neutral-500' : 'text-red-400'
                  )}
                >
                  {when(state.last_run, lang)} · {state.last_result}
                </div>
              )}
            </div>
          );
        })}
        {dirty && (
          <div className="flex justify-end">
            <ButtonBase
              className="box-border inline-flex h-9 items-center gap-2 rounded-lg bg-[var(--rigel-accent)] px-4 text-[13px] font-semibold text-[var(--rigel-on-accent)] transition-opacity hover:opacity-90"
              onClick={saveTasks}
            >
              {k('save')}
            </ButtonBase>
          </div>
        )}
      </Section>
    </>
  );
};
