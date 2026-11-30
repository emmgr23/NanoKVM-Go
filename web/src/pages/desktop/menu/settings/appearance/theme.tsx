import { Segmented } from 'antd';
import { useAtom } from 'jotai';
import { useTranslation } from 'react-i18next';

import { setTheme, type ThemeName } from '@/lib/theme.ts';
import { themeAtom } from '@/jotai/settings.ts';

// Choix du thème : sombre (celui de Sipeed), clair, cyberpunk, néon. Il s'applique
// tout de suite et reste enregistré dans le navigateur.
export const Theme = () => {
  const { t } = useTranslation();
  const [theme, setThemeAtom] = useAtom(themeAtom);

  const options = [
    { value: 'dark', label: t('settings.appearance.theme.dark') },
    { value: 'light', label: t('settings.appearance.theme.light') },
    { value: 'cyberpunk', label: t('settings.appearance.theme.cyberpunk') },
    { value: 'neon', label: t('settings.appearance.theme.neon') }
  ];

  function handleChange(value: string) {
    const name = value as ThemeName;
    if (name === theme) return;
    setThemeAtom(name);
    setTheme(name);
  }

  return (
    <div className="mt-5 flex w-full items-center justify-between gap-3">
      <div className="flex flex-col">
        <span>{t('settings.appearance.theme.title')}</span>
        <span className="text-xs text-neutral-500">{t('settings.appearance.theme.desc')}</span>
      </div>

      <Segmented value={theme} options={options} onChange={handleChange} />
    </div>
  );
};
