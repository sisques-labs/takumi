package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	tsdd "github.com/sisques-labs/takumi/internal/sdd"
)

func newSDDCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sdd",
		Short: "Drive spec-driven development workflows (spec -> plan -> tasks -> implement -> done)",
	}
	cmd.AddCommand(newSDDStartCmd())
	cmd.AddCommand(newSDDStatusCmd())
	cmd.AddCommand(newSDDNextCmd())
	cmd.AddCommand(newSDDListCmd())
	return cmd
}

func newSDDStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start <feature>",
		Short: "Start a new feature at the spec phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			f, err := tsdd.Start(root, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "feature %q started at phase %s.\n", f.Name, f.Phase)
			return nil
		},
	}
}

func newSDDStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <feature>",
		Short: "Show a feature's current phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			f, err := tsdd.Status(root, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %s\n", f.Name, f.Phase)
			return nil
		},
	}
}

func newSDDNextCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "next <feature>",
		Short: "Advance a feature to its next phase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			f, err := tsdd.Next(root, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "feature %q advanced to phase %s.\n", f.Name, f.Phase)
			return nil
		},
	}
}

func newSDDListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List every tracked feature and its phase",
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := projectRoot()
			if err != nil {
				return err
			}
			features, err := tsdd.List(root)
			if err != nil {
				return err
			}
			for _, f := range features {
				fmt.Fprintf(cmd.OutOrStdout(), "%-20s %s\n", f.Name, f.Phase)
			}
			return nil
		},
	}
}
