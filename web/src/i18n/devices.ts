// Textes de la page Appareils (Réglages) : appareils associés à KVM Remote par
// le QR code de l'écran Rigel, dans les 20 langues de l'interface web.

export type DevicesMessages = {
  title: string;
  intro: string;
  empty: string;
  online: string;
  lastSeen: string; // {{when}} : « il y a 3 h », formaté par Intl.RelativeTimeFormat
  paired: string; // {{date}}
  forget: string;
  forgetTitle: string; // {{name}}
  forgetHelp: string;
  cancel: string;
  loadFailed: string;
  forgetFailed: string;
  // Certificat du boîtier (service/rigel/certificat.go), à installer sur le Mac.
  certTitle: string;
  certIntro: string;
  certDownload: string;
  certFingerprint: string;
  certSteps: string; // {{name}} : nom du certificat dans le trousseau
  certFailed: string;
};

const en: DevicesMessages = {
  title: 'Paired devices',
  intro: 'Phones, tablets and Macs paired with KVM Remote by the QR code on the KVM screen.',
  empty: 'No device yet. On the KVM screen, tap the phone icon, then Pair a device.',
  online: 'Online',
  lastSeen: 'Last seen {{when}}',
  paired: 'Paired {{date}}',
  forget: 'Forget',
  forgetTitle: 'Forget {{name}}?',
  forgetHelp:
    'It will need to scan the QR code again to connect. Open sessions, this page included, will ask for the password again.',
  cancel: 'Cancel',
  loadFailed: 'Cannot read the device list',
  forgetFailed: 'Cannot forget this device',
  certTitle: 'KVM certificate',
  certIntro:
    'Install it once on your Mac and the browser stops showing the “connection is not private” warning. It is only valid for .local names and private addresses.',
  certDownload: 'Download the certificate',
  certFingerprint: 'SHA-256 fingerprint',
  certSteps:
    'On a Mac: open the file and add it to the System keychain. In Keychain Access, double-click “{{name}}”, open Trust and choose Always Trust. Then reload the KVM tab.',
  certFailed: 'Certificate unavailable'
};

