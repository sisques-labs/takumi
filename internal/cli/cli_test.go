package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func run(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer os.Chdir(prev)

	cmd := NewRootCmd()
	buf := &bytes.Buffer{}
	cmd.SetOut(buf)
	cmd.SetErr(buf)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return buf.String(), err
}

func TestInitThenSkillAndMCPLifecycle(t *testing.T) {
	dir := t.TempDir()

	if _, err := run(t, dir, "init", "claude-code"); err != nil {
		t.Fatalf("init: %v", err)
	}

	if _, err := run(t, dir, "skill", "add", "review", "-d", "Reviews code", "-c", "Do it well."); err != nil {
		t.Fatalf("skill add: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claude", "skills", "review", "SKILL.md")); err != nil {
		t.Fatalf("expected synced skill file: %v", err)
	}

	out, err := run(t, dir, "skill", "list")
	if err != nil {
		t.Fatalf("skill list: %v", err)
	}
	if out == "" {
		t.Fatal("expected skill list output")
	}

	if _, err := run(t, dir, "mcp", "add", "github", "--command", "npx", "--arg", "-y", "--arg", "github-mcp"); err != nil {
		t.Fatalf("mcp add: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".mcp.json")); err != nil {
		t.Fatalf("expected .mcp.json: %v", err)
	}

	if _, err := run(t, dir, "sdd", "start", "user-auth"); err != nil {
		t.Fatalf("sdd start: %v", err)
	}
	if _, err := run(t, dir, "sdd", "next", "user-auth"); err != nil {
		t.Fatalf("sdd next: %v", err)
	}
	out, err = run(t, dir, "sdd", "status", "user-auth")
	if err != nil {
		t.Fatalf("sdd status: %v", err)
	}
	if !bytes.Contains([]byte(out), []byte("plan")) {
		t.Fatalf("expected phase plan in status output, got %q", out)
	}
}

func TestInitRejectsUnknownAgent(t *testing.T) {
	dir := t.TempDir()
	if _, err := run(t, dir, "init", "not-a-real-agent"); err == nil {
		t.Fatal("expected error for unknown agent")
	}
}
