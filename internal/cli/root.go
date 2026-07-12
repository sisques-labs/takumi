// Package cli wires Takumi's cobra commands together.
package cli

import (
	"os"

	"github.com/spf13/cobra"
)

const version = "0.1.0"

// projectRoot returns the working directory Takumi operates against.
func projectRoot() (string, error) {
	return os.Getwd()
}

// NewRootCmd builds the root "takumi" command with all subcommands attached.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "takumi",
		Short:         "Takumi configures your AI coding agents' ecosystem",
		Long:          "Takumi is an ecosystem configurator for AI coding agents: it manages shared skills, MCP servers, and spec-driven development workflows across whichever agents you use (Claude Code, Cursor, ...).",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: false,
	}

	root.AddCommand(newInitCmd())
	root.AddCommand(newAgentCmd())
	root.AddCommand(newSkillCmd())
	root.AddCommand(newMCPCmd())
	root.AddCommand(newSDDCmd())

	return root
}

// Execute runs the root command against os.Args.
func Execute() error {
	return NewRootCmd().Execute()
}
