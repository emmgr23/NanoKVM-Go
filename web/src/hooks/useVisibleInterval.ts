import { useEffect, useRef } from 'react';

// Relève périodique qui s'arrête quand l'onglet du navigateur est caché.
// 18/12 : la page USB interrogeait le boîtier 40 fois par minute pour les
// lecteurs et autant pour la webcam, même pendant qu'Emm était sur une
// autre page. Au retour sur l'onglet, une relève part tout de suite.
export function useVisibleInterval(fn: () => void, ms: number) {
  const ref = useRef(fn);
  ref.current = fn;
  useEffect(() => {
    let id: number | undefined;
    const demarrer = () => {
      if (id !== undefined || document.hidden) return;
      ref.current();
      id = window.setInterval(() => ref.current(), ms);
    };
    const arreter = () => {
      if (id !== undefined) window.clearInterval(id);
      id = undefined;
    };
    const changer = () => (document.hidden ? arreter() : demarrer());
    demarrer();
    document.addEventListener('visibilitychange', changer);
    return () => {
      arreter();
      document.removeEventListener('visibilitychange', changer);
    };
  }, [ms]);
}
