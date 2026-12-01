import { useCallback, useEffect, useMemo, useState } from 'react';
import clsx from 'clsx';
import { BugIcon, ChevronDownIcon, ChevronLeftIcon, FileTextIcon, SendIcon } from 'lucide-react';

import { KvmWordmark } from '@/components/kvm-wordmark.tsx';
import { Card, SectionLabel } from '@/components/rigel/surfaces.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';

import * as ck from './cloudkit.ts';
import type { ReportMessages } from './messages.ts';

// Page Signaler (/report.html, 01/12) : la même chose que l'écran Signaler
// de KVM Remote, pour qui n'a pas l'app. Le journal du jour du boîtier est
// joint d'office ; seuls l'auteur et Emm le lisent (droits CloudKit).

type Props = {
  m: ReportMessages;
  locale: string;
  theme: 'black' | 'white';
  demo: boolean; // mode démo : pas d'iCloud, données d'exemple
};

type Entree = { t: string; src: string; lvl: string; msg: string };

// Le journal du jour : Rigel puis les services de Sipeed, une ligne par
// entrée « heure source niveau message », le format que l'app joint.
async function lireJournal(): Promise<ck.Journal> {
  const get = async (url: string) => {
    const r = await fetch(url, { credentials: 'same-origin' });
    if (!r.ok) throw new Error(String(r.status));
    const j = await r.json();
    if (j.code !== 0) throw new Error(String(j.code));
    return j.data;
  };
  const jours = await get('/api/rigel/journal/days');
  const jour: string | undefined = jours?.days?.[0];
  if (!jour) return { text: '', lines: 0, errors: 0 };
  const toutes: Entree[] = [];
  let offset = 0;
  // 20 pages de 5000 lignes au plus : 100 000 lignes, bien au delà d'une
  // journée normale (quelques milliers), sans boucler sur un serveur fou.
  for (let page = 0; page < 20; page++) {
    const d = await get(
      `/api/rigel/journal?day=${encodeURIComponent(jour)}&offset=${offset}&limit=5000`
    );
    toutes.push(...((d?.entries ?? []) as Entree[]));
    offset = d?.offset ?? offset;
    if (!d?.more) break;
  }
  const sys = await get(
    `/api/rigel/journal/system?day=${encodeURIComponent(jour)}&cursor=&limit=5000`
  ).catch(() => null);
  toutes.push(...((sys?.entries ?? []) as Entree[]));
  toutes.sort((a, b) => (a.t < b.t ? -1 : a.t > b.t ? 1 : 0));
  const lignes = toutes.map((e) => `${e.t} ${e.src} ${e.lvl.toUpperCase()} ${e.msg}`);
  return {
    text: lignes.join('\n') + '\n',
    lines: lignes.length,
    errors: toutes.filter((e) => e.lvl === 'error').length
  };
}

// Version et modèle pour le champ « contexte », comme l'app y met le KVM piloté.
async function lireContexte(): Promise<string> {
  try {
    const r = await fetch('/api/vm/info', { credentials: 'same-origin' });
    const j = await r.json();
    const v = j?.data?.application ? `Rigel ${j.data.application}` : 'Rigel';
    return `${v}, web`;
  } catch {
    return 'Rigel, web';
  }
}

function appareilWeb() {
  const ua = navigator.userAgent;
  const sys = /iPhone|iPad/.test(ua)
    ? 'iOS'
    : /Mac OS X/.test(ua)
      ? 'macOS'
      : /Windows/.test(ua)
        ? 'Windows'
        : /Android/.test(ua)
          ? 'Android'
          : /Linux/.test(ua)
            ? 'Linux'
            : '?';
  const nav = /Edg\//.test(ua)
    ? 'Edge'
    : /Firefox\//.test(ua)
      ? 'Firefox'
      : /Chrome\//.test(ua)
        ? 'Chromium'
        : /Safari\//.test(ua)
          ? 'Safari'
          : '?';
  return `Navigateur ${nav}, ${sys}`;
}

