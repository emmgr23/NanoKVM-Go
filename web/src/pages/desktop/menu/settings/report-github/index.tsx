import { useEffect, useMemo, useState } from 'react';
import { Checkbox, Input } from 'antd';
import { ExternalLinkIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import { construireTicket, type LigneJournal } from '@/lib/report-github.ts';
import { RIGEL_VERSION, useRigelBuild } from '@/lib/rigel-version.ts';
import { RButton } from '@/components/rigel/controls.tsx';
import { PageHeader } from '@/components/rigel/page.tsx';
import { Card } from '@/components/rigel/surfaces.tsx';

// Signaler un problème sur GitHub (26/12, demande d'Emm), sous le journal :
// titre, description, et les avertissements et erreurs du jour expurgés.
// GitHub s'ouvre avec le ticket rempli ; la personne le relit et l'envoie.

// 5 000 lignes du jour au plus : une journée normale en compte quelques
// milliers ; seules les lignes warn et error sont gardées ensuite.
const LIGNES_LUES = 5000;

function aujourdhui() {
  const d = new Date();
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

export const ReportGithub = () => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.reportGithub.${key}`);
  const build = useRigelBuild();
  const [titre, setTitre] = useState('');
  const [description, setDescription] = useState('');
  const [joindre, setJoindre] = useState(true);
  const [lignes, setLignes] = useState<LigneJournal[]>([]);

  useEffect(() => {
    api
      .getJournal(aujourdhui(), 0, LIGNES_LUES)
      .then((rsp: any) => rsp?.code === 0 && setLignes(rsp.data?.entries ?? []))
      .catch(() => undefined);
  }, []);

  const ticket = useMemo(
    () =>
      construireTicket({
        titre,
        description,
        version: RIGEL_VERSION,
        build,
        navigateur: navigator.userAgent.replace(/^Mozilla\/5\.0 /, ''),
        lignes: joindre ? lignes : []
      }),
    [titre, description, build, joindre, lignes]
  );
  const pret = titre.trim() !== '' && description.trim() !== '';

  return (
    <>
      <PageHeader tab="reportGithub" />
      <Card className="flex flex-col gap-3 p-4">
        <div className="text-[13px] leading-5 text-neutral-400">{k('intro')}</div>
        <Input
          className="h-9 bg-neutral-800"
          maxLength={120}
          placeholder={k('subject')}
          value={titre}
          onChange={(e) => setTitre(e.target.value)}
        />
        <Input.TextArea
          className="bg-neutral-800"
          autoSize={{ minRows: 4, maxRows: 10 }}
          maxLength={3000}
          placeholder={k('details')}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
        <Checkbox checked={joindre} onChange={(e) => setJoindre(e.target.checked)}>
          <span className="text-[13px] text-neutral-300">{k('attach')}</span>
        </Checkbox>
        <details className="text-[12px] text-neutral-500">
          <summary className="cursor-pointer select-none">{k('preview')}</summary>
          <pre className="mt-2 box-border max-h-56 overflow-auto whitespace-pre-wrap break-all rounded-lg border border-neutral-700/50 bg-neutral-950/60 p-3 font-mono text-[11.5px] leading-5 text-neutral-300">
            {`${titre.trim()}\n\n${ticket.corps}`}
          </pre>
        </details>
        <div className="flex flex-wrap items-center gap-3">
          <RButton disabled={!pret} onClick={() => window.open(ticket.url, '_blank', 'noopener')}>
            <ExternalLinkIcon size={15} />
            {k('open')}
          </RButton>
          <span className="min-w-0 flex-1 text-[12px] text-neutral-500">
            {pret ? k('account') : k('need')}
          </span>
          <a className="text-[12px] text-neutral-400 underline" href="/report.html">
            {k('private')}
          </a>
        </div>
      </Card>
    </>
  );
};
