import { createContext } from 'react';

// Une page posée dans une autre (refonte du 24/12 : Bluetooth dans « Clavier
// et souris », Rapports dans « Journal ») : son en-tête devient un petit titre
// de section, pour qu'une page n'ait qu'un seul grand titre.
export const PageImbriquee = createContext(false);
