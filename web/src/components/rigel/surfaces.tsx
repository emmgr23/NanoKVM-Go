import type { ReactNode } from 'react';
import clsx from 'clsx';

import { ButtonBase } from '@/components/ui/button-base.tsx';

// Briques de l'interface web refaite (01/12), dans le langage de l'écran du
// boîtier : cartes arrondies, tuiles à icône avec un point vert quand le
// service est actif, grandes valeurs, peu de texte. Les couleurs viennent
// des neutral de Tailwind, que chaque thème redéfinit (themes.css) : les
// quatre thèmes suivent sans règle de plus.

// Carte : surface arrondie de 12 px (le rayon des cartes de l'écran, 14 px
// sur 240 de large, ramené à la taille de la page web).
export const Card = ({ className, children }: { className?: string; children: ReactNode }) => (
  <div
    className={clsx(
      'box-border rounded-xl border border-neutral-700/40 bg-neutral-800/40',
      className
    )}
  >
    {children}
  </div>
);

// Titre de section : petit et discret, la hiérarchie vient des cartes.
// Le titre porte sa marge du haut (28 px) : 28 px séparent deux groupes,
// 10 px séparent le titre de ses tuiles.
export const SectionLabel = ({ children }: { children: ReactNode }) => (
  <div className="mb-2.5 mt-7 px-1 text-[12px] font-medium text-neutral-500">{children}</div>
);

// Point d'état, comme sur les tuiles de l'écran : vert actif, bleu nouveauté.
export const StatusDot = ({ tone = 'green' }: { tone?: 'green' | 'blue' | 'amber' }) => (
  <span
    className={clsx(
      'inline-block size-[7px] rounded-full',
      tone === 'green' && 'bg-green-500',
      tone === 'blue' && 'bg-blue-500',
      tone === 'amber' && 'bg-amber-500'
    )}
  />
);

type TileProps = {
  icon: ReactNode;
  label: string;
  dot?: 'green' | 'blue' | 'amber';
  value?: string; // petite valeur sous le libellé (nombre d'appareils, version)
  href?: string;
  onClick?: () => void;
  selected?: boolean;
};

const tileClass =
  'group relative box-border flex h-[96px] w-full min-w-0 flex-col items-center justify-center gap-2 rounded-xl border border-neutral-700/40 bg-neutral-800/40 px-2 text-center text-neutral-300 transition-colors duration-100 hover:border-neutral-600/60 hover:bg-neutral-700/40 hover:text-neutral-50';

// Tuile à icône : la tuile des Réglages de l'écran, en plus grand.
export const Tile = ({ icon, label, dot, value, href, onClick, selected }: TileProps) => {
  const inner = (
    <>
      {dot && (
        <span className="absolute right-2.5 top-2.5">
          <StatusDot tone={dot} />
        </span>
      )}
      {/* Icône à la couleur de la marque KVM du thème (themes.css). */}
      <span
        className="flex size-6 items-center justify-center"
        style={{ color: 'var(--rigel-accent)' }}
      >
        {icon}
      </span>
      {/* Deux lignes au plus : « Signaler un problème » tient en chasse fixe. */}
      <span className="line-clamp-2 max-w-full text-[12.5px] leading-tight">{label}</span>
      {value && <span className="-mt-1 text-[11px] text-neutral-500">{value}</span>}
    </>
  );
  if (href) {
    return (
      <a className={tileClass} href={href} target="_blank" rel="noreferrer">
        {inner}
      </a>
    );
  }
  return (
    <ButtonBase
      className={clsx(tileClass, selected && 'border-neutral-500/70 bg-neutral-700/50')}
      onClick={onClick}
    >
      {inner}
    </ButtonBase>
  );
};

// Carte d'information : icône, petit libellé, grande valeur.
export const InfoCard = ({
  icon,
  label,
  value,
  extra,
  className
}: {
  icon: ReactNode;
  label: ReactNode;
  value: ReactNode;
  extra?: ReactNode;
  className?: string;
}) => (
  <Card className={clsx('flex min-w-0 items-start gap-3 px-4 py-3.5', className)}>
    <span className="mt-0.5 flex size-4 shrink-0 items-center justify-center text-neutral-500">
      {icon}
    </span>
    <div className="min-w-0 flex-1">
      <div className="flex items-center gap-1.5 text-[11.5px] text-neutral-500">{label}</div>
      <div className="mt-0.5 break-words text-[15px] font-medium text-neutral-100">{value}</div>
    </div>
    {extra}
  </Card>
);
