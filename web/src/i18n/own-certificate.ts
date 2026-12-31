// Texts of the owner's own HTTPS certificate (service/rigel/certificat_propre.go),
// Settings, Network, in the 21 languages of the web interface.

export type OwnCertificateMessages = {
  title: string;
  intro: string;
  scope: string;
  chain: string;
  key: string;
  install: string;
  installHelp: string;
  installed: string;
  remove: string;
  removeHelp: string;
  removed: string;
  valid: string;
  expired: string;
  untrusted: string;
  unusable: string;
  https: string;
  config: string;
  files: string;
};

const en: OwnCertificateMessages = {
  title: 'Your own HTTPS certificate',
  intro:
    'Open this web interface under your own name, such as kvm.example.com, without a browser warning.',
  scope: 'The address of the KVM, .local names and pairing keep the KVM certificate.',
  chain: 'Certificate with its chain (PEM)',
  key: 'Private key (PEM)',
  install: 'Install',
  installHelp: 'The certificate is used at once, without a restart.',
  installed: 'Certificate installed',
  remove: 'Remove',
  removeHelp:
    'These names get the KVM certificate again. A browser that has used your certificate then refuses to open the KVM under these names for up to a year; its address still works.',
  removed: 'Certificate removed',
  valid: 'Valid until {{date}}',
  expired: 'Expired on {{date}}',
  untrusted:
    'No public authority confirms this certificate. If it comes from one, the intermediate certificate is missing from the file.',
  unusable: 'The files on the KVM cannot be used: {{error}}',
  https:
    'Open this page over HTTPS to change the certificate. Over HTTP, the private key would be sent unencrypted.',
  config: 'These files are set in server.yaml and can only be changed there.',
  files:
    'To renew without this page, replace these files on the KVM. They are read again every minute.'
};

