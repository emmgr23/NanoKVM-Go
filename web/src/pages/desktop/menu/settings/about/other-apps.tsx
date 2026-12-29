import { ExternalLinkIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { Card } from '@/components/rigel/surfaces.tsx';

// Les autres apps d'emmgr (29/12, demande d'Emm), dans l'ordre de la page
// « Du même développeur » de Remote Desktop (KVMGo/Platform/OtherApps.swift,
// lue le 29/12) : d'abord celles en vente, puis les projets open source.
// Liens repris tels quels de cette page ; Remote Desktop en tête, puisque
// c'est l'app qui pilote Rigel. Aucune image : la page ne charge rien hors
// du boîtier tant qu'on ne clique pas.
type App = {
  key:
    | 'remote'
    | 'nabukey'
    | 'silim'
    | 'plasma'
    | 'calib'
    | 'synapsdex'
    | 'gramatix'
    | 'eko'
    | 'vigyl';
  name: string;
  platforms: string;
  store: string;
  url: string;
};

const APPS: App[] = [
  {
    key: 'remote',
    name: 'Remote Desktop',
    platforms: 'iPhone, iPad, Mac',
    store: 'App Store',
    url: 'https://apps.apple.com/app/id6825457720'
  },
  {
    key: 'nabukey',
    name: 'NabuKey',
    platforms: 'iPhone, iPad',
    store: 'App Store',
    url: 'https://apps.apple.com/app/id6807318805'
  },
  {
    key: 'silim',
    name: 'Silim',
    platforms: 'iPhone, iPad',
    store: 'App Store',
    url: 'https://apps.apple.com/app/id6804481963'
  },
  {
    key: 'plasma',
    name: 'Plasma Ball',
    platforms: 'Mac',
    store: 'App Store',
    url: 'https://apps.apple.com/app/id6807157622'
  },
  {
    key: 'calib',
    name: 'Calib',
    platforms: 'Mac',
    store: 'App Store',
    url: 'https://apps.apple.com/app/id6832501235'
  },
  {
    key: 'synapsdex',
    name: 'Synapsdex',
    platforms: 'Chrome',
    store: 'Chrome Web Store',
    url: 'https://chromewebstore.google.com/detail/synapsdex/dlbcdaecibhalkjebnjoaklfmakjfoml'
  },
  {
    key: 'gramatix',
    name: 'Gramatix',
    platforms: 'Mac',
    store: 'GitHub',
    url: 'https://github.com/emmgr23/Gramatix'
  },
  {
    key: 'eko',
    name: 'Eko',
    platforms: 'Mac',
    store: 'GitHub',
    url: 'https://github.com/emmgr23/Eko'
  },
  {
    key: 'vigyl',
    name: 'Vigyl',
    platforms: 'Mac',
    store: 'GitHub',
    url: 'https://github.com/emmgr23/vigyl/releases/latest'
  }
];

export const OtherApps = () => {
  const { t } = useTranslation();

  return (
    <Card className="divide-y divide-neutral-800/80 overflow-hidden p-0">
      {APPS.map((app) => (
        <a
          key={app.key}
          href={app.url}
          target="_blank"
          rel="noreferrer"
          className="flex items-center gap-3 px-4 py-3 text-neutral-200 transition-colors hover:bg-neutral-800/50"
        >
          <div className="min-w-0 flex-1">
            <div className="flex items-baseline gap-2">
              <span className="text-[13.5px] font-medium">{app.name}</span>
              <span className="truncate text-[11.5px] text-neutral-500">{app.platforms}</span>
            </div>
            <div className="mt-0.5 text-[12.5px] leading-snug text-neutral-400">
              {t(`settings.emmgrApps.${app.key}`)}
            </div>
          </div>
          <span className="flex shrink-0 items-center gap-1 text-[11.5px] text-neutral-500">
            {app.store}
            <ExternalLinkIcon size={13} strokeWidth={1.75} />
          </span>
        </a>
      ))}
    </Card>
  );
};
