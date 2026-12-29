import { GithubOutlined } from '@ant-design/icons';
import { useSetAtom } from 'jotai';
import { BookOpenIcon, BugIcon, MessagesSquareIcon, MonitorSmartphoneIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { settingTabAtom } from '@/jotai/settings.ts';
import { Tile } from '@/components/rigel/surfaces.tsx';

// Liens de Rigel. 29/12 : le dépôt est emmgr23/NanoKVM-Go (l'ancien
// rigel-nanokvm-go-firmware n'a ni docs/USER_GUIDE.md ni docs/FAQ.md, les
// deux liens rendaient une erreur 404, vérifié ce jour là). Le Guide ouvre
// donc le guide intégré des Réglages, et la FAQ cède sa place au Discord
// d'emmgr (même lien que dans NabuKey, discord.gg/x5nB8EK6FN, relu dans son
// code le 29/12), où les questions se posent. Signaler : la page
// /report.html du boîtier.
export const DEPOT = 'https://github.com/emmgr23/NanoKVM-Go';
export const DISCORD = 'https://discord.gg/x5nB8EK6FN';

export const Community = () => {
  const { t } = useTranslation();
  const setSettingTab = useSetAtom(settingTabAtom);

  return (
    <div className="grid grid-cols-3 gap-2.5 sm:grid-cols-5">
      <Tile icon={<GithubOutlined style={{ fontSize: 20 }} />} label="GitHub" href={DEPOT} />
      <Tile
        icon={<BookOpenIcon size={20} strokeWidth={1.75} />}
        label={t('settings.aboutRigel.guide')}
        onClick={() => setSettingTab('guide')}
      />
      <Tile
        icon={<MessagesSquareIcon size={20} strokeWidth={1.75} />}
        label="Discord"
        href={DISCORD}
      />
      <Tile
        icon={<MonitorSmartphoneIcon size={20} strokeWidth={1.75} />}
        label="Remote Desktop"
        href="https://apps.apple.com/app/id6825457720"
      />
      <Tile
        icon={<BugIcon size={20} strokeWidth={1.75} />}
        label={t('settings.aboutRigel.issue')}
        href="/report.html"
      />
    </div>
  );
};
