import { http } from 'msw';

import { ok } from '../response.ts';

// Journal de Rigel en mode simulé : des lignes du même format que celles du
// boîtier (événements réels de Rigel, du garde et des services de Sipeed),
// pour développer et vérifier la page Journal sans boîtier.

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
    ligne(day, '09:41:04.900', 'reseau', 'info', 'address 192.168.8.114, Wi-Fi Maison-5G'),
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
    // Appareils associés : un iPhone en ligne, un iPad vu il y a 3 h, un Mac
    // vu il y a 2 jours ; Oublier les retire jusqu'au rechargement.
    http.get(`${origin}/api/rigel/devices`, () => {
      const now = Math.floor(Date.now() / 1000);
      return ok({
        devices: appareils(now).filter((d) => !oublies.has(d.id))
      });
    }),
    http.post(`${origin}/api/rigel/devices/forget`, async ({ request }) => {
      const body = (await request.json()) as { id?: string };
      if (body.id) oublies.add(body.id);
      return ok({});
    })
  ];
}

const oublies = new Set<string>();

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
