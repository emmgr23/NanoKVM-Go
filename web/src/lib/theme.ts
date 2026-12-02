import { theme as antdTheme, type ThemeConfig } from 'antd';

// Thèmes de l'interface web : sombre (celui de Sipeed), clair, cyberpunk et
// néon (jaune et cyan, demandé par Emm le 30/11).
// Les couleurs neutral, white et black de Tailwind lisent des variables CSS
// (tailwind.config.js) que chaque thème redéfinit (assets/styles/themes.css) :
// tous les écrans existants suivent sans être réécrits.

export type ThemeName = 'dark' | 'light' | 'cyberpunk' | 'neon';
export const themeNames: ThemeName[] = ['dark', 'light', 'cyberpunk', 'neon'];

const THEME_KEY = 'nano-kvm-theme';

export function getTheme(): ThemeName {
  try {
    const v = localStorage.getItem(THEME_KEY);
    if (v === 'light' || v === 'cyberpunk' || v === 'dark' || v === 'neon') return v;
  } catch {
    // stockage indisponible : thème par défaut
  }
  // Cyberpunk par défaut (titre jaune), demande d'Emm le 02/12, pour toute
  // l'interface comme pour l'écran de démarrage (public/splash.js).
  return 'cyberpunk';
}

export function setTheme(name: ThemeName) {
  try {
    localStorage.setItem(THEME_KEY, name);
  } catch {
    // le thème s'applique quand même pour cette session
  }
}

// data-theme pilote les variables ; la classe dark garde les variantes dark:
// de Tailwind actives pour les deux thèmes sombres.
export function applyTheme(name: ThemeName) {
  const root = document.documentElement;
  root.dataset.theme = name;
  root.classList.toggle('dark', name !== 'light');
  root.style.colorScheme = name === 'light' ? 'light' : 'dark';
}

const shared: ThemeConfig['components'] = {
  Collapse: {
    headerPadding: 0,
    contentPadding: 0
  },
  // Feedback at 1100 sits above standalone Ant Design Modals (CSS default
  // 1000) and the menu rail (LAYER_MENU_RAIL = 1000). See lib/layers.ts.
  Message: {
    zIndexPopup: 1100
  },
  // Notification defaults to 2050 in Ant Design; pin it to the same altitude
  // as Message so alerts no longer float above every nested modal.
  Notification: {
    zIndexPopup: 1100
  }
};

// Cyberpunk : néon cyan sur bleu nuit, magenta pour les erreurs, angles vifs
// (2 px) et police à chasse fixe.
const CYBER_FONT = "'JetBrains Mono', 'SFMono-Regular', ui-monospace, Menlo, Consolas, monospace";

export function antdThemeConfig(name: ThemeName): ThemeConfig {
  if (name === 'light') {
    return { algorithm: antdTheme.defaultAlgorithm, components: shared };
  }
  if (name === 'cyberpunk') {
    return {
      algorithm: antdTheme.darkAlgorithm,
      token: {
        colorPrimary: '#00f0ff',
        colorInfo: '#00f0ff',
        colorSuccess: '#39ff9f',
        colorWarning: '#f5ff3d',
        colorError: '#ff2a6d',
        colorBgBase: '#05060f',
        colorBgContainer: '#0b0d1f',
        colorBgElevated: '#0b0d1f',
        colorBorder: '#1f2552',
        colorTextBase: '#e8fdff',
        borderRadius: 2,
        fontFamily: CYBER_FONT
      },
      components: shared
    };
  }
  if (name === 'neon') {
    // Néon : jaune vif sur fond presque noir teinté de bleu, cyan pour les
    // informations. Texte foncé sur les boutons jaunes : le blanc sur ce jaune
    // tombe à un contraste de 1,2:1, le quasi-noir monte à 16:1.
    return {
      algorithm: antdTheme.darkAlgorithm,
      token: {
        colorPrimary: '#f2e600',
        colorInfo: '#00e5f0',
        colorLink: '#00e5f0',
        colorSuccess: '#3dffa8',
        colorWarning: '#ffb000',
        colorError: '#ff3b5c',
        colorBgBase: '#04080b',
        colorBgContainer: '#0a1218',
        colorBgElevated: '#0a1218',
        colorBorder: '#1c3440',
        colorTextBase: '#f4f9e8',
        colorTextLightSolid: '#06090b',
        borderRadius: 2,
        fontFamily: CYBER_FONT
      },
      components: shared
    };
  }
  return { algorithm: antdTheme.darkAlgorithm, components: shared };
}
