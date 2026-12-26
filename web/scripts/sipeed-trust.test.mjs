import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';

const webRoot = path.resolve(import.meta.dirname, '..');
const source = (file) => fs.readFileSync(path.join(webRoot, file), 'utf8');

const update = 'src/pages/desktop/menu/settings/update';
const component = source(`${update}/sipeed-trust.tsx`);
const signatureVerification = source(`${update}/signature-verification.tsx`);
const api = source('src/api/application.ts');

test('the switch sits with signature verification and shares its navigation lock', () => {
  assert.match(signatureVerification, /<SipeedTrust[\s\S]*?disabled=\{disabled \|\| isBusy\}/);
  assert.match(signatureVerification, /onBusyChange\(isBusy \|\| isSipeedTrustBusy\)/);
});

test('it stays hidden unless the server offers the choice, and starts off', () => {
  assert.match(component, /useState\(false\);\s*const \[isEnabled, setIsEnabled\] = useState\(false\)/);
  assert.match(component, /setIsAvailable\(rsp\.data\?\.available === true\)/);
  assert.match(component, /if \(!isAvailable\) return null;/);
});

test('every change requires re-authentication', () => {
  assert.match(api, /http\.get\('\/api\/application\/sipeed-trust'\)/);
  assert.match(api, /http\.post\('\/api\/application\/sipeed-trust', \{ enabled, challenge \}\)/);
  assert.match(component, /verifySensitiveAction\(\s*'update_signature_verification'/);
  assert.match(component, /setSipeedTrust\(nextEnabled, data\.challenge\)/);
  assert.match(component, /requirePassword=\{!isTwoFactorEnabled\}/);
});
