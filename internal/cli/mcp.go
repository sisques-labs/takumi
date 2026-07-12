package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	tmcp "github.com/sisques-labs/takumi/internal/mcp"
)

func newMCPCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Manage the shared MCP server registry",
	}
	cmd.AddCommand(newMCPAddCmd())
	cmd.AddCommand(newMCPListCmd())
	cmd.AddCommand(newMCPRemoveCmd())
	return cmd
}

func newMCPAddCmd() *cobra.Command {
	var command string
	var args []string
	var env []string

	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add or update an MCP server and sync it to every configured agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, cmdArgs []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			if command == "" {
				return fmt.Errorf("--command is required")
			}

			envMap := map[string]string{}
			for _, kv := range env {
				k, v, ok := strings.Cut(kv, "=")
				if !ok {
					return fmt.Errorf("invalid --env %q, expected KEY=VALUE", kv)
				}
				envMap[k] = v
			}

			s := tmcp.Server{Name: cmdArgs[0], Command: command, Args: args, Env: envMap}
			if err := tmcp.Add(root, s); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "mcp server %q saved and synced.\n", s.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&command, "command", "", "command used to launch the MCP server")
	cmd.Flags().StringArrayVar(&args, "arg", nil, "argument to pass to the command (repeatable)")
	cmd.Flags().StringArrayVar(&env, "env", nil, "KEY=VALUE environment variable (repeatable)")
	return cmd
}

func newMCPListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List registered MCP servers",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			servers, err := tmcp.List(root)
			if err != nil {
				return err
			}
			for _, s := range servers {
				fmt.Fprintf(cmd.OutOrStdout(), "%-20s %s %s\n", s.Name, s.Command, strings.Join(s.Args, " "))
			}
			return nil
		},
	}
}

func newMCPRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove an MCP server from the registry and every configured agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			if err := tmcp.Remove(root, args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "mcp server %q removed.\n", args[0])
			return nil
		},
	}
}
