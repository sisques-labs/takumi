package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// mcpServerJSON is the on-disk shape used by both Claude Code (.mcp.json)
// and Cursor (.cursor/mcp.json) — both consume the same "mcpServers" map.
type mcpServerJSON struct {
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

type mcpConfigJSON struct {
	MCPServers map[string]mcpServerJSON `json:"mcpServers"`
}

// writeMCPServersJSON overwrites path with the desired full set of servers.
func writeMCPServersJSON(path string, servers map[string]MCPServer) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	cfg := mcpConfigJSON{MCPServers: map[string]mcpServerJSON{}}
	for name, s := range servers {
		cfg.MCPServers[name] = mcpServerJSON{
			Command: s.Command,
			Args:    s.Args,
			Env:     s.Env,
		}
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}
