// Lecture de la vidéo du KVM (03/12). Brave bloque la lecture automatique,
// même muette : mesuré dans le Brave d'Emm, 617 images reçues, lecteur resté
// en pause, écran noir, et play() refusé « can only be initiated by a user
// gesture ». On essaie tout de suite ; si c'est refusé, le premier geste sur
// la page (clic, touche) relance la lecture.
// 30/12 : onBloquee(true) quand le navigateur refuse la lecture, pour que la
// page affiche « cliquez pour afficher l'écran » au lieu d'un écran noir muet ;
// onBloquee(false) dès que la vidéo joue.
export function lancerVideo(video: HTMLVideoElement, onBloquee?: (bloquee: boolean) => void) {
  const essayer = () =>
    video.play().then(
      () => true,
      () => false
    );
  void essayer().then((ok) => {
    onBloquee?.(!ok);
    if (ok) return;
    const auGeste = () => {
      void essayer().then((lance) => {
        if (lance) {
          onBloquee?.(false);
          window.removeEventListener('pointerdown', auGeste, true);
          window.removeEventListener('keydown', auGeste, true);
        }
      });
    };
    window.addEventListener('pointerdown', auGeste, true);
    window.addEventListener('keydown', auGeste, true);
  });
}
