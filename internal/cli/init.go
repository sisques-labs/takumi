package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/sisques-labs/takumi/internal/agent"
	"github.com/sisques-labs/takumi/internal/config"
	"github.com/sisques-labs/takumi/internal/mcp"
	"github.com/sisques-labs/takumi/internal/skill"
)

func newInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init <agent...>",
		Short: "Initialize Takumi for one or more AI coding agents in this project",
		Long: "Initialize creates .takumi/ in the current directory and registers " +
			"the given agents (e.g. claude-code, cursor), syncing any existing " +
			"skills and MCP servers into their native config formats.\n\n" +
			"Run `takumi agent list` to see supported agents.",
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}

			var unknown []string
			for _, name := range args {
				if _, ok := agent.Get(name); !ok {
					unknown = append(unknown, name)
				}
			}
			if len(unknown) > 0 {
				return fmt.Errorf("unknown agent(s): %s (run `takumi agent list`)", strings.Join(unknown, ", "))
			}

			cfg, err := config.Load(root)
			if err != nil {
				return err
			}
			for _, name := range args {
				if cfg.AddAgent(name) {
					fmt.Fprintf(cmd.OutOrStdout(), "added agent: %s\n", name)
				}
			}
			if err := config.Save(root, cfg); err != nil {
				return err
			}

			if err := skill.Sync(root); err != nil {
				return fmt.Errorf("sync skills: %w", err)
			}
			if err := mcp.Sync(root); err != nil {
				return fmt.Errorf("sync mcp servers: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "takumi initialized.")
			return nil
		},
	}
}
