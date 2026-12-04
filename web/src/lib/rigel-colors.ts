// Couleurs justes (F6, 04/12) : le pont HDMI de Sipeed a un pilote fermé,
// mais les deux erreurs courantes se corrigent exactement dans la page, sur
// l'image affichée :
// - plage limitée (16 à 235) montrée comme pleine : image grise et terne ;
//   on étire par 255/219 en retirant 16/219 ;
// - matrice BT.601 et BT.709 confondues : teintes décalées (rouges orangés,
//   verts jaunes) ; l'écart est une matrice 3x3 sur R'G'B', inversée ici.
// Le résultat est un filtre SVG feColorMatrix posé sur l'image (#screen).
// Sans module externe : lu tel quel par scripts/rigel-colors.test.mjs.

export type ColorRange = 'full' | 'limited';
export type ColorMatrix = 'none' | '601as709' | '709as601';
export type ColorSettings = { range: ColorRange; matrix: ColorMatrix };

type M3 = number[][];

// Kr et Kb des deux normes.
const coefficients = {
  bt601: { kr: 0.299, kb: 0.114 },
  bt709: { kr: 0.2126, kb: 0.0722 }
};

// R'G'B' vers Y'CbCr (sans décalage : les écarts de chroma sont centrés).
function versYCbCr(kr: number, kb: number): M3 {
  const kg = 1 - kr - kb;
  return [
    [kr, kg, kb],
    [-kr / (2 * (1 - kb)), -kg / (2 * (1 - kb)), 0.5],
    [0.5, -kg / (2 * (1 - kr)), -kb / (2 * (1 - kr))]
  ];
}

function produit(a: M3, b: M3): M3 {
  return a.map((ligne) => b[0].map((_, j) => ligne.reduce((s, v, k) => s + v * b[k][j], 0)));
}

function inverse(m: M3): M3 {
  const [[a, b, c], [d, e, f], [g, h, i]] = m;
  const det = a * (e * i - f * h) - b * (d * i - f * g) + c * (d * h - e * g);
  return [
    [(e * i - f * h) / det, (c * h - b * i) / det, (b * f - c * e) / det],
    [(f * g - d * i) / det, (a * i - c * g) / det, (c * d - a * f) / det],
    [(d * h - e * g) / det, (b * g - a * h) / det, (a * e - b * d) / det]
  ];
}

const identite: M3 = [
  [1, 0, 0],
  [0, 1, 0],
  [0, 0, 1]
];

// Correction de matrice : l'image a été codée avec la norme « source » et
// décodée avec la norme « vue ». Affiché = Vue⁻¹ · Source · vrai, donc
// vrai = Source⁻¹ · Vue · affiché.
export function matrixCorrection(matrix: ColorMatrix): M3 {
  if (matrix === 'none') return identite;
  const [source, vue] =
    matrix === '601as709'
      ? [coefficients.bt601, coefficients.bt709]
      : [coefficients.bt709, coefficients.bt601];
  return produit(inverse(versYCbCr(source.kr, source.kb)), versYCbCr(vue.kr, vue.kb));
}

// Valeurs de feColorMatrix (4 lignes de 5, décalage en fraction de 1).
export function colorMatrixValues(s: ColorSettings): number[] | null {
  if (s.range === 'full' && s.matrix === 'none') return null;
  const pente = s.range === 'limited' ? 255 / 219 : 1;
  const decalage = s.range === 'limited' ? -16 / 219 : 0;
  const m = matrixCorrection(s.matrix);
  const v: number[] = [];
  for (let i = 0; i < 3; i++) {
    const somme = m[i][0] + m[i][1] + m[i][2];
    v.push(m[i][0] * pente, m[i][1] * pente, m[i][2] * pente, 0, decalage * somme);
  }
  v.push(0, 0, 0, 1, 0);
  return v.map((x) => Math.round(x * 1e6) / 1e6);
}

const cle = 'rigel-colors';
const idFiltre = 'rigel-colors-filter';
const idStyle = 'rigel-colors-style';

export function loadColorSettings(): ColorSettings {
  try {
    const v = JSON.parse(localStorage.getItem(cle) ?? '{}');
    return {
      range: v.range === 'limited' ? 'limited' : 'full',
      matrix: v.matrix === '601as709' || v.matrix === '709as601' ? v.matrix : 'none'
    };
  } catch {
    return { range: 'full', matrix: 'none' };
  }
}

// Pose (ou retire) le filtre sur l'image du KVM et garde le choix dans ce
// navigateur.
export function applyColorSettings(s: ColorSettings) {
  try {
    localStorage.setItem(cle, JSON.stringify(s));
  } catch {
    // stockage indisponible : le réglage vaut pour cette page seulement
  }
  document.getElementById(idFiltre)?.remove();
  document.getElementById(idStyle)?.remove();
  const valeurs = colorMatrixValues(s);
  if (!valeurs) return;
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('id', idFiltre);
  svg.setAttribute('width', '0');
  svg.setAttribute('height', '0');
  svg.setAttribute('aria-hidden', 'true');
  svg.style.position = 'absolute';
  const filtre = document.createElementNS(ns, 'filter');
  filtre.setAttribute('id', 'rigel-colors');
  filtre.setAttribute('color-interpolation-filters', 'sRGB');
  const matrice = document.createElementNS(ns, 'feColorMatrix');
  matrice.setAttribute('type', 'matrix');
  matrice.setAttribute('values', valeurs.join(' '));
  filtre.appendChild(matrice);
  svg.appendChild(filtre);
  document.body.appendChild(svg);
  const style = document.createElement('style');
  style.id = idStyle;
  style.textContent = '#screen { filter: url(#rigel-colors); }';
  document.head.appendChild(style);
}