const DEMO: ck.Report[] = [
  {
    id: 'rapport-demo-1',
    title: 'La souris saute quand je passe en plein écran',
    state: 'encours',
    fixedIn: '',
    last: Date.now() - 3 * 3600_000,
    messages: [
      {
        id: 'a',
        fromDev: false,
        text: 'La souris saute quand je passe en plein écran. Ça arrive surtout sur le deuxième écran du Mac.',
        date: Date.now() / 1000 - 26 * 3600,
        log: 0
      },
      {
        id: 'b',
        fromDev: true,
        text: 'Merci, je vois le saut dans ton journal à 14:02. Je regarde la correction.',
        date: Date.now() / 1000 - 5 * 3600
      },
      { id: 'c', fromDev: true, text: '', date: Date.now() / 1000 - 3 * 3600, state: 'encours' }
    ]
  },
  {
    id: 'rapport-demo-2',
    title: 'Le QR ne se fermait pas après l’association',
    state: 'corrige',
    fixedIn: '0.3.1',
    last: Date.now() - 4 * 86400_000,
    messages: [
      {
        id: 'd',
        fromDev: false,
        text: 'Le QR ne se fermait pas après l’association.',
        date: Date.now() / 1000 - 6 * 86400
      },
      {
        id: 'e',
        fromDev: true,
        text: '',
        date: Date.now() / 1000 - 4 * 86400,
        state: 'corrige',
        fixedIn: '0.3.1'
      }
    ]
  }
];

const ETAT_COULEUR: Record<ck.ReportState, string> = {
  ouvert: 'bg-blue-500/15 text-blue-400',
  encours: 'bg-amber-500/15 text-amber-400',
  corrige: 'bg-green-500/15 text-green-400',
  ferme: 'bg-neutral-500/15 text-neutral-400'
};

