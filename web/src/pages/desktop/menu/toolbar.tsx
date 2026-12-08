import { useState, type DragEvent, type ReactNode } from 'react';
import clsx from 'clsx';
import { GripVerticalIcon, PinIcon, PinOffIcon, RotateCcwIcon, XIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';

import { ButtonBase } from '@/components/ui/button-base.tsx';

import {
  DEFAULT_PINNED,
  GROUP_LABELS,
  TOOLS,
  type ToolGroup,
  type ToolId
} from './toolbar-config.ts';

// Barre d'outils de Rigel (08/12, demande d'Emm) : quelques boutons épinglés
// dans la barre, tous les autres dans le panneau « + », rangés par groupe
// avec leur nom écrit en clair. Épingler, retirer et l'ordre sont gardés sur
// le KVM (/api/rigel/toolbar), donc la même barre sur le Mac et sur l'iPad.

type PanelProps = {
  pinned: ToolId[];
  available: (id: ToolId) => boolean;
  render: (id: ToolId) => ReactNode;
  onChange: (next: ToolId[]) => void;
  onClose: () => void;
};

// Le panneau « + » : en haut, les boutons de la barre dans leur ordre (on les
// glisse pour les déplacer) ; dessous, tous les outils par groupe, chacun
// utilisable tout de suite et épinglable d'un geste.
export const ToolsPanel = ({ pinned, available, render, onChange, onClose }: PanelProps) => {
  const { t } = useTranslation();
  const [dragging, setDragging] = useState<ToolId | null>(null);
  const [over, setOver] = useState<number | null>(null);

  const label = (id: ToolId) => t(TOOLS.find((tool) => tool.id === id)?.label ?? id);
  const inBar = pinned.filter(available);

  function toggle(id: ToolId) {
    onChange(pinned.includes(id) ? pinned.filter((p) => p !== id) : [...pinned, id]);
  }

  function drop(index: number) {
    if (!dragging) return;
    const without = pinned.filter((p) => p !== dragging);
    // L'indice visé est compté dans la liste affichée (outils disponibles),
    // on le reporte dans la liste complète pour ne rien perdre.
    const target = inBar[index];
    const at = target ? without.indexOf(target) : without.length;
    without.splice(at < 0 ? without.length : at, 0, dragging);
    onChange(without);
    setDragging(null);
    setOver(null);
  }

  const groups = (Object.keys(GROUP_LABELS) as ToolGroup[])
    .map((group) => ({
      group,
      tools: TOOLS.filter((tool) => tool.group === group && available(tool.id))
    }))
    .filter((g) => g.tools.length > 0);

  return (
    <div
      className="pointer-events-auto w-[min(640px,calc(100vw-24px))] rounded-2xl border border-solid border-neutral-700/50 bg-neutral-900/95 p-4 text-neutral-200 shadow-2xl shadow-black/50 backdrop-blur-xl"
      onKeyDown={(event) => {
        if (event.key === 'Escape') onClose();
      }}
    >
      <div className="mb-2 flex items-center justify-between">
        <span className="text-[11px] font-semibold uppercase tracking-wider text-neutral-500">
          {t('settings.rigelKvm.barInBar')}
        </span>
        <div className="flex items-center gap-1">
          <ButtonBase
            className="inline-flex h-7 items-center gap-1.5 rounded-md px-2 text-xs text-neutral-400 transition-colors hover:bg-white/[0.06] hover:text-neutral-100"
            onClick={() => onChange(DEFAULT_PINNED)}
          >
            <RotateCcwIcon size={13} />
            {t('settings.rigelKvm.barReset')}
          </ButtonBase>
          <ButtonBase
            aria-label={t('settings.close')}
            className="flex h-7 w-7 items-center justify-center rounded-md text-neutral-400 transition-colors hover:bg-white/[0.06] hover:text-neutral-100"
            onClick={onClose}
          >
            <XIcon size={15} />
          </ButtonBase>
        </div>
      </div>

      {inBar.length === 0 ? (
        <div className="rounded-xl border border-dashed border-neutral-700 px-3 py-3 text-center text-xs text-neutral-400">
          {t('settings.rigelKvm.barEmpty')}
        </div>
      ) : (
        <div
          className="flex flex-wrap gap-1.5"
          onDragOver={(event) => event.preventDefault()}
          onDrop={() => drop(inBar.length)}
        >
          {inBar.map((id, index) => (
            <div
              key={id}
              draggable
              onDragStart={(event: DragEvent) => {
                event.dataTransfer.effectAllowed = 'move';
                setDragging(id);
              }}
              onDragEnd={() => {
                setDragging(null);
                setOver(null);
              }}
              onDragOver={(event) => {
                event.preventDefault();
                event.stopPropagation();
                setOver(index);
              }}
              onDrop={(event) => {
                event.stopPropagation();
                drop(index);
              }}
              className={clsx(
                'group flex h-8 cursor-grab items-center gap-1 rounded-lg border border-solid pl-1 pr-1.5 text-xs transition-colors active:cursor-grabbing',
                dragging === id
                  ? 'border-blue-500/60 bg-blue-500/10 opacity-60'
                  : over === index && dragging
                    ? 'border-blue-400/70 bg-white/[0.06]'
                    : 'border-neutral-700/70 bg-white/[0.04]'
              )}
            >
              <GripVerticalIcon size={13} className="text-neutral-500" />
              <span className="max-w-[180px] truncate text-neutral-200">{label(id)}</span>
              <ButtonBase
                aria-label={t('settings.rigelKvm.barUnpin')}
                title={t('settings.rigelKvm.barUnpin')}
                className="ml-0.5 flex h-5 w-5 items-center justify-center rounded text-neutral-500 transition-colors hover:bg-white/[0.08] hover:text-neutral-100"
                onClick={() => toggle(id)}
              >
                <XIcon size={12} />
              </ButtonBase>
            </div>
          ))}
        </div>
      )}
      <p className="mb-0 mt-2 text-[11px] leading-snug text-neutral-500">
        {t('settings.rigelKvm.barOrderHint')}
      </p>

      <div className="my-3 h-px bg-neutral-700/60" />

      <span className="text-[11px] font-semibold uppercase tracking-wider text-neutral-500">
        {t('settings.rigelKvm.barAllTools')}
      </span>
      <div className="mt-2 flex max-h-[min(60vh,460px)] flex-col gap-3 overflow-y-auto pr-1">
        {groups.map(({ group, tools }) => (
          <div key={group}>
            <div className="mb-1.5 text-xs font-medium text-neutral-400">
              {t(GROUP_LABELS[group])}
            </div>
            <div className="grid grid-cols-[repeat(auto-fill,minmax(112px,1fr))] gap-1.5">
              {tools.map((tool) => {
                const isPinned = pinned.includes(tool.id);
                return (
                  <div
                    key={tool.id}
                    className={clsx(
                      'relative flex flex-col items-center gap-1 rounded-xl border border-solid px-2 pb-2 pt-2.5 transition-colors',
                      isPinned
                        ? 'border-blue-500/30 bg-blue-500/[0.06]'
                        : 'border-neutral-700/50 bg-white/[0.025] hover:border-neutral-600'
                    )}
                  >
                    <div className="flex h-[30px] items-center justify-center">
                      {render(tool.id)}
                    </div>
                    <span className="line-clamp-2 w-full text-center text-[11.5px] leading-tight text-neutral-300">
                      {t(tool.label)}
                    </span>
                    <ButtonBase
                      aria-label={t(
                        isPinned ? 'settings.rigelKvm.barUnpin' : 'settings.rigelKvm.barPin'
                      )}
                      title={t(
                        isPinned ? 'settings.rigelKvm.barUnpin' : 'settings.rigelKvm.barPin'
                      )}
                      onClick={() => toggle(tool.id)}
                      className={clsx(
                        'absolute right-1 top-1 flex h-5 w-5 items-center justify-center rounded transition-colors',
                        isPinned
                          ? 'text-blue-300 hover:bg-white/[0.08]'
                          : 'text-neutral-500 hover:bg-white/[0.08] hover:text-neutral-100'
                      )}
                    >
                      {isPinned ? <PinOffIcon size={12} /> : <PinIcon size={12} />}
                    </ButtonBase>
                  </div>
                );
              })}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
