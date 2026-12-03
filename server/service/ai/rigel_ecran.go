package ai

// Rigel (03/12) : état et réglage des services IA depuis l'écran du boîtier
// (pages IA et Mémoire, service/rigel/ia_ecran.go).

// RigelEtatServices : MCP et Memory Fabric allumés (choix enregistré).
func RigelEtatServices() (mcp bool, memfab bool, err error) {
	m, err := DefaultServiceStateManager().Get(aiServiceMCP)
	if err != nil {
		return false, false, err
	}
	f, err := DefaultServiceStateManager().Get(aiServiceMemoryFabric)
	if err != nil {
		return false, false, err
	}
	return m.Enabled, f.Enabled, nil
}

// RigelCouperMCP : l'écran peut seulement couper le MCP ; l'allumer reste une
// action sensible de la page web (mot de passe redemandé).
func RigelCouperMCP() error {
	_, err := DefaultServiceStateManager().Set(aiServiceMCP, false, "screen")
	return err
}

// RigelMemoryFabric : allumer ou couper Memory Fabric, comme la page web
// (SetMemoryFabric ne demande pas de mot de passe).
func RigelMemoryFabric(on bool) error {
	_, err := DefaultServiceStateManager().Set(aiServiceMemoryFabric, on, "screen")
	return err
}
