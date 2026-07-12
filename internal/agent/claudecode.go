package agent

import (
	"fmt"
	"os"
	"path/filepath"
)

func init() {
	Register(claudeCode{})
}

// claudeCode adapts Takumi's registries to Claude Code's on-disk format:
// skills under .claude/skills/<name>/SKILL.md, MCP servers in .mcp.json.
type claudeCode struct{}

func (claudeCode) Name() string        { return "claude-code" }
func (claudeCode) DisplayName() string { return "Claude Code" }

func (claudeCode) skillDir(root, name string) string {
	return filepath.Join(root, ".claude", "skills", name)
}

func (a claudeCode) WriteSkill(root string, s Skill) error {
	dir := a.skillDir(root, s.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	content := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n",
		s.Name, s.Description, s.Content)
	return os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644)
}

func (a claudeCode) RemoveSkill(root string, name string) error {
	err := os.RemoveAll(a.skillDir(root, name))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (claudeCode) WriteMCPServers(root string, servers map[string]MCPServer) error {
	return writeMCPServersJSON(filepath.Join(root, ".mcp.json"), servers)
}
