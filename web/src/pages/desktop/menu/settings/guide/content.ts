// Wiki de Rigel (04/12) : ce que Rigel ajoute au firmware de Sipeed, le
// comparatif avec Sipeed, chaque outil de la page KVM, chaque page des
// Réglages, puis chaque app Rigel. En français et en
// anglais ; les autres langues lisent l'anglais. Le texte décrit ce que le
// code fait, sans promesse : une fonction qui demande un réglage le dit.

// beta : codé, pas encore vérifié sur le boîtier ; le badge le dit tant que
// le test n'est pas fait.
export type GuideItem = { title: string; text: string; rigel?: boolean; beta?: boolean };
// Ligne du comparatif : ce que fait Sipeed 0.2.7, ce que fait Rigel.
export type CompareRow = { feature: string; sipeed: string; rigel: string };
export type GuideSection = {
  id: string;
  title: string;
  intro?: string;
  items: GuideItem[];
  rows?: CompareRow[];
};

const en: GuideSection[] = [
  {
    id: 'rigel',
    title: 'What Rigel adds to Sipeed',
    intro:
      'Rigel is built on Sipeed NanoKVM-Go 0.2.7 and keeps everything Sipeed does. Everything below exists only in Rigel.',
    items: [
      {
        title: 'Name of the device on the cable',
        text: 'The KVM recognises what is plugged in (MacBook Pro, iPad, iPhone, Windows PC) from its USB network address, its DHCP name and Bonjour, and shows it on its screen and in Settings, About.'
      },
      {
        title: 'Read text from the screen',
        text: 'Text button on the KVM page: draw a box on the picture, the KVM reads it with its own NPU (nothing leaves the KVM). Copy it, type it on the computer, or watch it.',
        beta: true
      },
      {
        title: 'Macros',
        text: 'Saved shortcuts and texts played by the KVM keyboard, also in the BIOS, GRUB or a disk password screen. Lightning button on the KVM page, Macros app on the KVM screen.',
        beta: true
      },
      {
        title: 'Scenarios',
        text: 'Steps played while looking at the screen: keys, text, click, wait until an area changes, settles, or shows a text. Works on any device on the cable.',
        beta: true
      },
      {
        title: 'Screen watchers',
        text: 'An area of the screen watched in the background: an alert when it changes, stops changing, shows or loses a text (export finished, build done, error window). It can also play a macro, here or on another KVM, or start a scenario.',
        beta: true
      },
      {
        title: 'Connection quality',
        text: 'Pulse button on the KVM page: frames per second, bitrate, lost packets, jitter, round trip and decoding time, every second.',
        beta: true
      },
      {
        title: 'Safer mouse',
        text: 'Double-click the picture to take control, press Esc twice to give it back. Leaving the picture keeps control. A mouse that runs away in a loop is detected and stopped.'
      },
      {
        title: 'Activity log kept on the KVM',
        text: 'Requests, keyboard and mouse counts (keys are never recorded), video, USB, power, temperature and clock changes, kept 3 days and across restarts. Settings, Journal.'
      },
      {
        title: 'Mac link through the cable',
        text: 'Clipboard both ways, sending and receiving files, the AI trust level, and a one-time Mac setup typed by the KVM. Settings, Mac link.'
      },
      {
        title: 'Keyboard layouts',
        text: 'Paste and AI typing use the layout of the computer (AZERTY Mac included), with a test line to compare.'
      },
      {
        title: 'Rigel touchscreen interface',
        text: 'Home screen with the device name, clock or dashboard, pages for devices, AI and memory, alerts, a screen code, and a switch back to the Sipeed interface.'
      },
      {
        title: 'Monitoring of the Mac',
        text: 'Every minute through the cable: reachable, restarted, battery, disk, frozen screen; Away mode alerts with a screenshot. Scheduled tasks and a wake signal.'
      },
      {
        title: 'Rigel apps',
        text: 'A second app catalogue (github.com/emmgr23/rigel-apps) above Sipeed’s. Rigel apps can run in the background, add a web page or AI tools, and declare what they need.'
      },
      {
        title: 'Extra AI tools',
        text: 'Besides Sipeed’s MCP tools: run a command on the Mac, act and wait for the screen, read the screen text, play macros and scenarios, Mac clipboard and interface.'
      },
      {
        title: 'Diagnostic and settings backup',
        text: 'Settings, About: network, router, Internet, video, USB, computer, storage, text reader and Bluetooth. Settings, Update: save and restore all Rigel settings (no password, no key), and download a copy of the installed Rigel firmware, to install again with Offline update if another firmware replaces it.',
        beta: true
      },
      {
        title: 'Updates that stay Rigel',
        text: 'Check for Updates looks at Rigel’s own releases, never Sipeed’s. When Sipeed publishes a newer version, Rigel says so: installing Sipeed’s package would remove Rigel.'
      },
      {
        title: 'Bluetooth keyboard and mouse',
        text: 'Settings, Bluetooth: the KVM becomes a Bluetooth keyboard and mouse for a second device (tablet, TV, another computer). Pairing stays open 2 minutes; a paired device comes back without pairing again. Keyboard and mouse go to Bluetooth only while a device is connected.',
        beta: true
      },
      {
        title: 'Several drives at once',
        text: 'Settings, USB drives and webcam: up to 3 drives besides the Storage menu one, each with its own .iso or .img image (the installer on one, the drivers on another). They cost no extra USB endpoint.',
        beta: true
      },
      {
        title: 'USB webcam',
        text: 'The camera of the browser becomes a USB webcam of the computer (MJPEG, 1280x720 or 640x480). It needs the USB webcam function in the kernel and two free USB endpoints. Measured on 8 December 2026: the NanoKVM Go+ kernel (4.19.125) has no USB webcam function, so the webcam cannot work on it; the page says so.',
        beta: true
      },
      {
        title: 'Screen recording',
        text: 'Record button on the KVM page: the browser records the picture it receives and downloads an MP4 or WebM file. Nothing is written on the KVM.',
        beta: true
      },
      {
        title: 'Correct colors',
        text: 'Colors button on the KVM page: fixes a washed-out picture (limited range shown as full) or shifted colors (BT.601 and BT.709 mixed up), in the browser.',
        beta: true
      },
      {
        title: 'Updates on trial',
        text: 'A new version is kept once it has run well for 90 s. Otherwise the KVM installs the previous version again after 5 minutes, from the copy Sipeed keeps. Settings, Update shows the state.',
        beta: true
      },
      {
        title: 'App testing by the AI',
        text: 'The AI connected to the KVM (MCP) tests an app on the iPhone, iPad or computer and writes a report step by step, with a screenshot of each step and a verdict. Settings, Test reports; download as one web page.',
        beta: true
      },
      {
        title: 'Install autopilot',
        text: 'Scenario steps for installing a system: tap (a boot key repeated at power on), hold (a key held, such as Option on a Mac), drive (an image put in an extra drive), then wait for a text on the screen.',
        beta: true
      },
      {
        title: 'KVM fleet',
        text: 'Several Rigel KVMs, each on its own computer, talk to each other: see the other screens, type there, send text read on this screen to another computer, a watcher that plays a macro on another KVM, AI tools for all of them. Requests are signed with a shared fleet key.',
        beta: true
      },
      {
        title: 'Pairing with KVM Remote',
        text: 'A QR code on the KVM screen pairs the iPhone and iPad app, with the KVM certificate checked. Settings, Paired devices.'
      },
      {
        title: 'Wi-Fi on the KVM screen',
        text: 'Wi-Fi, Choose a network: the list of networks, a phone-style keypad for the password, and a return to the previous network if the password is wrong. Saved networks: connect again without the password, or forget one.',
        rigel: true
      },
      {
        title: 'Orion base',
        text: 'Kernel and device tree built from Sipeed’s sources: the kernel log is kept across a reset, a frozen system restarts by itself, and a KVM that is not ready 120 s after power on writes what it was waiting for and restarts. Settings, About, Orion base.',
        rigel: true
      },
      {
        title: 'Storage check',
        text: 'Every day, a fingerprint of every system file is compared with the one taken at installation; a file that differs is read again from the disk before it is called damaged. Settings, About.',
        rigel: true,
        beta: true
      }
    ]
  },
  {
    id: 'compare',
    title: 'Sipeed and Rigel compared',
    intro:
      'Sipeed NanoKVM-Go 0.2.7 against Rigel. “Being tested” in the guide marks what is written but not yet checked on the KVM.',
    items: [],
    rows: [
      {
        feature: 'Video H.264 and H.265 in the browser (WebRTC and direct)',
        sipeed: 'Yes',
        rigel: 'Yes'
      },
      { feature: 'Keyframe on demand and low playout delay', sipeed: 'Yes', rigel: 'Yes' },
      {
        feature: 'Keyboard, relative and absolute mouse, stylus, touchscreen',
        sipeed: 'Yes',
        rigel: 'Yes'
      },
      {
        feature: 'Virtual USB drive',
        sipeed: 'One image at a time',
        rigel: 'Up to 4 at once (1 + 3)'
      },
      { feature: 'Microphone and computer sound', sipeed: 'Yes', rigel: 'Yes' },
      {
        feature: 'Remote access (Tailscale, ZeroTier, NetBird, frp, Cloudflare Tunnel)',
        sipeed: 'Yes',
        rigel: 'Yes'
      },
      {
        feature: 'MCP server for the AI, Memory Fabric, Screen Timelapse',
        sipeed: 'Yes',
        rigel: 'Yes, with more AI tools'
      },
      { feature: 'App catalogue', sipeed: 'Sipeed', rigel: 'Sipeed and Rigel' },
      {
        feature: 'Touchscreen interface',
        sipeed: 'Sipeed',
        rigel: 'Rigel, switch back to Sipeed possible'
      },
      { feature: 'Name of the device on the cable', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Read text from the screen (NPU)', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Macros, scenarios, screen watchers', sipeed: 'No', rigel: 'Yes' },
      {
        feature: 'Install autopilot (boot keys, drives, waiting for text)',
        sipeed: 'No',
        rigel: 'Yes'
      },
      { feature: 'Connection quality panel', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Bluetooth keyboard and mouse', sipeed: 'No', rigel: 'Yes' },
      {
        feature: 'USB webcam from the browser',
        sipeed: 'No',
        rigel: 'Not on the Go+ (no webcam function in its kernel)'
      },
      { feature: 'Real-time screen recording', sipeed: 'Timelapse only', rigel: 'Yes' },
      { feature: 'Color correction', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Updates on trial with automatic return', sipeed: 'No', rigel: 'Yes' },
      { feature: 'App test reports by the AI', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Fleet of KVMs talking to each other', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Mac link (clipboard, files, monitoring, tasks)', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Keyboard layouts for paste and AI typing', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Activity log kept 3 days', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Settings guide', sipeed: 'No', rigel: 'Yes' },
      { feature: 'Kernel log kept across a reset', sipeed: 'No', rigel: 'Yes (Orion)' },
      {
        feature: 'Start-up guard (restart instead of staying stuck)',
        sipeed: 'No',
        rigel: 'Yes (Orion)'
      },
      { feature: 'Daily storage check', sipeed: 'No', rigel: 'Yes' }
    ]
  },
  {
    id: 'kvm',
    title: 'KVM page',
    items: [
      {
        title: 'Take control',
        text: 'Double-click the picture, then move and click as usual. Esc twice gives control back.',
        rigel: true
      },
      {
        title: 'Text',
        text: 'Draw a box on the picture to read its text, then Copy, Type on the computer, Watch this text, Watch this zone, or type it on the computer of another KVM of the fleet.',
        rigel: true
      },
      {
        title: 'Connection',
        text: 'Opens the connection quality panel at the top right.',
        rigel: true
      },
      {
        title: 'Macros',
        text: 'Plays one of your macros; the button at the bottom opens Settings, Automations.',
        rigel: true
      },
      {
        title: 'Record',
        text: 'Records the picture received by this browser; a red dot and the duration while recording. Stop downloads the video.',
        rigel: true,
        beta: true
      },
      {
        title: 'Colors',
        text: 'Range (full, or limited shown as full) and color matrix (BT.601 or BT.709 mixed up). Kept by this browser.',
        rigel: true,
        beta: true
      },
      {
        title: 'Keyboard',
        text: 'Paste text as keystrokes, shortcuts, virtual keyboard, leader key.'
      },
      {
        title: 'Mouse',
        text: 'Absolute or relative mode, pointer profiles (absolute, stylus, touchscreen), calibration.'
      },
      {
        title: 'Storage, Script, Terminal, Wake-on-LAN',
        text: 'Virtual USB drive, scripts on the KVM, KVM terminal, wake a computer on the network (Sipeed).'
      },
      {
        title: 'Microphone and volume',
        text: 'Your microphone as the computer’s microphone, sound of the computer (Sipeed).'
      },
      {
        title: 'iPhone',
        text: 'iOS shows a mouse pointer only with AssistiveTouch: on the iPhone, Settings, Accessibility, Touch, AssistiveTouch. If the pointer does not follow, use the relative mouse mode.'
      }
    ]
  },
  {
    id: 'settings',
    title: 'Settings, page by page',
    items: [
      {
        title: 'General',
        text: 'Language, theme, page title, date and time, menu bar.'
      },
      {
        title: 'Video',
        text: 'Video mode, quality, frame rate, bitrate, EDID of the picture sent to the browser, HDMI capture (Sipeed).'
      },
      {
        title: 'KVM screen',
        text: 'Brightness, standby, orientation, theme, home screen, language and code of the KVM touchscreen; switch to the Sipeed interface.',
        rigel: true
      },
      {
        title: 'Network',
        text: 'Wi-Fi and Wi-Fi preset, SSH, mDNS.'
      },
      {
        title: 'Remote access',
        text: 'Tailscale, ZeroTier, NetBird, frp, Cloudflare Tunnel (Sipeed).'
      },
      {
        title: 'Keyboard and mouse',
        text: 'Mouse jiggler, Finger Robot (its engineering panel folded), Bluetooth keyboard and mouse: pairing, where keyboard and mouse go, paired devices.',
        rigel: true
      },
      {
        title: 'USB',
        text: 'Extra drives (0 to 3) and their image, USB webcam, virtual disk, virtual network card, virtual audio.',
        rigel: true
      },
      {
        title: 'Mac',
        text: 'SSH key for the Mac, test, clipboard, files, AI trust level, keyboard layout.',
        rigel: true
      },
      {
        title: 'Monitoring',
        text: 'Away mode, alerts and screenshots, scheduled tasks, wake the Mac.',
        rigel: true
      },
      {
        title: 'AI',
        text: 'MCP server, Memory Fabric and Screen Timelapse (Sipeed).'
      },
      {
        title: 'Automations',
        text: 'Macros, screen watchers (with an action: macro here or on another KVM, scenario) and scenarios (with the install autopilot steps tap, hold and drive).',
        rigel: true
      },
      {
        title: 'Apps',
        text: 'Rigel and Sipeed catalogues, search, install, update, background services.',
        rigel: true
      },
      {
        title: 'KVM fleet',
        text: 'Name of this KVM, fleet key (create, copy, paste), other KVMs with a thumbnail of their screen and text to type there.',
        rigel: true
      },
      {
        title: 'Paired devices',
        text: 'iPhones, iPads and Macs paired with KVM Remote, certificate.',
        rigel: true
      },
      {
        title: 'Account',
        text: 'Password, two-factor authentication, protected actions (Sipeed).'
      },
      {
        title: 'Updates',
        text: 'Rigel releases, offline update, signature check, settings backup, state of the update on trial.'
      },
      {
        title: 'Log',
        text: 'Live, Today and the previous days; Copy copies the Live and empties it. Below: test reports written by the AI when it tests an app through the KVM.',
        rigel: true
      },
      {
        title: 'Advanced',
        text: 'Static IP, USB identity, swap, low power, boot string, restart (Sipeed).'
      },
      {
        title: 'About',
        text: 'Versions, the device on the cable, hostname, Orion base, storage check, diagnostic, links.'
      }
    ]
  },
  {
    id: 'apps',
    title: 'Rigel apps, one by one',
    intro:
      'Installed from Settings, Apps (Rigel catalogue). Each one shows a page on the KVM touchscreen; most also give tools to the AI. The ones that use the Mac need the Mac link.',
    items: [
      {
        title: 'Macros',
        text: 'Your macros from Settings, Automations as buttons on the KVM touchscreen, six per page; a tap plays one on the computer, BIOS included. Six macOS shortcuts until you save your own.'
      },
      {
        title: 'Troubleshoot',
        text: 'For a slow or broken Mac. AI tools: health summary (macOS version, uptime, disk, memory, battery, heat), heaviest processes, recent errors of the system log, crash and panic reports.'
      },
      {
        title: 'Diagnostic',
        text: 'The KVM self-check on its touchscreen: network, router, DNS, internet, HDMI input, USB link, computer on the cable, storage, one line each. Also an AI tool.'
      },
      {
        title: 'Mac Files',
        text: 'Browse folders, read text files and find files by name (Spotlight) on the Mac, from a web page or by the AI. Read only.'
      },
      {
        title: 'QR Code',
        text: 'Shows a QR code on the KVM screen to scan with a phone: a text sent by the AI (link, Wi-Fi password, code) or the Mac clipboard.'
      },
      {
        title: 'Recipes',
        text: 'Named sequences of Mac commands the AI can list and run (updates check, backup status, network check); a failing command stops the recipe. Add your own in the app settings.'
      },
      {
        title: 'Keychain',
        text: 'Lets the AI check whether the Mac keychain has an item for a service, and read one password only after you touch Allow on the KVM screen within 30 seconds.'
      }
    ]
  }
];

const fr: GuideSection[] = [
  {
    id: 'rigel',
    title: 'Ce que Rigel ajoute à Sipeed',
    intro:
      'Rigel est construit sur NanoKVM-Go 0.2.7 de Sipeed et garde tout ce que fait Sipeed. Tout ce qui suit n’existe que dans Rigel.',
    items: [
      {
        title: 'Nom de l’appareil branché',
        text: 'Le KVM reconnaît ce qui est branché (MacBook Pro, iPad, iPhone, PC Windows) par son adresse sur le réseau USB, son nom DHCP et Bonjour, et l’affiche sur son écran et dans Réglages, À propos.'
      },
      {
        title: 'Lire le texte de l’écran',
        text: 'Bouton Texte de la page KVM : tracez un cadre sur l’image, le KVM le lit avec son propre NPU (rien ne sort du KVM). Copiez-le, tapez-le sur l’ordinateur, ou surveillez-le.',
        beta: true
      },
      {
        title: 'Macros',
        text: 'Raccourcis et textes enregistrés, joués par le clavier du KVM, aussi dans le BIOS, GRUB ou un écran de mot de passe de disque. Bouton éclair de la page KVM, app Macros sur l’écran du KVM.',
        beta: true
      },
      {
        title: 'Scénarios',
        text: 'Des étapes jouées en regardant l’écran : touches, texte, clic, attendre qu’une zone change, se stabilise ou affiche un texte. Sur tout appareil branché.',
        beta: true
      },
      {
        title: 'Guetteurs d’écran',
        text: 'Une zone de l’écran surveillée en arrière-plan : alerte quand elle change, cesse de changer, affiche ou perd un texte (export fini, compilation terminée, fenêtre d’erreur). Il peut aussi jouer une macro, ici ou sur un autre KVM, ou lancer un scénario.',
        beta: true
      },
      {
        title: 'Qualité de connexion',
        text: 'Bouton pouls de la page KVM : images par seconde, débit, paquets perdus, gigue, aller-retour et temps de décodage, chaque seconde.',
        beta: true
      },
      {
        title: 'Souris plus sûre',
        text: 'Double-clic sur l’image pour prendre la main, Échap deux fois pour la rendre. Sortir de l’image garde la main. Une souris qui part en boucle est repérée et arrêtée.'
      },
      {
        title: 'Journal d’activité gardé sur le KVM',
        text: 'Requêtes, nombre de frappes et de mouvements (jamais les touches), vidéo, USB, alimentation, température et sauts d’horloge, gardés 3 jours et après un redémarrage. Réglages, Journal.'
      },
      {
        title: 'Lien avec le Mac par le câble',
        text: 'Presse-papiers dans les deux sens, envoi et réception de fichiers, niveau de confiance de l’IA, et réglage du Mac tapé une fois par le KVM. Réglages, Lien Mac.'
      },
      {
        title: 'Dispositions clavier',
        text: 'Coller et la frappe de l’IA suivent la disposition de l’ordinateur (AZERTY Mac compris), avec une ligne de test pour comparer.'
      },
      {
        title: 'Interface tactile Rigel',
        text: 'Accueil avec le nom de l’appareil, horloge ou tableau de bord, pages Appareils, IA et Mémoire, alertes, code de l’écran, et retour à l’interface de Sipeed.'
      },
      {
        title: 'Surveillance du Mac',
        text: 'Chaque minute par le câble : joignable, redémarrage, batterie, disque, écran figé ; le mode Absence alerte avec une capture. Tâches planifiées et signal de réveil.'
      },
      {
        title: 'Apps Rigel',
        text: 'Un second catalogue (github.com/emmgr23/rigel-apps) au-dessus de celui de Sipeed. Les apps Rigel peuvent tourner en arrière-plan, ajouter une page web ou des outils pour l’IA, et déclarent ce qu’elles demandent.'
      },
      {
        title: 'Outils IA en plus',
        text: 'En plus des outils MCP de Sipeed : lancer une commande sur le Mac, agir et attendre l’écran, lire le texte de l’écran, jouer macros et scénarios, presse-papiers et interface du Mac.'
      },
      {
        title: 'Diagnostic et sauvegarde des réglages',
        text: 'Réglages, À propos : réseau, box, Internet, vidéo, USB, ordinateur, stockage, lecteur de texte et Bluetooth. Réglages, Mise à jour : enregistrer et restaurer tous les réglages Rigel (ni mot de passe, ni clé), et télécharger une copie du firmware Rigel installé, à réinstaller avec Mise à jour hors ligne si un autre firmware le remplace.',
        beta: true
      },
      {
        title: 'Des mises à jour qui restent Rigel',
        text: 'Rechercher les mises à jour regarde les versions de Rigel, jamais celles de Sipeed. Quand Sipeed publie une version plus récente, Rigel le dit : installer le paquet de Sipeed enlèverait Rigel.'
      },
      {
        title: 'Clavier et souris Bluetooth',
        text: 'Réglages, Bluetooth : le KVM devient un clavier et une souris Bluetooth pour un second appareil (tablette, téléviseur, autre ordinateur). L’appairage reste ouvert 2 minutes ; un appareil appairé revient sans nouvel appairage. Le clavier et la souris passent en Bluetooth seulement quand un appareil est relié.',
        beta: true
      },
      {
        title: 'Plusieurs lecteurs à la fois',
        text: 'Réglages, Lecteurs USB et webcam : jusqu’à 3 lecteurs en plus de celui du menu Stockage, chacun avec son image .iso ou .img (l’installateur sur l’un, les pilotes sur l’autre). Ils ne prennent aucun point d’accès USB de plus.',
        beta: true
      },
      {
        title: 'Webcam USB',
        text: 'La caméra du navigateur devient une webcam USB de l’ordinateur (MJPEG, 1280x720 ou 640x480). Il faut la fonction webcam USB dans le noyau et deux points d’accès USB libres. Mesuré le 8 décembre 2026 : le noyau du NanoKVM Go+ (4.19.125) n’a pas de fonction webcam USB, la webcam ne peut donc pas y marcher ; la page le dit.',
        beta: true
      },
      {
        title: 'Enregistrement de l’écran',
        text: 'Bouton Enregistrer de la page KVM : le navigateur enregistre l’image qu’il reçoit et télécharge un fichier MP4 ou WebM. Rien n’est écrit sur le KVM.',
        beta: true
      },
      {
        title: 'Couleurs justes',
        text: 'Bouton Couleurs de la page KVM : corrige une image terne (plage limitée affichée en pleine) ou des couleurs décalées (BT.601 et BT.709 confondus), dans le navigateur.',
        beta: true
      },
      {
        title: 'Mises à jour à l’essai',
        text: 'Une nouvelle version est gardée quand elle a bien tourné 90 s. Sinon, le KVM réinstalle la version d’avant au bout de 5 minutes, à partir de la copie que garde Sipeed. Réglages, Mise à jour montre l’état.',
        beta: true
      },
      {
        title: 'Test d’apps par l’IA',
        text: 'L’IA reliée au KVM (MCP) teste une app sur l’iPhone, l’iPad ou l’ordinateur et écrit un rapport étape par étape, avec une capture de chaque étape et un verdict. Réglages, Rapports de test ; téléchargeable en une page web.',
        beta: true
      },
      {
        title: 'Pilote d’installation',
        text: 'Étapes de scénario pour installer un système : tap (une touche de démarrage répétée à l’allumage), hold (une touche maintenue, comme Option sur un Mac), drive (une image mise dans un lecteur supplémentaire), puis attendre un texte à l’écran.',
        beta: true
      },
      {
        title: 'Flotte de KVM',
        text: 'Plusieurs KVM Rigel, chacun sur son ordinateur, se parlent : voir les autres écrans, taper chez eux, envoyer le texte lu sur cet écran vers un autre ordinateur, un guetteur qui joue une macro sur un autre KVM, des outils IA pour tous. Les requêtes sont signées par une clé de flotte commune.',
        beta: true
      },
      {
        title: 'Appairage avec KVM Remote',
        text: 'Un QR code sur l’écran du KVM appaire l’app iPhone et iPad, avec vérification du certificat du KVM. Réglages, Appareils associés.'
      },
      {
        title: 'Wi-Fi sur l’écran du KVM',
        text: 'Wi-Fi, Choisir un réseau : la liste des réseaux, un pavé de téléphone pour le mot de passe, et le retour au réseau d’avant si le mot de passe est faux. Réseaux enregistrés : se reconnecter sans le mot de passe, ou en oublier un.',
        rigel: true
      },
      {
        title: 'Base Orion',
        text: 'Noyau et arbre de périphériques construits depuis les sources de Sipeed : le journal du noyau survit à une remise à zéro, un système figé redémarre seul, et un KVM qui n’est pas prêt 120 s après la mise sous tension note ce qu’il attendait et redémarre. Réglages, À propos, Base Orion.',
        rigel: true
      },
      {
        title: 'Contrôle du stockage',
        text: 'Chaque jour, l’empreinte de chaque fichier du système est comparée à celle prise à l’installation ; un fichier différent est relu depuis le disque avant d’être dit abîmé. Réglages, À propos.',
        rigel: true,
        beta: true
      }
    ]
  },
  {
    id: 'compare',
    title: 'Sipeed et Rigel comparés',
    intro:
      'NanoKVM-Go 0.2.7 de Sipeed face à Rigel. « En test » dans le guide signale ce qui est écrit mais pas encore vérifié sur le KVM.',
    items: [],
    rows: [
      {
        feature: 'Vidéo H.264 et H.265 dans le navigateur (WebRTC et direct)',
        sipeed: 'Oui',
        rigel: 'Oui'
      },
      { feature: 'Image clé à la demande et faible délai de lecture', sipeed: 'Oui', rigel: 'Oui' },
      {
        feature: 'Clavier, souris relative et absolue, stylet, écran tactile',
        sipeed: 'Oui',
        rigel: 'Oui'
      },
      {
        feature: 'Lecteur USB virtuel',
        sipeed: 'Une image à la fois',
        rigel: 'Jusqu’à 4 à la fois (1 + 3)'
      },
      { feature: 'Micro et son de l’ordinateur', sipeed: 'Oui', rigel: 'Oui' },
      {
        feature: 'Accès à distance (Tailscale, ZeroTier, NetBird, frp, Cloudflare Tunnel)',
        sipeed: 'Oui',
        rigel: 'Oui'
      },
      {
        feature: 'Serveur MCP pour l’IA, Memory Fabric, Screen Timelapse',
        sipeed: 'Oui',
        rigel: 'Oui, avec plus d’outils IA'
      },
      { feature: 'Catalogue d’apps', sipeed: 'Sipeed', rigel: 'Sipeed et Rigel' },
      { feature: 'Interface tactile', sipeed: 'Sipeed', rigel: 'Rigel, retour à Sipeed possible' },
      { feature: 'Nom de l’appareil branché', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Lire le texte de l’écran (NPU)', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Macros, scénarios, guetteurs d’écran', sipeed: 'Non', rigel: 'Oui' },
      {
        feature: 'Pilote d’installation (touches de démarrage, lecteurs, attente d’un texte)',
        sipeed: 'Non',
        rigel: 'Oui'
      },
      { feature: 'Panneau de qualité de connexion', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Clavier et souris Bluetooth', sipeed: 'Non', rigel: 'Oui' },
      {
        feature: 'Webcam USB depuis le navigateur',
        sipeed: 'Non',
        rigel: 'Pas sur le Go+ (pas de fonction webcam dans son noyau)'
      },
      {
        feature: 'Enregistrement de l’écran en temps réel',
        sipeed: 'Accéléré seulement',
        rigel: 'Oui'
      },
      { feature: 'Correction des couleurs', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Mises à jour à l’essai avec retour automatique', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Rapports de test d’apps par l’IA', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Flotte de KVM qui se parlent', sipeed: 'Non', rigel: 'Oui' },
      {
        feature: 'Lien avec le Mac (presse-papiers, fichiers, surveillance, tâches)',
        sipeed: 'Non',
        rigel: 'Oui'
      },
      {
        feature: 'Dispositions clavier pour Coller et la frappe de l’IA',
        sipeed: 'Non',
        rigel: 'Oui'
      },
      { feature: 'Journal d’activité gardé 3 jours', sipeed: 'Non', rigel: 'Oui' },
      { feature: 'Guide des réglages', sipeed: 'Non', rigel: 'Oui' },
      {
        feature: 'Journal du noyau gardé après une remise à zéro',
        sipeed: 'Non',
        rigel: 'Oui (Orion)'
      },
      {
        feature: 'Gardien du démarrage (redémarre au lieu de rester bloqué)',
        sipeed: 'Non',
        rigel: 'Oui (Orion)'
      },
      { feature: 'Contrôle quotidien du stockage', sipeed: 'Non', rigel: 'Oui' }
    ]
  },
  {
    id: 'kvm',
    title: 'Page KVM',
    items: [
      {
        title: 'Prendre la main',
        text: 'Double-clic sur l’image, puis déplacez et cliquez comme d’habitude. Échap deux fois rend la main.',
        rigel: true
      },
      {
        title: 'Texte',
        text: 'Tracez un cadre sur l’image pour lire son texte, puis Copier, Taper sur l’ordinateur, Surveiller ce texte, Surveiller cette zone, ou le taper sur l’ordinateur d’un autre KVM de la flotte.',
        rigel: true
      },
      {
        title: 'Connexion',
        text: 'Ouvre le panneau de qualité de la connexion en haut à droite.',
        rigel: true
      },
      {
        title: 'Macros',
        text: 'Joue une de vos macros ; le bouton du bas ouvre Réglages, Automatisations.',
        rigel: true
      },
      {
        title: 'Enregistrer',
        text: 'Enregistre l’image reçue par ce navigateur ; un point rouge et la durée pendant l’enregistrement. Arrêter télécharge la vidéo.',
        rigel: true,
        beta: true
      },
      {
        title: 'Couleurs',
        text: 'Plage (pleine, ou limitée affichée en pleine) et matrice de couleurs (BT.601 ou BT.709 confondus). Gardé par ce navigateur.',
        rigel: true,
        beta: true
      },
      {
        title: 'Clavier',
        text: 'Coller du texte en frappes, raccourcis, clavier virtuel, touche de commande.'
      },
      {
        title: 'Souris',
        text: 'Mode absolu ou relatif, profils de pointeur (absolu, stylet, écran tactile), calibrage.'
      },
      {
        title: 'Stockage, Script, Terminal, Réveil réseau',
        text: 'Clé USB virtuelle, scripts sur le KVM, terminal du KVM, réveil d’un ordinateur sur le réseau (Sipeed).'
      },
      {
        title: 'Micro et volume',
        text: 'Votre micro devient celui de l’ordinateur, son de l’ordinateur (Sipeed).'
      },
      {
        title: 'iPhone',
        text: 'iOS n’affiche un pointeur de souris qu’avec AssistiveTouch : sur l’iPhone, Réglages, Accessibilité, Toucher, AssistiveTouch. Si le pointeur ne suit pas, passez la souris en mode relatif.'
      }
    ]
  },
  {
    id: 'settings',
    title: 'Les réglages, page par page',
    items: [
      {
        title: 'Général',
        text: 'Langue, thème, titre de la page, date et heure, barre de menu.'
      },
      {
        title: 'Vidéo',
        text: 'Mode vidéo, qualité, images par seconde, débit, EDID de l’image envoyée au navigateur, capture HDMI (Sipeed).'
      },
      {
        title: 'Écran du KVM',
        text: 'Luminosité, mise en veille, orientation, thème, accueil, langue et code de l’écran tactile ; retour à l’interface de Sipeed.',
        rigel: true
      },
      {
        title: 'Réseau',
        text: 'Wi-Fi et réseau Wi-Fi préréglé, SSH, mDNS.'
      },
      {
        title: 'Accès à distance',
        text: 'Tailscale, ZeroTier, NetBird, frp, Cloudflare Tunnel (Sipeed).'
      },
      {
        title: 'Clavier et souris',
        text: 'Anti-veille de la souris, robot doigt (son panneau technique replié), clavier et souris Bluetooth : appairage, où vont le clavier et la souris, appareils appairés.',
        rigel: true
      },
      {
        title: 'USB',
        text: 'Lecteurs en plus (0 à 3) et leur image, webcam USB, disque virtuel, carte réseau virtuelle, audio virtuel.',
        rigel: true
      },
      {
        title: 'Mac',
        text: 'Clé SSH du Mac, test, presse-papiers, fichiers, confiance accordée à l’IA, disposition du clavier.',
        rigel: true
      },
      {
        title: 'Surveillance',
        text: 'Mode absence, alertes et captures, tâches planifiées, réveil du Mac.',
        rigel: true
      },
      {
        title: 'IA',
        text: 'Serveur MCP, Memory Fabric et Screen Timelapse (Sipeed).'
      },
      {
        title: 'Automatisations',
        text: 'Macros, guetteurs d’écran (avec une action : macro ici ou sur un autre KVM, scénario) et scénarios (avec les étapes toucher, maintenir et conduire de l’installation guidée).',
        rigel: true
      },
      {
        title: 'Applications',
        text: 'Catalogues Rigel et Sipeed, recherche, installation, mise à jour, services en arrière-plan.',
        rigel: true
      },
      {
        title: 'Flotte de KVM',
        text: 'Nom de ce KVM, clé de flotte (créer, copier, coller), autres KVM avec la vignette de leur écran et un texte à y taper.',
        rigel: true
      },
      {
        title: 'Appareils associés',
        text: 'iPhone, iPad et Mac associés à KVM Remote, certificat.',
        rigel: true
      },
      {
        title: 'Compte',
        text: 'Mot de passe, double authentification, actions protégées (Sipeed).'
      },
      {
        title: 'Mises à jour',
        text: 'Versions de Rigel, mise à jour hors ligne, vérification de signature, sauvegarde des réglages, état de la mise à jour à l’essai.'
      },
      {
        title: 'Journal',
        text: 'Live, Aujourd’hui et les jours précédents ; Copier copie le Live et le vide. En dessous : les rapports écrits par l’IA quand elle teste une app à travers le KVM.',
        rigel: true
      },
      {
        title: 'Avancé',
        text: 'IP fixe, identité USB, swap, basse consommation, chaîne de démarrage, redémarrage (Sipeed).'
      },
      {
        title: 'À propos',
        text: 'Versions, l’appareil au bout du câble, nom d’hôte, base Orion, contrôle du stockage, diagnostic, liens.'
      }
    ]
  },
  {
    id: 'apps',
    title: 'Les apps Rigel, une par une',
    intro:
      'À installer depuis Réglages, Apps (catalogue Rigel). Chacune affiche une page sur l’écran tactile du KVM ; la plupart donnent aussi des outils à l’IA. Celles qui se servent du Mac demandent le lien Mac.',
    items: [
      {
        title: 'Macros',
        text: 'Vos macros de Réglages, Automatisations en boutons sur l’écran tactile du KVM, six par page ; un appui en joue une sur l’ordinateur, BIOS compris. Six raccourcis macOS tant que vous n’avez pas enregistré les vôtres.'
      },
      {
        title: 'Dépannage',
        text: 'Pour un Mac lent ou en panne. Outils IA : bilan de santé (version de macOS, durée de fonctionnement, disque, mémoire, batterie, chauffe), processus les plus lourds, erreurs récentes du journal système, rapports de plantage et de panique.'
      },
      {
        title: 'Diagnostic',
        text: 'Le contrôle du KVM sur son écran tactile : réseau, box, DNS, Internet, entrée HDMI, lien USB, ordinateur branché, stockage, une ligne chacun. Aussi un outil IA.'
      },
      {
        title: 'Fichiers Mac',
        text: 'Parcourir les dossiers, lire les fichiers texte et chercher par nom (Spotlight) sur le Mac, depuis une page web ou par l’IA. Lecture seule.'
      },
      {
        title: 'QR Code',
        text: 'Affiche un QR code sur l’écran du KVM à scanner avec un téléphone : un texte envoyé par l’IA (lien, mot de passe Wi-Fi, code) ou le presse-papiers du Mac.'
      },
      {
        title: 'Recettes',
        text: 'Suites nommées de commandes Mac que l’IA peut lister et lancer (mises à jour disponibles, état de la sauvegarde, réseau) ; une commande en échec arrête la recette. Ajoutez les vôtres dans les réglages de l’app.'
      },
      {
        title: 'Trousseau',
        text: 'Permet à l’IA de vérifier si le trousseau du Mac a une entrée pour un service, et de lire un mot de passe seulement après un appui sur Autoriser à l’écran du KVM, dans les 30 secondes.'
      }
    ]
  }
];

export function guideContent(language: string): GuideSection[] {
  return language.startsWith('fr') ? fr : en;
}

// Badge des fonctions pas encore vérifiées sur le boîtier.
export function betaLabel(language: string): string {
  return language.startsWith('fr') ? 'En test' : 'Being tested';
}

// En-têtes du comparatif.
export function compareHeaders(language: string): [string, string, string] {
  return language.startsWith('fr')
    ? ['Fonction', 'Sipeed 0.2.7', 'Rigel']
    : ['Feature', 'Sipeed 0.2.7', 'Rigel'];
}
