import { useTranslation } from 'react-i18next';

import { PageHeader, Section } from '@/components/rigel/page.tsx';

import { Language } from './language.tsx';
import { MenuIcons } from './menu-icons.tsx';
import { MenuMode } from './menu-mode.tsx';
import { MenuTour } from './menu-tour.tsx';
import { Theme } from './theme.tsx';
import { WebTitle } from './web-title.tsx';

export const Appearance = () => {
  const { t } = useTranslation();

  return (
    <>
      <PageHeader tab="appearance" />
      <Section title={t('settings.appearance.display')}>
        <Language />
        <Theme />
        <WebTitle />
      </Section>
      <Section title={t('settings.appearance.menuBar.title')}>
        <MenuMode />
        <MenuIcons />
        <MenuTour />
      </Section>
    </>
  );
};
