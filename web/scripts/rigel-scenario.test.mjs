import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import ts from 'typescript';

// Format texte des scénarios Rigel (src/lib/rigel-scenario.ts).
const webRoot = path.resolve(import.meta.dirname, '..');
const file = path.join(webRoot, 'src/lib/rigel-scenario.ts');
const output = ts.transpileModule(fs.readFileSync(file, 'utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  fileName: file
}).outputText;
const mod = { exports: {} };
vm.runInNewContext(output, { exports: mod.exports, module: mod }, { filename: file });
const { parseScenario, formatScenario, parseCombos, formatCombos, slugId } = mod.exports;
const plain = (v) => JSON.parse(JSON.stringify(v));

test('parses every step type', () => {
  const src = `# test
keys ControlLeft+KeyC
text Bonjour à tous
click 0.5 0.25
wait 1500
wait_change
wait_stable 0 0 1 0.5 20000
wait_text Build Succeeded 0.1 0.2 0.3 0.4 60000
wait_text_gone Chargement
macro ctrl-alt-del`;
  const { steps, error } = parseScenario(src);
  assert.equal(error, undefined);
  assert.deepEqual(plain(steps), [
    { type: 'keys', keys: ['ControlLeft', 'KeyC'] },
    { type: 'text', text: 'Bonjour à tous' },
    { type: 'click', x: 0.5, y: 0.25 },
    { type: 'wait', ms: 1500 },
    { type: 'wait_change' },
    { type: 'wait_stable', zone: { x: 0, y: 0, w: 1, h: 0.5 }, ms: 20000 },
    {
      type: 'wait_text',
      text: 'Build Succeeded',
      zone: { x: 0.1, y: 0.2, w: 0.3, h: 0.4 },
      ms: 60000
    },
    { type: 'wait_text_gone', text: 'Chargement' },
    { type: 'macro', macro: 'ctrl-alt-del' }
  ]);
  // Aller et retour : le texte reformé se relit à l'identique.
  assert.deepEqual(plain(parseScenario(formatScenario(steps)).steps), plain(steps));
});

test('reports the bad line', () => {
  assert.match(parseScenario('wait 10\nclick 2 0').error, /^2: /);
  assert.match(parseScenario('jump').error, /unknown/);
  assert.match(parseScenario('wait_change foo').error, /^1: /);
});

test('a text with two numbers keeps them', () => {
  const { steps } = parseScenario('wait_text Version 2 3');
  assert.equal(steps[0].text, 'Version 2 3');
});

test('macro shortcuts and ids', () => {
  assert.deepEqual(plain(parseCombos('ControlLeft+AltLeft+Delete, Enter ,')), [
    ['ControlLeft', 'AltLeft', 'Delete'],
    ['Enter']
  ]);
  assert.equal(formatCombos([['MetaLeft', 'KeyQ'], ['Enter']]), 'MetaLeft+KeyQ, Enter');
  assert.equal(slugId('Écran de démarrage !', []), 'ecran-de-demarrage');
  assert.equal(slugId('Test', ['test', 'test-2']), 'test-3');
});

test('parses the install autopilot steps (tap, hold, drive)', () => {
  const src = 'tap F12 8000\nhold AltLeft 5000\ndrive 1 ubuntu 24.04.iso\ndrive 2';
  const { steps, error } = parseScenario(src);
  assert.equal(error, undefined);
  assert.deepEqual(plain(steps), [
    { type: 'tap', keys: ['F12'], ms: 8000 },
    { type: 'hold', keys: ['AltLeft'], ms: 5000 },
    { type: 'drive', drive: 1, text: 'ubuntu 24.04.iso' },
    { type: 'drive', drive: 2 }
  ]);
  assert.equal(formatScenario(steps), src);
  assert.match(parseScenario('hold AltLeft 60000').error, /^1: hold/);
  assert.match(parseScenario('drive 4 x.iso').error, /^1: drive/);
  assert.match(parseScenario('tap F12').error, /^1: tap/);
});
