// Retrait de l'écran de démarrage (index.html, 02/12).
//
// Il reste au moins 1,4 s depuis le début du chargement de la page : un
// cycle d'animation complet du courant (2,6 s) n'est pas nécessaire, mais en
// dessous d'une seconde il ne ferait que clignoter. Ensuite il part dès que
// l'interface a affiché autre chose que son indicateur de chargement, et au
// plus tard 8 s après le début, pour ne jamais masquer une page lente ou en
// erreur.
const DUREE_MIN_MS = 1400;
const DUREE_MAX_MS = 8000;
// Fondu de 350 ms (transition de #splash dans index.html).
const FONDU_MS = 350;

export function hideSplash(immediat = false) {
  const splash = document.getElementById('splash');
  if (!splash) return;
  const root = document.getElementById('root');

  let parti = false;
  const partir = () => {
    if (parti) return;
    parti = true;
    observateur?.disconnect();
    splash.classList.add('splash-fin');
    window.setTimeout(() => splash.remove(), FONDU_MS);
  };

  if (immediat || !root) {
    partir();
    return;
  }

  // L'interface est prête quand #root contient autre chose que le Spin de
  // Suspense.
  const prete = () => root.childElementCount > 0 && !root.querySelector(':scope > div > .ant-spin');

  let observateur: MutationObserver | null = null;
  const attendre = () => {
    if (prete()) {
      partir();
      return;
    }
    observateur = new MutationObserver(() => {
      if (prete()) partir();
    });
    observateur.observe(root, { childList: true, subtree: true });
  };

  const ecoule = performance.now();
  window.setTimeout(attendre, Math.max(0, DUREE_MIN_MS - ecoule));
  window.setTimeout(partir, Math.max(0, DUREE_MAX_MS - ecoule));
}
