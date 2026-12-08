import { useEffect, useRef, useState } from 'react';

import { http } from '@/lib/http.ts';

// Barre d'outils de Rigel (08/12, demande d'Emm) : la liste des outils, leur
// groupe et leur nom, les boutons par défaut, et la lecture et l'écriture
// des boutons épinglés sur le KVM (/api/rigel/toolbar), donc la même barre
// sur le Mac et sur l'iPad. Le panneau « + » est dans toolbar.tsx.

export type ToolGroup = 'display' | 'media' | 'input' | 'tools' | 'automation' | 'system';

export type ToolId =
  | 'screen'
  | 'portal'
  | 'screenText'
  | 'connectionStats'
  | 'recorder'
  | 'colors'
  | 'pictureInPicture'
  | 'volume'
  | 'microphone'
  | 'keyboard'
  | 'mouse'
  | 'macros'
  | 'preview'
  | 'image'
  | 'script'
  | 'terminal'
  | 'wol'
  | 'screenTimelapse'
  | 'power'
  | 'fullscreen';

// Le nom de chaque outil : une clé déjà traduite dans les 21 langues quand
// l'outil en avait une, sinon une clé ajoutée au bloc 077.
export const TOOLS: { id: ToolId; group: ToolGroup; label: string }[] = [
  { id: 'screen', group: 'display', label: 'screen.title' },
  { id: 'portal', group: 'display', label: 'portal.title' },
  { id: 'screenText', group: 'display', label: 'settings.rigelKvm.textMenu' },
  { id: 'connectionStats', group: 'display', label: 'settings.rigelKvm.stats' },
  { id: 'recorder', group: 'display', label: 'settings.rigelKvm.recStart' },
  { id: 'colors', group: 'display', label: 'settings.rigelKvm.colors' },
  { id: 'pictureInPicture', group: 'display', label: 'settings.rigelKvm.toolPip' },
  { id: 'volume', group: 'media', label: 'volume.title' },
  { id: 'microphone', group: 'media', label: 'microphone.title' },
  { id: 'keyboard', group: 'input', label: 'keyboard.title' },
  { id: 'mouse', group: 'input', label: 'mouse.title' },
  { id: 'macros', group: 'input', label: 'settings.rigelKvm.macros' },
  { id: 'preview', group: 'input', label: 'preview.title' },
  { id: 'image', group: 'tools', label: 'storage.title' },
  { id: 'script', group: 'tools', label: 'script.title' },
  { id: 'terminal', group: 'tools', label: 'terminal.title' },
  { id: 'wol', group: 'tools', label: 'wol.title' },
  { id: 'screenTimelapse', group: 'automation', label: 'settings.rigelKvm.toolTimelapse' },
  { id: 'power', group: 'automation', label: 'settings.rigelKvm.toolRobot' },
  { id: 'fullscreen', group: 'system', label: 'fullscreen.toggle' }
];

export const GROUP_LABELS: Record<ToolGroup, string> = {
  display: 'settings.rigelKvm.barGDisplay',
  media: 'settings.rigelKvm.barGMedia',
  input: 'settings.rigelKvm.barGInput',
  tools: 'settings.rigelKvm.barGTools',
  automation: 'settings.rigelKvm.barGAuto',
  system: 'settings.rigelKvm.barGSystem'
};

// Six boutons par défaut : ceux dont on se sert à chaque séance (vidéo,
// clavier, souris, macros, disques, plein écran). Les 14 autres sont à un
// clic, dans le panneau.
export const DEFAULT_PINNED: ToolId[] = [
  'screen',
  'keyboard',
  'mouse',
  'macros',
  'image',
  'fullscreen'
];

const known = new Set<string>(TOOLS.map((tool) => tool.id));

function clean(list: unknown): ToolId[] | null {
  if (!Array.isArray(list)) return null;
  const out: ToolId[] = [];
  for (const id of list) {
    if (typeof id === 'string' && known.has(id) && !out.includes(id as ToolId)) {
      out.push(id as ToolId);
    }
  }
  return out;
}

// Les boutons épinglés, lus puis écrits sur le KVM. Tant que la lecture
// n'a pas répondu, les boutons par défaut s'affichent ; un KVM qui ne connaît
// pas encore /toolbar (ancien firmware) garde aussi les boutons par défaut.
export function usePinnedTools() {
  const [pinned, setPinned] = useState<ToolId[]>(DEFAULT_PINNED);
  const saved = useRef(false);

  useEffect(() => {
    http
      .get('/api/rigel/toolbar')
      .then((rsp: { code: number; data?: { pinned?: unknown } }) => {
        if (saved.current || rsp.code !== 0) return;
        const list = clean(rsp.data?.pinned);
        if (list) setPinned(list);
      })
      .catch(() => {});
  }, []);

  function save(next: ToolId[]) {
    saved.current = true;
    setPinned(next);
    http.post('/api/rigel/toolbar', { pinned: next }).catch(() => {});
  }

  return { pinned, save };
}
