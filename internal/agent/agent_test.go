package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryHasBuiltinAdapters(t *testing.T) {
	names := Names()
	want := map[string]bool{"claude-code": false, "cursor": false}
	for _, n := range names {
		if _, ok := want[n]; ok {
			want[n] = true
		}
	}
	for n, found := range want {
		if !found {
			t.Fatalf("expected adapter %q to be registered, got %v", n, names)
		}
	}
}

func TestClaudeCodeWriteAndRemoveSkill(t *testing.T) {
	root := t.TempDir()
	a, ok := Get("claude-code")
	if !ok {
		t.Fatal("claude-code adapter not registered")
	}

	s := Skill{Name: "review", Description: "Reviews code", Content: "Do the review."}
	if err := a.WriteSkill(root, s); err != nil {
		t.Fatalf("WriteSkill: %v", err)
	}

	path := filepath.Join(root, ".claude", "skills", "review", "SKILL.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected skill file at %s: %v", path, err)
	}
	if !strings.Contains(string(data), "description: Reviews code") {
		t.Fatalf("expected description in frontmatter, got: %s", data)
	}

	if err := a.RemoveSkill(root, "review"); err != nil {
		t.Fatalf("RemoveSkill: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected skill file to be removed")
	}
}

func TestClaudeCodeWriteMCPServers(t *testing.T) {
	root := t.TempDir()
	a, _ := Get("claude-code")

	servers := map[string]MCPServer{
		"github": {Command: "npx", Args: []string{"-y", "github-mcp"}},
	}
	if err := a.WriteMCPServers(root, servers); err != nil {
		t.Fatalf("WriteMCPServers: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		t.Fatalf("expected .mcp.json: %v", err)
	}
	if !strings.Contains(string(data), "\"github\"") {
		t.Fatalf("expected github server in output: %s", data)
	}
}

func TestCursorWriteSkillAsRule(t *testing.T) {
	root := t.TempDir()
	a, ok := Get("cursor")
	if !ok {
		t.Fatal("cursor adapter not registered")
	}

	s := Skill{Name: "review", Description: "Reviews code", Content: "Do the review."}
	if err := a.WriteSkill(root, s); err != nil {
		t.Fatalf("WriteSkill: %v", err)
	}

	path := filepath.Join(root, ".cursor", "rules", "review.mdc")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected rule file at %s: %v", path, err)
	}
}
