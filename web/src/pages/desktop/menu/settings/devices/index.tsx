import { useCallback, useEffect, useState } from 'react';
import { Button, Divider, Modal } from 'antd';
import { LaptopIcon, SmartphoneIcon, TabletIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import * as api from '@/api/rigel.ts';
import type { PairedDevice } from '@/api/rigel.ts';

import { CertificateCard } from './certificate.tsx';

// Appareils associés à KVM Remote par le QR code de l'écran Rigel : la même
// liste que la page Appareils de l'écran, avec Oublier. La liste est relue
// toutes les 10 s : l'app se signale toutes les 60 s, un appareil passe donc
// « en ligne » au plus 70 s après sa connexion.
const REFRESH_MS = 10_000;

// Codes de langue de l'interface vers des étiquettes BCP 47 pour Intl
// (« zh_tw » ou « cz » ne sont pas des étiquettes valides).
function intlLocale(language: string) {
  const map: Record<string, string> = { cz: 'cs', zh_tw: 'zh-TW', zh: 'zh-CN' };
  return map[language] ?? language.replace('_', '-');
}

function relativeTime(seconds: number, locale: string) {
  const diff = Math.round(seconds - Date.now() / 1000);
  const units: Array<[Intl.RelativeTimeFormatUnit, number]> = [
    ['day', 86400],
    ['hour', 3600],
    ['minute', 60]
  ];
  const format = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
  for (const [unit, size] of units) {
    if (Math.abs(diff) >= size) return format.format(Math.round(diff / size), unit);
  }
  return format.format(0, 'minute');
}

function DeviceIcon({ type }: { type: PairedDevice['type'] }) {
  if (type === 'mac') return <LaptopIcon size={18} />;
  if (type === 'ipad') return <TabletIcon size={18} />;
  return <SmartphoneIcon size={18} />;
}

export const Devices = () => {
  const { t, i18n } = useTranslation();
  const locale = intlLocale(i18n.resolvedLanguage || i18n.language);
  const [devices, setDevices] = useState<PairedDevice[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState('');
  const [forgetting, setForgetting] = useState<PairedDevice | null>(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(() => {
    api
      .getDevices()
      .then((rsp: any) => {
        if (rsp.code !== 0) {
          setError(t('settings.devices.loadFailed'));
          return;
        }
        setError('');
        setDevices(rsp.data?.devices ?? []);
      })
      .catch(() => setError(t('settings.devices.loadFailed')))
      .finally(() => setLoaded(true));
  }, [t]);

  useEffect(() => {
    load();
    const timer = window.setInterval(load, REFRESH_MS);
    return () => window.clearInterval(timer);
  }, [load]);

  const confirmForget = async () => {
    if (!forgetting) return;
    setBusy(true);
    try {
      const rsp: any = await api.forgetDevice(forgetting.id);
      if (rsp.code !== 0) {
        setError(t('settings.devices.forgetFailed'));
        return;
      }
      setDevices((list) => list.filter((d) => d.id !== forgetting.id));
      setForgetting(null);
    } catch {
      // Le serveur a changé la clé des jetons : la réponse peut arriver après
      // la déconnexion de cette page. On relit la liste au prochain passage.
      setForgetting(null);
    } finally {
      setBusy(false);
    }
  };

  const dateFormat = new Intl.DateTimeFormat(locale, { day: 'numeric', month: 'short' });

  return (
    <>
      <div className="flex items-center justify-between">
        <div className="text-base font-bold">{t('settings.devices.title')}</div>
      </div>
      <Divider className="opacity-50" />

      <div className="text-sm text-neutral-500">{t('settings.devices.intro')}</div>

      {error && <div className="mt-4 text-sm text-red-500">{error}</div>}

      {loaded && !error && devices.length === 0 && (
        <div className="mt-6 rounded-lg border border-neutral-500/20 px-4 py-6 text-center text-sm text-neutral-500">
          {t('settings.devices.empty')}
        </div>
      )}

      {devices.length > 0 && (
        <div className="mt-5 flex flex-col divide-y divide-neutral-500/15 rounded-lg border border-neutral-500/20">
          {devices.map((d) => (
            <div key={d.id} className="flex items-center gap-3 px-4 py-3">
              <div className={d.online ? 'text-green-500' : 'text-neutral-500'}>
                <DeviceIcon type={d.type} />
              </div>
              <div className="min-w-0 flex-1">
                <div className="truncate text-sm font-medium">{d.name}</div>
                <div className="flex flex-wrap items-center gap-x-3 whitespace-nowrap text-xs text-neutral-500">
                  {d.online ? (
                    <span className="flex items-center gap-1.5">
                      <span className="inline-block size-1.5 rounded-full bg-green-500" />
                      <span>{t('settings.devices.online')}</span>
                    </span>
                  ) : (
                    <span>
                      {t('settings.devices.lastSeen', { when: relativeTime(d.seen, locale) })}
                    </span>
                  )}
                  <span>
                    {t('settings.devices.paired', {
                      date: dateFormat.format(new Date(d.paired * 1000))
                    })}
                  </span>
                </div>
              </div>
              <Button size="small" danger type="text" onClick={() => setForgetting(d)}>
                {t('settings.devices.forget')}
              </Button>
            </div>
          ))}
        </div>
      )}

      <CertificateCard />

      <Modal
        open={forgetting !== null}
        title={t('settings.devices.forgetTitle', { name: forgetting?.name ?? '' })}
        okText={t('settings.devices.forget')}
        cancelText={t('settings.devices.cancel')}
        okButtonProps={{ danger: true, loading: busy }}
        onOk={confirmForget}
        onCancel={() => setForgetting(null)}
        centered
      >
        <div className="text-sm text-neutral-500">{t('settings.devices.forgetHelp')}</div>
      </Modal>
    </>
  );
};
