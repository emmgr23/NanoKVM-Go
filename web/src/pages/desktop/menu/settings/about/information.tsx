import { useEffect, useState } from 'react';
import { Tooltip } from 'antd';
import {
  CircleHelpIcon,
  EthernetPortIcon,
  GlobeIcon,
  HashIcon,
  LaptopIcon,
  LayersIcon,
  WifiIcon
} from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { getHost, type UsbHost } from '@/api/rigel.ts';
import { InfoCard } from '@/components/rigel/surfaces.tsx';

type IP = {
  name: string;
  addr: string;
  version: string;
  type: string;
};

export type Info = {
  image: string;
  ips: IP[];
  mdns: string;
  application: string;
  deviceKey: string;
  pn: string;
  arch: string;
};

// Libellé avec son aide au survol, comme avant.
const Help = ({ label, tip }: { label: string; tip: string }) => (
  <>
    <span>{label}</span>
    <Tooltip title={tip} placement="top">
      <CircleHelpIcon size={12} className="cursor-pointer" />
    </Tooltip>
  </>
);

// Informations du boîtier en cartes, deux par ligne. La version de
// l'application est en tête de page, elle n'est pas répétée ici.
export const Information = ({ information }: { information?: Info }) => {
  const { t } = useTranslation();
  const ips = information?.ips ?? [];
  const wireless = ips.length > 0 && ips[0].type === 'Wireless';
  const [host, setHost] = useState<UsbHost>();

  // Une lecture à l'ouverture : la sonde ne change qu'au branchement.
  useEffect(() => {
    getHost()
      .then((rsp) => {
        if (rsp.code === 0) setHost(rsp.data as UsbHost);
      })
      .catch(() => {});
  }, []);

  return (
    <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
      <InfoCard
        icon={wireless ? <WifiIcon size={16} /> : <EthernetPortIcon size={16} />}
        label={t('settings.about.ip')}
        value={
          ips.length > 0 ? (
            <div className="flex flex-col">
              {ips.map((ip) => (
                <span key={ip.addr} className="font-mono text-[14px]">
                  {ip.addr}
                </span>
              ))}
            </div>
          ) : (
            '-'
          )
        }
      />
      {!!host?.ip && (
        <InfoCard
          icon={<LaptopIcon size={16} />}
          label={t('settings.aboutRigel.computer')}
          value={host.name ? `${host.name}${host.system ? ` · ${host.system}` : ''}` : host.ip}
        />
      )}
      <InfoCard
        icon={<GlobeIcon size={16} />}
        label={t('settings.about.mdns')}
        value={information?.mdns || '-'}
      />
      <InfoCard
        icon={<LayersIcon size={16} />}
        label={<Help label={t('settings.about.image')} tip={t('settings.about.imageTip')} />}
        value={information ? information.image : '-'}
      />
      {!!information?.pn && (
        <InfoCard
          icon={<HashIcon size={16} />}
          label={t('settings.about.device_number')}
          value={information.pn}
        />
      )}
    </div>
  );
};
