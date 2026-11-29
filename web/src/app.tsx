import { useEffect, useMemo } from 'react';
import { ConfigProvider } from 'antd';
import { useAtomValue } from 'jotai';
import { useTranslation } from 'react-i18next';
import { RouterProvider } from 'react-router-dom';

import { getAntdLocale } from '@/i18n/locale.ts';
import { antdThemeConfig, applyTheme, getTheme } from '@/lib/theme.ts';
import { themeAtom } from '@/jotai/settings.ts';
import { AuthSessionNotice } from '@/components/auth-session-notice.tsx';

import { router } from './router';

// Static message.xxx() / notification.xxx() calls render through a global holder
// that only sees the theme registered here.
applyTheme(getTheme());
ConfigProvider.config({ theme: antdThemeConfig(getTheme()) });

export const App = () => {
  const { i18n } = useTranslation();
  const locale = getAntdLocale(i18n.resolvedLanguage || i18n.language);
  const themeName = useAtomValue(themeAtom);
  const themeConfig = useMemo(() => antdThemeConfig(themeName), [themeName]);

  useEffect(() => {
    applyTheme(themeName);
    ConfigProvider.config({ theme: themeConfig });
  }, [themeName, themeConfig]);

  return (
    <ConfigProvider locale={locale} theme={themeConfig}>
      <AuthSessionNotice />
      <RouterProvider router={router} />
    </ConfigProvider>
  );
};
