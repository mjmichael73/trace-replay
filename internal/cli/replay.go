package cli

import (
	"context"
	"fmt"
	"os"
	"github.com/spf13/cobra"
	"github.com/traffic-dev/trace-replay/internal/adapter"
	graphqladapter "github.com/traffic-dev/trace-replay/internal/adapter/graphql"
	httpadapter "github.com/traffic-dev/trace-replay/internal/adapter/http"
	"github.com/traffic-dev/trace-replay/internal/observability"
	"github.com/traffic-dev/trace-replay/internal/replay"
	"github.com/traffic-dev/trace-replay/internal/transform"
)

func newReplayCmd() *cobra.Command {
	var (
		inputPath      string
		target         string
		transformPath  string
		protocol       string
		service        string
		operation      string
		tag            string
		concurrency    int
		rate           float64
	)

	cmd := &cobra.Command{
		Use:   "replay",
		Short: "Replay interactions against a target environment",
		RunE: func(cmd *cobra.Command, args []string) error {
			if inputPath == "" {
				return fmt.Errorf("--input is required")
			}
			if target == "" {
				return fmt.Errorf("--target is required")
			}

			provider, err := observability.Init()
			if err != nil {
				return err
			}

			reg := adapter.NewRegistry()
			_ = reg.Register(httpadapter.New(httpadapter.Config{BaseURL: target}))
			_ = reg.Register(graphqladapter.New(graphqladapter.Config{BaseURL: target}))

			var pipeline *transform.Pipeline
			if transformPath != "" {
				cfg, err := transform.LoadConfig(transformPath)
				if err != nil {
					return err
				}
				pipeline = transform.FromConfig(cfg)
			} else {
				pipeline = transform.NewPipeline()
			}

			filter := replay.Filter{
				Protocol:  protocol,
				Service:   service,
				Operation: operation,
			}
			if tag != "" {
				filter.Tags = map[string]string{tag: ""}
			}

			engine := replay.NewEngine(reg, replay.EngineConfig{
				Scheduler: replay.SchedulerConfig{
					Concurrency: concurrency,
					Rate:        rate,
				},
				Filter:   filter,
				Pipeline: pipeline,
			})

			f, err := os.Open(inputPath)
			if err != nil {
				return fmt.Errorf("open input: %w", err)
			}
			defer f.Close()

			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}

			provider.PipelineEnter(ctx)
			defer provider.PipelineLeave(ctx)

			results, err := engine.Run(ctx, f)
			if err != nil {
				return err
			}

			for r := range results {
				provider.RecordReplay(ctx, r.InteractionID, r.Protocol, r.Success, float64(r.Latency.Milliseconds()))
				status := "FAIL"
				if r.Success {
					status = "OK"
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "%s %s latency=%dms status=%d\n",
					status, r.InteractionID, r.Latency.Milliseconds(), r.StatusCode)
				if r.Error != "" {
					fmt.Fprintf(cmd.ErrOrStderr(), "  error: %s\n", r.Error)
				}
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&inputPath, "input", "", "Input NDJSON file")
	cmd.Flags().StringVar(&target, "target", "", "Target base URL")
	cmd.Flags().StringVar(&transformPath, "transform", "", "Transform config YAML")
	cmd.Flags().StringVar(&protocol, "protocol", "", "Filter by protocol")
	cmd.Flags().StringVar(&service, "service", "", "Filter by service")
	cmd.Flags().StringVar(&operation, "operation", "", "Filter by operation")
	cmd.Flags().StringVar(&tag, "tag", "", "Filter by tag (e.g. tenant=abc)")
	cmd.Flags().IntVar(&concurrency, "concurrency", 4, "Replay concurrency")
	cmd.Flags().Float64Var(&rate, "rate", 0, "Rate limit (requests/sec)")

	return cmd
}
