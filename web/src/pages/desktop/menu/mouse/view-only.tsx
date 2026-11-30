import { useState } from 'react';
import { Switch } from 'antd';
import { EyeIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { isViewOnly, setViewOnly } from '@/lib/view-only.ts';

// Interrupteur « Regarder seulement » : rien n'est envoyé au boîtier.
export const ViewOnly = () => {
  const { t } = useTranslation();
  const [actif, setActif] = useState(isViewOnly);

  function basculer(valeur: boolean) {
    setViewOnly(valeur);
    setActif(valeur);
  }

  return (
    <div className="flex flex-col px-3 py-1">
      <div
        className="flex h-[30px] cursor-pointer select-none items-center justify-between space-x-2 text-neutral-300"
        onClick={() => basculer(!actif)}
      >
        <div className="flex items-center space-x-2">
          <EyeIcon size={18} />
          <span>{t('mouse.viewOnly')}</span>
        </div>
        <Switch
          size="small"
          checked={actif}
          onClick={(_, e) => e.stopPropagation()}
          onChange={basculer}
        />
      </div>
      <span className="max-w-[260px] text-xs text-neutral-500">{t('mouse.viewOnlyDesc')}</span>
    </div>
  );
};