const locales: Record<string, DevicesMessages> = {
  en,
  cz: {
    title: 'Spárovaná zařízení',
    intro: 'Telefony, tablety a Macy spárované s KVM Remote pomocí QR kódu na obrazovce KVM.',
    empty:
      'Zatím žádné zařízení. Na obrazovce KVM klepněte na ikonu telefonu a pak na Spárovat zařízení.',
    online: 'Online',
    lastSeen: 'Naposledy {{when}}',
    paired: 'Spárováno {{date}}',
    forget: 'Zapomenout',
    forgetTitle: 'Zapomenout {{name}}?',
    forgetHelp:
      'Pro připojení bude muset znovu naskenovat QR kód. Otevřené relace, včetně této stránky, si znovu vyžádají heslo.',
    cancel: 'Zrušit',
    loadFailed: 'Seznam zařízení nelze načíst',
    forgetFailed: 'Zařízení nelze zapomenout',
    certTitle: 'Certifikát KVM',
    certIntro:
      'Nainstalujte ho jednou do Macu a prohlížeč přestane zobrazovat varování o nezabezpečeném připojení. Platí jen pro názvy .local a soukromé adresy.',
    certDownload: 'Stáhnout certifikát',
    certFingerprint: 'Otisk SHA-256',
    certSteps:
      'Na Macu: otevřete soubor, přidejte ho do klíčenky Systém a v aplikaci Klíčenka nastavte „{{name}}“ jako vždy důvěryhodný. Poté znovu načtěte kartu KVM.',
    certFailed: 'Certifikát není k dispozici'
  },
  da: {
    title: 'Parrede enheder',
    intro: 'Telefoner, tablets og Mac-computere parret med KVM Remote via QR-koden på KVM-skærmen.',
    empty: 'Ingen enheder endnu. Tryk på telefonikonet på KVM-skærmen og derefter på Par en enhed.',
    online: 'Online',
    lastSeen: 'Sidst set {{when}}',
    paired: 'Parret {{date}}',
    forget: 'Glem',
    forgetTitle: 'Glem {{name}}?',
    forgetHelp:
      'Den skal scanne QR-koden igen for at oprette forbindelse. Åbne sessioner, også denne side, beder om adgangskoden igen.',
    cancel: 'Annuller',
    loadFailed: 'Enhedslisten kan ikke læses',
    forgetFailed: 'Enheden kan ikke glemmes',
    certTitle: 'KVM-certifikat',
    certIntro:
      'Installer det én gang på din Mac, så viser browseren ikke længere advarslen om en ikke-privat forbindelse. Det gælder kun for .local-navne og private adresser.',
    certDownload: 'Hent certifikatet',
    certFingerprint: 'SHA-256-fingeraftryk',
    certSteps:
      'På en Mac: åbn filen, føj den til nøgleringen System, og indstil „{{name}}“ til altid at have tillid i Nøgleringsadgang. Genindlæs derefter KVM-fanen.',
    certFailed: 'Certifikatet er ikke tilgængeligt'
  },
  hu: {
    title: 'Párosított eszközök',
    intro:
      'A KVM képernyőjén lévő QR-kóddal a KVM Remote-hoz párosított telefonok, táblagépek és Macek.',
    empty:
      'Még nincs eszköz. A KVM képernyőjén koppintson a telefon ikonra, majd az Eszköz párosítása gombra.',
    online: 'Online',
    lastSeen: 'Utoljára {{when}}',
    paired: 'Párosítva: {{date}}',
    forget: 'Elfelejtés',
    forgetTitle: 'Elfelejti ezt: {{name}}?',
    forgetHelp:
      'A csatlakozáshoz újra be kell olvasnia a QR-kódot. A nyitott munkamenetek, ez az oldal is, újra kérik a jelszót.',
    cancel: 'Mégse',
    loadFailed: 'Az eszközlista nem olvasható',
    forgetFailed: 'Az eszköz nem felejthető el',
    certTitle: 'KVM-tanúsítvány',
    certIntro:
      'Telepítse egyszer a Macre, és a böngésző nem jelzi többé, hogy a kapcsolat nem privát. Csak .local nevekre és privát címekre érvényes.',
    certDownload: 'Tanúsítvány letöltése',
    certFingerprint: 'SHA-256 ujjlenyomat',
    certSteps:
      'Macen: nyissa meg a fájlt, adja hozzá a Rendszer kulcskarikához, és a Kulcskarika-hozzáférésben állítsa a(z) „{{name}}” tanúsítványt mindig megbízhatóra. Ezután töltse újra a KVM lapját.',
    certFailed: 'A tanúsítvány nem érhető el'
  },
  id: {
    title: 'Perangkat yang dipasangkan',
    intro: 'Ponsel, tablet, dan Mac yang dipasangkan dengan KVM Remote lewat kode QR di layar KVM.',
    empty: 'Belum ada perangkat. Di layar KVM, ketuk ikon ponsel, lalu Pasangkan perangkat.',
    online: 'Online',
    lastSeen: 'Terakhir terlihat {{when}}',
    paired: 'Dipasangkan {{date}}',
    forget: 'Lupakan',
    forgetTitle: 'Lupakan {{name}}?',
    forgetHelp:
      'Perangkat harus memindai kode QR lagi untuk terhubung. Sesi yang terbuka, termasuk halaman ini, akan meminta kata sandi lagi.',
    cancel: 'Batal',
    loadFailed: 'Daftar perangkat tidak dapat dibaca',
    forgetFailed: 'Perangkat tidak dapat dilupakan',
    certTitle: 'Sertifikat KVM',
    certIntro:
      'Pasang sekali di Mac Anda dan browser tidak lagi menampilkan peringatan koneksi tidak pribadi. Hanya berlaku untuk nama .local dan alamat pribadi.',
    certDownload: 'Unduh sertifikat',
    certFingerprint: 'Sidik jari SHA-256',
    certSteps:
      'Di Mac: buka file, tambahkan ke keychain Sistem, lalu di Akses Keychain atur “{{name}}” agar selalu dipercaya. Setelah itu muat ulang tab KVM.',
    certFailed: 'Sertifikat tidak tersedia'
  },
  it: {
    title: 'Dispositivi abbinati',
    intro: 'Telefoni, tablet e Mac abbinati a KVM Remote con il codice QR dello schermo del KVM.',
    empty:
      'Nessun dispositivo. Sullo schermo del KVM tocca l’icona del telefono, poi Abbina un dispositivo.',
    online: 'Online',
    lastSeen: 'Visto {{when}}',
    paired: 'Abbinato il {{date}}',
    forget: 'Dimentica',
    forgetTitle: 'Dimenticare {{name}}?',
    forgetHelp:
      'Dovrà scansionare di nuovo il codice QR per connettersi. Le sessioni aperte, compresa questa pagina, chiederanno di nuovo la password.',
    cancel: 'Annulla',
    loadFailed: 'Impossibile leggere l’elenco dei dispositivi',
    forgetFailed: 'Impossibile dimenticare il dispositivo',
    certTitle: 'Certificato del KVM',
    certIntro:
      'Installalo una volta sul Mac e il browser non mostrerà più l’avviso di connessione non privata. Vale solo per i nomi .local e gli indirizzi privati.',
    certDownload: 'Scarica il certificato',
    certFingerprint: 'Impronta SHA-256',
    certSteps:
      'Su Mac: apri il file, aggiungilo al portachiavi Sistema e in Accesso Portachiavi imposta «{{name}}» come sempre attendibile. Poi ricarica la scheda del KVM.',
    certFailed: 'Certificato non disponibile'
  },
  ko: {
    title: '페어링된 기기',
    intro: 'KVM 화면의 QR 코드로 KVM Remote와 페어링한 휴대폰, 태블릿, Mac입니다.',
    empty: '아직 기기가 없습니다. KVM 화면에서 휴대폰 아이콘을 누른 다음 기기 페어링을 누르세요.',
    online: '온라인',
    lastSeen: '마지막 접속 {{when}}',
    paired: '{{date}} 페어링',
    forget: '삭제',
    forgetTitle: '{{name}}을(를) 삭제할까요?',
    forgetHelp:
      '다시 연결하려면 QR 코드를 다시 스캔해야 합니다. 이 페이지를 포함한 열린 세션은 비밀번호를 다시 묻습니다.',
    cancel: '취소',
    loadFailed: '기기 목록을 읽을 수 없습니다',
    forgetFailed: '기기를 삭제할 수 없습니다',
    certTitle: 'KVM 인증서',
    certIntro:
      'Mac에 한 번 설치하면 브라우저에 비공개 연결이 아니라는 경고가 더 이상 표시되지 않습니다. .local 이름과 사설 주소에만 유효합니다.',
    certDownload: '인증서 다운로드',
    certFingerprint: 'SHA-256 지문',
    certSteps:
      'Mac에서 파일을 열어 시스템 키체인에 추가한 다음, 키체인 접근에서 “{{name}}”을(를) 항상 신뢰하도록 설정하세요. 그런 다음 KVM 탭을 새로 고치세요.',
    certFailed: '인증서를 사용할 수 없음'
  },
  nb: {
    title: 'Sammenkoblede enheter',
    intro:
      'Telefoner, nettbrett og Mac-er sammenkoblet med KVM Remote via QR-koden på KVM-skjermen.',
    empty:
      'Ingen enheter ennå. Trykk på telefonikonet på KVM-skjermen, og deretter Koble til en enhet.',
    online: 'Tilkoblet',
    lastSeen: 'Sist sett {{when}}',
    paired: 'Sammenkoblet {{date}}',
    forget: 'Glem',
    forgetTitle: 'Glem {{name}}?',
    forgetHelp:
      'Den må skanne QR-koden på nytt for å koble til. Åpne økter, også denne siden, ber om passordet igjen.',
    cancel: 'Avbryt',
    loadFailed: 'Kan ikke lese enhetslisten',
    forgetFailed: 'Kan ikke glemme enheten',
    certTitle: 'KVM-sertifikat',
    certIntro:
      'Installer det én gang på Macen, så slutter nettleseren å vise advarselen om at tilkoblingen ikke er privat. Det gjelder bare for .local-navn og private adresser.',
    certDownload: 'Last ned sertifikatet',
    certFingerprint: 'SHA-256-fingeravtrykk',
    certSteps:
      'På en Mac: åpne filen, legg den til i nøkkelringen System, og sett «{{name}}» til alltid å stole på i Nøkkelringtilgang. Last deretter inn KVM-fanen på nytt.',
    certFailed: 'Sertifikatet er ikke tilgjengelig'
  },
  nl: {
    title: 'Gekoppelde apparaten',
    intro:
      'Telefoons, tablets en Macs die met de QR-code op het KVM-scherm aan KVM Remote zijn gekoppeld.',
    empty:
      'Nog geen apparaten. Tik op het KVM-scherm op het telefoonpictogram en daarna op Apparaat koppelen.',
    online: 'Online',
    lastSeen: 'Laatst gezien {{when}}',
    paired: 'Gekoppeld op {{date}}',
    forget: 'Vergeten',
    forgetTitle: '{{name}} vergeten?',
    forgetHelp:
      'Het moet de QR-code opnieuw scannen om verbinding te maken. Open sessies, ook deze pagina, vragen opnieuw om het wachtwoord.',
    cancel: 'Annuleren',
    loadFailed: 'Kan de lijst met apparaten niet lezen',
    forgetFailed: 'Kan het apparaat niet vergeten',
    certTitle: 'KVM-certificaat',
    certIntro:
      'Installeer het één keer op je Mac en de browser toont de waarschuwing over een niet-privéverbinding niet meer. Het geldt alleen voor .local-namen en privéadressen.',
    certDownload: 'Certificaat downloaden',
    certFingerprint: 'SHA-256-vingerafdruk',
    certSteps:
      'Op een Mac: open het bestand, voeg het toe aan de sleutelhanger Systeem en stel „{{name}}” in Sleutelhangertoegang in op altijd vertrouwen. Laad daarna het KVM-tabblad opnieuw.',
    certFailed: 'Certificaat niet beschikbaar'
  },
  pl: {
    title: 'Sparowane urządzenia',
    intro:
      'Telefony, tablety i komputery Mac sparowane z KVM Remote za pomocą kodu QR na ekranie KVM.',
    empty: 'Brak urządzeń. Na ekranie KVM dotknij ikony telefonu, a potem Sparuj urządzenie.',
    online: 'Online',
    lastSeen: 'Ostatnio {{when}}',
    paired: 'Sparowano {{date}}',
    forget: 'Zapomnij',
    forgetTitle: 'Zapomnieć {{name}}?',
    forgetHelp:
      'Aby się połączyć, będzie musiało ponownie zeskanować kod QR. Otwarte sesje, także ta strona, ponownie poproszą o hasło.',
    cancel: 'Anuluj',
    loadFailed: 'Nie można odczytać listy urządzeń',
    forgetFailed: 'Nie można zapomnieć urządzenia',
    certTitle: 'Certyfikat KVM',
    certIntro:
      'Zainstaluj go raz na Macu, a przeglądarka przestanie pokazywać ostrzeżenie o niebezpiecznym połączeniu. Działa tylko dla nazw .local i adresów prywatnych.',
    certDownload: 'Pobierz certyfikat',
    certFingerprint: 'Odcisk SHA-256',
    certSteps:
      'Na Macu: otwórz plik, dodaj go do pęku kluczy System i w Dostępie do pęku kluczy ustaw „{{name}}” jako zawsze zaufany. Następnie odśwież kartę KVM.',
    certFailed: 'Certyfikat niedostępny'
  },
  th: {
    title: 'อุปกรณ์ที่จับคู่',
    intro: 'โทรศัพท์ แท็บเล็ต และ Mac ที่จับคู่กับ KVM Remote ด้วยคิวอาร์โค้ดบนหน้าจอ KVM',
    empty: 'ยังไม่มีอุปกรณ์ บนหน้าจอ KVM ให้แตะไอคอนโทรศัพท์ แล้วแตะจับคู่อุปกรณ์',
    online: 'ออนไลน์',
    lastSeen: 'เห็นล่าสุด {{when}}',
    paired: 'จับคู่เมื่อ {{date}}',
    forget: 'ลืม',
    forgetTitle: 'ลืม {{name}} ไหม',
    forgetHelp:
      'ต้องสแกนคิวอาร์โค้ดอีกครั้งเพื่อเชื่อมต่อ เซสชันที่เปิดอยู่ รวมถึงหน้านี้ จะขอรหัสผ่านอีกครั้ง',
    cancel: 'ยกเลิก',
    loadFailed: 'อ่านรายการอุปกรณ์ไม่ได้',
    forgetFailed: 'ลืมอุปกรณ์นี้ไม่ได้',
    certTitle: 'ใบรับรองของ KVM',
    certIntro:
      'ติดตั้งครั้งเดียวบน Mac แล้วเบราว์เซอร์จะไม่แสดงคำเตือนว่าการเชื่อมต่อไม่เป็นส่วนตัวอีก ใช้ได้เฉพาะชื่อ .local และที่อยู่ส่วนตัวเท่านั้น',
    certDownload: 'ดาวน์โหลดใบรับรอง',
    certFingerprint: 'ลายนิ้วมือ SHA-256',
    certSteps:
      'บน Mac: เปิดไฟล์ เพิ่มลงในพวงกุญแจระบบ แล้วตั้งค่า “{{name}}” ให้เชื่อถือเสมอในการเข้าถึงพวงกุญแจ จากนั้นโหลดแท็บ KVM ใหม่',
    certFailed: 'ไม่มีใบรับรอง'
  },
  vi: {
    title: 'Thiết bị đã ghép nối',
    intro:
      'Điện thoại, máy tính bảng và máy Mac đã ghép nối với KVM Remote bằng mã QR trên màn hình KVM.',
    empty:
      'Chưa có thiết bị. Trên màn hình KVM, chạm vào biểu tượng điện thoại, rồi Ghép nối thiết bị.',
    online: 'Trực tuyến',
    lastSeen: 'Hoạt động {{when}}',
    paired: 'Ghép nối {{date}}',
    forget: 'Quên',
    forgetTitle: 'Quên {{name}}?',
    forgetHelp:
      'Thiết bị phải quét lại mã QR để kết nối. Các phiên đang mở, kể cả trang này, sẽ hỏi lại mật khẩu.',
    cancel: 'Hủy',
    loadFailed: 'Không đọc được danh sách thiết bị',
    forgetFailed: 'Không thể quên thiết bị này',
    certTitle: 'Chứng chỉ KVM',
    certIntro:
      'Cài một lần trên máy Mac và trình duyệt sẽ không còn hiện cảnh báo kết nối không riêng tư. Chỉ có hiệu lực với tên .local và địa chỉ riêng.',
    certDownload: 'Tải chứng chỉ',
    certFingerprint: 'Dấu vân tay SHA-256',
    certSteps:
      'Trên Mac: mở tệp, thêm vào chuỗi khóa Hệ thống, rồi trong Truy cập Chuỗi khóa đặt “{{name}}” thành luôn tin cậy. Sau đó tải lại thẻ KVM.',
    certFailed: 'Không có chứng chỉ'
  },
  zh_tw: {
    title: '已配對裝置',
    intro: '透過 KVM 螢幕上的 QR 碼與 KVM Remote 配對的手機、平板和 Mac。',
    empty: '尚無裝置。在 KVM 螢幕上點按手機圖示，再點按「配對裝置」。',
    online: '在線',
    lastSeen: '上次連線：{{when}}',
    paired: '配對於 {{date}}',
    forget: '移除',
    forgetTitle: '要移除 {{name}} 嗎？',
    forgetHelp: '它必須重新掃描 QR 碼才能連線。開啟中的工作階段（包括此頁面）會再次要求輸入密碼。',
    cancel: '取消',
    loadFailed: '無法讀取裝置清單',
    forgetFailed: '無法移除此裝置',
    certTitle: 'KVM 憑證',
    certIntro:
      '在 Mac 上安裝一次後，瀏覽器就不會再顯示「連線不是私人連線」的警告。僅適用於 .local 名稱和私人位址。',
    certDownload: '下載憑證',
    certFingerprint: 'SHA-256 指紋',
    certSteps:
      '在 Mac 上：打開檔案並加入「系統」鑰匙圈，然後在鑰匙圈存取中將「{{name}}」設為永遠信任。之後重新載入 KVM 分頁。',
    certFailed: '無法取得憑證'
  },
  fr: {
    title: 'Appareils associés',
    intro: 'Téléphones, tablettes et Mac associés à KVM Remote par le QR code de l’écran du KVM.',
    empty:
      'Aucun appareil. Sur l’écran du KVM, touche l’icône du téléphone, puis Associer un appareil.',
    online: 'En ligne',
    lastSeen: 'Vu {{when}}',
    paired: 'Associé le {{date}}',
    forget: 'Oublier',
    forgetTitle: 'Oublier {{name}} ?',
    forgetHelp:
      'Il devra scanner à nouveau le QR code pour se connecter. Les sessions ouvertes, cette page comprise, redemanderont le mot de passe.',
    cancel: 'Annuler',
    loadFailed: 'Impossible de lire la liste des appareils',
    forgetFailed: 'Impossible d’oublier cet appareil',
    certTitle: 'Certificat du KVM',
    certIntro:
      'Installé une fois sur ton Mac, il supprime l’avertissement « connexion non privée » du navigateur. Il ne vaut que pour les noms en .local et les adresses privées.',
    certDownload: 'Télécharger le certificat',
    certFingerprint: 'Empreinte SHA-256',
    certSteps:
      'Sur Mac : ouvre le fichier et ajoute-le au trousseau Système. Dans Trousseau d’accès, double-clique sur « {{name}} », ouvre Se fier et choisis Toujours approuver. Recharge ensuite l’onglet du KVM.',
    certFailed: 'Certificat indisponible'
  },
  es: {
    title: 'Dispositivos vinculados',
    intro:
      'Teléfonos, tabletas y Mac vinculados a KVM Remote con el código QR de la pantalla del KVM.',
    empty:
      'Ningún dispositivo. En la pantalla del KVM, toca el icono del teléfono y luego Vincular un dispositivo.',
    online: 'En línea',
    lastSeen: 'Visto {{when}}',
    paired: 'Vinculado el {{date}}',
    forget: 'Olvidar',
    forgetTitle: '¿Olvidar {{name}}?',
    forgetHelp:
      'Tendrá que escanear de nuevo el código QR para conectarse. Las sesiones abiertas, incluida esta página, volverán a pedir la contraseña.',
    cancel: 'Cancelar',
    loadFailed: 'No se puede leer la lista de dispositivos',
    forgetFailed: 'No se puede olvidar este dispositivo',
    certTitle: 'Certificado del KVM',
    certIntro:
      'Instálalo una vez en tu Mac y el navegador dejará de mostrar el aviso de conexión no privada. Solo es válido para nombres .local y direcciones privadas.',
    certDownload: 'Descargar el certificado',
    certFingerprint: 'Huella SHA-256',
    certSteps:
      'En un Mac: abre el archivo, añádelo al llavero Sistema y, en Acceso a Llaveros, marca «{{name}}» como de confianza siempre. Después recarga la pestaña del KVM.',
    certFailed: 'Certificado no disponible'
  },
  zh: {
    title: '已配对设备',
    intro: '通过 KVM 屏幕上的二维码与 KVM Remote 配对的手机、平板和 Mac。',
    empty: '还没有设备。在 KVM 屏幕上点按手机图标，再点按“配对设备”。',
    online: '在线',
    lastSeen: '上次在线：{{when}}',
    paired: '配对于 {{date}}',
    forget: '移除',
    forgetTitle: '要移除 {{name}} 吗？',
    forgetHelp: '它需要重新扫描二维码才能连接。打开的会话（包括本页面）会再次要求输入密码。',
    cancel: '取消',
    loadFailed: '无法读取设备列表',
    forgetFailed: '无法移除此设备',
    certTitle: 'KVM 证书',
    certIntro:
      '在 Mac 上安装一次后，浏览器将不再显示“连接不是私密连接”的警告。它仅对 .local 名称和私有地址有效。',
    certDownload: '下载证书',
    certFingerprint: 'SHA-256 指纹',
    certSteps:
      '在 Mac 上：打开文件并添加到“系统”钥匙串，然后在钥匙串访问中将“{{name}}”设为始终信任。之后重新加载 KVM 标签页。',
    certFailed: '证书不可用'
  },
  pt: {
    title: 'Dispositivos associados',
    intro: 'Telemóveis, tablets e Macs associados ao KVM Remote pelo código QR do ecrã do KVM.',
    empty:
      'Nenhum dispositivo. No ecrã do KVM, toque no ícone do telefone e depois em Associar um dispositivo.',
    online: 'Online',
    lastSeen: 'Visto {{when}}',
    paired: 'Associado em {{date}}',
    forget: 'Esquecer',
    forgetTitle: 'Esquecer {{name}}?',
    forgetHelp:
      'Terá de ler de novo o código QR para se ligar. As sessões abertas, incluindo esta página, voltarão a pedir a palavra-passe.',
    cancel: 'Cancelar',
    loadFailed: 'Não é possível ler a lista de dispositivos',
    forgetFailed: 'Não é possível esquecer este dispositivo',
    certTitle: 'Certificado do KVM',
    certIntro:
      'Instale-o uma vez no Mac e o navegador deixa de mostrar o aviso de ligação não privada. Só é válido para nomes .local e endereços privados.',
    certDownload: 'Transferir o certificado',
    certFingerprint: 'Impressão digital SHA-256',
    certSteps:
      'No Mac: abra o ficheiro, adicione-o ao porta-chaves Sistema e, no Acesso a Porta-chaves, defina «{{name}}» como sempre confiável. Depois recarregue o separador do KVM.',
    certFailed: 'Certificado indisponível'
  },
  de: {
    title: 'Gekoppelte Geräte',
    intro:
      'Telefone, Tablets und Macs, die über den QR-Code auf dem KVM-Bildschirm mit KVM Remote gekoppelt sind.',
    empty:
      'Noch kein Gerät. Tippe auf dem KVM-Bildschirm auf das Telefonsymbol und dann auf Gerät koppeln.',
    online: 'Online',
    lastSeen: 'Zuletzt {{when}}',
    paired: 'Gekoppelt am {{date}}',
    forget: 'Entfernen',
    forgetTitle: '{{name}} entfernen?',
    forgetHelp:
      'Es muss den QR-Code erneut scannen, um sich zu verbinden. Offene Sitzungen, auch diese Seite, fragen erneut nach dem Passwort.',
    cancel: 'Abbrechen',
    loadFailed: 'Geräteliste kann nicht gelesen werden',
    forgetFailed: 'Gerät kann nicht entfernt werden',
    certTitle: 'KVM-Zertifikat',
    certIntro:
      'Einmal auf deinem Mac installiert, zeigt der Browser die Warnung zur nicht privaten Verbindung nicht mehr an. Es gilt nur für .local-Namen und private Adressen.',
    certDownload: 'Zertifikat herunterladen',
    certFingerprint: 'SHA-256-Fingerabdruck',
    certSteps:
      'Auf dem Mac: Datei öffnen, zum Schlüsselbund „System“ hinzufügen und „{{name}}“ in der Schlüsselbundverwaltung immer vertrauen. Danach den KVM-Tab neu laden.',
    certFailed: 'Zertifikat nicht verfügbar'
  },
  ru: {
    title: 'Связанные устройства',
    intro: 'Телефоны, планшеты и Mac, связанные с KVM Remote по QR-коду с экрана KVM.',
    empty: 'Устройств пока нет. На экране KVM нажмите значок телефона, затем «Связать устройство».',
    online: 'В сети',
    lastSeen: 'Был в сети {{when}}',
    paired: 'Связано {{date}}',
    forget: 'Забыть',
    forgetTitle: 'Забыть {{name}}?',
    forgetHelp:
      'Для подключения нужно будет снова отсканировать QR-код. Открытые сеансы, включая эту страницу, снова запросят пароль.',
    cancel: 'Отмена',
    loadFailed: 'Не удалось прочитать список устройств',
    forgetFailed: 'Не удалось забыть устройство',
    certTitle: 'Сертификат KVM',
    certIntro:
      'Установите его один раз на Mac, и браузер перестанет предупреждать о незащищённом подключении. Действует только для имён .local и частных адресов.',
    certDownload: 'Скачать сертификат',
    certFingerprint: 'Отпечаток SHA-256',
    certSteps:
      'На Mac: откройте файл, добавьте его в связку ключей «Система» и в приложении «Связка ключей» настройте для «{{name}}» постоянное доверие. Затем перезагрузите вкладку KVM.',
    certFailed: 'Сертификат недоступен'
  },
  uk: {
    title: 'Пов’язані пристрої',
    intro: 'Телефони, планшети й Mac, пов’язані з KVM Remote за QR-кодом з екрана KVM.',
    empty:
      'Пристроїв ще немає. На екрані KVM торкніться значка телефона, потім «Зв’язати пристрій».',
    online: 'У мережі',
    lastSeen: 'Був у мережі {{when}}',
    paired: 'Пов’язано {{date}}',
    forget: 'Забути',
    forgetTitle: 'Забути {{name}}?',
    forgetHelp:
      'Для підключення доведеться знову відсканувати QR-код. Відкриті сеанси, зокрема ця сторінка, знову попросять пароль.',
    cancel: 'Скасувати',
    loadFailed: 'Не вдалося прочитати список пристроїв',
    forgetFailed: 'Не вдалося забути пристрій',
    certTitle: 'Сертифікат KVM',
    certIntro:
      'Встановіть його один раз на Mac, і браузер більше не попереджатиме про незахищене з’єднання. Діє лише для імен .local і приватних адрес.',
    certDownload: 'Завантажити сертифікат',
    certFingerprint: 'Відбиток SHA-256',
    certSteps:
      'На Mac: відкрийте файл, додайте його до в’язки ключів «Система» і в програмі «В’язка ключів» налаштуйте для «{{name}}» постійну довіру. Потім перезавантажте вкладку KVM.',
    certFailed: 'Сертифікат недоступний'
  },
  ja: {
    title: '登録済みデバイス',
    intro: 'KVM 画面の QR コードで KVM Remote とペアリングした iPhone、iPad、Mac です。',
    empty:
      'デバイスはまだありません。KVM の画面で電話のアイコンをタップし、「デバイスを登録」をタップしてください。',
    online: 'オンライン',
    lastSeen: '最終接続：{{when}}',
    paired: '{{date}} に登録',
    forget: '登録解除',
    forgetTitle: '{{name}} の登録を解除しますか？',
    forgetHelp:
      '再接続するには QR コードをもう一度読み取る必要があります。このページを含む開いているセッションでは、パスワードを再入力する必要があります。',
    cancel: 'キャンセル',
    loadFailed: 'デバイスの一覧を読み込めません',
    forgetFailed: 'このデバイスの登録を解除できません',
    certTitle: 'KVM の証明書',
    certIntro:
      'Mac に一度インストールすると、ブラウザに「この接続ではプライバシーが保護されません」という警告が表示されなくなります。.local の名前とプライベートアドレスにのみ有効です。',
    certDownload: '証明書をダウンロード',
    certFingerprint: 'SHA-256 フィンガープリント',
    certSteps:
      'Mac の場合：ファイルを開いてシステムキーチェーンに追加し、キーチェーンアクセスで「{{name}}」を常に信頼に設定します。その後 KVM のタブを再読み込みしてください。',
    certFailed: '証明書を利用できません'
  }
};

export default function devicesMessages(language: string): DevicesMessages {
  return locales[language] ?? en;
}
