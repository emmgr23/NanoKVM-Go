// Rigel: texts of the Sipeed trust switch (Settings, Updates), in the 20
// languages of the web interface.

export type SipeedTrustMessages = {
  title: string;
  offDesc: string;
  onDesc: string;
  enableAuthDesc: string;
  disableAuthDesc: string;
  enableConfirm: string;
  disableConfirm: string;
  changeFailed: string;
};

const locales: Record<string, SipeedTrustMessages> = {
  en: {
    title: 'Accept Sipeed-signed updates',
    offDesc: 'While signature verification is on, only packages signed by Rigel are installed.',
    onDesc: 'Packages signed by Sipeed are installed too and replace Rigel.',
    enableAuthDesc: 'Confirm to also accept update packages signed by Sipeed.',
    disableAuthDesc: 'Confirm to accept only update packages signed by Rigel.',
    enableConfirm: 'Accept Sipeed packages',
    disableConfirm: 'Accept Rigel only',
    changeFailed: 'Could not change which updates are accepted.'
  },
  cz: {
    title: 'Přijímat aktualizace podepsané Sipeed',
    offDesc: 'Se zapnutým ověřováním podpisu se instalují jen balíčky podepsané Rigel.',
    onDesc: 'Instalují se i balíčky podepsané Sipeed a nahradí Rigel.',
    enableAuthDesc: 'Potvrďte, že chcete přijímat i aktualizační balíčky podepsané Sipeed.',
    disableAuthDesc: 'Potvrďte, že chcete přijímat jen aktualizační balíčky podepsané Rigel.',
    enableConfirm: 'Přijímat balíčky Sipeed',
    disableConfirm: 'Přijímat jen Rigel',
    changeFailed: 'Nepodařilo se změnit, které aktualizace se přijímají.'
  },
  da: {
    title: 'Accepter opdateringer signeret af Sipeed',
    offDesc: 'Når signaturkontrol er slået til, installeres kun pakker signeret af Rigel.',
    onDesc: 'Pakker signeret af Sipeed installeres også og erstatter Rigel.',
    enableAuthDesc: 'Bekræft for også at acceptere opdateringspakker signeret af Sipeed.',
    disableAuthDesc: 'Bekræft for kun at acceptere opdateringspakker signeret af Rigel.',
    enableConfirm: 'Accepter Sipeed-pakker',
    disableConfirm: 'Accepter kun Rigel',
    changeFailed: 'Kunne ikke ændre, hvilke opdateringer der accepteres.'
  },
  de: {
    title: 'Von Sipeed signierte Updates annehmen',
    offDesc:
      'Bei eingeschalteter Signaturprüfung werden nur von Rigel signierte Pakete installiert.',
    onDesc: 'Auch von Sipeed signierte Pakete werden installiert und ersetzen Rigel.',
    enableAuthDesc: 'Bestätigen, um auch von Sipeed signierte Update-Pakete anzunehmen.',
    disableAuthDesc: 'Bestätigen, um nur von Rigel signierte Update-Pakete anzunehmen.',
    enableConfirm: 'Sipeed-Pakete annehmen',
    disableConfirm: 'Nur Rigel annehmen',
    changeFailed: 'Die angenommenen Updates konnten nicht geändert werden.'
  },
  es: {
    title: 'Aceptar actualizaciones firmadas por Sipeed',
    offDesc: 'Con la verificación de firma activada, solo se instalan paquetes firmados por Rigel.',
    onDesc: 'Los paquetes firmados por Sipeed también se instalan y sustituyen a Rigel.',
    enableAuthDesc: 'Confirma para aceptar también paquetes de actualización firmados por Sipeed.',
    disableAuthDesc: 'Confirma para aceptar solo paquetes de actualización firmados por Rigel.',
    enableConfirm: 'Aceptar paquetes de Sipeed',
    disableConfirm: 'Aceptar solo Rigel',
    changeFailed: 'No se pudo cambiar qué actualizaciones se aceptan.'
  },
  fr: {
    title: 'Accepter les mises à jour signées par Sipeed',
    offDesc:
      'Tant que la vérification de signature est activée, seuls les paquets signés par Rigel sont installés.',
    onDesc: 'Les paquets signés par Sipeed sont aussi installés et remplacent Rigel.',
    enableAuthDesc: 'Confirmez pour accepter aussi les paquets de mise à jour signés par Sipeed.',
    disableAuthDesc: 'Confirmez pour n’accepter que les paquets de mise à jour signés par Rigel.',
    enableConfirm: 'Accepter les paquets Sipeed',
    disableConfirm: 'Rigel uniquement',
    changeFailed: 'Impossible de modifier les mises à jour acceptées.'
  },
  hu: {
    title: 'Sipeed által aláírt frissítések elfogadása',
    offDesc: 'Bekapcsolt aláírás-ellenőrzésnél csak a Rigel által aláírt csomagok települnek.',
    onDesc: 'A Sipeed által aláírt csomagok is települnek, és lecserélik a Rigelt.',
    enableAuthDesc: 'Erősítse meg, hogy a Sipeed által aláírt frissítőcsomagokat is elfogadja.',
    disableAuthDesc: 'Erősítse meg, hogy csak a Rigel által aláírt frissítőcsomagokat fogadja el.',
    enableConfirm: 'Sipeed-csomagok elfogadása',
    disableConfirm: 'Csak Rigel elfogadása',
    changeFailed: 'Nem sikerült módosítani az elfogadott frissítéseket.'
  },
  id: {
    title: 'Terima pembaruan bertanda tangan Sipeed',
    offDesc:
      'Selama verifikasi tanda tangan aktif, hanya paket bertanda tangan Rigel yang dipasang.',
    onDesc: 'Paket bertanda tangan Sipeed juga dipasang dan menggantikan Rigel.',
    enableAuthDesc: 'Konfirmasi untuk juga menerima paket pembaruan bertanda tangan Sipeed.',
    disableAuthDesc: 'Konfirmasi untuk hanya menerima paket pembaruan bertanda tangan Rigel.',
    enableConfirm: 'Terima paket Sipeed',
    disableConfirm: 'Hanya terima Rigel',
    changeFailed: 'Gagal mengubah pembaruan yang diterima.'
  },
  it: {
    title: 'Accetta aggiornamenti firmati da Sipeed',
    offDesc:
      'Con la verifica della firma attiva vengono installati solo i pacchetti firmati da Rigel.',
    onDesc: 'Vengono installati anche i pacchetti firmati da Sipeed, che sostituiscono Rigel.',
    enableAuthDesc: 'Conferma per accettare anche i pacchetti di aggiornamento firmati da Sipeed.',
    disableAuthDesc: 'Conferma per accettare solo i pacchetti di aggiornamento firmati da Rigel.',
    enableConfirm: 'Accetta pacchetti Sipeed',
    disableConfirm: 'Accetta solo Rigel',
    changeFailed: 'Impossibile modificare gli aggiornamenti accettati.'
  },
  ja: {
    title: 'Sipeed 署名の更新を受け付ける',
    offDesc: '署名検証が有効な間は、Rigel が署名したパッケージのみインストールします。',
    onDesc: 'Sipeed が署名したパッケージもインストールされ、Rigel を置き換えます。',
    enableAuthDesc: 'Sipeed 署名の更新パッケージも受け付けるには確認してください。',
    disableAuthDesc: 'Rigel 署名の更新パッケージのみ受け付けるには確認してください。',
    enableConfirm: 'Sipeed パッケージを受け付ける',
    disableConfirm: 'Rigel のみ受け付ける',
    changeFailed: '受け付ける更新を変更できませんでした。'
  },
  ko: {
    title: 'Sipeed 서명 업데이트 허용',
    offDesc: '서명 검증이 켜져 있으면 Rigel이 서명한 패키지만 설치됩니다.',
    onDesc: 'Sipeed가 서명한 패키지도 설치되며 Rigel을 대체합니다.',
    enableAuthDesc: 'Sipeed가 서명한 업데이트 패키지도 허용하려면 확인하세요.',
    disableAuthDesc: 'Rigel이 서명한 업데이트 패키지만 허용하려면 확인하세요.',
    enableConfirm: 'Sipeed 패키지 허용',
    disableConfirm: 'Rigel만 허용',
    changeFailed: '허용하는 업데이트를 변경하지 못했습니다.'
  },
  nb: {
    title: 'Godta oppdateringer signert av Sipeed',
    offDesc: 'Når signaturkontroll er på, installeres bare pakker signert av Rigel.',
    onDesc: 'Pakker signert av Sipeed installeres også og erstatter Rigel.',
    enableAuthDesc: 'Bekreft for også å godta oppdateringspakker signert av Sipeed.',
    disableAuthDesc: 'Bekreft for bare å godta oppdateringspakker signert av Rigel.',
    enableConfirm: 'Godta Sipeed-pakker',
    disableConfirm: 'Godta bare Rigel',
    changeFailed: 'Kunne ikke endre hvilke oppdateringer som godtas.'
  },
  nl: {
    title: 'Door Sipeed ondertekende updates accepteren',
    offDesc:
      'Zolang de handtekeningcontrole aan staat, worden alleen door Rigel ondertekende pakketten geïnstalleerd.',
    onDesc: 'Ook door Sipeed ondertekende pakketten worden geïnstalleerd en vervangen Rigel.',
    enableAuthDesc: 'Bevestig om ook door Sipeed ondertekende updatepakketten te accepteren.',
    disableAuthDesc: 'Bevestig om alleen door Rigel ondertekende updatepakketten te accepteren.',
    enableConfirm: 'Sipeed-pakketten accepteren',
    disableConfirm: 'Alleen Rigel accepteren',
    changeFailed: 'Kan niet wijzigen welke updates worden geaccepteerd.'
  },
  pl: {
    title: 'Akceptuj aktualizacje podpisane przez Sipeed',
    offDesc:
      'Przy włączonej weryfikacji podpisu instalowane są tylko pakiety podpisane przez Rigel.',
    onDesc: 'Instalowane są też pakiety podpisane przez Sipeed, które zastępują Rigel.',
    enableAuthDesc: 'Potwierdź, aby akceptować także pakiety aktualizacji podpisane przez Sipeed.',
    disableAuthDesc: 'Potwierdź, aby akceptować tylko pakiety aktualizacji podpisane przez Rigel.',
    enableConfirm: 'Akceptuj pakiety Sipeed',
    disableConfirm: 'Tylko Rigel',
    changeFailed: 'Nie udało się zmienić akceptowanych aktualizacji.'
  },
  ru: {
    title: 'Принимать обновления с подписью Sipeed',
    offDesc: 'При включённой проверке подписи устанавливаются только пакеты с подписью Rigel.',
    onDesc: 'Пакеты с подписью Sipeed тоже устанавливаются и заменяют Rigel.',
    enableAuthDesc: 'Подтвердите, чтобы принимать также пакеты обновлений с подписью Sipeed.',
    disableAuthDesc: 'Подтвердите, чтобы принимать только пакеты обновлений с подписью Rigel.',
    enableConfirm: 'Принимать пакеты Sipeed',
    disableConfirm: 'Только Rigel',
    changeFailed: 'Не удалось изменить, какие обновления принимаются.'
  },
  th: {
    title: 'ยอมรับการอัปเดตที่ลงนามโดย Sipeed',
    offDesc: 'เมื่อเปิดการตรวจสอบลายเซ็น จะติดตั้งเฉพาะแพ็กเกจที่ลงนามโดย Rigel',
    onDesc: 'แพ็กเกจที่ลงนามโดย Sipeed จะถูกติดตั้งด้วยและแทนที่ Rigel',
    enableAuthDesc: 'ยืนยันเพื่อยอมรับแพ็กเกจอัปเดตที่ลงนามโดย Sipeed ด้วย',
    disableAuthDesc: 'ยืนยันเพื่อยอมรับเฉพาะแพ็กเกจอัปเดตที่ลงนามโดย Rigel',
    enableConfirm: 'ยอมรับแพ็กเกจ Sipeed',
    disableConfirm: 'ยอมรับเฉพาะ Rigel',
    changeFailed: 'ไม่สามารถเปลี่ยนการอัปเดตที่ยอมรับได้'
  },
  uk: {
    title: 'Приймати оновлення з підписом Sipeed',
    offDesc: 'Коли перевірку підпису ввімкнено, встановлюються лише пакети з підписом Rigel.',
    onDesc: 'Пакети з підписом Sipeed теж встановлюються та замінюють Rigel.',
    enableAuthDesc: 'Підтвердьте, щоб приймати також пакети оновлень із підписом Sipeed.',
    disableAuthDesc: 'Підтвердьте, щоб приймати лише пакети оновлень із підписом Rigel.',
    enableConfirm: 'Приймати пакети Sipeed',
    disableConfirm: 'Лише Rigel',
    changeFailed: 'Не вдалося змінити, які оновлення приймаються.'
  },
  vi: {
    title: 'Chấp nhận bản cập nhật do Sipeed ký',
    offDesc: 'Khi bật xác minh chữ ký, chỉ các gói do Rigel ký mới được cài đặt.',
    onDesc: 'Các gói do Sipeed ký cũng được cài đặt và thay thế Rigel.',
    enableAuthDesc: 'Xác nhận để chấp nhận cả gói cập nhật do Sipeed ký.',
    disableAuthDesc: 'Xác nhận để chỉ chấp nhận gói cập nhật do Rigel ký.',
    enableConfirm: 'Chấp nhận gói Sipeed',
    disableConfirm: 'Chỉ chấp nhận Rigel',
    changeFailed: 'Không thể thay đổi loại bản cập nhật được chấp nhận.'
  },
  zh: {
    title: '接受 Sipeed 签名的更新',
    offDesc: '开启签名校验时，只安装 Rigel 签名的软件包。',
    onDesc: '也会安装 Sipeed 签名的软件包，它们会替换 Rigel。',
    enableAuthDesc: '确认后也接受 Sipeed 签名的更新包。',
    disableAuthDesc: '确认后仅接受 Rigel 签名的更新包。',
    enableConfirm: '接受 Sipeed 软件包',
    disableConfirm: '仅接受 Rigel',
    changeFailed: '无法更改接受的更新。'
  },
  zh_tw: {
    title: '接受 Sipeed 簽署的更新',
    offDesc: '開啟簽章驗證時，只安裝 Rigel 簽署的套件。',
    onDesc: '也會安裝 Sipeed 簽署的套件，它們會取代 Rigel。',
    enableAuthDesc: '確認後也接受 Sipeed 簽署的更新套件。',
    disableAuthDesc: '確認後僅接受 Rigel 簽署的更新套件。',
    enableConfirm: '接受 Sipeed 套件',
    disableConfirm: '僅接受 Rigel',
    changeFailed: '無法變更接受的更新。'
  }
};

export default function sipeedTrustMessages(language: string): SipeedTrustMessages {
  return locales[language] ?? locales.en;
}
