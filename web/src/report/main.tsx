import React from 'react';
import ReactDOM from 'react-dom/client';

import { isMockedDevelopment } from '@/lib/runtime-mode.ts';

import reportMessages from './messages.ts';
import { ReportPage } from './page.tsx';

import '@/assets/styles/index.css';

// Entrée de la page Signaler (/report.html), séparée de l'interface : c'est
// la seule page à laquelle le serveur permet le script d'iCloud
// (middleware/tls.go) ; l'interface garde sa politique stricte.

// Langue choisie dans l'interface (même clé que lib/localstorage.ts), lue
// directement : le module de langues de l'interface tire les traductions
// d'Ant Design (1,1 Mo) dont cette page n'a pas besoin.
function langue(): string {
  let l: string | null = null;
  try {
    l = localStorage.getItem('nano-kvm-language');
  } catch {
    // stockage indisponible : langue du navigateur
  }
  const brut = (l || navigator.language || 'en').toLowerCase();
  if (brut === 'zh_tw' || brut.startsWith('zh-tw') || brut.startsWith('zh-hant')) return 'zh_tw';
  if (brut.startsWith('cs') || brut === 'cz') return 'cz';
  if (brut.startsWith('no') || brut.startsWith('nb')) return 'nb';
  return brut.split(/[-_]/)[0];
}

// Thème de l'interface (même clé et même application que lib/theme.ts, qui
// importe Ant Design pour ses réglages : inutile ici).
type Theme = 'dark' | 'light' | 'cyberpunk' | 'neon';
function themeChoisi(): Theme {
  try {
    const v = localStorage.getItem('nano-kvm-theme');
    if (v === 'light' || v === 'cyberpunk' || v === 'dark' || v === 'neon') return v;
  } catch {
    // stockage indisponible : cyberpunk, le thème par défaut
  }
  return 'cyberpunk';
}
function appliquer(theme: Theme) {
  const root = document.documentElement;
  root.dataset.theme = theme;
  root.classList.toggle('dark', theme !== 'light');
  root.style.colorScheme = theme === 'light' ? 'light' : 'dark';
}

// Codes de langue de l'interface vers des étiquettes BCP 47 pour Intl.
function intlLocale(language: string) {
  const map: Record<string, string> = { cz: 'cs', zh_tw: 'zh-TW', zh: 'zh-CN' };
  return map[language] ?? language.replace('_', '-');
}

async function demarrer() {
  const demo =
    import.meta.env.DEV && isMockedDevelopment(import.meta.env.MODE, import.meta.env.DEV);
  if (demo) {
    const { startMockedFrontend } = await import('@/mocks/browser.ts');
    await startMockedFrontend();
  }
  const theme = themeChoisi();
  appliquer(theme);
  const language = langue();
  document.documentElement.lang = intlLocale(language);
  document.title = `${reportMessages(language).title} · KVM Rigel`;
  ReactDOM.createRoot(document.getElementById('root')!).render(
    <React.StrictMode>
      <ReportPage
        m={reportMessages(language)}
        locale={intlLocale(language)}
        theme={theme === 'light' ? 'black' : 'white'}
        demo={demo}
      />
    </React.StrictMode>
  );
}

void demarrer();