export const ReportPage = ({ m, locale, theme, demo }: Props) => {
  const [journal, setJournal] = useState<ck.Journal | null>(null);
  const [journalErr, setJournalErr] = useState(false);
  const [joindre, setJoindre] = useState(true);
  const [texte, setTexte] = useState('');
  const [db, setDb] = useState<
    Awaited<ReturnType<typeof ck.container>>['publicCloudDatabase'] | null
  >(null);
  const [user, setUser] = useState<{ userRecordName: string } | null>(
    demo ? { userRecordName: 'demo' } : null
  );
  const [icloudErr, setIcloudErr] = useState(false);
  const [envoi, setEnvoi] = useState(false);
  const [message, setMessage] = useState<{ ok: boolean; text: string } | null>(null);
  const [rapports, setRapports] = useState<ck.Report[]>(demo ? DEMO : []);
  const [ouvert, setOuvert] = useState<string | null>(demo ? DEMO[0].id : null);
  const [reponse, setReponse] = useState('');

  const etat = (s: ck.ReportState) =>
    ({ ouvert: m.open, encours: m.working, corrige: m.fixed, ferme: m.closed })[s] ?? m.open;

  useEffect(() => {
    lireJournal()
      .then(setJournal)
      .catch(() => setJournalErr(true));
  }, []);

  const recharger = useCallback(
    async (base = db, qui = user) => {
      if (!base || !qui) return;
      try {
        setRapports(await ck.mesRapports(base, qui));
      } catch {
        setIcloudErr(true);
      }
    },
    [db, user]
  );

  // Connexion à iCloud : Apple dessine son bouton dans #apple-sign-in-button.
  useEffect(() => {
    if (demo) return;
    let fini = false;
    ck.container(theme)
      .then(async (c) => {
        if (fini) return;
        const base = c.publicCloudDatabase;
        setDb(base);
        const suivre = (u: { userRecordName: string }) => {
          setUser(u);
          void recharger(base, u);
          c.whenUserSignsOut().then(() => {
            setUser(null);
            setRapports([]);
            c.whenUserSignsIn().then(suivre);
          });
        };
        const u = await c.setUpAuth();
        if (u) suivre(u);
        else c.whenUserSignsIn().then(suivre);
      })
      .catch(() => setIcloudErr(true));
    return () => {
      fini = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [demo, theme]);

  const envoyer = async () => {
    if (!texte.trim() || envoi) return;
    setEnvoi(true);
    setMessage(null);
    try {
      if (!demo && db) {
        const contexte = await lireContexte();
        await ck.envoyer(db, texte, joindre ? journal : null, appareilWeb(), contexte);
        await recharger();
      }
      setTexte('');
      setMessage({ ok: true, text: m.sent });
    } catch {
      setMessage({ ok: false, text: m.failed });
    } finally {
      setEnvoi(false);
    }
  };

  const repondre = async (id: string) => {
    if (!reponse.trim() || envoi) return;
    setEnvoi(true);
    try {
      if (!demo && db) {
        await ck.repondre(db, id, reponse);
        await recharger();
      }
      setReponse('');
    } catch {
      setMessage({ ok: false, text: m.failed });
    } finally {
      setEnvoi(false);
    }
  };

  const dateCourte = useMemo(
    () =>
      new Intl.DateTimeFormat(locale, {
        day: 'numeric',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit'
      }),
    [locale]
  );

  return (
    <div className="min-h-screen w-full">
      <div className="mx-auto box-border w-full max-w-[680px] px-5 pb-16 pt-5">
        <div className="flex h-10 items-center justify-between">
          <a
            href="/"
            className="flex h-8 items-center gap-1 rounded-md pl-1 pr-2.5 text-[13px] text-neutral-400 no-underline transition-colors hover:bg-neutral-800 hover:text-neutral-100"
          >
            <ChevronLeftIcon size={17} aria-hidden="true" />
            <span>{m.back}</span>
          </a>
          <div className="-mr-2 scale-90">
            <KvmWordmark height={20} />
          </div>
        </div>

        <div className="mt-6 flex items-start gap-4">
          <span className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-red-500/15 text-red-400">
            <BugIcon size={22} strokeWidth={1.75} />
          </span>
          <div>
            <h1 className="m-0 text-[21px] font-semibold tracking-tight text-neutral-50">
              {m.title}
            </h1>
            <p className="m-0 mt-1 text-[13.5px] leading-relaxed text-neutral-400">{m.intro}</p>
          </div>
        </div>

        <SectionLabel>{m.newReport}</SectionLabel>
        <Card className="p-4">
          <textarea
            value={texte}
            onChange={(e) => setTexte(e.target.value)}
            placeholder={m.placeholder}
            rows={5}
            className="box-border w-full resize-y rounded-lg border border-neutral-700/50 bg-neutral-900/60 px-3 py-2.5 font-[inherit] text-[14px] leading-relaxed text-neutral-100 outline-none placeholder:text-neutral-500 focus:border-neutral-500"
          />

          <label className="mt-3 flex cursor-pointer select-none items-center gap-3 rounded-lg px-1 py-1.5">
            <input
              type="checkbox"
              checked={joindre && !!journal}
              disabled={!journal}
              onChange={(e) => setJoindre(e.target.checked)}
              className="size-4 accent-current"
            />
            <FileTextIcon size={16} className="shrink-0 text-neutral-500" />
            <span className="text-[13px] text-neutral-300">{m.journal}</span>
            <span className="ml-auto text-[12px] text-neutral-500">
              {journal
                ? m.journalLines
                    .replace('{{lines}}', journal.lines.toLocaleString(locale))
                    .replace('{{errors}}', String(journal.errors))
                : journalErr
                  ? ''
                  : m.journalLoading}
            </span>
          </label>
          {journalErr && <div className="px-1 text-[12px] text-amber-400">{m.journalFailed}</div>}

          {/* Les deux boutons d'Apple restent dans la page : CloudKit JS les
              dessine au démarrage et les réutilise après une déconnexion. */}
          <div className={clsx('mt-3 flex items-center justify-between gap-3', !user && 'hidden')}>
            <div id="apple-sign-out-button" className="min-h-[1px]" />
            <ButtonBase
              className="flex h-9 items-center gap-2 rounded-lg px-4 text-[13.5px] font-medium transition-opacity disabled:opacity-40"
              style={{ background: 'var(--rigel-accent)', color: 'var(--rigel-on-accent)' }}
              disabled={!texte.trim() || envoi}
              onClick={envoyer}
            >
              <SendIcon size={15} />
              <span>{envoi ? m.sending : m.send}</span>
            </ButtonBase>
          </div>
          <div className={clsx('mt-3 flex w-full flex-col items-start gap-2.5', user && 'hidden')}>
            <div className="text-[12.5px] text-neutral-400">{m.signInHint}</div>
            <div id="apple-sign-in-button" />
          </div>
          {message && (
            <div
              className={clsx('mt-3 text-[12.5px]', message.ok ? 'text-green-400' : 'text-red-400')}
            >
              {message.text}
            </div>
          )}
          {icloudErr && <div className="mt-3 text-[12.5px] text-red-400">{m.loadFailed}</div>}
        </Card>

        {user && (
          <>
            <SectionLabel>{m.mine}</SectionLabel>
            {rapports.length === 0 ? (
              <Card className="px-4 py-6 text-center text-[13px] text-neutral-500">{m.none}</Card>
            ) : (
              <div className="flex flex-col gap-2.5">
                {rapports.map((r) => {
                  const deplie = ouvert === r.id;
                  return (
                    <Card key={r.id} className="overflow-hidden">
                      <ButtonBase
                        className="flex w-full items-center gap-3 px-4 py-3.5 text-left"
                        onClick={() => setOuvert(deplie ? null : r.id)}
                      >
                        <div className="min-w-0 flex-1">
                          <div className="truncate text-[14px] font-medium text-neutral-100">
                            {r.title}
                          </div>
                          <div className="mt-0.5 text-[12px] text-neutral-500">
                            {dateCourte.format(new Date(r.last))}
                          </div>
                        </div>
                        <span
                          className={clsx(
                            'shrink-0 rounded-full px-2.5 py-0.5 text-[11.5px] font-medium',
                            ETAT_COULEUR[r.state]
                          )}
                        >
                          {r.state === 'corrige' && r.fixedIn
                            ? m.fixedIn.replace('{{v}}', r.fixedIn)
                            : etat(r.state)}
                        </span>
                        <ChevronDownIcon
                          size={16}
                          className={clsx(
                            'shrink-0 text-neutral-500 transition-transform',
                            deplie && 'rotate-180'
                          )}
                        />
                      </ButtonBase>
                      {deplie && (
                        <div className="border-0 border-t border-solid border-neutral-700/40 px-4 pb-4 pt-3">
                          <div className="flex flex-col gap-2">
                            {r.messages.map((msg) =>
                              msg.state ? (
                                <div
                                  key={msg.id}
                                  className="py-1 text-center text-[11.5px] text-neutral-500"
                                >
                                  {m.stateChanged.replace(
                                    '{{state}}',
                                    msg.state === 'corrige' && msg.fixedIn
                                      ? m.fixedIn.replace('{{v}}', msg.fixedIn)
                                      : etat(msg.state as ck.ReportState)
                                  )}
                                </div>
                              ) : (
                                <div
                                  key={msg.id}
                                  className={clsx(
                                    'flex',
                                    msg.fromDev ? 'justify-start' : 'justify-end'
                                  )}
                                >
                                  <div
                                    className={clsx(
                                      'max-w-[85%] rounded-2xl px-3.5 py-2.5',
                                      msg.fromDev ? 'bg-neutral-700/50' : 'bg-neutral-800/90'
                                    )}
                                  >
                                    <div className="mb-0.5 text-[11px] text-neutral-500">
                                      {msg.fromDev ? m.developer : m.you} ·{' '}
                                      {dateCourte.format(new Date(msg.date * 1000))}
                                      {msg.log !== undefined && (
                                        <FileTextIcon
                                          size={11}
                                          className="ml-1.5 inline align-[-1px]"
                                        />
                                      )}
                                    </div>
                                    <div className="whitespace-pre-wrap text-[13.5px] leading-relaxed text-neutral-100">
                                      {msg.text}
                                    </div>
                                  </div>
                                </div>
                              )
                            )}
                          </div>
                          {r.state !== 'ferme' && (
                            <div className="mt-3 flex items-end gap-2">
                              <textarea
                                value={reponse}
                                onChange={(e) => setReponse(e.target.value)}
                                placeholder={m.replyPlaceholder}
                                rows={2}
                                className="box-border min-w-0 flex-1 resize-none rounded-lg border border-neutral-700/50 bg-neutral-900/60 px-3 py-2 font-[inherit] text-[13.5px] text-neutral-100 outline-none placeholder:text-neutral-500 focus:border-neutral-500"
                              />
                              <ButtonBase
                                className="flex h-9 shrink-0 items-center rounded-lg border border-solid border-neutral-600/60 px-3.5 text-[13px] text-neutral-200 hover:bg-neutral-700/40 disabled:opacity-40"
                                disabled={!reponse.trim() || envoi}
                                onClick={() => repondre(r.id)}
                              >
                                {m.reply}
                              </ButtonBase>
                            </div>
                          )}
                        </div>
                      )}
                    </Card>
                  );
                })}
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
};
