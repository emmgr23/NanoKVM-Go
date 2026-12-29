// Les autres apps d'emmgr dans À propos (29/12, demande d'Emm) : une ligne
// courte par app, dans les 21 langues de l'interface web. Les noms d'apps,
// « App Store », « GitHub », « Chrome Web Store » et « Discord » ne se
// traduisent pas. Phrases tirées de la page « Du même développeur » de
// Remote Desktop (KVMGo/Platform/OtherApps.swift, 29/12), raccourcies pour
// tenir sur une ligne.

export type EmmgrAppsMessages = {
  title: string;
  remote: string;
  nabukey: string;
  silim: string;
  plasma: string;
  calib: string;
  synapsdex: string;
  gramatix: string;
  eko: string;
  vigyl: string;
};

const en: EmmgrAppsMessages = {
  title: 'Other apps by emmgr',
  remote: 'Control a Mac or PC through a KVM, VNC or the Mac app',
  nabukey: 'Keyboard with dictation, correction and translation',
  silim: 'RSS reader and browser that blocks ads and trackers',
  plasma: 'Animated 3D plasma ball as a wallpaper',
  calib: 'Full-screen test patterns for a projector, TV or monitor',
  synapsdex: 'A panel in X to prepare replies and posts',
  gramatix: 'Corrects, explains and translates selected text',
  eko: 'Captures, processes and routes the sound of any app',
  vigyl: 'Shows what starts, runs and talks to the internet on a Mac'
};

