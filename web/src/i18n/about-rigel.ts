// Textes de la page À propos refaite (01/12) : liens de Rigel (dépôt GitHub,
// guide, FAQ, signaler un problème) à la place de ceux de Sipeed, dans les
// 21 langues de l'interface web. « GitHub » et « KVM Remote » ne se
// traduisent pas.

export type AboutRigelMessages = {
  version: string;
  links: string;
  guide: string;
  faq: string;
  issue: string;
  computer: string;
};

const en: AboutRigelMessages = {
  version: 'Version',
  links: 'Links',
  guide: 'Guide',
  faq: 'FAQ',
  issue: 'Report a problem',
  computer: 'Computer'
};

const locales: Record<string, AboutRigelMessages> = {
  en,
  fr: {
    version: 'Version',
    links: 'Liens',
    guide: 'Guide',
    faq: 'FAQ',
    issue: 'Signaler un problème',
    computer: 'Ordinateur'
  },
  es: {
    version: 'Versión',
    links: 'Enlaces',
    guide: 'Guía',
    faq: 'FAQ',
    issue: 'Informar de un problema',
    computer: 'Ordenador'
  },
  de: {
    version: 'Version',
    links: 'Links',
    guide: 'Anleitung',
    faq: 'FAQ',
    issue: 'Problem melden',
    computer: 'Computer'
  },
  it: {
    version: 'Versione',
    links: 'Link',
    guide: 'Guida',
    faq: 'FAQ',
    issue: 'Segnala un problema',
    computer: 'Computer'
  },
  pt: {
    version: 'Versão',
    links: 'Ligações',
    guide: 'Guia',
    faq: 'FAQ',
    issue: 'Comunicar um problema',
    computer: 'Computador'
  },
  nl: {
    version: 'Versie',
    links: 'Links',
    guide: 'Handleiding',
    faq: 'FAQ',
    issue: 'Probleem melden',
    computer: 'Computer'
  },
  pl: {
    version: 'Wersja',
    links: 'Linki',
    guide: 'Przewodnik',
    faq: 'FAQ',
    issue: 'Zgłoś problem',
    computer: 'Komputer'
  },
  cz: {
    version: 'Verze',
    links: 'Odkazy',
    guide: 'Návod',
    faq: 'FAQ',
    issue: 'Nahlásit problém',
    computer: 'Počítač'
  },
  da: {
    version: 'Version',
    links: 'Links',
    guide: 'Vejledning',
    faq: 'FAQ',
    issue: 'Rapportér et problem',
    computer: 'Computer'
  },
  hu: {
    version: 'Verzió',
    links: 'Hivatkozások',
    guide: 'Útmutató',
    faq: 'GYIK',
    issue: 'Hiba bejelentése',
    computer: 'Számítógép'
  },
  id: {
    version: 'Versi',
    links: 'Tautan',
    guide: 'Panduan',
    faq: 'FAQ',
    issue: 'Laporkan masalah',
    computer: 'Komputer'
  },
  ko: {
    version: '버전',
    links: '링크',
    guide: '가이드',
    faq: 'FAQ',
    issue: '문제 신고',
    computer: '컴퓨터'
  },
  nb: {
    version: 'Versjon',
    links: 'Lenker',
    guide: 'Veiledning',
    faq: 'FAQ',
    issue: 'Rapporter et problem',
    computer: 'Datamaskin'
  },
  th: {
    version: 'เวอร์ชัน',
    links: 'ลิงก์',
    guide: 'คู่มือ',
    faq: 'คำถามที่พบบ่อย',
    issue: 'รายงานปัญหา',
    computer: 'คอมพิวเตอร์'
  },
  vi: {
    version: 'Phiên bản',
    links: 'Liên kết',
    guide: 'Hướng dẫn',
    faq: 'Hỏi đáp',
    issue: 'Báo lỗi',
    computer: 'Máy tính'
  },
  zh: {
    version: '版本',
    links: '链接',
    guide: '指南',
    faq: '常见问题',
    issue: '报告问题',
    computer: '电脑'
  },
  zh_tw: {
    version: '版本',
    links: '連結',
    guide: '指南',
    faq: '常見問題',
    issue: '回報問題',
    computer: '電腦'
  },
  ru: {
    version: 'Версия',
    links: 'Ссылки',
    guide: 'Руководство',
    faq: 'Вопросы',
    issue: 'Сообщить о проблеме',
    computer: 'Компьютер'
  },
  uk: {
    version: 'Версія',
    links: 'Посилання',
    guide: 'Посібник',
    faq: 'Питання',
    issue: 'Повідомити про проблему',
    computer: "Комп'ютер"
  },
  ja: {
    version: 'バージョン',
    links: 'リンク',
    guide: 'ガイド',
    faq: 'よくある質問',
    issue: '問題を報告',
    computer: 'コンピューター'
  }
};

export default function aboutRigelMessages(language: string): AboutRigelMessages {
  return locales[language] ?? en;
}
