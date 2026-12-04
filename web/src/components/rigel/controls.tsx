import type { ButtonHTMLAttributes, ReactNode } from 'react';
import clsx from 'clsx';

// Boutons et lignes des pages du bloc 075 (04/12), mêmes classes que les
// pages Automatisations et Sauvegarde : 36 px de haut, bord fin, texte 13 px.

export const RButton = ({
  className,
  children,
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { children: ReactNode }) => (
  <button
    type="button"
    className={clsx(
      'box-border inline-flex h-9 shrink-0 cursor-pointer items-center gap-2 rounded-lg border border-solid border-neutral-700/60 bg-neutral-800/60 px-3.5 font-[inherit] text-[13px] font-medium text-neutral-200 transition-colors hover:border-neutral-500 hover:text-neutral-50 disabled:cursor-default disabled:opacity-50',
      className
    )}
    {...rest}
  >
    {children}
  </button>
);

export const IconButton = ({
  className,
  children,
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { children: ReactNode }) => (
  <button
    type="button"
    className={clsx(
      'inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-lg border-0 bg-transparent font-[inherit] text-neutral-400 transition-colors hover:bg-neutral-700/60 hover:text-neutral-100 disabled:cursor-default disabled:opacity-40',
      className
    )}
    {...rest}
  >
    {children}
  </button>
);

// Ligne de réglage : libellé et aide à gauche, contrôle à droite.
export const Row = ({
  label,
  hint,
  children
}: {
  label: ReactNode;
  hint?: ReactNode;
  children?: ReactNode;
}) => (
  <div className="flex items-center justify-between gap-4">
    <div className="min-w-0">
      <div className="text-[14px] text-neutral-100">{label}</div>
      {hint && <div className="mt-0.5 text-[12px] leading-relaxed text-neutral-500">{hint}</div>}
    </div>
    {children && <div className="flex shrink-0 items-center gap-2">{children}</div>}
  </div>
);

// Pastille d'état : verte, orange, rouge ou grise.
export const Dot = ({ tone }: { tone: 'ok' | 'warn' | 'bad' | 'off' }) => (
  <span
    className={clsx(
      'inline-block size-2 shrink-0 rounded-full',
      tone === 'ok' && 'bg-emerald-400',
      tone === 'warn' && 'bg-amber-400',
      tone === 'bad' && 'bg-red-400',
      tone === 'off' && 'bg-neutral-600'
    )}
  />
);

// Message sous une carte quand une fonction n'est pas disponible : ce que le
// boîtier a répondu, tel quel.
export const Notice = ({ children }: { children: ReactNode }) => (
  <div className="rounded-lg bg-neutral-800/50 px-3 py-2 text-[12px] leading-relaxed text-neutral-400">
    {children}
  </div>
);
