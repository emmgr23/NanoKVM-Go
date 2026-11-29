// Textes du choix de thème (Réglages, Apparence), dans les 20 langues de
// l'interface web.

export type ThemeMessages = {
  title: string;
  desc: string;
  dark: string;
  light: string;
  cyberpunk: string;
};

const locales: Record<string, ThemeMessages> = {
  en: {
    title: 'Theme',
    desc: 'Colors of the web interface',
    dark: 'Dark',
    light: 'Light',
    cyberpunk: 'Cyberpunk'
  },
  fr: {
    title: 'Thème',
    desc: "Couleurs de l'interface web",
    dark: 'Sombre',
    light: 'Clair',
    cyberpunk: 'Cyberpunk'
  },
  es: {
    title: 'Tema',
    desc: 'Colores de la interfaz web',
    dark: 'Oscuro',
    light: 'Claro',
    cyberpunk: 'Cyberpunk'
  },
  zh: { title: '主题', desc: '网页界面的配色', dark: '深色', light: '浅色', cyberpunk: '赛博朋克' },
  zh_tw: {
    title: '主題',
    desc: '網頁介面的配色',
    dark: '深色',
    light: '淺色',
    cyberpunk: '賽博龐克'
  },
  pt: {
    title: 'Tema',
    desc: 'Cores da interface web',
    dark: 'Escuro',
    light: 'Claro',
    cyberpunk: 'Cyberpunk'
  },
  de: {
    title: 'Design',
    desc: 'Farben der Weboberfläche',
    dark: 'Dunkel',
    light: 'Hell',
    cyberpunk: 'Cyberpunk'
  },
  ru: {
    title: 'Тема',
    desc: 'Цвета веб-интерфейса',
    dark: 'Тёмная',
    light: 'Светлая',
    cyberpunk: 'Киберпанк'
  },
  uk: {
    title: 'Тема',
    desc: 'Кольори вебінтерфейсу',
    dark: 'Темна',
    light: 'Світла',
    cyberpunk: 'Кіберпанк'
  },
  ja: {
    title: 'テーマ',
    desc: 'Web 画面の配色',
    dark: 'ダーク',
    light: 'ライト',
    cyberpunk: 'サイバーパンク'
  },
  cz: {
    title: 'Motiv',
    desc: 'Barvy webového rozhraní',
    dark: 'Tmavý',
    light: 'Světlý',
    cyberpunk: 'Kyberpunk'
  },
  da: {
    title: 'Tema',
    desc: 'Farver i webgrænsefladen',
    dark: 'Mørk',
    light: 'Lys',
    cyberpunk: 'Cyberpunk-stil'
  },
  hu: {
    title: 'Téma',
    desc: 'A webes felület színei',
    dark: 'Sötét',
    light: 'Világos',
    cyberpunk: 'Kiberpunk'
  },
  id: {
    title: 'Tema',
    desc: 'Warna antarmuka web',
    dark: 'Gelap',
    light: 'Terang',
    cyberpunk: 'Siberpunk'
  },
  it: {
    title: 'Tema',
    desc: "Colori dell'interfaccia web",
    dark: 'Scuro',
    light: 'Chiaro',
    cyberpunk: 'Cyberpunk'
  },
  ko: {
    title: '테마',
    desc: '웹 인터페이스 색상',
    dark: '다크',
    light: '라이트',
    cyberpunk: '사이버펑크'
  },
  nb: {
    title: 'Tema',
    desc: 'Farger i nettgrensesnittet',
    dark: 'Mørkt',
    light: 'Lyst',
    cyberpunk: 'Cyberpunk-stil'
  },
  nl: {
    title: 'Thema',
    desc: 'Kleuren van de webinterface',
    dark: 'Donker',
    light: 'Licht',
    cyberpunk: 'Cyberpunkstijl'
  },
  pl: {
    title: 'Motyw',
    desc: 'Kolory interfejsu WWW',
    dark: 'Ciemny',
    light: 'Jasny',
    cyberpunk: 'Cyberpunkowy'
  },
  th: {
    title: 'ธีม',
    desc: 'สีของหน้าเว็บ',
    dark: 'มืด',
    light: 'สว่าง',
    cyberpunk: 'ไซเบอร์พังก์'
  },
  vi: {
    title: 'Giao diện',
    desc: 'Màu sắc của giao diện web',
    dark: 'Tối',
    light: 'Sáng',
    cyberpunk: 'Phong cách cyberpunk'
  }
};

export default function themeMessages(language: string): ThemeMessages {
  return locales[language] ?? locales.en;
}
