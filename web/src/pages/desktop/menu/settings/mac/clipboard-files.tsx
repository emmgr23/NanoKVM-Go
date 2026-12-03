import { useCallback, useEffect, useRef, useState } from 'react';
import { Input } from 'antd';
import {
  ClipboardPasteIcon,
  DownloadIcon,
  FileIcon,
  FolderIcon,
  SendIcon,
  UploadIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { MacEntry } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { Card } from '@/components/rigel/surfaces.tsx';
import { ButtonBase } from '@/components/ui/button-base.tsx';

// Presse-papiers (C5) et fichiers (C6) du Mac par le lien SSH du câble.
// Le Bureau est relu après chaque envoi ; 10 Mo au plus par fichier.

// 03/12 : Emm ne voyait pas « Get the Mac clipboard », le gris sur gris du
// thème Cyberpunk ne se lisait pas comme un bouton. Lire est l'action
// principale (pleine, couleur d'accent) ; les deux autres ont un contour
// d'accent.
const buttonClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg bg-transparent px-3.5 ring-1 ring-inset ring-[var(--rigel-accent)] text-[13px] font-medium text-[var(--rigel-accent)] transition-opacity hover:opacity-85 disabled:cursor-default disabled:opacity-40';
const primaryClass =
  'box-border inline-flex h-9 items-center gap-2 rounded-lg bg-[var(--rigel-accent)] px-4 text-[13px] font-semibold text-[var(--rigel-on-accent)] transition-opacity hover:opacity-90 disabled:cursor-default disabled:opacity-40';

function taille(n: number) {
  if (n < 1024) return `${n} o`;
  if (n < 1024 * 1024) return `${Math.round(n / 1024)} Ko`;
  return `${(n / 1024 / 1024).toFixed(1)} Mo`;
}

// ready : le lien SSH est réglé. Sans lui, la carte reste visible (03/12,
// Emm ne la trouvait pas) avec ses boutons grisés et ce qu'il faut faire.
export const ClipboardFiles = ({ ready }: { ready: boolean }) => {
  const { t } = useTranslation();
  const k = (key: string) => t(`settings.rigelKvm.${key}`);
  const [text, setText] = useState('');
  const [busy, setBusy] = useState(false);
  const [entries, setEntries] = useState<MacEntry[]>([]);
  const fileRef = useRef<HTMLInputElement>(null);

  const loadDesktop = useCallback(() => {
    api
      .getMacFiles()
      .then((rsp) => rsp.code === 0 && setEntries(rsp.data.entries))
      .catch(() => {});
  }, []);

  useEffect(() => {
    if (ready) loadDesktop();
  }, [ready, loadDesktop]);

  const read = async () => {
    setBusy(true);
    const rsp = await api.getMacClipboard().catch(() => undefined);
    setBusy(false);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
    else setText(rsp.data.text);
  };

  const send = async () => {
    setBusy(true);
    const rsp = await api.setMacClipboard(text).catch(() => undefined);
    setBusy(false);
    if (!rsp || rsp.code !== 0) feedback.error(rsp?.msg ?? '');
    else feedback.success(k('clipSend'));
  };

  const upload = async (file: File) => {
    setBusy(true);
    const rsp = await api.uploadToMac(file).catch(() => undefined);
    setBusy(false);
    if (fileRef.current) fileRef.current.value = '';
    if (!rsp || rsp.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    feedback.success(`${k('fileSent')} ${rsp.data.name}`);
    loadDesktop();
  };

  return (
    <Card className="flex flex-col gap-3 p-4">
      <div className="text-[14px] text-neutral-200">{k('clipTitle')}</div>
      {!ready && <div className="text-[12.5px] text-amber-300/90">{k('clipNeedsLink')}</div>}
      <Input.TextArea
        value={text}
        maxLength={65536}
        autoSize={{ minRows: 2, maxRows: 6 }}
        placeholder={k('clipPlaceholder')}
        onChange={(e) => setText(e.target.value)}
      />
      <div className="flex flex-wrap gap-2">
        <ButtonBase className={primaryClass} disabled={!ready || busy} onClick={read}>
          <ClipboardPasteIcon size={15} />
          {k('clipRead')}
        </ButtonBase>
        <ButtonBase className={buttonClass} disabled={!ready || busy || text === ''} onClick={send}>
          <SendIcon size={15} />
          {k('clipSend')}
        </ButtonBase>
        <ButtonBase
          className={buttonClass}
          disabled={!ready || busy}
          onClick={() => fileRef.current?.click()}
        >
          <UploadIcon size={15} />
          {k('fileSend')}
        </ButtonBase>
        <input
          ref={fileRef}
          type="file"
          className="hidden"
          onChange={(e) => e.target.files?.[0] && upload(e.target.files[0])}
        />
      </div>
      {entries.length > 0 && (
        <div className="flex flex-col">
          <div className="mb-1 text-[12px] text-neutral-500">{k('desktopFiles')}</div>
          <div className="max-h-56 divide-y divide-neutral-800 overflow-y-auto rounded-lg border border-neutral-800">
            {entries.map((e) => (
              <div key={e.name} className="flex items-center gap-2 px-3 py-2 text-[13px]">
                {e.dir ? (
                  <FolderIcon size={14} className="shrink-0 text-neutral-500" />
                ) : (
                  <FileIcon size={14} className="shrink-0 text-neutral-500" />
                )}
                <span className="min-w-0 flex-1 truncate text-neutral-200">{e.name}</span>
                {!e.dir && (
                  <>
                    <span className="shrink-0 font-mono text-[11.5px] text-neutral-500">
                      {taille(e.size)}
                    </span>
                    <a
                      href={api.macDownloadUrl(`~/Desktop/${e.name}`)}
                      className="shrink-0 text-neutral-400 hover:text-neutral-100"
                      aria-label={e.name}
                    >
                      <DownloadIcon size={14} />
                    </a>
                  </>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
    </Card>
  );
};
