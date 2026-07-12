// Command takumi is an ecosystem configurator for AI coding agents.
package main

import (
	"fmt"
	"os"

	"github.com/sisques-labs/takumi/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
