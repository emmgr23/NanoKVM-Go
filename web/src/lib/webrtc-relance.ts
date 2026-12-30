// Relance automatique de la vidéo WebRTC (30/12).
// Le 30/12, Emm voyait sans cesse « WebRTC could not connect » : la page
// déclarait l'échec dès la première coupure (redémarrage du KVM après une mise
// à jour, Wi-Fi qui décroche) ou si la connexion mettait plus de 10 s à
// s'établir pendant le démarrage du boîtier (charge mesurée à 2,57 une minute
// après le démarrage), et ne réessayait jamais.

// 5 relances à 1, 2, 4, 8 puis 15 s : 30 s en tout, plus que les 15 à 16 s
// mesurées pour un redémarrage à chaud du KVM le 28/12, donc la vidéo revient
// seule après un redémarrage avant que le message n'apparaisse.
export const RELANCES_MAX = 5;
const DELAIS_MS = [1000, 2000, 4000, 8000, 15000];

// 20 s pour établir la connexion au lieu de 10 : un KVM qui vient de démarrer
// répond plus lentement.
export const DELAI_CONNEXION_MS = 20 * 1000;

// Une coupure « disconnected » se rétablit souvent seule ; on attend 5 s avant
// de reconstruire la connexion.
export const DELAI_COUPURE_MS = 5 * 1000;

export function delaiRelance(echecs: number): number {
  if (echecs < 0) return DELAIS_MS[0];
  return DELAIS_MS[Math.min(echecs, DELAIS_MS.length - 1)];
}

// Vrai tant qu'on doit encore réessayer plutôt qu'afficher le message.
export function doitRelancer(echecs: number): boolean {
  return echecs < RELANCES_MAX;
}
