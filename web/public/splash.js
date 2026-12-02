// Écran de démarrage (02/12) : posé avant tout le reste de la page, il lit le
// thème choisi dans l'interface (même clé que lib/theme.ts) pour que
// l'écran de démarrage ait déjà ses couleurs. Fichier à part : la politique
// de sécurité du boîtier interdit le script écrit dans la page.
// Sans thème choisi, l'écran de démarrage est en cyberpunk (titre jaune),
// demande d'Emm le 02/12.
(function () {
  var theme = 'cyberpunk';
  try {
    var v = localStorage.getItem('nano-kvm-theme');
    if (v === 'dark' || v === 'light' || v === 'cyberpunk' || v === 'neon') theme = v;
  } catch (e) {
    // stockage indisponible : cyberpunk
  }
  document.documentElement.setAttribute('data-splash', theme);
})();
