package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func newValidateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate [file]",
		Short: "Validate an interaction NDJSON file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := os.Open(args[0])
			if err != nil {
				return fmt.Errorf("open file: %w", err)
			}
			defer f.Close()

			ctx := context.Background()
			ch, err := interaction.StreamToChannel(ctx, f)
			if err != nil {
				return err
			}

			var count, invalid int
			for i := range ch {
				count++
				if err := i.Validate(); err != nil {
					invalid++
					fmt.Fprintf(os.Stderr, "invalid interaction %s: %v\n", i.ID, err)
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "validated %d interactions, %d invalid\n", count, invalid)
			if invalid > 0 {
				return fmt.Errorf("%d invalid interactions", invalid)
			}
			return nil
		},
	}
	return cmd
}
