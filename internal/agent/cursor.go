package agent

import (
	"fmt"
	"os"
	"path/filepath"
)

func init() {
	Register(cursor{})
}

// cursor adapts Takumi's registries to Cursor's on-disk format: skills
// become rules under .cursor/rules/<name>.mdc, MCP servers in .cursor/mcp.json.
type cursor struct{}

func (cursor) Name() string        { return "cursor" }
func (cursor) DisplayName() string { return "Cursor" }

func (cursor) rulePath(root, name string) string {
	return filepath.Join(root, ".cursor", "rules", name+".mdc")
}

func (a cursor) WriteSkill(root string, s Skill) error {
	path := a.rulePath(root, s.Name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	content := fmt.Sprintf("---\ndescription: %s\nalwaysApply: false\n---\n\n%s\n",
		s.Description, s.Content)
	return os.WriteFile(path, []byte(content), 0o644)
}

func (a cursor) RemoveSkill(root string, name string) error {
	err := os.Remove(a.rulePath(root, name))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (cursor) WriteMCPServers(root string, servers map[string]MCPServer) error {
	return writeMCPServersJSON(filepath.Join(root, ".cursor", "mcp.json"), servers)
}
