package config

import "testing"

func TestLoadMissingReturnsDefault(t *testing.T) {
	dir := t.TempDir()

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Version != 1 || len(cfg.Agents) != 0 {
		t.Fatalf("expected default config, got %+v", cfg)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()

	cfg := Default()
	cfg.AddAgent("claude-code")

	if err := Save(dir, cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !loaded.HasAgent("claude-code") {
		t.Fatalf("expected claude-code agent, got %+v", loaded)
	}
}

func TestAddAgentIdempotent(t *testing.T) {
	cfg := Default()
	if !cfg.AddAgent("cursor") {
		t.Fatal("expected first add to report added")
	}
	if cfg.AddAgent("cursor") {
		t.Fatal("expected second add to report already present")
	}
	if len(cfg.Agents) != 1 {
		t.Fatalf("expected one agent, got %v", cfg.Agents)
	}
}

func TestRemoveAgent(t *testing.T) {
	cfg := Default()
	cfg.AddAgent("cursor")

	if !cfg.RemoveAgent("cursor") {
		t.Fatal("expected removal to succeed")
	}
	if cfg.HasAgent("cursor") {
		t.Fatal("expected cursor to be removed")
	}
	if cfg.RemoveAgent("cursor") {
		t.Fatal("expected second removal to report not found")
	}
}
