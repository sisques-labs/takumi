package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sisques-labs/takumi/internal/config"
)

func setupProject(t *testing.T, agents ...string) string {
	t.Helper()
	root := t.TempDir()
	cfg := config.Default()
	for _, a := range agents {
		cfg.AddAgent(a)
	}
	if err := config.Save(root, cfg); err != nil {
		t.Fatalf("config.Save: %v", err)
	}
	return root
}

func TestAddListRemove(t *testing.T) {
	root := setupProject(t, "claude-code")

	if err := Add(root, Server{Name: "github", Command: "npx", Args: []string{"-y", "github-mcp"}}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	servers, err := List(root)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(servers) != 1 || servers[0].Name != "github" {
		t.Fatalf("expected one github server, got %+v", servers)
	}

	data, err := os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		t.Fatalf("expected .mcp.json: %v", err)
	}
	if !strings.Contains(string(data), "github-mcp") {
		t.Fatalf("expected github-mcp in synced file: %s", data)
	}

	if err := Remove(root, "github"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	servers, err = List(root)
	if err != nil {
		t.Fatalf("List after remove: %v", err)
	}
	if len(servers) != 0 {
		t.Fatalf("expected no servers after remove, got %+v", servers)
	}

	data, err = os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		t.Fatalf("expected .mcp.json to still exist: %v", err)
	}
	if strings.Contains(string(data), "github-mcp") {
		t.Fatalf("expected github-mcp to be gone from synced file: %s", data)
	}
}

func TestRemoveMissingErrors(t *testing.T) {
	root := setupProject(t)
	if err := Remove(root, "missing"); err == nil {
		t.Fatal("expected error removing missing server")
	}
}
