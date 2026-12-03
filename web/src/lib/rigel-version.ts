import { useEffect, useState } from 'react';

// Version de Rigel, la même que celle de l'écran du boîtier
// (rigel/src/pages.hpp, VERSION_RIGEL) ; scripts/rigel-version.test.mjs
// vérifie que les deux restent égales.
export const RIGEL_VERSION = '0.3.0';

// Numéro du build et commit écrits par la CI à côté de l'interface
// (/rigel-build.json). Absent en développement : null.
export type RigelBuild = { build: number; commit: string };

export function useRigelBuild() {
  const [build, setBuild] = useState<RigelBuild | null>(null);
  useEffect(() => {
    fetch('/rigel-build.json', { cache: 'no-store' })
      .then((r) => (r.ok ? r.json() : null))
      .then((b) => {
        if (b && typeof b.build === 'number')
          setBuild({ build: b.build, commit: String(b.commit ?? '') });
      })
      .catch(() => setBuild(null));
  }, []);
  return build;
}
