package skill

import (
	"os"
	"path/filepath"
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

	s := Skill{Name: "review", Description: "Reviews code", Content: "Body."}
	if err := Add(root, s); err != nil {
		t.Fatalf("Add: %v", err)
	}

	skills, err := List(root)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(skills) != 1 || skills[0].Name != "review" {
		t.Fatalf("expected one review skill, got %+v", skills)
	}

	syncedPath := filepath.Join(root, ".claude", "skills", "review", "SKILL.md")
	if _, err := os.Stat(syncedPath); err != nil {
		t.Fatalf("expected synced skill file: %v", err)
	}

	if err := Remove(root, "review"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	skills, err = List(root)
	if err != nil {
		t.Fatalf("List after remove: %v", err)
	}
	if len(skills) != 0 {
		t.Fatalf("expected no skills after remove, got %+v", skills)
	}
	if _, err := os.Stat(syncedPath); !os.IsNotExist(err) {
		t.Fatalf("expected synced skill file to be removed")
	}
}

func TestAddRejectsEmptyName(t *testing.T) {
	root := setupProject(t)
	if err := Add(root, Skill{Description: "no name"}); err == nil {
		t.Fatal("expected error for empty skill name")
	}
}

func TestSyncPicksUpNewAgent(t *testing.T) {
	root := setupProject(t)

	if err := Add(root, Skill{Name: "review", Description: "d", Content: "c"}); err != nil {
		t.Fatalf("Add: %v", err)
	}

	cfg, err := config.Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cfg.AddAgent("cursor")
	if err := config.Save(root, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	if err := Sync(root); err != nil {
		t.Fatalf("Sync: %v", err)
	}

	rulePath := filepath.Join(root, ".cursor", "rules", "review.mdc")
	if _, err := os.Stat(rulePath); err != nil {
		t.Fatalf("expected cursor rule after sync: %v", err)
	}
}
