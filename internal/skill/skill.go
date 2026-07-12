// Package skill manages Takumi's skill registry: reusable capability
// descriptions that get synced into every configured agent's native format.
package skill

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/sisques-labs/takumi/internal/agent"
	"github.com/sisques-labs/takumi/internal/config"
)

// Skill is a reusable capability description.
type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Content     string `yaml:"content"`
}

func dir(root string) string {
	return filepath.Join(config.Dir(root), "skills")
}

func path(root, name string) string {
	return filepath.Join(dir(root), name+".yaml")
}

// Add registers a skill in .takumi/skills and syncs it to every configured agent.
func Add(root string, s Skill) error {
	if s.Name == "" {
		return fmt.Errorf("skill name must not be empty")
	}

	if err := os.MkdirAll(dir(root), 0o755); err != nil {
		return err
	}

	data, err := yaml.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path(root, s.Name), data, 0o644); err != nil {
		return err
	}

	return syncOne(root, s)
}

// List returns all registered skills, sorted by name.
func List(root string) ([]Skill, error) {
	entries, err := os.ReadDir(dir(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var skills []Skill
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir(root), e.Name()))
		if err != nil {
			return nil, err
		}
		var s Skill
		if err := yaml.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		skills = append(skills, s)
	}

	sort.Slice(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	return skills, nil
}

// Remove deletes a skill from the registry and every configured agent.
func Remove(root string, name string) error {
	if err := os.Remove(path(root, name)); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("skill %q not found", name)
		}
		return err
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
		if err := a.RemoveSkill(root, name); err != nil {
			return err
		}
	}
	return nil
}

// syncOne writes a single skill to every agent configured for the project.
func syncOne(root string, s Skill) error {
	cfg, err := config.Load(root)
	if err != nil {
		return err
	}

	as := agent.Skill{Name: s.Name, Description: s.Description, Content: s.Content}
	for _, agentName := range cfg.Agents {
		a, ok := agent.Get(agentName)
		if !ok {
			continue
		}
		if err := a.WriteSkill(root, as); err != nil {
			return fmt.Errorf("sync skill %q to %s: %w", s.Name, agentName, err)
		}
	}
	return nil
}

// Sync rewrites every registered skill to every configured agent. Useful
// after adding a new agent so it picks up pre-existing skills.
func Sync(root string) error {
	skills, err := List(root)
	if err != nil {
		return err
	}
	for _, s := range skills {
		if err := syncOne(root, s); err != nil {
			return err
		}
	}
	return nil
}
