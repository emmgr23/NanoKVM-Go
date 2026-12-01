import { useEffect, useState } from 'react';
import { Button } from 'antd';
import { DownloadIcon, ShieldCheckIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { BoxCertificate } from '@/api/rigel.ts';

// Empreinte en groupes de 2 signes séparés par « : », sur deux lignes de 16
// octets : la même forme que le trousseau du Mac, pour comparer à l'œil.
function formatFingerprint(hex: string) {
  const pairs = hex.toUpperCase().match(/.{2}/g) ?? [];
  return [pairs.slice(0, 16).join(':'), pairs.slice(16).join(':')].filter(Boolean);
}

export const CertificateCard = () => {
  const { t } = useTranslation();
  const [cert, setCert] = useState<BoxCertificate | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    api
      .getCertificate()
      .then((rsp: any) => {
        if (rsp.code !== 0 || !rsp.data?.pem) {
          setFailed(true);
          return;
        }
        setCert(rsp.data);
      })
      .catch(() => setFailed(true));
  }, []);

  const download = () => {
    if (!cert) return;
    const url = URL.createObjectURL(new Blob([cert.pem], { type: 'application/x-x509-ca-cert' }));
    const a = document.createElement('a');
    a.href = url;
    a.download = cert.file || 'KVM-Rigel.crt';
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="mt-8 rounded-lg border border-neutral-500/20 px-4 py-4">
      <div className="flex items-center gap-2 text-sm font-medium">
        <ShieldCheckIcon size={16} className="text-neutral-500" />
        <span>{t('settings.devices.certTitle')}</span>
      </div>
      <div className="mt-2 text-sm text-neutral-500">{t('settings.devices.certIntro')}</div>

      {failed && (
        <div className="mt-3 text-sm text-red-500">{t('settings.devices.certFailed')}</div>
      )}

      {cert && (
        <>
          <div className="mt-4">
            <Button icon={<DownloadIcon size={14} />} onClick={download}>
              {t('settings.devices.certDownload')}
            </Button>
          </div>
          <div className="mt-4 text-xs text-neutral-500">
            {t('settings.devices.certSteps', { name: cert.name })}
          </div>
          <div className="mt-3 text-xs text-neutral-500">
            <div>{t('settings.devices.certFingerprint')}</div>
            <div className="mt-1 break-all font-mono text-[11px] leading-5 text-neutral-400">
              {formatFingerprint(cert.sha256).map((line) => (
                <div key={line}>{line}</div>
              ))}
            </div>
          </div>
        </>
      )}
    </div>
  );
};
