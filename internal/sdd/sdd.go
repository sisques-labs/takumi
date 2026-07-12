// Package sdd implements Takumi's spec-driven development workflow: a
// feature moves through a fixed sequence of phases (spec, plan, tasks,
// implement, done), each one materialized as a markdown artifact under
// .takumi/specs/<feature>/.
package sdd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/sisques-labs/takumi/internal/config"
)

// Phase is a stage in the spec-driven development lifecycle.
type Phase string

const (
	PhaseSpec      Phase = "spec"
	PhasePlan      Phase = "plan"
	PhaseTasks     Phase = "tasks"
	PhaseImplement Phase = "implement"
	PhaseDone      Phase = "done"
)

// order defines the fixed phase sequence a feature progresses through.
var order = []Phase{PhaseSpec, PhasePlan, PhaseTasks, PhaseImplement, PhaseDone}

// stubFile maps a phase to the markdown artifact created when it's entered.
// Phases with no stub (implement, done) produce no file here.
var stubFile = map[Phase]string{
	PhaseSpec:  "spec.md",
	PhasePlan:  "plan.md",
	PhaseTasks: "tasks.md",
}

// Transition records when a feature entered a given phase.
type Transition struct {
	Phase Phase     `yaml:"phase"`
	At    time.Time `yaml:"at"`
}

// Feature tracks a single spec-driven development workflow instance.
type Feature struct {
	Name    string       `yaml:"name"`
	Phase   Phase        `yaml:"phase"`
	History []Transition `yaml:"history"`
}

func specsDir(root string) string {
	return filepath.Join(config.Dir(root), "specs")
}

func featureDir(root, name string) string {
	return filepath.Join(specsDir(root), name)
}

func statusPath(root, name string) string {
	return filepath.Join(featureDir(root, name), "status.yaml")
}

func load(root, name string) (*Feature, error) {
	data, err := os.ReadFile(statusPath(root, name))
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("feature %q not found", name)
	}
	if err != nil {
		return nil, err
	}
	var f Feature
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func save(root string, f *Feature) error {
	dir := featureDir(root, f.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := yaml.Marshal(f)
	if err != nil {
		return err
	}
	return os.WriteFile(statusPath(root, f.Name), data, 0o644)
}

func writeStub(root string, f *Feature) error {
	name, ok := stubFile[f.Phase]
	if !ok {
		return nil
	}
	dir := featureDir(root, f.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, name)
	if _, err := os.Stat(path); err == nil {
		return nil // don't clobber existing content on repeat calls
	}
	content := fmt.Sprintf("# %s: %s\n\n_Phase started %s._\n", f.Name, f.Phase, time.Now().Format(time.RFC3339))
	return os.WriteFile(path, []byte(content), 0o644)
}

// Start creates a new feature at the first phase (spec).
func Start(root string, name string) (*Feature, error) {
	if name == "" {
		return nil, fmt.Errorf("feature name must not be empty")
	}
	if _, err := os.Stat(statusPath(root, name)); err == nil {
		return nil, fmt.Errorf("feature %q already exists", name)
	}

	f := &Feature{
		Name:    name,
		Phase:   PhaseSpec,
		History: []Transition{{Phase: PhaseSpec, At: time.Now()}},
	}
	if err := writeStub(root, f); err != nil {
		return nil, err
	}
	if err := save(root, f); err != nil {
		return nil, err
	}
	return f, nil
}

// Status returns the current state of a feature.
func Status(root string, name string) (*Feature, error) {
	return load(root, name)
}

// List returns every tracked feature, in directory order.
func List(root string) ([]Feature, error) {
	entries, err := os.ReadDir(specsDir(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var features []Feature
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		f, err := load(root, e.Name())
		if err != nil {
			continue
		}
		features = append(features, *f)
	}
	return features, nil
}

// Next advances a feature to the following phase, creating its stub
// artifact. Returns an error if the feature is already done.
func Next(root string, name string) (*Feature, error) {
	f, err := load(root, name)
	if err != nil {
		return nil, err
	}

	idx := phaseIndex(f.Phase)
	if idx < 0 {
		return nil, fmt.Errorf("feature %q has unknown phase %q", name, f.Phase)
	}
	if idx == len(order)-1 {
		return nil, fmt.Errorf("feature %q is already done", name)
	}

	f.Phase = order[idx+1]
	f.History = append(f.History, Transition{Phase: f.Phase, At: time.Now()})

	if err := writeStub(root, f); err != nil {
		return nil, err
	}
	if err := save(root, f); err != nil {
		return nil, err
	}
	return f, nil
}

func phaseIndex(p Phase) int {
	for i, phase := range order {
		if phase == p {
			return i
		}
	}
	return -1
}
