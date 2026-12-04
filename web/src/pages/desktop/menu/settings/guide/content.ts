// Wiki de Rigel (04/12) : ce que Rigel ajoute au firmware de Sipeed, puis
// chaque page des Réglages et chaque outil de la page KVM. En français et en
// anglais ; les autres langues lisent l'anglais. Le texte décrit ce que le
// code fait, sans promesse : une fonction qui demande un réglage le dit.

export type GuideItem = { title: string; text: string; rigel?: boolean };
export type GuideSection = { id: string; title: string; intro?: string; items: GuideItem[] };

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
        text: 'Text button on the KVM page: draw a box on the picture, the KVM reads it with its own NPU (nothing leaves the KVM). Copy it, type it on the computer, or watch it.'
      },
      {
        title: 'Macros',
        text: 'Saved shortcuts and texts played by the KVM keyboard, also in the BIOS, GRUB or a disk password screen. Lightning button on the KVM page, Macros app on the KVM screen.'
      },
      {
        title: 'Scenarios',
        text: 'Steps played while looking at the screen: keys, text, click, wait until an area changes, settles, or shows a text. Works on any device on the cable.'
      },
      {
        title: 'Screen watchers',
        text: 'An area of the screen watched in the background: an alert when it changes, stops changing, shows or loses a text (export finished, build done, error window).'
      },
      {
        title: 'Connection quality',
        text: 'Pulse button on the KVM page: frames per second, bitrate, lost packets, jitter, round trip and decoding time, every second.'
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
        text: 'Settings, About: network, router, Internet, video, USB, computer, storage, text reader and Bluetooth. Settings, Update: save and restore all Rigel settings (no password, no key).'
      },
      {
        title: 'Updates that stay Rigel',
        text: 'Check for Updates looks at Rigel’s own releases, never Sipeed’s. When Sipeed publishes a newer version, Rigel says so: installing Sipeed’s package would remove Rigel.'
      },
      {
        title: 'Pairing with KVM Remote',
        text: 'A QR code on the KVM screen pairs the iPhone and iPad app, with the KVM certificate checked. Settings, Devices.'
      }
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
        text: 'Draw a box on the picture to read its text, then Copy, Type on the computer, Watch this text or Watch this zone.',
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
      { title: 'About', text: 'Versions, the device on the cable, hostname, diagnostic, links.' },
      { title: 'Appearance', text: 'Theme, language, menu bar.' },
      {
        title: 'Screen',
        text: 'Video mode, quality, frame rate, bitrate, EDID of the picture sent to the browser (Sipeed).'
      },
      {
        title: 'KVM screen',
        text: 'Brightness, standby, orientation, theme, home screen, language and code of the KVM touchscreen; switch to the Sipeed interface.',
        rigel: true
      },
      {
        title: 'Device',
        text: 'Wi-Fi, date and time, SSH, mDNS, mouse jiggler, Finger Robot, HDMI capture, virtual devices, restart (Sipeed).'
      },
      { title: 'AI', text: 'MCP server, Memory Fabric and Screen Timelapse (Sipeed).' },
      { title: 'Automations', text: 'Macros, screen watchers and scenarios.', rigel: true },
      {
        title: 'Apps',
        text: 'Rigel and Sipeed catalogues, search, install, update, background services.',
        rigel: true
      },
      {
        title: 'Remote network',
        text: 'Tailscale, ZeroTier, NetBird, frp, Cloudflare Tunnel (Sipeed).'
      },
      {
        title: 'Update',
        text: 'Rigel releases, offline update, signature check, settings backup.'
      },
      {
        title: 'Devices',
        text: 'iPhones and iPads paired with KVM Remote, certificate.',
        rigel: true
      },
      {
        title: 'Mac link',
        text: 'SSH key for the Mac, test, clipboard, files, AI trust level, keyboard layout.',
        rigel: true
      },
      {
        title: 'Monitoring',
        text: 'Away mode, alerts and screenshots, scheduled tasks, wake the Mac.',
        rigel: true
      },
      {
        title: 'Journal',
        text: 'Live, Today and the previous days; Copy copies the Live and empties it.',
        rigel: true
      },
      { title: 'Account', text: 'Password, two-factor authentication, protected actions (Sipeed).' }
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
        text: 'Bouton Texte de la page KVM : tracez un cadre sur l’image, le KVM le lit avec son propre NPU (rien ne sort du KVM). Copiez-le, tapez-le sur l’ordinateur, ou surveillez-le.'
      },
      {
        title: 'Macros',
        text: 'Raccourcis et textes enregistrés, joués par le clavier du KVM, aussi dans le BIOS, GRUB ou un écran de mot de passe de disque. Bouton éclair de la page KVM, app Macros sur l’écran du KVM.'
      },
      {
        title: 'Scénarios',
        text: 'Des étapes jouées en regardant l’écran : touches, texte, clic, attendre qu’une zone change, se stabilise ou affiche un texte. Sur tout appareil branché.'
      },
      {
        title: 'Guetteurs d’écran',
        text: 'Une zone de l’écran surveillée en arrière-plan : alerte quand elle change, cesse de changer, affiche ou perd un texte (export fini, compilation terminée, fenêtre d’erreur).'
      },
      {
        title: 'Qualité de connexion',
        text: 'Bouton pouls de la page KVM : images par seconde, débit, paquets perdus, gigue, aller-retour et temps de décodage, chaque seconde.'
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
        text: 'Réglages, À propos : réseau, box, Internet, vidéo, USB, ordinateur, stockage, lecteur de texte et Bluetooth. Réglages, Mise à jour : enregistrer et restaurer tous les réglages Rigel (ni mot de passe, ni clé).'
      },
      {
        title: 'Des mises à jour qui restent Rigel',
        text: 'Rechercher les mises à jour regarde les versions de Rigel, jamais celles de Sipeed. Quand Sipeed publie une version plus récente, Rigel le dit : installer le paquet de Sipeed enlèverait Rigel.'
      },
      {
        title: 'Appairage avec KVM Remote',
        text: 'Un QR code sur l’écran du KVM appaire l’app iPhone et iPad, avec vérification du certificat du KVM. Réglages, Appareils.'
      }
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
        text: 'Tracez un cadre sur l’image pour lire son texte, puis Copier, Taper sur l’ordinateur, Surveiller ce texte ou Surveiller cette zone.',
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
      { title: 'À propos', text: 'Versions, appareil branché, nom réseau, diagnostic, liens.' },
      { title: 'Apparence', text: 'Thème, langue, barre de menu.' },
      {
        title: 'Écran',
        text: 'Mode vidéo, qualité, images par seconde, débit, EDID de l’image envoyée au navigateur (Sipeed).'
      },
      {
        title: 'Écran du KVM',
        text: 'Luminosité, veille, orientation, thème, accueil, langue et code de l’écran tactile ; passage à l’interface de Sipeed.',
        rigel: true
      },
      {
        title: 'Appareil',
        text: 'Wi-Fi, date et heure, SSH, mDNS, mouse jiggler, Finger Robot, capture HDMI, appareils virtuels, redémarrage (Sipeed).'
      },
      { title: 'IA', text: 'Serveur MCP, Memory Fabric et Screen Timelapse (Sipeed).' },
      { title: 'Automatisations', text: 'Macros, guetteurs d’écran et scénarios.', rigel: true },
      {
        title: 'Apps',
        text: 'Catalogues Rigel et Sipeed, recherche, installation, mise à jour, services en arrière-plan.',
        rigel: true
      },
      {
        title: 'Réseau à distance',
        text: 'Tailscale, ZeroTier, NetBird, frp, Cloudflare Tunnel (Sipeed).'
      },
      {
        title: 'Mise à jour',
        text: 'Versions de Rigel, mise à jour hors ligne, vérification de signature, sauvegarde des réglages.'
      },
      {
        title: 'Appareils',
        text: 'iPhone et iPad appairés avec KVM Remote, certificat.',
        rigel: true
      },
      {
        title: 'Lien Mac',
        text: 'Clé SSH pour le Mac, test, presse-papiers, fichiers, confiance de l’IA, disposition clavier.',
        rigel: true
      },
      {
        title: 'Surveillance',
        text: 'Mode Absence, alertes et captures, tâches planifiées, réveil du Mac.',
        rigel: true
      },
      {
        title: 'Journal',
        text: 'Live, Aujourd’hui et les jours d’avant ; Copier copie le Live et le vide.',
        rigel: true
      },
      {
        title: 'Compte',
        text: 'Mot de passe, double authentification, actions protégées (Sipeed).'
      }
    ]
  }
];

export function guideContent(language: string): GuideSection[] {
  return language.startsWith('fr') ? fr : en;
}
