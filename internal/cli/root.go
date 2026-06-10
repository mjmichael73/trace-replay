package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version is set at build time.
var Version = "dev"

// NewRoot creates the trace-replay CLI root command.
func NewRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   CommandName,
		Short: "Interaction capture, import, transformation, replay, and analysis",
		Long:  CommandName + " is a protocol-agnostic interaction engineering platform.",
	}

	root.AddCommand(newImportCmd())
	root.AddCommand(newReplayCmd())
	root.AddCommand(newValidateCmd())
	root.AddCommand(newVersionCmd())

	return root
}

// Execute runs the CLI.
func Execute() {
	root := NewRoot()
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
