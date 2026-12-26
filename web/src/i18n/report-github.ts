// Section « Signaler un problème » de la page Journal (26/12, demande
// d'Emm) : ouvre un ticket GitHub déjà rempli. Les 20 langues de
// l'interface web.

export type ReportGithubMessages = {
  title: string;
  intro: string;
  subject: string;
  details: string;
  attach: string;
  preview: string;
  open: string;
  account: string;
  private: string;
  need: string;
};

const en: ReportGithubMessages = {
  title: 'Report a problem',
  intro:
    'Describe what happened. GitHub opens with your report filled in: check it, then press Create. Issues on GitHub are public.',
  subject: 'Short title',
  details: 'What happened, what you expected, and how to see it again',
  attach: "Add today's warnings and errors (IP and MAC addresses removed)",
  preview: 'What will be sent',
  open: 'Open on GitHub',
  account: 'You need a GitHub account.',
  private: 'Private report instead (iCloud)',
  need: 'Write a title and a description first.'
};

const locales: Record<string, ReportGithubMessages> = {
  en,
  fr: {
    title: 'Signaler un problème',
    intro:
      'Décrivez ce qui s’est passé. GitHub s’ouvre avec votre signalement déjà rempli : relisez-le, puis appuyez sur Create. Les tickets GitHub sont publics.',
    subject: 'Titre court',
    details: 'Ce qui s’est passé, ce que vous attendiez, et comment le revoir',
    attach: 'Ajouter les avertissements et erreurs du jour (adresses IP et MAC retirées)',
    preview: 'Ce qui sera envoyé',
    open: 'Ouvrir sur GitHub',
    account: 'Il faut un compte GitHub.',
    private: 'Signalement privé plutôt (iCloud)',
    need: 'Écrivez d’abord un titre et une description.'
  },
  es: {
    title: 'Informar de un problema',
    intro:
      'Describe lo que pasó. GitHub se abre con el informe ya escrito: revísalo y pulsa Create. Las incidencias de GitHub son públicas.',
    subject: 'Título corto',
    details: 'Qué pasó, qué esperabas y cómo volver a verlo',
    attach: 'Añadir los avisos y errores de hoy (sin direcciones IP ni MAC)',
    preview: 'Lo que se enviará',
    open: 'Abrir en GitHub',
    account: 'Necesitas una cuenta de GitHub.',
    private: 'Mejor un informe privado (iCloud)',
    need: 'Escribe primero un título y una descripción.'
  },
  de: {
    title: 'Problem melden',
    intro:
      'Beschreibe, was passiert ist. GitHub öffnet sich mit deinem ausgefüllten Bericht: prüfe ihn und tippe auf Create. Issues auf GitHub sind öffentlich.',
    subject: 'Kurzer Titel',
    details: 'Was passiert ist, was du erwartet hast und wie man es wieder sieht',
    attach: 'Warnungen und Fehler von heute anhängen (ohne IP- und MAC-Adressen)',
    preview: 'Was gesendet wird',
    open: 'Auf GitHub öffnen',
    account: 'Du brauchst ein GitHub-Konto.',
    private: 'Stattdessen privat melden (iCloud)',
    need: 'Schreibe zuerst einen Titel und eine Beschreibung.'
  },
  it: {
    title: 'Segnala un problema',
    intro:
      'Descrivi cosa è successo. GitHub si apre con la segnalazione già compilata: controllala e premi Create. Le issue su GitHub sono pubbliche.',
    subject: 'Titolo breve',
    details: 'Cosa è successo, cosa ti aspettavi e come rivederlo',
    attach: 'Aggiungi avvisi ed errori di oggi (senza indirizzi IP e MAC)',
    preview: 'Cosa verrà inviato',
    open: 'Apri su GitHub',
    account: 'Serve un account GitHub.',
    private: 'Segnalazione privata invece (iCloud)',
    need: 'Scrivi prima un titolo e una descrizione.'
  },
  pt: {
    title: 'Comunicar um problema',
    intro:
      'Descreva o que aconteceu. O GitHub abre com o relatório já preenchido: reveja-o e carregue em Create. Os issues do GitHub são públicos.',
    subject: 'Título curto',
    details: 'O que aconteceu, o que esperava e como voltar a ver',
    attach: 'Juntar os avisos e erros de hoje (sem endereços IP e MAC)',
    preview: 'O que será enviado',
    open: 'Abrir no GitHub',
    account: 'Precisa de uma conta GitHub.',
    private: 'Antes um relatório privado (iCloud)',
    need: 'Escreva primeiro um título e uma descrição.'
  },
  nl: {
    title: 'Probleem melden',
    intro:
      'Beschrijf wat er gebeurde. GitHub opent met je melding al ingevuld: controleer hem en druk op Create. Issues op GitHub zijn openbaar.',
    subject: 'Korte titel',
    details: 'Wat er gebeurde, wat je verwachtte en hoe je het opnieuw ziet',
    attach: 'Waarschuwingen en fouten van vandaag toevoegen (zonder IP- en MAC-adressen)',
    preview: 'Wat er wordt verstuurd',
    open: 'Openen op GitHub',
    account: 'Je hebt een GitHub-account nodig.',
    private: 'Liever een privémelding (iCloud)',
    need: 'Schrijf eerst een titel en een beschrijving.'
  },
  pl: {
    title: 'Zgłoś problem',
    intro:
      'Opisz, co się stało. GitHub otworzy się z wypełnionym zgłoszeniem: sprawdź je i naciśnij Create. Zgłoszenia na GitHubie są publiczne.',
    subject: 'Krótki tytuł',
    details: 'Co się stało, czego się spodziewałeś i jak to powtórzyć',
    attach: 'Dodaj dzisiejsze ostrzeżenia i błędy (bez adresów IP i MAC)',
    preview: 'Co zostanie wysłane',
    open: 'Otwórz na GitHubie',
    account: 'Potrzebne jest konto GitHub.',
    private: 'Zamiast tego zgłoszenie prywatne (iCloud)',
    need: 'Najpierw wpisz tytuł i opis.'
  },
  cz: {
    title: 'Nahlásit problém',
    intro:
      'Popište, co se stalo. GitHub se otevře s vyplněným hlášením: zkontrolujte ho a stiskněte Create. Issues na GitHubu jsou veřejné.',
    subject: 'Krátký název',
    details: 'Co se stalo, co jste čekali a jak to znovu uvidět',
    attach: 'Přidat dnešní varování a chyby (bez adres IP a MAC)',
    preview: 'Co bude odesláno',
    open: 'Otevřít na GitHubu',
    account: 'Potřebujete účet GitHub.',
    private: 'Raději soukromé hlášení (iCloud)',
    need: 'Nejdřív napište název a popis.'
  },
  da: {
    title: 'Rapportér et problem',
    intro:
      'Beskriv, hvad der skete. GitHub åbner med din rapport udfyldt: tjek den, og tryk på Create. Issues på GitHub er offentlige.',
    subject: 'Kort titel',
    details: 'Hvad der skete, hvad du forventede, og hvordan man ser det igen',
    attach: 'Tilføj dagens advarsler og fejl (uden IP- og MAC-adresser)',
    preview: 'Det, der sendes',
    open: 'Åbn på GitHub',
    account: 'Du skal have en GitHub-konto.',
    private: 'Hellere en privat rapport (iCloud)',
    need: 'Skriv først en titel og en beskrivelse.'
  },
  hu: {
    title: 'Probléma jelentése',
    intro:
      'Írd le, mi történt. A GitHub kitöltött jelentéssel nyílik meg: ellenőrizd, majd nyomd meg a Create gombot. A GitHub issue-k nyilvánosak.',
    subject: 'Rövid cím',
    details: 'Mi történt, mit vártál, és hogyan lehet újra előidézni',
    attach: 'A mai figyelmeztetések és hibák hozzáadása (IP- és MAC-címek nélkül)',
    preview: 'Amit elküldünk',
    open: 'Megnyitás a GitHubon',
    account: 'GitHub-fiók szükséges.',
    private: 'Inkább privát jelentés (iCloud)',
    need: 'Előbb írj címet és leírást.'
  },
  id: {
    title: 'Laporkan masalah',
    intro:
      'Jelaskan apa yang terjadi. GitHub terbuka dengan laporan yang sudah terisi: periksa, lalu tekan Create. Issue di GitHub bersifat publik.',
    subject: 'Judul singkat',
    details: 'Apa yang terjadi, apa yang diharapkan, dan cara melihatnya lagi',
    attach: 'Tambahkan peringatan dan galat hari ini (tanpa alamat IP dan MAC)',
    preview: 'Yang akan dikirim',
    open: 'Buka di GitHub',
    account: 'Perlu akun GitHub.',
    private: 'Laporan pribadi saja (iCloud)',
    need: 'Tulis judul dan deskripsi terlebih dahulu.'
  },
  ko: {
    title: '문제 신고',
    intro:
      '무슨 일이 있었는지 적어 주세요. 신고 내용이 채워진 채로 GitHub가 열립니다. 확인한 뒤 Create를 누르세요. GitHub 이슈는 공개됩니다.',
    subject: '짧은 제목',
    details: '무슨 일이 있었는지, 기대한 결과, 다시 재현하는 방법',
    attach: '오늘의 경고와 오류 추가 (IP 및 MAC 주소 제거)',
    preview: '보낼 내용',
    open: 'GitHub에서 열기',
    account: 'GitHub 계정이 필요합니다.',
    private: '대신 비공개 신고 (iCloud)',
    need: '먼저 제목과 설명을 입력하세요.'
  },
  nb: {
    title: 'Rapporter et problem',
    intro:
      'Beskriv hva som skjedde. GitHub åpnes med rapporten ferdig utfylt: sjekk den, og trykk på Create. Issues på GitHub er offentlige.',
    subject: 'Kort tittel',
    details: 'Hva som skjedde, hva du ventet, og hvordan du ser det igjen',
    attach: 'Legg til dagens advarsler og feil (uten IP- og MAC-adresser)',
    preview: 'Det som sendes',
    open: 'Åpne på GitHub',
    account: 'Du trenger en GitHub-konto.',
    private: 'Heller en privat rapport (iCloud)',
    need: 'Skriv først en tittel og en beskrivelse.'
  },
  th: {
    title: 'รายงานปัญหา',
    intro:
      'อธิบายสิ่งที่เกิดขึ้น GitHub จะเปิดพร้อมรายงานที่กรอกไว้แล้ว ตรวจสอบแล้วกด Create Issue บน GitHub เป็นแบบสาธารณะ',
    subject: 'ชื่อเรื่องสั้น ๆ',
    details: 'เกิดอะไรขึ้น คุณคาดหวังอะไร และทำซ้ำได้อย่างไร',
    attach: 'แนบคำเตือนและข้อผิดพลาดของวันนี้ (ลบที่อยู่ IP และ MAC แล้ว)',
    preview: 'สิ่งที่จะส่ง',
    open: 'เปิดบน GitHub',
    account: 'ต้องมีบัญชี GitHub',
    private: 'รายงานแบบส่วนตัวแทน (iCloud)',
    need: 'เขียนชื่อเรื่องและคำอธิบายก่อน'
  },
  vi: {
    title: 'Báo cáo sự cố',
    intro:
      'Mô tả điều đã xảy ra. GitHub sẽ mở với báo cáo đã điền sẵn: kiểm tra rồi nhấn Create. Issue trên GitHub là công khai.',
    subject: 'Tiêu đề ngắn',
    details: 'Điều gì đã xảy ra, bạn mong đợi gì và cách tái hiện',
    attach: 'Thêm cảnh báo và lỗi hôm nay (đã bỏ địa chỉ IP và MAC)',
    preview: 'Nội dung sẽ gửi',
    open: 'Mở trên GitHub',
    account: 'Cần có tài khoản GitHub.',
    private: 'Báo cáo riêng tư thay vào đó (iCloud)',
    need: 'Hãy viết tiêu đề và mô tả trước.'
  },
  zh: {
    title: '报告问题',
    intro:
      '描述发生了什么。GitHub 会打开并填好你的报告：检查后点击 Create。GitHub 上的 issue 是公开的。',
    subject: '简短标题',
    details: '发生了什么、你期望的结果，以及如何复现',
    attach: '附上今天的警告和错误（已去除 IP 和 MAC 地址）',
    preview: '将要发送的内容',
    open: '在 GitHub 上打开',
    account: '需要 GitHub 账号。',
    private: '改为私密报告（iCloud）',
    need: '请先填写标题和描述。'
  },
  ru: {
    title: 'Сообщить о проблеме',
    intro:
      'Опишите, что произошло. GitHub откроется с уже заполненным отчётом: проверьте его и нажмите Create. Issues на GitHub публичны.',
    subject: 'Короткий заголовок',
    details: 'Что произошло, чего вы ожидали и как это повторить',
    attach: 'Добавить сегодняшние предупреждения и ошибки (без IP- и MAC-адресов)',
    preview: 'Что будет отправлено',
    open: 'Открыть на GitHub',
    account: 'Нужна учётная запись GitHub.',
    private: 'Лучше частный отчёт (iCloud)',
    need: 'Сначала напишите заголовок и описание.'
  },
  uk: {
    title: 'Повідомити про проблему',
    intro:
      'Опишіть, що сталося. GitHub відкриється з уже заповненим звітом: перевірте його й натисніть Create. Issues на GitHub публічні.',
    subject: 'Короткий заголовок',
    details: 'Що сталося, чого ви очікували і як це повторити',
    attach: 'Додати сьогоднішні попередження й помилки (без IP- і MAC-адрес)',
    preview: 'Що буде надіслано',
    open: 'Відкрити на GitHub',
    account: 'Потрібен обліковий запис GitHub.',
    private: 'Краще приватний звіт (iCloud)',
    need: 'Спершу напишіть заголовок і опис.'
  },
  ja: {
    title: '問題を報告',
    intro:
      '起きたことを書いてください。報告を記入した状態で GitHub が開きます。確認して Create を押してください。GitHub の issue は公開されます。',
    subject: '短いタイトル',
    details: '起きたこと、期待した結果、再現する手順',
    attach: '今日の警告とエラーを添付（IP アドレスと MAC アドレスは削除）',
    preview: '送信される内容',
    open: 'GitHub で開く',
    account: 'GitHub アカウントが必要です。',
    private: '代わりに非公開で報告（iCloud）',
    need: '先にタイトルと説明を書いてください。'
  }
};

export default function reportGithubMessages(language: string): ReportGithubMessages {
  return locales[language] ?? en;
}
