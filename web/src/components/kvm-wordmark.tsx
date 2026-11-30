// Marque « KVM » de la barre de menu : lettres anguleuses dessinées ici (pas
// de police), inclinées de 12°, sur une ombre décalée, et deux tranches
// horizontales qui sautent brièvement toutes les 7 s. Couleurs prises dans
// themes.css (--kvm-face, --kvm-ombre, --kvm-rayure), une paire par thème.

// Lettres dans une grille de 40 de haut : K, V et M, avec des coupes en biais.
const LETTRES =
  'M0 0H10V15L22 0H34L19 19L35 40H23L10 23V40H0Z' +
  'M37 0H48L56 25L64 0H75L61 40H51Z' +
  'M78 0H90L98 17L106 0H118V40H108V17L101 31H95L88 17V40H78Z';

// Tranches qui glissent : y 9 à 14 et y 27 à 30, dans la grille de 40.
const TRANCHES = [
  { id: 'a', y: 9, h: 5 },
  { id: 'b', y: 27, h: 3 }
];

export const KvmWordmark = ({ height = 22 }: { height?: number }) => {
  // 118 de large sur 40, plus 10 de marge pour l'inclinaison et l'ombre.
  const width = (height * 128) / 40;
  return (
    <div className="kvm-mot pointer-events-none select-none items-center px-2" aria-label="KVM">
      <svg width={width} height={height} viewBox="-4 0 128 40" aria-hidden="true">
        <defs>
          {TRANCHES.map((t) => (
            <clipPath key={t.id} id={`kvm-tranche-${t.id}`}>
              <rect x="-10" y={t.y} width="150" height={t.h} />
            </clipPath>
          ))}
        </defs>
        <g transform="skewX(-12) translate(8 0)">
          {/* Ombre cyan décalée de 3 à droite et 2 en bas. */}
          <path
            d={LETTRES}
            style={{ fill: 'var(--kvm-ombre)' }}
            opacity="0.85"
            transform="translate(3 2)"
          />
          <path d={LETTRES} style={{ fill: 'var(--kvm-face)' }} />
          {/* Fines rayures sombres dans le jaune (1 de haut, tous les 8). */}
          {[6, 14, 22, 33].map((y) => (
            <rect
              key={y}
              x="-6"
              y={y}
              width="130"
              height="0.9"
              style={{ fill: 'var(--kvm-rayure)' }}
              opacity="0.55"
            />
          ))}
          {TRANCHES.map((t) => (
            <g key={t.id} className={`tranche-${t.id}`} clipPath={`url(#kvm-tranche-${t.id})`}>
              <path d={LETTRES} style={{ fill: 'var(--kvm-ombre)' }} transform="translate(3 2)" />
              <path d={LETTRES} style={{ fill: 'var(--kvm-face)' }} />
            </g>
          ))}
        </g>
      </svg>
    </div>
  );
};
