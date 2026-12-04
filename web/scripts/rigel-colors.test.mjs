import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import vm from 'node:vm';
import ts from 'typescript';

// Couleurs justes (src/lib/rigel-colors.ts) : la correction de matrice
// inverse exactement l'erreur, le gris reste gris, la plage limitée
// redevient pleine.
const webRoot = path.resolve(import.meta.dirname, '..');
const file = path.join(webRoot, 'src/lib/rigel-colors.ts');
const output = ts.transpileModule(fs.readFileSync(file, 'utf8'), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  fileName: file
}).outputText;
const mod = { exports: {} };
vm.runInNewContext(output, { exports: mod.exports, module: mod }, { filename: file });
const { matrixCorrection, colorMatrixValues } = mod.exports;

const apply = (m, v) => m.map((r) => r[0] * v[0] + r[1] * v[1] + r[2] * v[2]);

// Codage Y'CbCr puis décodage, comme un pont HDMI qui se trompe de norme.
function wrongDecode(rgb, enc, dec) {
  const K = { 601: [0.299, 0.114], 709: [0.2126, 0.0722] };
  const [kr, kb] = K[enc];
  const y = kr * rgb[0] + (1 - kr - kb) * rgb[1] + kb * rgb[2];
  const cb = (rgb[2] - y) / (2 * (1 - kb));
  const cr = (rgb[0] - y) / (2 * (1 - kr));
  const [kr2, kb2] = K[dec];
  const r = y + 2 * (1 - kr2) * cr;
  const b = y + 2 * (1 - kb2) * cb;
  const g = (y - kr2 * r - kb2 * b) / (1 - kr2 - kb2);
  return [r, g, b];
}

test('matrix correction undoes a 601/709 mix-up', () => {
  for (const rgb of [
    [0.9, 0.1, 0.1],
    [0.2, 0.7, 0.3],
    [0.1, 0.2, 0.8]
  ]) {
    const shown = wrongDecode(rgb, 601, 709);
    const fixed = apply(matrixCorrection('601as709'), shown);
    fixed.forEach((v, i) => assert.ok(Math.abs(v - rgb[i]) < 1e-9, `${v} vs ${rgb[i]}`));
    const shown2 = wrongDecode(rgb, 709, 601);
    const fixed2 = apply(matrixCorrection('709as601'), shown2);
    fixed2.forEach((v, i) => assert.ok(Math.abs(v - rgb[i]) < 1e-9));
  }
});

test('grey stays grey and limited range becomes full', () => {
  const m = matrixCorrection('601as709');
  const g = apply(m, [0.5, 0.5, 0.5]);
  g.forEach((v) => assert.ok(Math.abs(v - 0.5) < 1e-9));
  assert.equal(colorMatrixValues({ range: 'full', matrix: 'none' }), null);
  const v = colorMatrixValues({ range: 'limited', matrix: 'none' });
  const red = (x) => v[0] * x + v[4];
  assert.ok(Math.abs(red(16 / 255)) < 1e-6);
  assert.ok(Math.abs(red(235 / 255) - 1) < 1e-6);
  assert.equal(v.length, 20);
});
