import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Button } from 'antd';
import { FileIcon, FileKeyIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { OwnCertificate as OwnCertificateState } from '@/api/rigel.ts';
import { feedback } from '@/lib/feedback.tsx';
import { useSensitiveConfirmation } from '@/hooks/useSensitiveConfirmation.tsx';
import { Section } from '@/components/rigel/page.tsx';

// The owner's own certificate (service/rigel/certificat_propre.go), for names
// Rigel's own certificate (Settings, Paired devices) may not certify.

type FilePickProps = {
  label: string;
  icon: ReactNode;
  file?: File;
  onPick: (file: File) => void;
};

const FilePick = ({ label, icon, file, onPick }: FilePickProps) => {
  const inputRef = useRef<HTMLInputElement>(null);
  return (
    <div className="flex min-w-0 items-center gap-3">
      <Button icon={icon} onClick={() => inputRef.current?.click()}>
        {label}
      </Button>
      <span className="truncate text-xs text-neutral-500">{file?.name}</span>
      <input
        ref={inputRef}
        type="file"
        accept=".pem,.crt,.cer,.key"
        aria-label={label}
        className="hidden"
        onChange={(e) => {
          const chosen = e.target.files?.[0];
          e.target.value = '';
          if (chosen) onPick(chosen);
        }}
      />
    </div>
  );
};

export const OwnCertificate = () => {
  const { t } = useTranslation();
  const k = (key: string, o?: Record<string, unknown>) =>
    t(`settings.network.certificate.${key}`, o);
  const confirmation = useSensitiveConfirmation();
  const [own, setOwn] = useState<OwnCertificateState>();
  const [chain, setChain] = useState<File>();
  const [key, setKey] = useState<File>();

  useEffect(() => {
    api
      .getOwnCertificate()
      .then((rsp) => {
        if (rsp.code === 0) setOwn(rsp.data as OwnCertificateState);
      })
      .catch(() => undefined);
  }, []);

  // An older server does not know this page.
  if (!own) return null;

  async function apply(request: ReturnType<typeof api.installOwnCertificate>, done: string) {
    const rsp = await request.catch(() => undefined);
    if (rsp?.code !== 0) {
      feedback.error(rsp?.msg ?? '');
      return;
    }
    setOwn(rsp.data as OwnCertificateState);
    setChain(undefined);
    setKey(undefined);
    feedback.success(done);
  }

  async function install() {
    if (!chain || !key) return;
    const [certificate, privateKey] = await Promise.all([chain.text(), key.text()]);
    await confirmation.ask({
      action: 'own_certificate',
      title: k('title'),
      description: k('installHelp'),
      confirmText: k('install'),
      run: (challenge) =>
        apply(api.installOwnCertificate(certificate, privateKey, challenge), k('installed'))
    });
  }

  async function remove() {
    await confirmation.ask({
      action: 'own_certificate',
      title: k('title'),
      description: k('removeHelp'),
      confirmText: k('remove'),
      danger: true,
      run: (challenge) => apply(api.removeOwnCertificate(challenge), k('removed'))
    });
  }

  const expired = own.active && own.not_after * 1000 < Date.now();
  // ISO dates, as in the alerts.
  const until = new Date(own.not_after * 1000).toISOString().slice(0, 10);

  return (
    <Section>
      <div>
        <div className="flex flex-col space-y-1">
          <span>{k('title')}</span>
          <span className="text-xs text-neutral-500">{k('intro')}</span>
          <span className="text-xs text-neutral-500">{k('scope')}</span>
        </div>

        {own.active && (
          <div className="mt-4 flex items-start justify-between gap-3">
            <div className="min-w-0 text-sm">
              {own.names.map((name) => (
                <div key={name} className="break-all font-medium">
                  {name}
                </div>
              ))}
              <div className={expired ? 'text-xs text-red-500' : 'text-xs text-neutral-500'}>
                {k(expired ? 'expired' : 'valid', { date: until })}
                {own.issuer && ` · ${own.issuer}`}
              </div>
            </div>
            {own.https && !own.from_config && (
              <Button
                size="small"
                danger
                type="text"
                disabled={confirmation.busy}
                onClick={() => void remove()}
              >
                {k('remove')}
              </Button>
            )}
          </div>
        )}
        {own.active && !own.trusted && (
          <div className="mt-3 text-xs text-amber-500">{k('untrusted')}</div>
        )}
        {own.error && (
          <div className="mt-3 text-xs text-red-500">{k('unusable', { error: own.error })}</div>
        )}

        {!own.from_config && !own.https && (
          <div className="mt-4 text-xs text-amber-500">{k('https')}</div>
        )}
        {!own.from_config && own.https && (
          <div className="mt-4 flex flex-col gap-3">
            <FilePick
              label={k('chain')}
              icon={<FileIcon size={14} />}
              file={chain}
              onPick={setChain}
            />
            <FilePick
              label={k('key')}
              icon={<FileKeyIcon size={14} />}
              file={key}
              onPick={setKey}
            />
            <div>
              <Button
                type="primary"
                disabled={!chain || !key}
                loading={confirmation.busy}
                onClick={() => void install()}
              >
                {k('install')}
              </Button>
            </div>
          </div>
        )}
        <div className="mt-4 text-xs text-neutral-500">
          <div>{k(own.from_config ? 'config' : 'files')}</div>
          <div className="mt-1 break-all font-mono text-[11px] leading-5 text-neutral-400">
            <div>{own.cert_file}</div>
            <div>{own.key_file}</div>
          </div>
        </div>
        {confirmation.modal}
      </div>
    </Section>
  );
};