const locales: Record<string, OwnCertificateMessages> = {
  cz: {
    title: 'Vlastní certifikát HTTPS',
    intro:
      'Otevřete toto webové rozhraní pod vlastním názvem, například kvm.example.com, bez varování prohlížeče.',
    scope: 'Adresa KVM, názvy .local a párování si ponechají certifikát KVM.',
    chain: 'Certifikát s řetězcem (PEM)',
    key: 'Soukromý klíč (PEM)',
    install: 'Nainstalovat',
    installHelp: 'Certifikát se použije ihned, bez restartu.',
    installed: 'Certifikát nainstalován',
    remove: 'Odebrat',
    removeHelp:
      'Tyto názvy znovu dostanou certifikát KVM. Prohlížeč, který váš certifikát už použil, pak pod těmito názvy odmítne KVM otevřít až po dobu jednoho roku; adresa funguje dál.',
    removed: 'Certifikát odebrán',
    valid: 'Platí do {{date}}',
    expired: 'Platnost skončila {{date}}',
    untrusted:
      'Tento certifikát nepotvrzuje žádná veřejná autorita. Pokud od ní pochází, v souboru chybí zprostředkující certifikát.',
    unusable: 'Soubory v KVM nelze použít: {{error}}',
    https:
      'Chcete-li certifikát změnit, otevřete tuto stránku přes HTTPS. Přes HTTP by se soukromý klíč odeslal nešifrovaně.',
    config: 'Tyto soubory jsou nastaveny v server.yaml a lze je změnit jen tam.',
    files:
      'Pro obnovení bez této stránky nahraďte v KVM tyto soubory. Znovu se načítají každou minutu.'
  },
  da: {
    title: 'Dit eget HTTPS-certifikat',
    intro:
      'Åbn denne webgrænseflade under dit eget navn, for eksempel kvm.example.com, uden en browseradvarsel.',
    scope: 'KVM’ens adresse, .local-navne og parring beholder KVM-certifikatet.',
    chain: 'Certifikat med kæde (PEM)',
    key: 'Privat nøgle (PEM)',
    install: 'Installer',
    installHelp: 'Certifikatet bruges med det samme, uden genstart.',
    installed: 'Certifikatet er installeret',
    remove: 'Fjern',
    removeHelp:
      'Disse navne får KVM-certifikatet igen. En browser, der har brugt dit certifikat, nægter derefter at åbne KVM’en under disse navne i op til et år; adressen virker stadig.',
    removed: 'Certifikatet er fjernet',
    valid: 'Gyldigt til {{date}}',
    expired: 'Udløb {{date}}',
    untrusted:
      'Ingen offentlig udsteder bekræfter dette certifikat. Hvis det kommer fra en, mangler mellemcertifikatet i filen.',
    unusable: 'Filerne på KVM’en kan ikke bruges: {{error}}',
    https:
      'Åbn denne side via HTTPS for at ændre certifikatet. Via HTTP ville den private nøgle blive sendt ukrypteret.',
    config: 'Disse filer er angivet i server.yaml og kan kun ændres der.',
    files: 'Forny uden denne side ved at erstatte disse filer på KVM’en. De læses igen hvert minut.'
  },
  hu: {
    title: 'Saját HTTPS-tanúsítvány',
    intro:
      'Nyissa meg ezt a webes felületet saját néven, például a kvm.example.com néven, böngészőfigyelmeztetés nélkül.',
    scope: 'A KVM címe, a .local nevek és a párosítás megtartják a KVM tanúsítványát.',
    chain: 'Tanúsítvány a lánccal (PEM)',
    key: 'Privát kulcs (PEM)',
    install: 'Telepítés',
    installHelp: 'A tanúsítvány azonnal használatba kerül, újraindítás nélkül.',
    installed: 'Tanúsítvány telepítve',
    remove: 'Eltávolítás',
    removeHelp:
      'Ezek a nevek újra a KVM tanúsítványát kapják. Az a böngésző, amely már használta az Ön tanúsítványát, ezután akár egy évig nem nyitja meg a KVM-et ezeken a neveken; a címe továbbra is működik.',
    removed: 'Tanúsítvány eltávolítva',
    valid: 'Érvényes eddig: {{date}}',
    expired: 'Lejárt: {{date}}',
    untrusted:
      'Ezt a tanúsítványt egyetlen nyilvános hitelesítésszolgáltató sem igazolja. Ha mégis onnan származik, a fájlból hiányzik a köztes tanúsítvány.',
    unusable: 'A KVM-en lévő fájlok nem használhatók: {{error}}',
    https:
      'A tanúsítvány módosításához nyissa meg ezt az oldalt HTTPS-en. HTTP-n a privát kulcs titkosítás nélkül kerülne elküldésre.',
    config: 'Ezek a fájlok a server.yaml fájlban vannak beállítva, és csak ott módosíthatók.',
    files:
      'Az oldal nélküli megújításhoz cserélje le ezeket a fájlokat a KVM-en. Percenként újra beolvasásra kerülnek.'
  },
  id: {
    title: 'Sertifikat HTTPS Anda sendiri',
    intro:
      'Buka antarmuka web ini dengan nama Anda sendiri, misalnya kvm.example.com, tanpa peringatan browser.',
    scope: 'Alamat KVM, nama .local, dan pemasangan perangkat tetap memakai sertifikat KVM.',
    chain: 'Sertifikat beserta rantainya (PEM)',
    key: 'Kunci privat (PEM)',
    install: 'Pasang',
    installHelp: 'Sertifikat langsung digunakan, tanpa mulai ulang.',
    installed: 'Sertifikat terpasang',
    remove: 'Hapus',
    removeHelp:
      'Nama-nama ini kembali memakai sertifikat KVM. Browser yang pernah memakai sertifikat Anda akan menolak membuka KVM dengan nama ini hingga satu tahun; alamatnya tetap berfungsi.',
    removed: 'Sertifikat dihapus',
    valid: 'Berlaku hingga {{date}}',
    expired: 'Kedaluwarsa pada {{date}}',
    untrusted:
      'Tidak ada otoritas publik yang mengesahkan sertifikat ini. Jika berasal dari otoritas publik, sertifikat perantara tidak ada dalam file.',
    unusable: 'File di KVM tidak dapat digunakan: {{error}}',
    https:
      'Buka halaman ini melalui HTTPS untuk mengubah sertifikat. Melalui HTTP, kunci privat akan dikirim tanpa enkripsi.',
    config: 'File ini diatur di server.yaml dan hanya dapat diubah di sana.',
    files:
      'Untuk memperbarui tanpa halaman ini, ganti file berikut di KVM. File dibaca ulang setiap menit.'
  },
  it: {
    title: 'Il tuo certificato HTTPS',
    intro:
      'Apri questa interfaccia web con un nome tuo, ad esempio kvm.example.com, senza avvisi del browser.',
    scope: 'L’indirizzo del KVM, i nomi .local e l’abbinamento mantengono il certificato del KVM.',
    chain: 'Certificato con la catena (PEM)',
    key: 'Chiave privata (PEM)',
    install: 'Installa',
    installHelp: 'Il certificato è usato subito, senza riavvio.',
    installed: 'Certificato installato',
    remove: 'Rimuovi',
    removeHelp:
      'Questi nomi ricevono di nuovo il certificato del KVM. Un browser che ha già usato il tuo certificato rifiuterà poi di aprire il KVM con questi nomi fino a un anno; l’indirizzo continua a funzionare.',
    removed: 'Certificato rimosso',
    valid: 'Valido fino al {{date}}',
    expired: 'Scaduto il {{date}}',
    untrusted:
      'Nessuna autorità pubblica conferma questo certificato. Se proviene da una di esse, nel file manca il certificato intermedio.',
    unusable: 'I file sul KVM non sono utilizzabili: {{error}}',
    https:
      'Apri questa pagina in HTTPS per cambiare il certificato. In HTTP la chiave privata sarebbe inviata senza cifratura.',
    config: 'Questi file sono impostati in server.yaml e si possono cambiare solo lì.',
    files:
      'Per rinnovare senza questa pagina, sostituisci questi file sul KVM. Vengono riletti ogni minuto.'
  },
  ko: {
    title: '내 HTTPS 인증서',
    intro:
      'kvm.example.com 같은 직접 사용하는 이름으로 이 웹 인터페이스를 브라우저 경고 없이 엽니다.',
    scope: 'KVM의 주소, .local 이름, 기기 등록에는 KVM 인증서를 계속 사용합니다.',
    chain: '체인이 포함된 인증서(PEM)',
    key: '개인 키(PEM)',
    install: '설치',
    installHelp: '다시 시작하지 않아도 인증서가 바로 사용됩니다.',
    installed: '인증서를 설치했습니다',
    remove: '제거',
    removeHelp:
      '이 이름에는 다시 KVM 인증서가 사용됩니다. 내 인증서를 사용한 적이 있는 브라우저는 최대 1년 동안 이 이름으로 KVM을 열지 않습니다. 주소로는 계속 열 수 있습니다.',
    removed: '인증서를 제거했습니다',
    valid: '{{date}}까지 유효',
    expired: '{{date}}에 만료됨',
    untrusted:
      '이 인증서를 확인해 주는 공인 인증 기관이 없습니다. 공인 기관에서 발급한 경우 파일에 중간 인증서가 빠져 있습니다.',
    unusable: 'KVM에 있는 파일을 사용할 수 없습니다: {{error}}',
    https:
      '인증서를 변경하려면 이 페이지를 HTTPS로 여세요. HTTP에서는 개인 키가 암호화되지 않은 채 전송됩니다.',
    config: '이 파일은 server.yaml에 설정되어 있으며 그곳에서만 변경할 수 있습니다.',
    files: '이 페이지 없이 갱신하려면 KVM에서 다음 파일을 교체하세요. 1분마다 다시 읽습니다.'
  },
  nb: {
    title: 'Ditt eget HTTPS-sertifikat',
    intro:
      'Åpne dette nettgrensesnittet under ditt eget navn, for eksempel kvm.example.com, uten nettleseradvarsel.',
    scope: 'Adressen til KVM-en, .local-navn og sammenkobling beholder KVM-sertifikatet.',
    chain: 'Sertifikat med kjede (PEM)',
    key: 'Privat nøkkel (PEM)',
    install: 'Installer',
    installHelp: 'Sertifikatet brukes med en gang, uten omstart.',
    installed: 'Sertifikatet er installert',
    remove: 'Fjern',
    removeHelp:
      'Disse navnene får KVM-sertifikatet igjen. En nettleser som har brukt sertifikatet ditt, nekter deretter å åpne KVM-en under disse navnene i opptil et år; adressen virker fortsatt.',
    removed: 'Sertifikatet er fjernet',
    valid: 'Gyldig til {{date}}',
    expired: 'Utløp {{date}}',
    untrusted:
      'Ingen offentlig utsteder bekrefter dette sertifikatet. Hvis det kommer fra en, mangler mellomsertifikatet i filen.',
    unusable: 'Filene på KVM-en kan ikke brukes: {{error}}',
    https:
      'Åpne denne siden over HTTPS for å endre sertifikatet. Over HTTP ville den private nøkkelen blitt sendt ukryptert.',
    config: 'Disse filene er angitt i server.yaml og kan bare endres der.',
    files:
      'For å fornye uten denne siden, bytt ut disse filene på KVM-en. De leses på nytt hvert minutt.'
  },
  nl: {
    title: 'Je eigen HTTPS-certificaat',
    intro:
      'Open deze webinterface onder een eigen naam, zoals kvm.example.com, zonder browserwaarschuwing.',
    scope: 'Het adres van de KVM, .local-namen en koppelen houden het KVM-certificaat.',
    chain: 'Certificaat met keten (PEM)',
    key: 'Privésleutel (PEM)',
    install: 'Installeren',
    installHelp: 'Het certificaat wordt meteen gebruikt, zonder herstart.',
    installed: 'Certificaat geïnstalleerd',
    remove: 'Verwijderen',
    removeHelp:
      'Deze namen krijgen weer het KVM-certificaat. Een browser die jouw certificaat heeft gebruikt, weigert daarna tot een jaar lang de KVM onder deze namen te openen; het adres blijft werken.',
    removed: 'Certificaat verwijderd',
    valid: 'Geldig tot {{date}}',
    expired: 'Verlopen op {{date}}',
    untrusted:
      'Geen openbare instantie bevestigt dit certificaat. Komt het wel van zo’n instantie, dan ontbreekt het tussenliggende certificaat in het bestand.',
    unusable: 'De bestanden op de KVM zijn niet bruikbaar: {{error}}',
    https:
      'Open deze pagina via HTTPS om het certificaat te wijzigen. Via HTTP zou de privésleutel onversleuteld worden verzonden.',
    config: 'Deze bestanden zijn ingesteld in server.yaml en kunnen alleen daar worden gewijzigd.',
    files:
      'Vernieuwen zonder deze pagina: vervang deze bestanden op de KVM. Ze worden elke minuut opnieuw gelezen.'
  },
  pl: {
    title: 'Własny certyfikat HTTPS',
    intro:
      'Otwieraj ten interfejs WWW pod własną nazwą, na przykład kvm.example.com, bez ostrzeżenia przeglądarki.',
    scope: 'Adres KVM, nazwy .local i parowanie zachowują certyfikat KVM.',
    chain: 'Certyfikat z łańcuchem (PEM)',
    key: 'Klucz prywatny (PEM)',
    install: 'Zainstaluj',
    installHelp: 'Certyfikat działa od razu, bez ponownego uruchamiania.',
    installed: 'Certyfikat zainstalowany',
    remove: 'Usuń',
    removeHelp:
      'Te nazwy znów otrzymają certyfikat KVM. Przeglądarka, która użyła Twojego certyfikatu, przez maksymalnie rok nie otworzy potem KVM pod tymi nazwami; adres nadal działa.',
    removed: 'Certyfikat usunięty',
    valid: 'Ważny do {{date}}',
    expired: 'Wygasł {{date}}',
    untrusted:
      'Żaden publiczny urząd nie potwierdza tego certyfikatu. Jeśli pochodzi z takiego urzędu, w pliku brakuje certyfikatu pośredniego.',
    unusable: 'Nie można użyć plików na KVM: {{error}}',
    https:
      'Aby zmienić certyfikat, otwórz tę stronę przez HTTPS. Przez HTTP klucz prywatny zostałby wysłany bez szyfrowania.',
    config: 'Te pliki są ustawione w server.yaml i można je zmienić tylko tam.',
    files:
      'Aby odnowić certyfikat bez tej strony, podmień te pliki na KVM. Są odczytywane co minutę.'
  },
  th: {
    title: 'ใบรับรอง HTTPS ของคุณเอง',
    intro:
      'เปิดเว็บอินเทอร์เฟซนี้ด้วยชื่อของคุณเอง เช่น kvm.example.com โดยไม่มีคำเตือนจากเบราว์เซอร์',
    scope: 'ที่อยู่ของ KVM ชื่อ .local และการจับคู่ยังใช้ใบรับรองของ KVM',
    chain: 'ใบรับรองพร้อมเชน (PEM)',
    key: 'คีย์ส่วนตัว (PEM)',
    install: 'ติดตั้ง',
    installHelp: 'ใบรับรองจะถูกใช้ทันทีโดยไม่ต้องรีสตาร์ท',
    installed: 'ติดตั้งใบรับรองแล้ว',
    remove: 'ลบ',
    removeHelp:
      'ชื่อเหล่านี้จะกลับไปใช้ใบรับรองของ KVM เบราว์เซอร์ที่เคยใช้ใบรับรองของคุณจะไม่ยอมเปิด KVM ด้วยชื่อเหล่านี้นานสูงสุดหนึ่งปี แต่ยังเปิดด้วยที่อยู่ได้',
    removed: 'ลบใบรับรองแล้ว',
    valid: 'ใช้ได้ถึง {{date}}',
    expired: 'หมดอายุเมื่อ {{date}}',
    untrusted:
      'ไม่มีผู้ออกใบรับรองสาธารณะรายใดยืนยันใบรับรองนี้ หากออกโดยผู้ออกสาธารณะ แสดงว่าไฟล์ขาดใบรับรองตัวกลาง',
    unusable: 'ใช้ไฟล์บน KVM ไม่ได้: {{error}}',
    https:
      'เปิดหน้านี้ผ่าน HTTPS เพื่อเปลี่ยนใบรับรอง หากใช้ HTTP คีย์ส่วนตัวจะถูกส่งโดยไม่เข้ารหัส',
    config: 'ไฟล์เหล่านี้ตั้งค่าไว้ใน server.yaml และเปลี่ยนได้ที่นั่นเท่านั้น',
    files: 'หากต้องการต่ออายุโดยไม่ใช้หน้านี้ ให้แทนที่ไฟล์เหล่านี้บน KVM ระบบจะอ่านใหม่ทุกนาที'
  },
  vi: {
    title: 'Chứng chỉ HTTPS của riêng bạn',
    intro:
      'Mở giao diện web này bằng tên của riêng bạn, ví dụ kvm.example.com, mà không có cảnh báo của trình duyệt.',
    scope: 'Địa chỉ của KVM, tên .local và việc ghép nối vẫn dùng chứng chỉ của KVM.',
    chain: 'Chứng chỉ kèm chuỗi (PEM)',
    key: 'Khóa riêng (PEM)',
    install: 'Cài đặt',
    installHelp: 'Chứng chỉ được dùng ngay, không cần khởi động lại.',
    installed: 'Đã cài chứng chỉ',
    remove: 'Gỡ bỏ',
    removeHelp:
      'Các tên này sẽ dùng lại chứng chỉ của KVM. Trình duyệt từng dùng chứng chỉ của bạn sau đó sẽ từ chối mở KVM bằng các tên này trong tối đa một năm; địa chỉ vẫn hoạt động.',
    removed: 'Đã gỡ chứng chỉ',
    valid: 'Có hiệu lực đến {{date}}',
    expired: 'Đã hết hạn ngày {{date}}',
    untrusted:
      'Không có tổ chức công cộng nào xác nhận chứng chỉ này. Nếu chứng chỉ do tổ chức công cộng cấp thì tệp đang thiếu chứng chỉ trung gian.',
    unusable: 'Không dùng được các tệp trên KVM: {{error}}',
    https:
      'Hãy mở trang này qua HTTPS để thay đổi chứng chỉ. Qua HTTP, khóa riêng sẽ được gửi mà không mã hóa.',
    config: 'Các tệp này được đặt trong server.yaml và chỉ có thể thay đổi ở đó.',
    files:
      'Để gia hạn mà không cần trang này, hãy thay các tệp sau trên KVM. Chúng được đọc lại mỗi phút.'
  },
  zh_tw: {
    title: '你自己的 HTTPS 憑證',
    intro: '用你自己的名稱（例如 kvm.example.com）開啟此網頁介面，瀏覽器不再顯示警告。',
    scope: 'KVM 的位址、.local 名稱和配對仍使用 KVM 憑證。',
    chain: '含憑證鏈的憑證（PEM）',
    key: '私密金鑰（PEM）',
    install: '安裝',
    installHelp: '憑證會立即生效，無須重新啟動。',
    installed: '已安裝憑證',
    remove: '移除',
    removeHelp:
      '這些名稱會重新使用 KVM 憑證。用過你的憑證的瀏覽器之後最長一年內會拒絕以這些名稱開啟 KVM；使用位址仍可開啟。',
    removed: '已移除憑證',
    valid: '有效期至 {{date}}',
    expired: '已於 {{date}} 過期',
    untrusted: '沒有公開的憑證機構確認此憑證。如果它由公開機構簽發，則檔案中缺少中繼憑證。',
    unusable: '無法使用 KVM 上的檔案：{{error}}',
    https: '請透過 HTTPS 開啟此頁面以變更憑證。透過 HTTP 時，私密金鑰會以未加密方式傳送。',
    config: '這些檔案在 server.yaml 中設定，只能在該處變更。',
    files: '若要不透過此頁面續期，請替換 KVM 上的這些檔案，系統每分鐘會重新讀取。'
  },
  fr: {
    title: 'Ton propre certificat HTTPS',
    intro:
      'Ouvre cette interface web sous un nom à toi, par exemple kvm.example.com, sans avertissement du navigateur.',
    scope: 'L’adresse du KVM, les noms en .local et l’association gardent le certificat du KVM.',
    chain: 'Certificat avec sa chaîne (PEM)',
    key: 'Clé privée (PEM)',
    install: 'Installer',
    installHelp: 'Le certificat sert tout de suite, sans redémarrage.',
    installed: 'Certificat installé',
    remove: 'Retirer',
    removeHelp:
      'Ces noms reçoivent à nouveau le certificat du KVM. Un navigateur qui a déjà utilisé ton certificat refusera ensuite d’ouvrir le KVM sous ces noms pendant un an au plus ; son adresse fonctionne toujours.',
    removed: 'Certificat retiré',
    valid: 'Valable jusqu’au {{date}}',
    expired: 'Expiré le {{date}}',
    untrusted:
      'Aucune autorité publique ne confirme ce certificat. S’il vient de l’une d’elles, il manque le certificat intermédiaire dans le fichier.',
    unusable: 'Les fichiers du KVM sont inutilisables : {{error}}',
    https:
      'Ouvre cette page en HTTPS pour changer le certificat. En HTTP, la clé privée partirait sans chiffrement.',
    config: 'Ces fichiers sont indiqués dans server.yaml et ne se changent que là.',
    files:
      'Pour renouveler sans cette page, remplace ces fichiers sur le KVM. Ils sont relus chaque minute.'
  },
  es: {
    title: 'Tu propio certificado HTTPS',
    intro:
      'Abre esta interfaz web con un nombre tuyo, por ejemplo kvm.example.com, sin avisos del navegador.',
    scope:
      'La dirección del KVM, los nombres .local y la vinculación conservan el certificado del KVM.',
    chain: 'Certificado con su cadena (PEM)',
    key: 'Clave privada (PEM)',
    install: 'Instalar',
    installHelp: 'El certificado se usa al momento, sin reiniciar.',
    installed: 'Certificado instalado',
    remove: 'Quitar',
    removeHelp:
      'Estos nombres vuelven a recibir el certificado del KVM. Un navegador que ya haya usado tu certificado se negará después a abrir el KVM con estos nombres durante un año como máximo; su dirección sigue funcionando.',
    removed: 'Certificado quitado',
    valid: 'Válido hasta el {{date}}',
    expired: 'Caducó el {{date}}',
    untrusted:
      'Ninguna autoridad pública confirma este certificado. Si procede de una, falta el certificado intermedio en el archivo.',
    unusable: 'Los archivos del KVM no se pueden usar: {{error}}',
    https:
      'Abre esta página por HTTPS para cambiar el certificado. Por HTTP, la clave privada se enviaría sin cifrar.',
    config: 'Estos archivos están definidos en server.yaml y solo se pueden cambiar allí.',
    files:
      'Para renovarlo sin esta página, sustituye estos archivos en el KVM. Se vuelven a leer cada minuto.'
  },
  zh: {
    title: '你自己的 HTTPS 证书',
    intro: '用你自己的名称（例如 kvm.example.com）打开此网页界面，浏览器不再显示警告。',
    scope: 'KVM 的地址、.local 名称和配对仍使用 KVM 证书。',
    chain: '含证书链的证书（PEM）',
    key: '私钥（PEM）',
    install: '安装',
    installHelp: '证书立即生效，无需重启。',
    installed: '证书已安装',
    remove: '移除',
    removeHelp:
      '这些名称将重新使用 KVM 证书。用过你的证书的浏览器此后最长一年内会拒绝以这些名称打开 KVM；使用地址仍可打开。',
    removed: '证书已移除',
    valid: '有效期至 {{date}}',
    expired: '已于 {{date}} 过期',
    untrusted: '没有公共证书机构确认此证书。如果它由公共机构签发，则文件中缺少中间证书。',
    unusable: '无法使用 KVM 上的文件：{{error}}',
    https: '请通过 HTTPS 打开此页面以更改证书。通过 HTTP 时，私钥会以未加密方式发送。',
    config: '这些文件在 server.yaml 中设置，只能在那里更改。',
    files: '如需不通过此页面续期，请替换 KVM 上的这些文件，系统每分钟会重新读取。'
  },
  pt: {
    title: 'O seu próprio certificado HTTPS',
    intro:
      'Abra esta interface web com um nome seu, por exemplo kvm.example.com, sem avisos do navegador.',
    scope: 'O endereço do KVM, os nomes .local e a associação mantêm o certificado do KVM.',
    chain: 'Certificado com a cadeia (PEM)',
    key: 'Chave privada (PEM)',
    install: 'Instalar',
    installHelp: 'O certificado é usado de imediato, sem reiniciar.',
    installed: 'Certificado instalado',
    remove: 'Remover',
    removeHelp:
      'Estes nomes voltam a receber o certificado do KVM. Um navegador que já tenha usado o seu certificado recusa depois abrir o KVM com estes nomes durante um ano, no máximo; o endereço continua a funcionar.',
    removed: 'Certificado removido',
    valid: 'Válido até {{date}}',
    expired: 'Expirou em {{date}}',
    untrusted:
      'Nenhuma autoridade pública confirma este certificado. Se vier de uma, falta o certificado intermédio no ficheiro.',
    unusable: 'Não é possível usar os ficheiros do KVM: {{error}}',
    https:
      'Abra esta página por HTTPS para alterar o certificado. Por HTTP, a chave privada seria enviada sem encriptação.',
    config: 'Estes ficheiros estão definidos em server.yaml e só podem ser alterados aí.',
    files:
      'Para renovar sem esta página, substitua estes ficheiros no KVM. São lidos de novo a cada minuto.'
  },
  de: {
    title: 'Dein eigenes HTTPS-Zertifikat',
    intro:
      'Öffne dieses Webinterface unter einem eigenen Namen wie kvm.example.com ohne Browserwarnung.',
    scope: 'Die Adresse des KVM, .local-Namen und das Koppeln behalten das KVM-Zertifikat.',
    chain: 'Zertifikat mit Kette (PEM)',
    key: 'Privater Schlüssel (PEM)',
    install: 'Installieren',
    installHelp: 'Das Zertifikat gilt sofort, ohne Neustart.',
    installed: 'Zertifikat installiert',
    remove: 'Entfernen',
    removeHelp:
      'Diese Namen bekommen wieder das KVM-Zertifikat. Ein Browser, der dein Zertifikat schon genutzt hat, öffnet den KVM unter diesen Namen danach bis zu ein Jahr lang nicht mehr; über die Adresse geht es weiterhin.',
    removed: 'Zertifikat entfernt',
    valid: 'Gültig bis {{date}}',
    expired: 'Abgelaufen am {{date}}',
    untrusted:
      'Keine öffentliche Zertifizierungsstelle bestätigt dieses Zertifikat. Falls es von einer stammt, fehlt in der Datei das Zwischenzertifikat.',
    unusable: 'Die Dateien auf dem KVM sind nicht nutzbar: {{error}}',
    https:
      'Öffne diese Seite über HTTPS, um das Zertifikat zu ändern. Über HTTP würde der private Schlüssel unverschlüsselt gesendet.',
    config: 'Diese Dateien sind in server.yaml eingetragen und lassen sich nur dort ändern.',
    files:
      'Zum Erneuern ohne diese Seite ersetze diese Dateien auf dem KVM. Sie werden jede Minute neu gelesen.'
  },
  ru: {
    title: 'Собственный сертификат HTTPS',
    intro:
      'Открывайте этот веб-интерфейс под собственным именем, например kvm.example.com, без предупреждения браузера.',
    scope: 'Для адреса KVM, имён .local и сопряжения остаётся сертификат KVM.',
    chain: 'Сертификат с цепочкой (PEM)',
    key: 'Закрытый ключ (PEM)',
    install: 'Установить',
    installHelp: 'Сертификат начинает действовать сразу, без перезапуска.',
    installed: 'Сертификат установлен',
    remove: 'Удалить',
    removeHelp:
      'Для этих имён снова будет использоваться сертификат KVM. Браузер, который уже использовал ваш сертификат, после этого до года будет отказываться открывать KVM по этим именам; по адресу он по-прежнему доступен.',
    removed: 'Сертификат удалён',
    valid: 'Действует до {{date}}',
    expired: 'Истёк {{date}}',
    untrusted:
      'Ни один общедоступный центр сертификации не подтверждает этот сертификат. Если он выдан таким центром, в файле не хватает промежуточного сертификата.',
    unusable: 'Файлы на KVM непригодны: {{error}}',
    https:
      'Чтобы изменить сертификат, откройте эту страницу по HTTPS. По HTTP закрытый ключ был бы отправлен без шифрования.',
    config: 'Эти файлы заданы в server.yaml, изменить их можно только там.',
    files:
      'Чтобы обновлять сертификат без этой страницы, замените эти файлы на KVM. Они перечитываются каждую минуту.'
  },
  uk: {
    title: 'Власний сертифікат HTTPS',
    intro:
      'Відкривайте цей вебінтерфейс під власним іменем, наприклад kvm.example.com, без попередження браузера.',
    scope: 'Для адреси KVM, імен .local і зв’язування залишається сертифікат KVM.',
    chain: 'Сертифікат із ланцюжком (PEM)',
    key: 'Закритий ключ (PEM)',
    install: 'Встановити',
    installHelp: 'Сертифікат діє одразу, без перезапуску.',
    installed: 'Сертифікат встановлено',
    remove: 'Видалити',
    removeHelp:
      'Для цих імен знову використовуватиметься сертифікат KVM. Браузер, який уже використовував ваш сертифікат, після цього до року відмовлятиметься відкривати KVM за цими іменами; за адресою він і далі доступний.',
    removed: 'Сертифікат видалено',
    valid: 'Діє до {{date}}',
    expired: 'Термін дії минув {{date}}',
    untrusted:
      'Жоден загальнодоступний центр сертифікації не підтверджує цей сертифікат. Якщо його видав такий центр, у файлі бракує проміжного сертифіката.',
    unusable: 'Файли на KVM непридатні: {{error}}',
    https:
      'Щоб змінити сертифікат, відкрийте цю сторінку через HTTPS. Через HTTP закритий ключ було б надіслано без шифрування.',
    config: 'Ці файли задано в server.yaml, змінити їх можна лише там.',
    files:
      'Щоб поновлювати сертифікат без цієї сторінки, замініть ці файли на KVM. Вони перечитуються щохвилини.'
  },
  ja: {
    title: '独自の HTTPS 証明書',
    intro:
      'kvm.example.com のような独自の名前で、この Web インターフェースをブラウザの警告なしで開けます。',
    scope: 'KVM のアドレス、.local の名前、デバイスの登録には引き続き KVM の証明書を使用します。',
    chain: 'チェーンを含む証明書（PEM）',
    key: '秘密鍵（PEM）',
    install: 'インストール',
    installHelp: '再起動せずにすぐ使用されます。',
    installed: '証明書をインストールしました',
    remove: '削除',
    removeHelp:
      'これらの名前には再び KVM の証明書が使われます。独自の証明書を使用したことのあるブラウザは、その後最長 1 年間、これらの名前で KVM を開けなくなります。アドレスでは引き続き開けます。',
    removed: '証明書を削除しました',
    valid: '有効期限：{{date}}',
    expired: '{{date}} に期限切れ',
    untrusted:
      'この証明書を確認する公的な認証局がありません。公的な認証局が発行したものであれば、ファイルに中間証明書が含まれていません。',
    unusable: 'KVM 上のファイルを使用できません：{{error}}',
    https:
      '証明書を変更するには、このページを HTTPS で開いてください。HTTP では秘密鍵が暗号化されずに送信されます。',
    config: 'これらのファイルは server.yaml で設定されており、変更はそこでのみ可能です。',
    files:
      'このページを使わずに更新するには、KVM 上の次のファイルを置き換えてください。1 分ごとに読み直されます。'
  }
};

export default function ownCertificateMessages(language: string): OwnCertificateMessages {
  return locales[language] ?? en;
}
