package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sisques-labs/takumi/internal/agent"
)

func newAgentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Inspect supported AI coding agents",
	}
	cmd.AddCommand(newAgentListCmd())
	return cmd
}

func newAgentListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List agents Takumi knows how to configure",
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, name := range agent.Names() {
				a, _ := agent.Get(name)
				fmt.Fprintf(cmd.OutOrStdout(), "%-14s %s\n", a.Name(), a.DisplayName())
			}
			return nil
		},
	}
}
