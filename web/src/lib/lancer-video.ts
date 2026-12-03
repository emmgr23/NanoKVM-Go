// Lecture de la vidéo du KVM (03/12). Brave bloque la lecture automatique,
// même muette : mesuré dans le Brave d'Emm, 617 images reçues, lecteur resté
// en pause, écran noir, et play() refusé « can only be initiated by a user
// gesture ». On essaie tout de suite ; si c'est refusé, le premier geste sur
// la page (clic, touche) relance la lecture.
export function lancerVideo(video: HTMLVideoElement) {
  const essayer = () =>
    video.play().then(
      () => true,
      () => false
    );
  void essayer().then((ok) => {
    if (ok) return;
    const auGeste = () => {
      void essayer().then((lance) => {
        if (lance) {
          window.removeEventListener('pointerdown', auGeste, true);
          window.removeEventListener('keydown', auGeste, true);
        }
      });
    };
    window.addEventListener('pointerdown', auGeste, true);
    window.addEventListener('keydown', auGeste, true);
  });
}
