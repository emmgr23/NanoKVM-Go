import assert from 'node:assert/strict';
import test from 'node:test';

import {
  DELAI_CONNEXION_MS,
  delaiRelance,
  doitRelancer,
  RELANCES_MAX
} from '../src/lib/webrtc-relance.ts';

test('les relances couvrent un redémarrage à chaud du KVM (16 s)', () => {
  let total = 0;
  for (let i = 0; i < RELANCES_MAX; i++) total += delaiRelance(i);
  assert.equal(total, 30000);
  assert.ok(total > 16000);
});

test('le délai grandit puis plafonne à 15 s', () => {
  assert.deepEqual([0, 1, 2, 3, 4, 9].map(delaiRelance), [1000, 2000, 4000, 8000, 15000, 15000]);
  assert.equal(delaiRelance(-1), 1000);
});

test('le message ne vient qu après la dernière relance', () => {
  assert.equal(doitRelancer(0), true);
  assert.equal(doitRelancer(RELANCES_MAX - 1), true);
  assert.equal(doitRelancer(RELANCES_MAX), false);
  assert.equal(DELAI_CONNEXION_MS, 20000);
});