const locales: Record<string, EmmgrAppsMessages> = {
  en,
  fr: {
    title: 'Les autres apps d’emmgr',
    remote: 'Contrôler un Mac ou un PC par un KVM, VNC ou l’app Mac',
    nabukey: 'Clavier avec dictée, correction et traduction',
    silim: 'Lecteur RSS et navigateur qui bloque publicités et traqueurs',
    plasma: 'Une boule de plasma 3D animée en fond d’écran',
    calib: 'Des mires plein écran pour régler projecteur, télé ou moniteur',
    synapsdex: 'Un panneau dans X pour préparer réponses et posts',
    gramatix: 'Corrige, explique et traduit le texte sélectionné',
    eko: 'Capte, traite et dirige le son de n’importe quelle app',
    vigyl: 'Montre ce qui démarre, tourne et parle à internet sur un Mac'
  },
  es: {
    title: 'Otras apps de emmgr',
    remote: 'Controla un Mac o PC con un KVM, VNC o la app de Mac',
    nabukey: 'Teclado con dictado, corrección y traducción',
    silim: 'Lector RSS y navegador que bloquea anuncios y rastreadores',
    plasma: 'Una bola de plasma 3D animada como fondo de pantalla',
    calib: 'Cartas de ajuste a pantalla completa para proyector, TV o monitor',
    synapsdex: 'Un panel en X para preparar respuestas y publicaciones',
    gramatix: 'Corrige, explica y traduce el texto seleccionado',
    eko: 'Capta, procesa y dirige el sonido de cualquier app',
    vigyl: 'Muestra lo que arranca, se ejecuta y habla con internet en un Mac'
  },
  de: {
    title: 'Weitere Apps von emmgr',
    remote: 'Einen Mac oder PC über KVM, VNC oder die Mac-App steuern',
    nabukey: 'Tastatur mit Diktat, Korrektur und Übersetzung',
    silim: 'RSS-Reader und Browser, der Werbung und Tracker blockiert',
    plasma: 'Animierte 3D-Plasmakugel als Hintergrundbild',
    calib: 'Testbilder im Vollbild für Beamer, Fernseher oder Monitor',
    synapsdex: 'Ein Bereich in X, um Antworten und Beiträge vorzubereiten',
    gramatix: 'Korrigiert, erklärt und übersetzt markierten Text',
    eko: 'Nimmt den Ton jeder App auf, bearbeitet und leitet ihn weiter',
    vigyl: 'Zeigt, was auf einem Mac startet, läuft und ins Internet spricht'
  },
  it: {
    title: 'Altre app di emmgr',
    remote: 'Controlla un Mac o un PC con un KVM, VNC o l’app Mac',
    nabukey: 'Tastiera con dettatura, correzione e traduzione',
    silim: 'Lettore RSS e browser che blocca pubblicità e tracker',
    plasma: 'Una sfera di plasma 3D animata come sfondo',
    calib: 'Schermate di prova a tutto schermo per proiettore, TV o monitor',
    synapsdex: 'Un pannello in X per preparare risposte e post',
    gramatix: 'Corregge, spiega e traduce il testo selezionato',
    eko: 'Cattura, elabora e instrada l’audio di qualsiasi app',
    vigyl: 'Mostra cosa si avvia, gira e comunica con internet su un Mac'
  },
  pt: {
    title: 'Outras apps de emmgr',
    remote: 'Controlar um Mac ou PC através de um KVM, VNC ou da app Mac',
    nabukey: 'Teclado com ditado, correção e tradução',
    silim: 'Leitor RSS e navegador que bloqueia anúncios e rastreadores',
    plasma: 'Uma bola de plasma 3D animada como fundo de ecrã',
    calib: 'Padrões de teste em ecrã inteiro para projetor, TV ou monitor',
    synapsdex: 'Um painel no X para preparar respostas e publicações',
    gramatix: 'Corrige, explica e traduz o texto selecionado',
    eko: 'Capta, processa e encaminha o som de qualquer app',
    vigyl: 'Mostra o que arranca, corre e fala com a internet num Mac'
  },
  nl: {
    title: 'Andere apps van emmgr',
    remote: 'Een Mac of pc bedienen via een KVM, VNC of de Mac-app',
    nabukey: 'Toetsenbord met dicteren, correctie en vertaling',
    silim: 'RSS-lezer en browser die advertenties en trackers blokkeert',
    plasma: 'Een geanimeerde 3D-plasmabol als achtergrond',
    calib: 'Testbeelden op volledig scherm voor projector, tv of monitor',
    synapsdex: 'Een paneel in X om antwoorden en berichten voor te bereiden',
    gramatix: 'Corrigeert, legt uit en vertaalt geselecteerde tekst',
    eko: 'Vangt, bewerkt en stuurt het geluid van elke app door',
    vigyl: 'Toont wat op een Mac start, draait en met internet praat'
  },
  pl: {
    title: 'Inne aplikacje emmgr',
    remote: 'Sterowanie Makiem lub PC przez KVM, VNC lub aplikację na Maca',
    nabukey: 'Klawiatura z dyktowaniem, korektą i tłumaczeniem',
    silim: 'Czytnik RSS i przeglądarka blokująca reklamy i trackery',
    plasma: 'Animowana kula plazmy 3D jako tapeta',
    calib: 'Plansze testowe na pełnym ekranie dla projektora, TV lub monitora',
    synapsdex: 'Panel w X do przygotowywania odpowiedzi i postów',
    gramatix: 'Poprawia, wyjaśnia i tłumaczy zaznaczony tekst',
    eko: 'Przechwytuje, przetwarza i kieruje dźwięk dowolnej aplikacji',
    vigyl: 'Pokazuje, co na Macu się uruchamia, działa i łączy z internetem'
  },
  cz: {
    title: 'Další aplikace od emmgr',
    remote: 'Ovládání Macu nebo PC přes KVM, VNC nebo aplikaci pro Mac',
    nabukey: 'Klávesnice s diktováním, opravami a překladem',
    silim: 'Čtečka RSS a prohlížeč, který blokuje reklamy a sledovače',
    plasma: 'Animovaná 3D plazmová koule jako tapeta',
    calib: 'Testovací obrazce na celou obrazovku pro projektor, TV či monitor',
    synapsdex: 'Panel v X pro přípravu odpovědí a příspěvků',
    gramatix: 'Opravuje, vysvětluje a překládá vybraný text',
    eko: 'Zachytí, zpracuje a přesměruje zvuk libovolné aplikace',
    vigyl: 'Ukazuje, co se na Macu spouští, běží a komunikuje s internetem'
  },
  da: {
    title: 'Andre apps fra emmgr',
    remote: 'Styr en Mac eller pc via en KVM, VNC eller Mac-appen',
    nabukey: 'Tastatur med diktering, rettelse og oversættelse',
    silim: 'RSS-læser og browser, der blokerer reklamer og trackere',
    plasma: 'En animeret 3D-plasmakugle som baggrund',
    calib: 'Testbilleder i fuld skærm til projektor, tv eller skærm',
    synapsdex: 'Et panel i X til at forberede svar og opslag',
    gramatix: 'Retter, forklarer og oversætter markeret tekst',
    eko: 'Opfanger, behandler og sender lyden fra enhver app videre',
    vigyl: 'Viser, hvad der starter, kører og taler med internettet på en Mac'
  },
  hu: {
    title: 'További emmgr alkalmazások',
    remote: 'Mac vagy PC vezérlése KVM-en, VNC-n vagy a Mac alkalmazáson át',
    nabukey: 'Billentyűzet diktálással, javítással és fordítással',
    silim: 'RSS olvasó és böngésző, amely letiltja a hirdetéseket és követőket',
    plasma: 'Animált 3D plazmagömb háttérképként',
    calib: 'Teljes képernyős tesztábrák projektorhoz, tévéhez vagy monitorhoz',
    synapsdex: 'Panel az X-ben válaszok és bejegyzések előkészítéséhez',
    gramatix: 'Javítja, elmagyarázza és lefordítja a kijelölt szöveget',
    eko: 'Bármely alkalmazás hangját rögzíti, feldolgozza és továbbítja',
    vigyl: 'Megmutatja, mi indul, fut és kommunikál az internettel egy Macen'
  },
  id: {
    title: 'Aplikasi lain dari emmgr',
    remote: 'Kendalikan Mac atau PC lewat KVM, VNC, atau aplikasi Mac',
    nabukey: 'Keyboard dengan dikte, koreksi, dan terjemahan',
    silim: 'Pembaca RSS dan browser yang memblokir iklan dan pelacak',
    plasma: 'Bola plasma 3D animasi sebagai wallpaper',
    calib: 'Pola uji layar penuh untuk proyektor, TV, atau monitor',
    synapsdex: 'Panel di X untuk menyiapkan balasan dan postingan',
    gramatix: 'Mengoreksi, menjelaskan, dan menerjemahkan teks terpilih',
    eko: 'Menangkap, mengolah, dan mengarahkan suara aplikasi apa pun',
    vigyl: 'Menunjukkan apa yang berjalan dan terhubung ke internet di Mac'
  },
  ko: {
    title: 'emmgr의 다른 앱',
    remote: 'KVM, VNC 또는 Mac 앱으로 Mac이나 PC를 제어',
    nabukey: '받아쓰기, 교정, 번역이 되는 키보드',
    silim: '광고와 추적기를 차단하는 RSS 리더 겸 브라우저',
    plasma: '움직이는 3D 플라스마 볼 배경화면',
    calib: '프로젝터, TV, 모니터용 전체 화면 테스트 패턴',
    synapsdex: 'X에서 답글과 게시물을 준비하는 패널',
    gramatix: '선택한 텍스트를 교정하고 설명하고 번역',
    eko: '모든 앱의 소리를 받아 처리하고 보냄',
    vigyl: 'Mac에서 시작되고 실행되며 인터넷과 통신하는 것을 보여줌'
  },
  nb: {
    title: 'Andre apper fra emmgr',
    remote: 'Styr en Mac eller PC via en KVM, VNC eller Mac-appen',
    nabukey: 'Tastatur med diktering, retting og oversettelse',
    silim: 'RSS-leser og nettleser som blokkerer reklame og sporere',
    plasma: 'En animert 3D-plasmakule som bakgrunn',
    calib: 'Testbilder i fullskjerm for projektor, TV eller skjerm',
    synapsdex: 'Et panel i X for å forberede svar og innlegg',
    gramatix: 'Retter, forklarer og oversetter markert tekst',
    eko: 'Fanger, behandler og sender lyden fra hvilken som helst app',
    vigyl: 'Viser hva som starter, kjører og snakker med internett på en Mac'
  },
  th: {
    title: 'แอปอื่นของ emmgr',
    remote: 'ควบคุม Mac หรือ PC ผ่าน KVM, VNC หรือแอป Mac',
    nabukey: 'คีย์บอร์ดที่พิมพ์ด้วยเสียง แก้คำ และแปลภาษา',
    silim: 'เครื่องอ่าน RSS และเบราว์เซอร์ที่บล็อกโฆษณาและตัวติดตาม',
    plasma: 'ลูกบอลพลาสมา 3 มิติเคลื่อนไหวเป็นภาพพื้นหลัง',
    calib: 'ภาพทดสอบเต็มจอสำหรับโปรเจกเตอร์ ทีวี หรือจอภาพ',
    synapsdex: 'แผงใน X สำหรับเตรียมคำตอบและโพสต์',
    gramatix: 'แก้ไข อธิบาย และแปลข้อความที่เลือก',
    eko: 'จับ ประมวลผล และส่งต่อเสียงของแอปใดก็ได้',
    vigyl: 'แสดงสิ่งที่เริ่มทำงาน ทำงานอยู่ และติดต่ออินเทอร์เน็ตบน Mac'
  },
  vi: {
    title: 'Ứng dụng khác của emmgr',
    remote: 'Điều khiển Mac hoặc PC qua KVM, VNC hoặc ứng dụng Mac',
    nabukey: 'Bàn phím có đọc chính tả, sửa lỗi và dịch',
    silim: 'Trình đọc RSS và trình duyệt chặn quảng cáo, trình theo dõi',
    plasma: 'Quả cầu plasma 3D chuyển động làm hình nền',
    calib: 'Mẫu thử toàn màn hình cho máy chiếu, TV hoặc màn hình',
    synapsdex: 'Bảng trong X để soạn trả lời và bài đăng',
    gramatix: 'Sửa, giải thích và dịch văn bản đã chọn',
    eko: 'Thu, xử lý và chuyển âm thanh của bất kỳ ứng dụng nào',
    vigyl: 'Cho thấy những gì khởi động, chạy và kết nối internet trên Mac'
  },
  zh: {
    title: 'emmgr 的其他应用',
    remote: '通过 KVM、VNC 或 Mac 应用控制 Mac 或 PC',
    nabukey: '带听写、纠错和翻译的键盘',
    silim: '能屏蔽广告和跟踪器的 RSS 阅读器与浏览器',
    plasma: '动态 3D 等离子球桌面壁纸',
    calib: '用于投影仪、电视或显示器的全屏测试图',
    synapsdex: '在 X 中准备回复和帖子的面板',
    gramatix: '纠正、解释并翻译所选文字',
    eko: '捕获、处理并转发任意应用的声音',
    vigyl: '显示 Mac 上启动、运行和连网的程序'
  },
  zh_tw: {
    title: 'emmgr 的其他 App',
    remote: '透過 KVM、VNC 或 Mac App 控制 Mac 或 PC',
    nabukey: '具備聽寫、校正與翻譯的鍵盤',
    silim: '能封鎖廣告與追蹤器的 RSS 閱讀器與瀏覽器',
    plasma: '動態 3D 電漿球桌布',
    calib: '供投影機、電視或螢幕使用的全螢幕測試圖',
    synapsdex: '在 X 中準備回覆與貼文的面板',
    gramatix: '校正、解釋並翻譯所選文字',
    eko: '擷取、處理並轉送任何 App 的聲音',
    vigyl: '顯示 Mac 上啟動、執行與連網的程式'
  },
  ru: {
    title: 'Другие приложения emmgr',
    remote: 'Управление Mac или ПК через KVM, VNC или приложение для Mac',
    nabukey: 'Клавиатура с диктовкой, исправлением и переводом',
    silim: 'RSS-ридер и браузер, блокирующий рекламу и трекеры',
    plasma: 'Анимированный 3D плазменный шар в качестве обоев',
    calib: 'Полноэкранные тестовые таблицы для проектора, ТВ или монитора',
    synapsdex: 'Панель в X для подготовки ответов и постов',
    gramatix: 'Исправляет, объясняет и переводит выделенный текст',
    eko: 'Захватывает, обрабатывает и направляет звук любого приложения',
    vigyl: 'Показывает, что запускается, работает и выходит в интернет на Mac'
  },
  uk: {
    title: 'Інші застосунки emmgr',
    remote: 'Керування Mac або ПК через KVM, VNC або застосунок для Mac',
    nabukey: 'Клавіатура з диктуванням, виправленням і перекладом',
    silim: 'RSS-читач і браузер, що блокує рекламу та трекери',
    plasma: 'Анімована 3D плазмова куля як шпалери',
    calib: 'Повноекранні тестові таблиці для проєктора, ТВ або монітора',
    synapsdex: 'Панель у X для підготовки відповідей і дописів',
    gramatix: 'Виправляє, пояснює та перекладає виділений текст',
    eko: 'Захоплює, обробляє та спрямовує звук будь-якого застосунку',
    vigyl: 'Показує, що запускається, працює та виходить в інтернет на Mac'
  },
  ja: {
    title: 'emmgr のほかのアプリ',
    remote: 'KVM、VNC、または Mac アプリで Mac や PC を操作',
    nabukey: '音声入力、校正、翻訳ができるキーボード',
    silim: '広告とトラッカーをブロックする RSS リーダー兼ブラウザ',
    plasma: '動く 3D プラズマボールの壁紙',
    calib: 'プロジェクター、テレビ、モニター用の全画面テストパターン',
    synapsdex: 'X で返信や投稿を準備するパネル',
    gramatix: '選択したテキストを校正、説明、翻訳',
    eko: 'あらゆるアプリの音を取り込み、処理して送る',
    vigyl: 'Mac で起動、実行、通信しているものを表示'
  }
};

export default function emmgrAppsMessages(language: string): EmmgrAppsMessages {
  return locales[language] ?? en;
}
