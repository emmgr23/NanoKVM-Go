package ai

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Outils IA des applications Rigel (type « outils_ia », service/rigel/outils.go).
// Même mécanique que les outils de Memory Fabric (memfab_bridge.go) : la liste
// est relue à chaque requête MCP, les outils nouveaux sont ajoutés, les
// disparus retirés, sans redémarrer le serveur MCP. Les deux fonctions sont
// branchées par le routeur ; nil : aucun outil d'application.

type RigelAppTool struct {
	Name        string
	Description string
	InputSchema json.RawMessage
}

var (
	RigelAppTools    func() []RigelAppTool
	RigelCallAppTool func(ctx context.Context, name string, arguments json.RawMessage) (json.RawMessage, error)
	rigelAppTools    = map[string]RigelAppTool{}
)

// reconcileRigelApps : appelé par ServeHTTP, sous le verrou du contrôleur.
func (c *mcpController) reconcileRigelApps() {
	c.mu.Lock()
	defer c.mu.Unlock()
	var next = map[string]RigelAppTool{}
	if RigelAppTools != nil && RigelCallAppTool != nil {
		for _, t := range RigelAppTools() {
			if _, control := c.controlToolNames[t.Name]; control {
				continue
			}
			if _, memory := c.memoryTools[t.Name]; memory {
				continue
			}
			if !memfabToolName.MatchString(t.Name) || t.Description == "" || len(t.InputSchema) == 0 {
				continue
			}
			next[t.Name] = t
		}
	}
	for name, t := range next {
		if old, ok := rigelAppTools[name]; ok && old.Description == t.Description && bytes.Equal(old.InputSchema, t.InputSchema) {
			continue
		}
		c.server.AddTool(&mcp.Tool{Name: t.Name, Description: t.Description, InputSchema: append(json.RawMessage(nil), t.InputSchema...)}, rigelAppToolHandler(t.Name))
	}
	remove := make([]string, 0)
	for name := range rigelAppTools {
		if _, ok := next[name]; !ok {
			remove = append(remove, name)
		}
	}
	if len(remove) > 0 {
		c.server.RemoveTools(remove...)
	}
	rigelAppTools = next
}

func rigelAppToolHandler(name string) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if RigelCallAppTool == nil || req == nil || req.Params == nil || req.Params.Name != name {
			return memoryToolError("invalid app tool request"), nil
		}
		arguments := req.Params.Arguments
		if len(arguments) == 0 {
			arguments = json.RawMessage([]byte("{}"))
		}
		result, err := RigelCallAppTool(ctx, name, arguments)
		if err != nil {
			return memoryToolError(err.Error()), nil
		}
		text := string(result)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}, StructuredContent: map[string]any{"result": text}}, nil
	}
}
