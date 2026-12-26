import assert from 'node:assert/strict';
import { test } from 'node:test';

import { construireTicket, LONGUEUR_MAX_URL, masquer } from '../src/lib/report-github.ts';

test('masquer retire les adresses IP et MAC', () => {
  assert.equal(
    masquer('host 192.168.8.114 lladdr 36:f4:7d:a6:b5:01 via fd7a:115c:a1e0::e42a:4358'),
    'host <ip> lladdr <mac> via <ip>'
  );
  const intact = '2026-12-26T09:10:47.618+00:00 21:37:23 3840x2160 at 29 fps, version 0.3.4';
  assert.equal(masquer(intact), intact);
  assert.equal(masquer('fe80::1 et ::1'), '<ip> et <ip>');
});

test('le ticket garde seulement les avertissements et erreurs, expurgés', () => {
  const t = construireTicket({
    titre: 'Écran figé',
    description: 'Bloqué sur le logo',
    version: '0.3.4',
    build: { build: 81, commit: 'f424f89' },
    lignes: [
      { t: '10:00', src: 'etat', lvl: 'debug', msg: 'ok' },
      { t: '10:01', src: 'usb', lvl: 'warn', msg: 'lien 10.47.127.100 perdu' }
    ]
  });
  assert.equal(t.lignes, 1);
  assert.match(t.corps, /Rigel 0\.3\.4 \(build 81, f424f89\)/);
  assert.match(t.corps, /usb: lien <ip> perdu/);
  assert.doesNotMatch(t.corps, /10\.47\.127\.100/);
  assert.ok(t.url.startsWith('https://github.com/emmgr23/NanoKVM-Go/issues/new?title='));
});

test("l'adresse reste sous la limite de GitHub", () => {
  const lignes = Array.from({ length: 2000 }, (_, i) => ({
    t: `10:${i}`,
    src: 'video',
    lvl: 'warn',
    msg: 'video: no video signal, long text to fill the address quickly'
  }));
  const t = construireTicket({ titre: 'x', description: 'y', version: '0.3.4', lignes });
  assert.ok(t.url.length <= LONGUEUR_MAX_URL, `${t.url.length}`);
  assert.ok(t.lignes > 0 && t.lignes < 2000);
});
