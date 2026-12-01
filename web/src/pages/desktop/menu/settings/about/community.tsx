import { GithubOutlined } from '@ant-design/icons';
import { BookOpenIcon, BugIcon, MessageCircleQuestionIcon, SmartphoneIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { Tile } from '@/components/rigel/surfaces.tsx';

// Liens de Rigel (01/12), à la place de ceux de Sipeed : dépôt public du
// firmware, son guide et sa FAQ (docs/ du dépôt, branche main), l'app KVM
// Remote sur l'App Store, et Signaler : la page /report.html du boîtier, qui
// crée la même fiche privée que l'écran Signaler de l'app (journal joint,
// lisible seulement par l'auteur et Emm). Pas de Discord tant que Rigel
// n'en a pas.
const DEPOT = 'https://github.com/emmgr23/rigel-nanokvm-go-firmware';

export const Community = () => {
  const { t } = useTranslation();

  const links = [
    {
      key: 'github',
      label: 'GitHub',
      icon: <GithubOutlined style={{ fontSize: 20 }} />,
      url: DEPOT
    },
    {
      key: 'guide',
      label: t('settings.aboutRigel.guide'),
      icon: <BookOpenIcon size={20} strokeWidth={1.75} />,
      url: `${DEPOT}/blob/main/docs/USER_GUIDE.md`
    },
    {
      key: 'faq',
      label: t('settings.aboutRigel.faq'),
      icon: <MessageCircleQuestionIcon size={20} strokeWidth={1.75} />,
      url: `${DEPOT}/blob/main/docs/FAQ.md`
    },
    {
      key: 'app',
      label: 'KVM Remote',
      icon: <SmartphoneIcon size={20} strokeWidth={1.75} />,
      url: 'https://apps.apple.com/us/app/kvm/id6825457720'
    },
    {
      key: 'issue',
      label: t('settings.aboutRigel.issue'),
      icon: <BugIcon size={20} strokeWidth={1.75} />,
      url: '/report.html'
    }
  ];

  return (
    <div className="grid grid-cols-3 gap-2.5 sm:grid-cols-5">
      {links.map((link) => (
        <Tile key={link.key} icon={link.icon} label={link.label} href={link.url} />
      ))}
    </div>
  );
};
