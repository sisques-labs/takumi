package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	tskill "github.com/sisques-labs/takumi/internal/skill"
)

func newSkillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Manage the shared skill registry",
	}
	cmd.AddCommand(newSkillAddCmd())
	cmd.AddCommand(newSkillListCmd())
	cmd.AddCommand(newSkillRemoveCmd())
	return cmd
}

func newSkillAddCmd() *cobra.Command {
	var description, content, contentFile string

	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add or update a skill and sync it to every configured agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}

			if contentFile != "" {
				data, err := os.ReadFile(contentFile)
				if err != nil {
					return fmt.Errorf("read content file: %w", err)
				}
				content = string(data)
			}

			s := tskill.Skill{Name: args[0], Description: description, Content: content}
			if err := tskill.Add(root, s); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "skill %q saved and synced.\n", s.Name)
			return nil
		},
	}

	cmd.Flags().StringVarP(&description, "description", "d", "", "short description of the skill")
	cmd.Flags().StringVarP(&content, "content", "c", "", "skill instructions/body")
	cmd.Flags().StringVarP(&contentFile, "file", "f", "", "read skill instructions/body from a file")
	return cmd
}

func newSkillListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List registered skills",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			skills, err := tskill.List(root)
			if err != nil {
				return err
			}
			for _, s := range skills {
				fmt.Fprintf(cmd.OutOrStdout(), "%-20s %s\n", s.Name, s.Description)
			}
			return nil
		},
	}
}

func newSkillRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a skill from the registry and every configured agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			if err := tskill.Remove(root, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "skill %q removed.\n", args[0])
			return nil
		},
	}
}
