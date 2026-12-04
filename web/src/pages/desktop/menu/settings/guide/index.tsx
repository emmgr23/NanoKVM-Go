import { useMemo, useState } from 'react';
import { Input } from 'antd';
import { SearchIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { PageHeader } from '@/components/rigel/page.tsx';

import { guideContent } from './content.ts';

// Wiki de Rigel dans les Réglages (04/12) : ce que Rigel ajoute à Sipeed,
// la page KVM, puis chaque page des Réglages, avec une recherche.

export const Guide = () => {
  const { t, i18n } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [query, setQuery] = useState('');
  const sections = guideContent(i18n.language);

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return sections;
    return sections
      .map((s) => ({
        ...s,
        intro: undefined,
        items: s.items.filter((it) => `${it.title} ${it.text}`.toLowerCase().includes(q))
      }))
      .filter((s) => s.items.length > 0);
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
