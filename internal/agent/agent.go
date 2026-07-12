// Package agent defines the abstraction layer between Takumi's registries
// (skills, MCP servers) and the on-disk configuration format each coding
// agent (Claude Code, Cursor, ...) expects.
package agent

import "sort"

// Skill is a reusable capability description synced into an agent's
// skill/rule directory.
type Skill struct {
	Name        string
	Description string
	Content     string
}

// MCPServer describes a Model Context Protocol server to expose to an agent.
type MCPServer struct {
	Name    string
	Command string
	Args    []string
	Env     map[string]string
}

// Adapter translates Takumi's registries into an agent's native config files.
type Adapter interface {
	// Name is the stable identifier used in .takumi/config.yaml (e.g. "claude-code").
	Name() string
	// DisplayName is the human-readable agent name (e.g. "Claude Code").
	DisplayName() string
	// WriteSkill materializes a single skill in the agent's expected format.
	WriteSkill(root string, s Skill) error
	// RemoveSkill deletes a previously written skill, if present.
	RemoveSkill(root string, name string) error
	// WriteMCPServers overwrites the agent's MCP config with the full desired set.
	WriteMCPServers(root string, servers map[string]MCPServer) error
}

var registry = map[string]Adapter{}

// Register adds an adapter to the global registry. Intended to be called
// from adapter package init() functions.
func Register(a Adapter) {
	registry[a.Name()] = a
}

// Get looks up an adapter by name.
func Get(name string) (Adapter, bool) {
	a, ok := registry[name]
	return a, ok
}

// Names returns all registered adapter names, sorted.
func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
