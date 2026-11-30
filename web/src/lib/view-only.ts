import { suspendInput } from '@/lib/input-suspension.ts';

// Mode « regarder seulement » de Rigel : la page n'envoie ni souris ni clavier.
// Pour la page ouverte sur l'ordinateur que le boîtier pilote : chaque
// mouvement envoyé y fait bouger le vrai pointeur, la page le renvoie, et le
// pointeur part hors de la fenêtre (constaté par Emm le 30/11 sur son Mac).
// Passe par suspendInput, qui coupe toutes les voies HID de la page (souris,
// clavier, clavier virtuel, menus, WebHID), comme pendant la visite guidée.

const CLE = 'rigel-view-only';
let relacher: (() => void) | null = null;

export function isViewOnly() {
  try {
    return localStorage.getItem(CLE) === '1';
  } catch {
    return false;
  }
}

export function applyViewOnly(actif: boolean) {
  if (actif && !relacher) relacher = suspendInput(CLE);
  if (!actif && relacher) {
    relacher();
    relacher = null;
  }
}

export function setViewOnly(actif: boolean) {
  try {
    if (actif) localStorage.setItem(CLE, '1');
    else localStorage.removeItem(CLE);
  } catch {
    // Stockage indisponible : le réglage vaut pour cette page seulement.
  }
  applyViewOnly(actif);
}
