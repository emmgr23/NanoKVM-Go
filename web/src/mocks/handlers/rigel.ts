import { http, HttpResponse } from 'msw';

import { ok } from '../response.ts';

let mockToolbar: string[] | null = null;

// Journal de Rigel en mode simulé : des lignes du même format que celles du
// boîtier (événements réels de Rigel, du garde et des services de Sipeed),
// pour développer et vérifier la page Journal sans boîtier.

const automates: { macros: unknown[]; scenarios: unknown[]; watchers: unknown[] } = {
  macros: [
    { id: 'ctrl-alt-del', name: 'Ctrl Alt Del', keys: [['ControlLeft', 'AltLeft', 'Delete']] },
    { id: 'mot-de-passe-bios', name: 'BIOS password', text: 'example' }
  ],
  scenarios: [
    {
      id: 'ouvrir-terminal',
      name: 'Ouvrir le Terminal',
      steps: [
        { type: 'keys', keys: ['MetaLeft', 'Space'] },
        { type: 'text', text: 'Terminal' },
        { type: 'keys', keys: ['Enter'] },
        { type: 'wait_stable' }
      ]
    }
  ],
  watchers: [
    {
      id: 'export',
      name: 'Export finished',
      zone: { x: 0.3, y: 0.4, w: 0.4, h: 0.2 },
      mode: 'text',
      text: 'Export complete',
      enabled: true
    }
  ]
};

