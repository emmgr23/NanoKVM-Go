// Écriture des scénarios en texte, une étape par ligne (A2, 04/12) :
//
//   keys ControlLeft+KeyC
//   text Bonjour
//   click 0.5 0.25
//   wait 1500
//   wait_change [x y w h] [délai ms]
//   wait_stable [x y w h] [délai ms]
//   wait_text Terminé [x y w h] [délai ms]
//   wait_text_gone Chargement [x y w h] [délai ms]
//   macro identifiant
//   tap F12 8000            touche répétée toutes les 200 ms pendant 8 s
//   hold AltLeft 5000       touche maintenue 5 s (30 s au plus)
//   drive 1 ubuntu.iso      image dans le lecteur supplémentaire 1 ; « drive 1 » l'éjecte
//
// Une zone est faite de quatre fractions de l'image (0 à 1). Les lignes
// vides et celles qui commencent par # sont ignorées. Sans module externe :
// lu tel quel par les tests (scripts/rigel-scenario.test.mjs).

export type Zone = { x: number; y: number; w: number; h: number };
export type Step = {
  type: string;
  keys?: string[];
  text?: string;
  x?: number;
  y?: number;
  ms?: number;
  zone?: Zone;
  macro?: string;
  drive?: number;
};

const waits = new Set(['wait_change', 'wait_stable', 'wait_text', 'wait_text_gone']);

function isFraction(v: number) {
  return Number.isFinite(v) && v >= 0 && v <= 1;
}

// Fin de ligne « [x y w h] [ms] » : quatre ou cinq nombres en fin de ligne.
function trailingNumbers(words: string[]): { rest: string[]; zone?: Zone; ms?: number } {
  const nums: number[] = [];
  let i = words.length - 1;
  while (i >= 0 && nums.length < 5 && /^-?\d+(\.\d+)?$/.test(words[i])) {
    nums.unshift(Number(words[i]));
    i--;
  }
  const rest = words.slice(0, i + 1);
  let zone: Zone | undefined;
  let ms: number | undefined;
  if (nums.length === 5 || nums.length === 4) {
    const [x, y, w, h] = nums;
    if ([x, y, w, h].every(isFraction)) zone = { x, y, w, h };
    if (nums.length === 5) ms = nums[4];
  } else if (nums.length === 1) {
    ms = nums[0];
  } else if (nums.length > 0) {
    // 2 ou 3 nombres : ils font partie du texte attendu.
    return { rest: words };
  }
  return { rest, zone, ms };
}

export function parseScenario(source: string): { steps: Step[]; error?: string } {
  const steps: Step[] = [];
  const lines = source.split(/\r?\n/);
  for (let n = 0; n < lines.length; n++) {
    const line = lines[n].trim();
    if (!line || line.startsWith('#')) continue;
    const words = line.split(/\s+/);
    const type = words[0];
    const args = words.slice(1);
    const fail = (why: string) => ({ steps, error: `${n + 1}: ${why}` });
    switch (type) {
      case 'keys':
        if (args.length !== 1) return fail('keys Ctrl+KeyC');
        steps.push({ type, keys: args[0].split('+').filter(Boolean) });
        break;
      case 'text':
        if (!args.length) return fail('text …');
        steps.push({ type, text: line.slice(5) });
        break;
      case 'click': {
        const [x, y] = args.map(Number);
        if (args.length !== 2 || !isFraction(x) || !isFraction(y))
          return fail('click x y (0 to 1)');
        steps.push({ type, x, y });
        break;
      }
      case 'wait': {
        const ms = Number(args[0]);
        if (args.length !== 1 || !Number.isInteger(ms) || ms < 0) return fail('wait ms');
        steps.push({ type, ms });
        break;
      }
      case 'macro':
        if (args.length !== 1) return fail('macro id');
        steps.push({ type, macro: args[0] });
        break;
      case 'tap':
      case 'hold': {
        const ms = Number(args[1]);
        if (
          args.length !== 2 ||
          !Number.isInteger(ms) ||
          ms <= 0 ||
          (type === 'hold' && ms > 30000)
        )
          return fail(`${type} Key ms`);
        steps.push({ type, keys: args[0].split('+').filter(Boolean), ms });
        break;
      }
      case 'drive': {
        const n = Number(args[0]);
        if (!Number.isInteger(n) || n < 1 || n > 3) return fail('drive 1-3 [image]');
        const image = args.slice(1).join(' ');
        steps.push(image ? { type, drive: n, text: image } : { type, drive: n });
        break;
      }
      default: {
        if (!waits.has(type)) return fail(`unknown step "${type}"`);
        const { rest, zone, ms } = trailingNumbers(args);
        const step: Step = { type };
        if (zone) step.zone = zone;
        if (ms !== undefined) step.ms = ms;
        if (type === 'wait_text' || type === 'wait_text_gone') {
          if (!rest.length) return fail(`${type} text`);
          step.text = rest.join(' ');
        } else if (rest.length) {
          return fail(`${type} [x y w h] [ms]`);
        }
        steps.push(step);
      }
    }
  }
  return { steps };
}

function zoneText(z?: Zone) {
  if (!z || (z.w <= 0 && z.h <= 0)) return '';
  return ` ${z.x} ${z.y} ${z.w} ${z.h}`;
}

export function formatScenario(steps: Step[]): string {
  return steps
    .map((s) => {
      switch (s.type) {
        case 'keys':
          return `keys ${(s.keys ?? []).join('+')}`;
        case 'text':
          return `text ${s.text ?? ''}`;
        case 'click':
          return `click ${s.x ?? 0} ${s.y ?? 0}`;
        case 'wait':
          return `wait ${s.ms ?? 0}`;
        case 'macro':
          return `macro ${s.macro ?? ''}`;
        case 'tap':
        case 'hold':
          return `${s.type} ${(s.keys ?? []).join('+')} ${s.ms ?? 0}`;
        case 'drive':
          return `drive ${s.drive ?? 1}${s.text ? ` ${s.text}` : ''}`;
        default: {
          const text = s.text ? ` ${s.text}` : '';
          const ms = s.ms ? ` ${s.ms}` : '';
          return `${s.type}${text}${zoneText(s.zone)}${ms}`;
        }
      }
    })
    .join('\n');
}

// Raccourcis d'une macro : « ControlLeft+AltLeft+Delete, Enter ».
export function parseCombos(source: string): string[][] {
  return source
    .split(',')
    .map((c) =>
      c
        .trim()
        .split('+')
        .map((k) => k.trim())
        .filter(Boolean)
    )
    .filter((c) => c.length > 0);
}

export function formatCombos(combos?: string[][]): string {
  return (combos ?? []).map((c) => c.join('+')).join(', ');
}

// Identifiant tiré du nom : minuscules, chiffres, tirets (40 au plus).
export function slugId(name: string, taken: string[]): string {
  const base =
    name
      .normalize('NFD')
      .replace(/[̀-ͯ]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '')
      .slice(0, 32) || 'item';
  let id = base;
  for (let i = 2; taken.includes(id); i++) id = `${base}-${i}`;
  return id;
}
