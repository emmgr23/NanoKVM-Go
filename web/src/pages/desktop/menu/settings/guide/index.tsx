import { useMemo, useState } from 'react';
import { Input } from 'antd';
import clsx from 'clsx';
import { SearchIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { PageHeader } from '@/components/rigel/page.tsx';

import { betaLabel, compareHeaders, guideContent } from './content.ts';

// Wiki de Rigel dans les Réglages (04/12) : ce que Rigel ajoute à Sipeed,
// le comparatif (tableau), la page KVM, chaque page des Réglages et chaque
// app Rigel, avec une recherche.

export const Guide = () => {
  const { t, i18n } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [query, setQuery] = useState('');
  const sections = guideContent(i18n.language);
  const headers = compareHeaders(i18n.language);
  const beta = betaLabel(i18n.language);
  // Cases « non » du comparatif, en gris.
  const no = new Set(['No', 'Non']);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return sections;
    return sections
      .map((s) => ({
        ...s,
        intro: undefined,
        items: s.items.filter((it) => `${it.title} ${it.text}`.toLowerCase().includes(q)),
        rows: s.rows?.filter((r) => `${r.feature} ${r.sipeed} ${r.rigel}`.toLowerCase().includes(q))
      }))
      .filter((s) => s.items.length > 0 || (s.rows?.length ?? 0) > 0);
  }, [query, sections]);

  return (
    <div className="flex flex-col gap-5">
      <PageHeader tab="guide" />
      <Input
        allowClear
        value={query}
        prefix={<SearchIcon size={15} className="text-neutral-500" />}
        placeholder={k('guideSearch')}
        onChange={(e) => setQuery(e.target.value)}
      />
      {filtered.length === 0 && (
        <div className="text-[13px] text-neutral-400">{k('guideNone')}</div>
      )}
      {filtered.map((s) => (
        <section key={s.id} className="flex flex-col gap-2">
          <h3 className="m-0 text-[15px] font-semibold text-neutral-100">{s.title}</h3>
          {s.intro && <p className="m-0 text-[13px] leading-relaxed text-neutral-400">{s.intro}</p>}
          {s.rows && s.rows.length > 0 && (
            <div className="overflow-hidden rounded-xl border border-solid border-neutral-800">
              <table className="w-full border-collapse text-[12.5px]">
                <thead>
                  <tr className="bg-neutral-900/80 text-left text-neutral-400">
                    {headers.map((h, i) => (
                      <th
                        key={h}
                        className={
                          i === 0 ? 'px-3 py-2 font-medium' : 'w-[24%] px-3 py-2 font-medium'
                        }
                      >
                        {h}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {s.rows.map((r) => (
                    <tr
                      key={r.feature}
                      className="border-0 border-t border-solid border-neutral-800"
                    >
                      <td className="px-3 py-2 text-neutral-200">{r.feature}</td>
                      <td
                        className={clsx(
                          'px-3 py-2',
                          no.has(r.sipeed) ? 'text-neutral-500' : 'text-neutral-300'
                        )}
                      >
                        {r.sipeed}
                      </td>
                      <td className="px-3 py-2 font-medium text-[var(--rigel-accent)]">
                        {r.rigel}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          <div className="grid grid-cols-1 gap-2 md:grid-cols-2">
            {s.items.map((it) => (
              <div
                key={it.title}
                className="rounded-xl border border-solid border-neutral-800 bg-neutral-900/50 p-3"
              >
                <div className="mb-1 flex items-center gap-2">
                  <span className="text-[13.5px] font-medium text-neutral-100">{it.title}</span>
                  {(it.rigel || s.id === 'rigel') && (
                    <span className="rounded-full bg-[color-mix(in_srgb,var(--rigel-accent)_15%,transparent)] px-2 py-px text-[10.5px] font-semibold text-[var(--rigel-accent)]">
                      Rigel
                    </span>
                  )}
                  {it.beta && (
                    <span className="rounded-full bg-amber-500/15 px-2 py-px text-[10.5px] font-semibold text-amber-300">
                      {beta}
                    </span>
                  )}
                </div>
                <div className="text-[12.5px] leading-relaxed text-neutral-400">{it.text}</div>
              </div>
            ))}
          </div>
        </section>
      ))}
    </div>
  );
};
