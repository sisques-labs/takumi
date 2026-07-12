package sdd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStartCreatesSpecStub(t *testing.T) {
	root := t.TempDir()

	f, err := Start(root, "user-auth")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if f.Phase != PhaseSpec {
		t.Fatalf("expected phase spec, got %s", f.Phase)
	}

	if _, err := os.Stat(filepath.Join(featureDir(root, "user-auth"), "spec.md")); err != nil {
		t.Fatalf("expected spec.md stub: %v", err)
	}
}

func TestStartDuplicateErrors(t *testing.T) {
	root := t.TempDir()
	if _, err := Start(root, "user-auth"); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := Start(root, "user-auth"); err == nil {
		t.Fatal("expected error starting duplicate feature")
	}
}

func TestNextAdvancesThroughAllPhases(t *testing.T) {
	root := t.TempDir()
	if _, err := Start(root, "user-auth"); err != nil {
		t.Fatalf("Start: %v", err)
	}

	wantPhases := []Phase{PhasePlan, PhaseTasks, PhaseImplement, PhaseDone}
	for _, want := range wantPhases {
		f, err := Next(root, "user-auth")
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		if f.Phase != want {
			t.Fatalf("expected phase %s, got %s", want, f.Phase)
		}
	}

	if _, err := Next(root, "user-auth"); err == nil {
		t.Fatal("expected error advancing past done")
	}
}

func TestNextCreatesStubsForPlanAndTasks(t *testing.T) {
	root := t.TempDir()
	Start(root, "user-auth")
	Next(root, "user-auth") // -> plan

	if _, err := os.Stat(filepath.Join(featureDir(root, "user-auth"), "plan.md")); err != nil {
		t.Fatalf("expected plan.md stub: %v", err)
	}

	Next(root, "user-auth") // -> tasks
	if _, err := os.Stat(filepath.Join(featureDir(root, "user-auth"), "tasks.md")); err != nil {
		t.Fatalf("expected tasks.md stub: %v", err)
	}
}

func TestStatusAndList(t *testing.T) {
	root := t.TempDir()
	Start(root, "user-auth")
	Start(root, "billing")

	f, err := Status(root, "user-auth")
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if f.Name != "user-auth" {
		t.Fatalf("expected user-auth, got %s", f.Name)
	}

	features, err := List(root)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(features) != 2 {
		t.Fatalf("expected 2 features, got %d", len(features))
	}
}

func TestStatusMissingErrors(t *testing.T) {
	root := t.TempDir()
	if _, err := Status(root, "missing"); err == nil {
		t.Fatal("expected error for missing feature")
	}
}
