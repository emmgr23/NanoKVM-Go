// Marque « KVM Rigel » de la barre de menu : lettres anguleuses dessinées ici
// (pas de police), inclinées de 12°, sur une ombre décalée, et deux tranches
// horizontales qui sautent brièvement toutes les 7 s. Couleurs prises dans
// themes.css (--kvm-face, --kvm-ombre, --kvm-rayure), une paire par thème.
// « RIGEL » (demande d'Emm le 01/12) reprend le même dessin, plus petit et
// calé sur le bas de « KVM », pour signer le fork.

// Lettres dans une grille de 40 de haut : K, V et M, avec des coupes en biais.
const LETTRES =
  'M0 0H10V15L22 0H34L19 19L35 40H23L10 23V40H0Z' +
  'M37 0H48L56 25L64 0H75L61 40H51Z' +
  'M78 0H90L98 17L106 0H118V40H108V17L101 31H95L88 17V40H78Z';

// R, I, G, E et L dans la même grille de 40, mêmes fûts de 10 et mêmes coins
// coupés en biais, 3 d'écart entre les lettres comme pour K, V et M.
// Le R et le G ont un creux : dessinés en evenodd.
const RIGEL =
  // R de 0 à 33, creux de 10 à 22 sur 9 à 16.
  'M0 0H25L33 8V18L27 23L33 40H21L16 25H10V40H0Z M10 9V16H21L22 15V10L21 9Z' +
  // I de 36 à 46.
  'M36 0H46V40H36Z' +
  // G de 49 à 81, avec son coin coupé en haut à gauche et en bas à gauche.
  'M57 0H81V10H61L59 12V28L61 30H71V25H66V17H81V40H57L49 32V8Z' +
  // E de 84 à 112.
  'M84 0H112V9H94V16H108V24H94V31H112V40H84Z' +
  // L de 115 à 141.
  'M115 0H125V31H141V40H115Z';

// RIGEL à 60 % de KVM (24 de haut sur 40), 10 après la fin de KVM (118),
// calé en bas : décalé de 16 (40 moins 24).
const RIGEL_ECHELLE = 0.6;
const RIGEL_X = 128;
const RIGEL_Y = 40 - 40 * RIGEL_ECHELLE;

// Largeur totale : 128 plus 141 × 0,6 = 213, plus 11 de marge pour
// l'inclinaison et l'ombre, soit 224.
const LARGEUR = 224;

// Tranches qui glissent : y 9 à 14 et y 27 à 30, dans la grille de 40.
const TRANCHES = [
  { id: 'a', y: 9, h: 5 },
  { id: 'b', y: 27, h: 3 }
];

// Un calque du mot entier (KVM plus RIGEL) dans une couleur.
const Calque = ({ couleur, ombre }: { couleur: string; ombre?: boolean }) => (
  <>
    {/* Ombre décalée de 3 à droite et 2 en bas. */}
    <path d={LETTRES} style={{ fill: couleur }} transform={ombre ? 'translate(3 2)' : undefined} />
    <g transform={`translate(${RIGEL_X} ${RIGEL_Y}) scale(${RIGEL_ECHELLE})`}>
      {/* Même décalage d'ombre à l'écran : 3 / 0,6 = 5 et 2 / 0,6 ≈ 3,3. */}
      <path
        d={RIGEL}
        fillRule="evenodd"
        style={{ fill: couleur }}
        transform={ombre ? 'translate(5 3.3)' : undefined}
      />
    </g>
  </>
);

// barre : dans la barre de menu, où themes.css ne garde que KVM sous 820 px.
export const KvmWordmark = ({
  height = 22,
  barre = false
}: {
  height?: number;
  barre?: boolean;
}) => {
  const width = (height * LARGEUR) / 40;
  return (
    <div
      className={`kvm-mot pointer-events-none select-none items-center px-2${barre ? 'kvm-mot--barre' : ''}`}
      aria-label="KVM Rigel"
    >
      <svg
        width={width}
        height={height}
        viewBox={`-4 0 ${LARGEUR} 40`}
        aria-hidden="true"
        // Sous 820 px de large, themes.css ramène la largeur à celle de KVM
        // seul : « slice » garde la hauteur et coupe RIGEL à droite.
        preserveAspectRatio="xMinYMid slice"
      >
        <defs>
          {/* Forme des lettres, pour que les rayures ne débordent pas dans
              les vides (au-dessus de RIGEL et entre les lettres). Repère
              incliné, comme le groupe qui l'utilise. */}
          <clipPath id="kvm-lettres">
            <path d={LETTRES} />
            <path
              d={RIGEL}
              clipRule="evenodd"
              transform={`translate(${RIGEL_X} ${RIGEL_Y}) scale(${RIGEL_ECHELLE})`}
            />
          </clipPath>
          {TRANCHES.map((t) => (
            <clipPath key={t.id} id={`kvm-tranche-${t.id}`}>
              <rect x="-10" y={t.y} width={LARGEUR + 20} height={t.h} />
            </clipPath>
          ))}
        </defs>
        <g transform="skewX(-12) translate(8 0)">
          <g opacity="0.85">
            <Calque couleur="var(--kvm-ombre)" ombre />
          </g>
          <Calque couleur="var(--kvm-face)" />
          {/* Fines rayures sombres dans la face (0,9 de haut). */}
          <g clipPath="url(#kvm-lettres)">
            {[6, 14, 22, 33].map((y) => (
              <rect
                key={y}
                x="-6"
                y={y}
                width={LARGEUR + 10}
                height="0.9"
                style={{ fill: 'var(--kvm-rayure)' }}
                opacity="0.55"
              />
            ))}
          </g>
          {TRANCHES.map((t) => (
            <g key={t.id} className={`tranche-${t.id}`} clipPath={`url(#kvm-tranche-${t.id})`}>
              <Calque couleur="var(--kvm-ombre)" ombre />
              <Calque couleur="var(--kvm-face)" />
            </g>
          ))}
        </g>
      </svg>
    </div>
  );
};
