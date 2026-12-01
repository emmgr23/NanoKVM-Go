// Groupes du menu des Réglages (refonte du 01/12) : 11 onglets en une seule
// liste se lisaient mal, ils sont rangés en quatre groupes, comme les réglages
// de macOS. Dans les 21 langues de l'interface web.

export type SettingsGroupMessages = {
  general: string;
  connection: string;
  tools: string;
  system: string;
};

const en: SettingsGroupMessages = {
  general: 'General',
  connection: 'Connection',
  tools: 'Tools',
  system: 'System'
};

const locales: Record<string, SettingsGroupMessages> = {
  en,
  fr: { general: 'Général', connection: 'Connexion', tools: 'Outils', system: 'Système' },
  es: { general: 'General', connection: 'Conexión', tools: 'Herramientas', system: 'Sistema' },
  de: { general: 'Allgemein', connection: 'Verbindung', tools: 'Werkzeuge', system: 'System' },
  it: { general: 'Generale', connection: 'Connessione', tools: 'Strumenti', system: 'Sistema' },
  pt: { general: 'Geral', connection: 'Ligação', tools: 'Ferramentas', system: 'Sistema' },
  nl: { general: 'Algemeen', connection: 'Verbinding', tools: 'Hulpmiddelen', system: 'Systeem' },
  pl: { general: 'Ogólne', connection: 'Połączenie', tools: 'Narzędzia', system: 'System' },
  cz: { general: 'Obecné', connection: 'Připojení', tools: 'Nástroje', system: 'Systém' },
  da: { general: 'Generelt', connection: 'Forbindelse', tools: 'Værktøjer', system: 'System' },
  hu: { general: 'Általános', connection: 'Kapcsolat', tools: 'Eszközök', system: 'Rendszer' },
  id: { general: 'Umum', connection: 'Koneksi', tools: 'Alat', system: 'Sistem' },
  ko: { general: '일반', connection: '연결', tools: '도구', system: '시스템' },
  nb: { general: 'Generelt', connection: 'Tilkobling', tools: 'Verktøy', system: 'System' },
  th: { general: 'ทั่วไป', connection: 'การเชื่อมต่อ', tools: 'เครื่องมือ', system: 'ระบบ' },
  vi: { general: 'Chung', connection: 'Kết nối', tools: 'Công cụ', system: 'Hệ thống' },
  zh: { general: '通用', connection: '连接', tools: '工具', system: '系统' },
  zh_tw: { general: '一般', connection: '連線', tools: '工具', system: '系統' },
  ru: { general: 'Основные', connection: 'Подключение', tools: 'Инструменты', system: 'Система' },
  uk: { general: 'Загальні', connection: 'Підключення', tools: 'Інструменти', system: 'Система' },
  ja: { general: '一般', connection: '接続', tools: 'ツール', system: 'システム' }
};

export default function settingsGroupMessages(language: string): SettingsGroupMessages {
  return locales[language] ?? en;
}