function jour(decalage: number) {
  const d = new Date();
  d.setDate(d.getDate() - decalage);
  const p = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`;
}

function ligne(day: string, hms: string, src: string, lvl: string, msg: string) {
  return { t: `${day}T${hms}+00:00`, src, lvl, msg };
}

function exemples(day: string) {
  return [
    ligne(day, '09:41:02.118', 'garde', 'info', 'starting Rigel'),
    ligne(
      day,
      '09:41:02.402',
      'rigel',
      'info',
      '0.2.9 started: language 1, brightness 75 %, standby 2, orientation 0'
    ),
    ligne(
      day,
      '09:41:02.405',
      'toucher',
      'info',
      'correction loaded from /var/lib/rigel/tactile.conf'
    ),
    ligne(day, '09:41:02.410', 'ecran', 'info', 'orientation 0 (LVGL rotation 270, offset 0,0)'),
    ligne(day, '09:41:04.900', 'reseau', 'info', 'address 192.168.1.42, Wi-Fi Maison-5G'),
    ligne(
      day,
      '09:42:11.230',
      'toucher',
      'debug',
      'press raw 105,152 corrected 118,144 on reglages'
    ),
    ligne(day, '09:42:11.512', 'ecran', 'info', 'page ecran'),
    ligne(day, '09:42:13.001', 'reglages', 'info', 'brightness 50 %'),
    ligne(day, '09:42:19.744', 'reglages', 'info', 'orientation 90 deg'),
    ligne(day, '09:43:02.300', 'nanokvm-go', 'info', 'GET /api/rigel/journal 200 1.2ms'),
    ligne(day, '09:44:40.030', 'kvmcomm', 'warn', 'kvm_vin: HDMI signal lost'),
    ligne(day, '09:44:41.880', 'kvmcomm', 'info', 'kvm_vin: HDMI 1920x1080 60 Hz'),
    ligne(day, '09:51:20.000', 'ecran', 'info', 'standby after 300 s idle'),
    ligne(day, '10:02:33.451', 'reglages', 'error', 'cannot write /var/lib/rigel/rigel.conf')
  ];
}

const catalogueRigel = [
  {
    directory: 'boutons',
    archive: 'boutons.zip',
    manifest: {
      app_id: 'dev.rigel.boutons',
      name: 'Macros',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Six macOS shortcuts on the touchscreen: Spotlight, app switcher, Mission Control, screenshot, lock screen, force quit.',
      rigel: { min_rigel: '0.3.0', types: ['ecran'], permissions: ['clavier_souris'] }
    }
  },
  {
    directory: 'depannage',
    archive: 'depannage.zip',
    manifest: {
      app_id: 'dev.rigel.depannage',
      name: 'Troubleshoot',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'AI tools to look into a slow or broken Mac: health summary, heaviest processes, recent errors, crash and panic reports.',
      rigel: {
        min_rigel: '0.3.0',
        types: ['ecran', 'outils_ia'],
        permissions: ['mac_ssh'],
        outils_ia: 'outils.json'
      }
    }
  },
  {
    directory: 'diagnostic',
    archive: 'diagnostic.zip',
    manifest: {
      app_id: 'dev.rigel.diagnostic',
      name: 'Diagnostic',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Checks network, internet, video input, USB link, the computer on the cable and storage, one line each.',
      rigel: {
        min_rigel: '0.3.0',
        types: ['ecran', 'outils_ia'],
        permissions: [],
        outils_ia: 'outils.json'
      }
    }
  },
  {
    directory: 'fichiers',
    archive: 'fichiers.zip',
    manifest: {
      app_id: 'dev.rigel.fichiers',
      name: 'Mac Files',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Browse folders, read text files and search by name on the Mac on the cable, from a web page or by the AI. Read only.',
      rigel: {
        min_rigel: '0.3.0',
        types: ['ecran', 'outils_ia', 'web'],
        permissions: ['mac_ssh'],
        outils_ia: 'outils.json',
        web: 'web'
      }
    }
  },
  {
    directory: 'qr-code',
    archive: 'qr-code.zip',
    manifest: {
      app_id: 'dev.rigel.qr_code',
      name: 'QR Code',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Shows a QR code on the KVM screen to scan with a phone: text sent by the AI, or the Mac clipboard.',
      rigel: {
        min_rigel: '0.3.0',
        types: ['ecran', 'outils_ia'],
        permissions: ['mac_ssh'],
        outils_ia: 'outils.json'
      }
    }
  },
  {
    directory: 'recettes',
    archive: 'recettes.zip',
    manifest: {
      app_id: 'dev.rigel.recettes',
      name: 'Recipes',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Named sequences of Mac commands the AI can list and run: updates check, backup status, network check. Add your own in the settings.',
      rigel: {
        min_rigel: '0.3.0',
        types: ['ecran', 'outils_ia'],
        permissions: ['mac_ssh'],
        outils_ia: 'outils.json'
      }
    }
  },
  {
    directory: 'trousseau',
    archive: 'trousseau.zip',
    manifest: {
      app_id: 'dev.rigel.trousseau',
      name: 'Keychain',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Lets the AI read one password from the keychain of the Mac on the cable, only after you touch Allow on the KVM screen.',
      rigel: {
        min_rigel: '0.3.0',
        types: ['ecran', 'outils_ia'],
        permissions: ['mac_ssh'],
        outils_ia: 'outils.json'
      }
    }
  }
];

export function createRigelHandlers(origin: string) {
  let tick = 0;
  return [
    http.get(`${origin}/api/rigel/journal/days`, () => ok({ days: [0, 1, 2, 4].map(jour) })),
    http.get(`${origin}/api/rigel/journal`, ({ request }) => {
      const url = new URL(request.url);
      const day = url.searchParams.get('day') ?? jour(0);
      const offset = Number(url.searchParams.get('offset') ?? '0');
      const toutes = exemples(day).filter((e) => !['nanokvm-go', 'kvmcomm'].includes(e.src));
      if (offset === 0) {
        return ok({ day, offset: 1000, size: 1000, reset: false, more: false, entries: toutes });
      }
      // Live : un appui simulé de temps en temps.
      tick += 1;
      const now = new Date();
      const hms =
        now.toTimeString().slice(0, 8) + '.' + String(now.getMilliseconds()).padStart(3, '0');
      const entries =
        tick % 3 === 0
          ? [
              ligne(
                day,
                hms,
                'toucher',
                'debug',
                `press raw ${100 + tick},${140 + tick} corrected ${110 + tick},${132 + tick} on journal`
              )
            ]
          : [];
      return ok({
        day,
        offset: offset + entries.length * 100,
        size: offset,
        reset: false,
        more: false,
        entries
      });
    }),
    http.get(`${origin}/api/rigel/journal/system`, ({ request }) => {
      const day = new URL(request.url).searchParams.get('day') ?? jour(0);
      const entries = exemples(day)
        .filter((e) => ['nanokvm-go', 'kvmcomm'].includes(e.src))
        .map((e, i) => ({ ...e, cursor: `c${i}` }));
      return ok({
        entries: new URL(request.url).searchParams.get('cursor') ? [] : entries,
        next: 'c|0'
      });
    }),
    // Activité continue (03/12) : une requête, un bilan d'entrées et un état
    // du boîtier par interrogation, comme sur le vrai boîtier.
    http.get(`${origin}/api/rigel/activity`, ({ request }) => {
      const since = Number(new URL(request.url).searchParams.get('since') ?? 0);
      const t = (d: Date) => d.toISOString().replace('Z', '+00:00');
      const maintenant = new Date();
      const base = since === 0 ? 1 : since + 1;
      const n = since === 0 ? 12 : 3;
      const entries = Array.from({ length: n }, (_, i) => {
        const seq = base + i;
        const quand = new Date(maintenant.getTime() - (n - i) * 400);
        const genre = seq % 3;
        return genre === 0
          ? {
              seq,
              t: t(quand),
              src: 'etat',
              lvl: 'debug',
              msg: 'video 3840x2160 29 fps · load 0.42 · RAM 61 % used · 52.3 °C · Wi-Fi -54 dBm'
            }
          : genre === 1
            ? {
                seq,
                t: t(quand),
                src: 'http',
                lvl: 'info',
                msg: 'GET /api/vm/info 200 3 ms 512 B 192.168.1.20'
              }
            : {
                seq,
                t: t(quand),
                src: 'entrees',
                lvl: 'info',
                msg: 'last 2 s: absolute-pointer 84, keyboard-state 6 (keys not recorded)'
              };
      });
      return ok({ entries, next: base + n - 1 });
    }),
    // Appareils associés : un iPhone en ligne, un iPad vu il y a 3 h, un Mac
    // vu il y a 2 jours ; Oublier les retire jusqu'au rechargement.
    http.get(`${origin}/api/rigel/devices`, () => {
      const now = Math.floor(Date.now() / 1000);
      return ok({
        devices: appareils(now).filter((d) => !oublies.has(d.id))
      });
    }),
    // Numéro du build (écrit par la CI dans le paquet) : valeur d'exemple.
    http.get(`${origin}/rigel-build.json`, () =>
      HttpResponse.json({
        build: 24,
        commit: 'a1b2c3d',
        version: '0.2.7',
        date: '2026-12-02T10:30Z'
      })
    ),
    // Applications : deux applications Rigel et une de Sipeed, comme sur le
    // boîtier après installation des archives de rigel-apps.
    http.get(`${origin}/api/apps`, () =>
      ok(appsSimulees.map(({ directory, manifest }) => ({ directory, manifest })))
    ),
    // Magasin (03/12) : les deux serveurs intégrés, et le vrai catalogue de
    // emmgr23/rigel-apps (16 applications) pour juger la page Apps.
    http.get(`${origin}/api/apps/servers`, () =>
      ok([
        {
          id: 'rigel',
          name: 'Rigel',
          url: 'https://github.com/emmgr23/rigel-apps',
          official: true,
          builtin: true
        },
        {
          id: 'sipeed',
          name: 'Sipeed',
          url: 'https://github.com/sipeed/NanoKVM-Go-Apps',
          official: true,
          builtin: true
        }
      ])
    ),
    http.get(`${origin}/api/apps/servers/:id/catalog`, ({ params }) =>
      ok({ apps: params.id === 'rigel' ? catalogueRigel : [] })
    ),
    http.get(`${origin}/api/rigel/apps`, () => ok({ apps: appsRigel() })),
    // Automatisations simulées (04/12) : listes gardées en mémoire.
    http.post(`${origin}/api/rigel/screen-text`, async () => {
      await new Promise((r) => setTimeout(r, 600));
      return ok({
        text: 'Build Succeeded\nemm@MacBook-Pro ~ % make release',
        blocks: [{ text: 'Build Succeeded', box: [120, 80, 420, 112], confidence: 0.97 }],
        ms: 612
      });
    }),
    http.get(`${origin}/api/rigel/macros`, () => ok(automates.macros)),
    http.put(`${origin}/api/rigel/macros`, async ({ request }) => {
      automates.macros = (await request.json()) as unknown[];
      return ok(null);
    }),
    http.post(`${origin}/api/rigel/macros/:id/run`, () => ok(null)),
    http.get(`${origin}/api/rigel/scenarios`, () => ok(automates.scenarios)),
    http.put(`${origin}/api/rigel/scenarios`, async ({ request }) => {
      automates.scenarios = (await request.json()) as unknown[];
      return ok(null);
    }),
    http.post(`${origin}/api/rigel/scenarios/:id/run`, () => ok(null)),
    http.post(`${origin}/api/rigel/scenarios/stop`, () => ok(null)),
    http.get(`${origin}/api/rigel/scenarios/status`, () =>
      ok({
        id: 'ouvrir-terminal',
        name: 'Ouvrir le Terminal',
        step: 4,
        steps: 4,
        started: new Date().toISOString(),
        ended: new Date().toISOString()
      })
    ),
    http.get(`${origin}/api/rigel/watchers`, () => ok(automates.watchers)),
    http.put(`${origin}/api/rigel/watchers`, async ({ request }) => {
      automates.watchers = (await request.json()) as unknown[];
      return ok(null);
    }),
    http.get(`${origin}/api/rigel/watchers/status`, () =>
      ok({ export: { last_check: new Date().toISOString(), text_seen: false } })
    ),
    http.get(`${origin}/api/rigel/diagnostic`, () =>
      ok([
        { name: 'Network', ok: true, detail: '192.168.1.42' },
        { name: 'Router', ok: true, detail: '192.168.1.1' },
        { name: 'DNS', ok: true, detail: '18 ms' },
        { name: 'Internet', ok: true, detail: '41 ms' },
        { name: 'Video input', ok: true, detail: '2560x1440 60 fps' },
        { name: 'USB link', ok: true, detail: 'configured' },
        { name: 'Computer', ok: true, detail: 'MacBook Pro (macOS)' },
        { name: 'Storage', ok: true, detail: '51.3 GB free' },
        { name: 'Text reader (NPU)', ok: true, detail: '/kvmcomm/ocr/nano_ocr_app' },
        { name: 'Bluetooth', ok: false, detail: 'no Bluetooth controller seen by the kernel' }
      ])
    ),
    http.get(`${origin}/api/rigel/backup`, () =>
      ok({
        rigel_settings: 2,
        saved: Math.floor(Date.now() / 1000),
        screen: { langue: 'fr' },
        services: [],
        macros: automates.macros,
        scenarios: automates.scenarios,
        watchers: automates.watchers,
        tasks: []
      })
    ),
    http.post(`${origin}/api/rigel/backup`, () => ok({ restored: ['screen', 'macros'] })),
    // Bloc 075 (04/12) : états plausibles pour les captures de la maquette.
    http.get(`${origin}/api/rigel/bluetooth`, () =>
      ok({
        present: true,
        enabled: true,
        ready: true,
        pairing: false,
        pairing_end: 0,
        address: '9C:B8:B4:12:34:56',
        connected: '3C:22:FB:AA:01:02',
        output: 'bluetooth',
        paired: ['3C:22:FB:AA:01:02']
      })
    ),
    http.post(`${origin}/api/rigel/bluetooth`, () => ok(null)),
    http.post(`${origin}/api/rigel/bluetooth/pair`, () => ok(null)),
    http.post(`${origin}/api/rigel/bluetooth/forget`, () => ok(null)),
    http.get(`${origin}/api/rigel/drives`, () =>
      ok({
        available: true,
        count: 2,
        active: 2,
        main: 'ubuntu-24.04-desktop-amd64.iso',
        drives: [
          { index: 1, file: 'drivers.img', cdrom: false, read_only: true, present: true },
          { index: 2, file: '', cdrom: false, read_only: false, present: true }
        ],
        images: ['drivers.img', 'ubuntu-24.04-desktop-amd64.iso', 'win11.iso'],
        restart_needed: false
      })
    ),
    http.post(`${origin}/api/rigel/drives/count`, () => ok(null)),
    http.post(`${origin}/api/rigel/drives/insert`, () => ok(null)),
    // 08/12 : comme le Go+ réel, noyau sans fonction webcam.
    http.get(`${origin}/api/rigel/webcam`, () =>
      ok({
        available: false,
        enabled: false,
        unsupported: true,
        reason:
          "this KVM's system has no USB webcam function (uvc), so the webcam cannot work on it",
        streaming: false,
        frames: 0
      })
    ),
    // Barre d'outils (08/12) : gardée en mémoire le temps de la page.
    http.get(`${origin}/api/rigel/toolbar`, () => ok({ pinned: mockToolbar })),
    http.post(`${origin}/api/rigel/toolbar`, async ({ request }) => {
      const body = (await request.json()) as { pinned?: string[] };
      mockToolbar = body.pinned ?? [];
      return ok({ pinned: mockToolbar });
    }),
    // Copie du firmware (11/12) : 55 Mo, prête.
    http.get(`${origin}/api/rigel/firmware-backup`, () =>
      ok({ version: '0.3.0', available: true, size: 57671680 })
    ),
    // Base Orion et vérification du stockage (17/12) : valeurs mesurées sur
    // le boîtier d'Emm (18 910 fichiers, 82 s cache vidé, aucun problème).
    http.get(`${origin}/api/rigel/integrity`, () =>
      ok({
        running: false,
        started: Date.UTC(2026, 11, 17, 11, 15) / 1000 - 82,
        finished: Date.UTC(2026, 11, 17, 11, 15) / 1000,
        duration_s: 82,
        files: 18910,
        bytes: 996147200,
        updated: 0,
        added: 0,
        removed: 0,
        // Comme chez Emm le 24/12 : un journal lu faux une fois, juste à la
        // relecture du disque.
        problems: [
          {
            path: 'opt/data/AXSyslog/syslog/2026-12-09-21-18-13.log',
            kind: 'reread',
            detail:
              'read wrong once, right when read again from the disk: memory or transfer error, the file is intact'
          }
        ],
        problem_count: 0,
        reread_count: 1,
        reference: '2026-12-17',
        orion: {
          dtb: 'orion',
          dtb_md5: '6b62b3adf289223ad931abd0e1d7cdb9',
          watchdog: true,
          version: '4',
          removed: false,
          pending: false,
          kernel: 'orion',
          kernel_running: 'orion'
        }
      })
    ),
    http.post(`${origin}/api/rigel/integrity/check`, () => ok(null)),
    http.post(`${origin}/api/rigel/orion`, () => ok(null)),
    // Valeurs mesurées le 17/12 (1 785 383 Ko écrits, 22 Mo par jour).
    http.get(`${origin}/api/rigel/orion/diag`, () =>
      ok({
        boot: Date.UTC(2026, 11, 17, 15, 3) / 1000,
        abort_raw: '0x00000000',
        abort: false,
        crash_logs: [],
        written_kb: 1785383,
        written_boot_kb: 8888,
        avg_day_kb: 22528,
        // Lignes du boîtier d'Emm, 22/12 (Orion 2) et 20/12 (panique).
        crash_cause:
          'kernel panic: Attempted to kill init! exitcode=0x00007f00 (the start-up script could not start the system)',
        power_cut: true,
        boot_steps: [
          '0.569998 s start',
          '0.578437 s /dev/mmcblk1p2 present',
          '1.570313 s switch_root to /dev/mmcblk1p2'
        ]
      })
    ),
    http.post(`${origin}/api/rigel/webcam`, () => ok(null)),
    http.get(`${origin}/api/rigel/update-trial`, () =>
      ok({
        installed: '0.2.7-rigel.38',
        confirmed: '0.2.7-rigel.38',
        on_trial: false,
        previous_cached: true,
        cached_versions: ['0.2.7-rigel.37', '0.2.7-rigel.38']
      })
    ),
    http.get(`${origin}/api/rigel/reports`, () =>
      ok({
        reports: [
          {
            id: '20261204-151200',
            title: 'NabuKey dictation',
            target: 'iPhone 17 Pro Max, NabuKey 1.4',
            started: Date.UTC(2026, 11, 4, 15, 12),
            ended: Date.UTC(2026, 11, 4, 15, 19),
            verdict: 'fail',
            steps: null
          }
        ]
      })
    ),
    http.get(`${origin}/api/rigel/reports/:id`, () =>
      ok({
        id: '20261204-151200',
        title: 'NabuKey dictation',
        target: 'iPhone 17 Pro Max, NabuKey 1.4',
        goal: 'Dictate a sentence in Notes and check the text.',
        started: Date.UTC(2026, 11, 4, 15, 12),
        ended: Date.UTC(2026, 11, 4, 15, 19),
        verdict: 'fail',
        summary: 'Dictation stops after 2 s.',
        steps: [
          {
            n: 1,
            at: Date.UTC(2026, 11, 4, 15, 13),
            action: 'Open Notes and tap the mic key',
            expected: 'Recording starts',
            observed: 'Red dot shown',
            result: 'pass',
            screenshot: false
          },
          {
            n: 2,
            at: Date.UTC(2026, 11, 4, 15, 14),
            action: 'Speak for 10 seconds',
            expected: 'The whole sentence is written',
            observed: 'Recording stops after 2 s',
            result: 'fail',
            screenshot: false
          }
        ]
      })
    ),
    http.delete(`${origin}/api/rigel/reports/:id`, () => ok(null)),
    http.get(`${origin}/api/rigel/fleet`, () =>
      ok({
        key_set: true,
        name: 'Bureau',
        peers: [
          {
            id: 'a1b2c3d4e5f6',
            name: 'Salon',
            address: '192.168.1.21:443',
            fingerprint: '',
            computer: 'iMac (macOS)',
            version: '0.2.7-rigel.38',
            online: true
          }
        ]
      })
    ),
    http.get(`${origin}/api/rigel/fleet/key`, () => ok({ key: 'ab'.repeat(32) })),
    http.post(`${origin}/api/rigel/fleet/key`, () => ok(null)),

    http.get(`${origin}/api/rigel/upstream`, () =>
      ok({
        base: '0.2.7',
        latest: '0.2.7',
        newer: false,
        checked_at: Math.floor(Date.now() / 1000)
      })
    ),
    http.post(`${origin}/api/rigel/apps/service`, async ({ request }) => {
      const body = (await request.json()) as { id?: string; enabled?: boolean };
      if (body.id) servicesActifs[body.id] = !!body.enabled;
      return ok({});
    }),
    // Lien avec le Mac : clé d'exemple, utilisateur réglé, test réussi.
    http.get(`${origin}/api/rigel/mac`, () =>
      ok({
        user: macUser,
        key: MOCK_MAC_KEY,
        install: `mkdir -p ~/.ssh && chmod 700 ~/.ssh && touch ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys && (grep -qxF '${MOCK_MAC_KEY}' ~/.ssh/authorized_keys || echo '${MOCK_MAC_KEY}' >> ~/.ssh/authorized_keys)`,
        host_key: macUser ? 'SHA256:3qM0p9aX4nYb2c8T1fLr7wKzVhE6uJdGsQ5oN0iPyRk' : '',
        ip: '10.47.127.100'
      })
    ),
    http.post(`${origin}/api/rigel/mac`, async ({ request }) => {
      const body = (await request.json()) as { user?: string };
      macUser = body.user ?? '';
      return ok({});
    }),
    http.post(`${origin}/api/rigel/mac/test`, () =>
      ok({ output: 'macOS\n26.1\nEmms-MacBook-Pro.local\n', code: 0, ms: 182 })
    ),
    http.post(`${origin}/api/rigel/mac/forget-host`, () => ok({})),
    http.get(`${origin}/api/rigel/keyboard-layout`, () =>
      ok({
        layout: dispositionSimulee,
        layouts: ['us', 'fr-mac'],
        test: 'azqwm AZQWM 0123456789 éèàçù êëî @#&$*%?!.,;:/=+-_()[]{}<>|\\ "\''
      })
    ),
    http.post(`${origin}/api/rigel/keyboard-layout`, async ({ request }) => {
      dispositionSimulee = ((await request.json()) as { layout?: string }).layout ?? 'us';
      return ok({});
    }),
    http.post(`${origin}/api/rigel/keyboard-layout/test`, () => ok({})),
    // Écran du KVM, alertes, mode Absence, tâches (ecran.go, alertes.go, taches.go).
    http.get(`${origin}/api/rigel/screen`, () =>
      ok({
        settings: { language: 'fr', brightness: 75, standby: 0, orientation: 0, theme: 2, home: 0 },
        pin_set: true
      })
    ),
    http.post(`${origin}/api/rigel/screen`, async ({ request }) =>
      ok({ settings: await request.json() })
    ),
    http.post(`${origin}/api/rigel/screen/pin`, () => ok({})),
    http.get(`${origin}/api/rigel/trust`, () =>
      ok({ level: 'approuve', levels: ['lecture', 'approuve', 'autonome'] })
    ),
    http.post(`${origin}/api/rigel/trust`, () => ok({})),
    http.get(`${origin}/api/rigel/away`, () => ok({ away: false })),
    http.post(`${origin}/api/rigel/away`, () => ok({})),
    http.get(`${origin}/api/rigel/captures`, () => ok({ captures: [] })),
    http.get(`${origin}/api/rigel/alerts`, () => {
      const t = Math.floor(Date.now() / 1000);
      return ok({
        unread: 2,
        alerts: [
          {
            id: 'a3',
            type: 'batterie',
            level: 'warn',
            message: 'Mac battery low: 12%',
            detail: '12%',
            source: 'surveillance',
            t: t - 300,
            read: false
          },
          {
            id: 'a2',
            type: 'mac_injoignable',
            level: 'info',
            message: 'Mac reachable again',
            detail: 'ok',
            source: 'surveillance',
            t: t - 3600,
            read: false
          },
          {
            id: 'a1',
            type: 'mac_redemarre',
            level: 'warn',
            message: 'Mac restarted at 2026-12-02 08:12',
            detail: '08:12',
            source: 'surveillance',
            t: t - 22000,
            read: true
          }
        ]
      });
    }),
    http.post(`${origin}/api/rigel/alerts/read`, () => ok({})),
    http.get(`${origin}/api/rigel/tasks`, () =>
      ok({
        now: '14:40',
        tasks: [
          {
            id: 't1',
            name: 'Réveil du matin',
            time: '07:45',
            days: [1, 2, 3, 4, 5],
            action: 'wake',
            enabled: true
          },
          {
            id: 't2',
            name: 'Nettoyer les téléchargements',
            time: '03:30',
            days: [],
            action: 'mac_run',
            command: 'find ~/Downloads -mtime +30 -delete',
            enabled: true
          }
        ],
        state: {
          t1: {
            last_run: Math.floor(Date.now() / 1000) - 25000,
            last_result: 'usb remote wakeup sent; shift pressed; mouse moved',
            ok: true
          }
        }
      })
    ),
    http.post(`${origin}/api/rigel/tasks`, async ({ request }) =>
      ok({ tasks: ((await request.json()) as { tasks: unknown[] }).tasks })
    ),
    http.post(`${origin}/api/rigel/wake`, () =>
      ok({ done: ['usb remote wakeup sent', 'shift pressed', 'mouse moved'] })
    ),
    // Ordinateur branché : le Mac d'exemple de la sonde (hote.go, famille.go).
    http.get(`${origin}/api/rigel/host`, () =>
      ok({ ip: '10.47.127.100', model: 'MacBookPro18,2', name: 'MacBook Pro', system: 'macOS' })
    ),
    // Autorité du boîtier : un vrai certificat créé par service/rigel/certificat.go.
    http.get(`${origin}/api/rigel/certificate`, () =>
      ok({
        pem: MOCK_CA_PEM,
        sha256: 'd0a22238b6c1723f78db6064b9d21c2487c927b6078668e1bc78853b2ac43c7a',
        name: 'KVM Rigel kvm-8fbf',
        file: 'KVM-Rigel-kvm-8fbf.crt'
      })
    ),
    http.get(`${origin}/api/rigel/certificate/own`, () => ok(ownCertificate)),
    http.post(`${origin}/api/rigel/certificate/own`, () => {
      ownCertificate = { ...ownCertificate, ...MOCK_OWN_CERTIFICATE };
      return ok(ownCertificate);
    }),
    http.post(`${origin}/api/rigel/certificate/own/remove`, () => {
      ownCertificate = { ...ownCertificate, active: false, names: [], trusted: false };
      return ok(ownCertificate);
    }),
    http.post(`${origin}/api/rigel/devices/forget`, async ({ request }) => {
      const body = (await request.json()) as { id?: string };
      if (body.id) oublies.add(body.id);
      return ok({});
    })
  ];
}

const oublies = new Set<string>();

const MOCK_OWN_CERTIFICATE = {
  active: true,
  names: ['kvm.example.com'],
  issuer: "Let's Encrypt R13",
  sha256: '3b'.repeat(32),
  not_before: Math.floor(Date.now() / 1000) - 10 * 86400,
  not_after: Math.floor(Date.now() / 1000) + 54 * 86400,
  trusted: true
};

let ownCertificate = {
  active: false,
  from_config: false,
  cert_file: '/etc/kvm/rigel_own.crt',
  key_file: '/etc/kvm/rigel_own.key',
  names: [] as string[],
  issuer: '',
  sha256: '',
  not_before: 0,
  not_after: 0,
  trusted: false,
  error: '',
  https: true
};

function appareils(now: number) {
  return [
    {
      id: 'a1b2c3d4e5f60718',
      name: 'iPhone',
      type: 'iphone',
      paired: now - 86400 * 2,
      seen: now - 20,
      online: true
    },
    {
      id: '8899aabbccddeeff',
      name: 'iPad',
      type: 'ipad',
      paired: now - 86400 * 9,
      seen: now - 3 * 3600,
      online: false
    },
    {
      id: '0011223344556677',
      name: 'Mac',
      type: 'mac',
      paired: now - 86400 * 20,
      seen: now - 2 * 86400,
      online: false
    }
  ];
}

const MOCK_CA_PEM =
  '-----BEGIN CERTIFICATE-----\nMIICVDCCAfugAwIBAgIRANG4XVNodQYPd8VwgkqF++EwCgYIKoZIzj0EAwIwMTES\nMBAGA1UEChMJS1ZNIFJpZ2VsMRswGQYDVQQDExJLVk0gUmlnZWwga3ZtLThmYmYw\nHhcNMjYxMjAxMTkzODM1WhcNMzYxMTI4MjAzODM1WjAxMRIwEAYDVQQKEwlLVk0g\nUmlnZWwxGzAZBgNVBAMTEktWTSBSaWdlbCBrdm0tOGZiZjBZMBMGByqGSM49AgEG\nCCqGSM49AwEHA0IABCiIkDUPYfoi8M1e4x12QpKmUTMZ9hRIhkAeZpaa7/Uw9mnr\ncuANcfOev3/QoZvezMlDiI3M3s6jV5XNFjn2F1mjgfMwgfAwDgYDVR0PAQH/BAQD\nAgEGMBIGA1UdEwEB/wQIMAYBAf8CAQAwHQYDVR0OBBYEFBq9hijj7ceUXkDG39q3\nsX8UkhxfMIGqBgNVHR4BAf8EgZ8wgZyggZkwB4IFbG9jYWwwCocICgAAAP8AAAAw\nCocIrBAAAP/wAAAwCocIwKgAAP//AAAwCocIZEAAAP/AAAAwCocIqf4AAP//AAAw\nCocIfwAAAP8AAAAwIocg/AAAAAAAAAAAAAAAAAAAAP4AAAAAAAAAAAAAAAAAAAAw\nIocg/oAAAAAAAAAAAAAAAAAAAP/AAAAAAAAAAAAAAAAAAAAwCgYIKoZIzj0EAwID\nRwAwRAIgV5RpipzsERR2apqlFZGXNl4cR8bxAmOqfutiFUcypqcCIDily12Q9K3L\nihI4IKSdId2txT+807WYbRylJziWCSCA\n-----END CERTIFICATE-----\n';

const MOCK_MAC_KEY =
  'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIBm3Xk7qTzR0VhJ4eYp2LcN8wA6uFgD1sH9oK5iMvE2t kvm-rigel';
let macUser = 'emm';
let dispositionSimulee = 'fr-mac';
const servicesActifs: Record<string, boolean> = { gardien: true };

const appsSimulees = [
  {
    directory: 'gardien',
    manifest: {
      app_id: 'dev.rigel.gardien',
      name: 'Mac Watch',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Watches the Mac on the cable every minute: unreachable, restarted, low battery. Each change goes to the KVM log.',
      rigel: { types: ['service', 'ecran'], permissions: ['mac_ssh'], service: 'service.py' }
    },
    tools: [] as string[]
  },
  {
    directory: 'etat-boitier',
    manifest: {
      app_id: 'dev.rigel.etat_boitier',
      name: 'Device Status',
      creator: 'Rigel',
      create_time: '2026-12-02',
      version: '0.1.0',
      desc: 'Temperature, processor, memory, storage, address and uptime of the KVM, on the screen, on a web page and for the AI.',
      rigel: {
        types: ['ecran', 'outils_ia', 'web'],
        permissions: [],
        outils_ia: 'outils.json',
        web: 'web'
      }
    },
    tools: ['etat']
  },
  {
    directory: 'hello-world',
    manifest: {
      app_id: 'com.example.hello_world',
      name: 'Hello World',
      creator: 'Sipeed',
      create_time: '2026-07-30',
      version: '1.1.0',
      desc: 'A minimal NanoKVM App.'
    },
    tools: [] as string[]
  }
];

function appsRigel() {
  return appsSimulees.map(({ directory, manifest, tools }) => {
    const r = (manifest as { rigel?: { types: string[]; permissions: string[] } }).rigel;
    const service = r?.types.includes('service');
    const actif = !!servicesActifs[directory];
    return {
      id: directory,
      app_id: manifest.app_id,
      name: manifest.name,
      version: manifest.version,
      desc: manifest.desc,
      rigel: !!r,
      types: r?.types ?? [],
      permissions: r?.permissions ?? [],
      enforced: (r?.permissions ?? []).filter((p) =>
        ['mac_ssh', 'ecran_mac', 'clavier_souris'].includes(p)
      ),
      service: service ? { state: actif ? 'running' : 'off', restarts: 0 } : undefined,
      enabled: actif,
      tools,
      web: r?.types.includes('web') ? `/rigel-apps/${directory}/` : undefined
    };
  });
}
