// Package mcp manages Takumi's registry of Model Context Protocol servers
// and syncs the full set into every configured agent's native config file.
package mcp

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/sisques-labs/takumi/internal/agent"
	"github.com/sisques-labs/takumi/internal/config"
)

// Server describes an MCP server to expose to configured agents.
type Server struct {
	Name    string            `yaml:"name"`
	Command string            `yaml:"command"`
	Args    []string          `yaml:"args,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
}

func registryPath(root string) string {
	return filepath.Join(config.Dir(root), "mcp.yaml")
}

type registryFile struct {
	Servers map[string]Server `yaml:"servers"`
}

func loadRegistry(root string) (map[string]Server, error) {
	data, err := os.ReadFile(registryPath(root))
	if os.IsNotExist(err) {
		return map[string]Server{}, nil
	}
	if err != nil {
		return nil, err
	}

	var f registryFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Servers == nil {
		f.Servers = map[string]Server{}
	}
	return f.Servers, nil
}

func saveRegistry(root string, servers map[string]Server) error {
	if err := os.MkdirAll(config.Dir(root), 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(registryFile{Servers: servers})
	if err != nil {
		return err
	}
	return os.WriteFile(registryPath(root), data, 0o644)
}

// Add registers (or replaces) an MCP server and resyncs every configured agent.
func Add(root string, s Server) error {
	if s.Name == "" {
		return fmt.Errorf("mcp server name must not be empty")
	}

	servers, err := loadRegistry(root)
	if err != nil {
		return err
	}
	servers[s.Name] = s
	if err := saveRegistry(root, servers); err != nil {
		return err
	}
	return Sync(root)
}

// List returns all registered MCP servers, sorted by name.
func List(root string) ([]Server, error) {
	servers, err := loadRegistry(root)
	if err != nil {
		return nil, err
	}

	list := make([]Server, 0, len(servers))
	for _, s := range servers {
		list = append(list, s)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}

// Remove deletes an MCP server from the registry and resyncs every configured agent.
func Remove(root string, name string) error {
	servers, err := loadRegistry(root)
	if err != nil {
		return err
	}
	if _, ok := servers[name]; !ok {
		return fmt.Errorf("mcp server %q not found", name)
	}
	delete(servers, name)
	if err := saveRegistry(root, servers); err != nil {
		return err
	}
	return Sync(root)
}

// Sync rewrites every configured agent's MCP config with the full registry.
func Sync(root string) error {
	servers, err := loadRegistry(root)
	if err != nil {
		return err
	}

	agentServers := make(map[string]agent.MCPServer, len(servers))
	for name, s := range servers {
		agentServers[name] = agent.MCPServer{
			Name:    s.Name,
			Command: s.Command,
			Args:    s.Args,
			Env:     s.Env,
		}
	}

	cfg, err := config.Load(root)
	if err != nil {
		return err
	}
	for _, agentName := range cfg.Agents {
		a, ok := agent.Get(agentName)
		if !ok {
			continue
		}
		if err := a.WriteMCPServers(root, agentServers); err != nil {
			return fmt.Errorf("sync mcp servers to %s: %w", agentName, err)
		}
	}
	return nil
}
