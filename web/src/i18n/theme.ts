// Textes du choix de thème (Réglages, Apparence), dans les 20 langues de
// l'interface web.

export type ThemeMessages = {
  title: string;
  desc: string;
  dark: string;
  light: string;
  cyberpunk: string;
  neon: string;
};

const locales: Record<string, ThemeMessages> = {
  en: {
    title: 'Theme',
    desc: 'Colors of the web interface',
    dark: 'Dark',
    light: 'Light',
    cyberpunk: 'Cyberpunk',
    neon: 'Neon'
  },
  fr: {
    title: 'Thème',
    desc: "Couleurs de l'interface web",
    dark: 'Sombre',
    light: 'Clair',
    cyberpunk: 'Cyberpunk',
    neon: 'Néon'
  },
  es: {
    title: 'Tema',
    desc: 'Colores de la interfaz web',
    dark: 'Oscuro',
    light: 'Claro',
    cyberpunk: 'Cyberpunk',
    neon: 'Neón'
  },
  zh: {
    title: '主题',
    desc: '网页界面的配色',
    dark: '深色',
    light: '浅色',
    cyberpunk: '赛博朋克',
    neon: '霓虹'
  },
  zh_tw: {
    title: '主題',
    desc: '網頁介面的配色',
    dark: '深色',
    light: '淺色',
    cyberpunk: '賽博龐克',
    neon: '霓虹'
  },
  pt: {
    title: 'Tema',
    desc: 'Cores da interface web',
    dark: 'Escuro',
    light: 'Claro',
    cyberpunk: 'Cyberpunk',
    neon: 'Néon'
  },
  de: {
    title: 'Design',
    desc: 'Farben der Weboberfläche',
    dark: 'Dunkel',
    light: 'Hell',
    cyberpunk: 'Cyberpunk',
    neon: 'Neonfarben'
  },
  ru: {
    title: 'Тема',
    desc: 'Цвета веб-интерфейса',
    dark: 'Тёмная',
    light: 'Светлая',
    cyberpunk: 'Киберпанк',
    neon: 'Неон'
  },
  uk: {
    title: 'Тема',
    desc: 'Кольори вебінтерфейсу',
    dark: 'Темна',
    light: 'Світла',
    cyberpunk: 'Кіберпанк',
    neon: 'Неон'
  },
  ja: {
    title: 'テーマ',
    desc: 'Web 画面の配色',
    dark: 'ダーク',
    light: 'ライト',
    cyberpunk: 'サイバーパンク',
    neon: 'ネオン'
  },
  cz: {
    title: 'Motiv',
    desc: 'Barvy webového rozhraní',
    dark: 'Tmavý',
    light: 'Světlý',
    cyberpunk: 'Kyberpunk',
    neon: 'Neonový'
  },
  da: {
    title: 'Tema',
    desc: 'Farver i webgrænsefladen',
    dark: 'Mørk',
    light: 'Lys',
    cyberpunk: 'Cyberpunk-stil',
    neon: 'Neonfarvet'
  },
  hu: {
    title: 'Téma',
    desc: 'A webes felület színei',
    dark: 'Sötét',
    light: 'Világos',
    cyberpunk: 'Kiberpunk',
    neon: 'Neonfény'
  },
  id: {
    title: 'Tema',
    desc: 'Warna antarmuka web',
    dark: 'Gelap',
    light: 'Terang',
    cyberpunk: 'Siberpunk',
    neon: 'Lampu neon'
  },
  it: {
    title: 'Tema',
    desc: "Colori dell'interfaccia web",
    dark: 'Scuro',
    light: 'Chiaro',
    cyberpunk: 'Cyberpunk',
    neon: 'Al neon'
  },
  ko: {
    title: '테마',
    desc: '웹 인터페이스 색상',
    dark: '다크',
    light: '라이트',
    cyberpunk: '사이버펑크',
    neon: '네온'
  },
  nb: {
    title: 'Tema',
    desc: 'Farger i nettgrensesnittet',
    dark: 'Mørkt',
    light: 'Lyst',
    cyberpunk: 'Cyberpunk-stil',
    neon: 'Neonfarget'
  },
  nl: {
    title: 'Thema',
    desc: 'Kleuren van de webinterface',
    dark: 'Donker',
    light: 'Licht',
    cyberpunk: 'Cyberpunkstijl',
    neon: 'Neonkleuren'
  },
  pl: {
    title: 'Motyw',
    desc: 'Kolory interfejsu WWW',
    dark: 'Ciemny',
    light: 'Jasny',
    cyberpunk: 'Cyberpunkowy',
    neon: 'Neonowy'
  },
  th: {
    title: 'ธีม',
    desc: 'สีของหน้าเว็บ',
    dark: 'มืด',
    light: 'สว่าง',
    cyberpunk: 'ไซเบอร์พังก์',
    neon: 'นีออน'
  },
  vi: {
    title: 'Giao diện',
    desc: 'Màu sắc của giao diện web',
    dark: 'Tối',
    light: 'Sáng',
    cyberpunk: 'Phong cách cyberpunk',
    neon: 'Đèn neon'
  }
};

export default function themeMessages(language: string): ThemeMessages {
  return locales[language] ?? locales.en;
}
