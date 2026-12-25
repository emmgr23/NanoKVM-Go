import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

// La page web et l'écran du boîtier doivent afficher la même version de Rigel.
test('version de Rigel identique dans la page web et sur l’écran', () => {
  const web = readFileSync(new URL('../src/lib/rigel-version.ts', import.meta.url), 'utf8');
  const ecran = readFileSync(new URL('../../rigel/src/pages.hpp', import.meta.url), 'utf8');
  const v1 = web.match(/RIGEL_VERSION = '([0-9.]+)'/)?.[1];
  const v2 = ecran.match(/VERSION_RIGEL = "([0-9.]+)"/)?.[1];
  const serveur = readFileSync(new URL('../../server/service/rigel/maj.go', import.meta.url), 'utf8');
  const v3 = serveur.match(/const VersionRigel = "([0-9.]+)"/)?.[1];
  assert.ok(v1 && v2 && v3);
  assert.equal(v1, v2);
  assert.equal(v1, v3);
});
