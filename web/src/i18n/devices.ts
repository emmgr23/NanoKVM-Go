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
  forgetFailed: 'Cannot forget this device'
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
    forgetFailed: 'Zařízení nelze zapomenout'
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
    forgetFailed: 'Enheden kan ikke glemmes'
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
    forgetFailed: 'Az eszköz nem felejthető el'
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
    forgetFailed: 'Perangkat tidak dapat dilupakan'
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
    forgetFailed: 'Impossibile dimenticare il dispositivo'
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
    forgetFailed: '기기를 삭제할 수 없습니다'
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
    forgetFailed: 'Kan ikke glemme enheten'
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
    forgetFailed: 'Kan het apparaat niet vergeten'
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
    forgetFailed: 'Nie można zapomnieć urządzenia'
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
    forgetFailed: 'ลืมอุปกรณ์นี้ไม่ได้'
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
    forgetFailed: 'Không thể quên thiết bị này'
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
    forgetFailed: '無法移除此裝置'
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
    forgetFailed: 'Impossible d’oublier cet appareil'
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
    forgetFailed: 'No se puede olvidar este dispositivo'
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
    forgetFailed: '无法移除此设备'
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
    forgetFailed: 'Não é possível esquecer este dispositivo'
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
    forgetFailed: 'Gerät kann nicht entfernt werden'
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
    forgetFailed: 'Не удалось забыть устройство'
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
    forgetFailed: 'Не вдалося забути пристрій'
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
    forgetFailed: 'このデバイスの登録を解除できません'
  }
};

export default function devicesMessages(language: string): DevicesMessages {
  return locales[language] ?? en;
}
