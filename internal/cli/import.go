package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/traffic-dev/trace-replay/internal/importer"
	"github.com/traffic-dev/trace-replay/internal/observability"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func newImportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import [importer] [file]",
		Short: "Import interactions from external formats",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			importerName := args[0]
			filePath := args[1]

			provider, err := observability.Init()
			if err != nil {
				return err
			}

			reg := importer.DefaultRegistry()
			imp, err := reg.Get(importerName)
			if err != nil {
				return err
			}

			f, err := os.Open(filePath)
			if err != nil {
				return fmt.Errorf("open file: %w", err)
			}
			defer f.Close()

			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}

			provider.PipelineEnter(ctx)
			defer provider.PipelineLeave(ctx)

			ch, err := imp.Import(ctx, f)
			if err != nil {
				return err
			}

			writer := interaction.NewStreamWriter(cmd.OutOrStdout())
			var count int64
			for i := range ch {
				if err := writer.Write(i); err != nil {
					return err
				}
				count++
			}
			provider.RecordImport(ctx, count, importerName)
			return nil
		},
	}
	return cmd
}
