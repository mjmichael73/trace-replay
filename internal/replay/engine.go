package replay

import (
	"context"
	"io"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/internal/transform"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// Engine orchestrates filtering, transformation, and replay.
type Engine struct {
	scheduler *Scheduler
	pipeline  *transform.Pipeline
	filter    Filter
}

// EngineConfig holds replay engine configuration.
type EngineConfig struct {
	Scheduler SchedulerConfig
	Filter    Filter
	Pipeline  *transform.Pipeline
}

// NewEngine creates a replay engine.
func NewEngine(registry *adapter.Registry, cfg EngineConfig) *Engine {
	pipeline := cfg.Pipeline
	if pipeline == nil {
		pipeline = transform.NewPipeline()
	}
	return &Engine{
		scheduler: NewScheduler(registry, cfg.Scheduler),
		pipeline:  pipeline,
		filter:    cfg.Filter,
	}
}

// Run replays interactions from a reader through the full pipeline.
func (e *Engine) Run(ctx context.Context, reader io.Reader) (<-chan adapter.ReplayResult, error) {
	stream, err := interaction.StreamToChannel(ctx, reader)
	if err != nil {
		return nil, err
	}

	filtered := FilterStream(stream, e.filter)
	transformed := e.pipeline.ProcessStream(ctx, filtered)
	return e.scheduler.Run(ctx, transformed), nil
}

// RunFromChannel replays interactions from an existing channel.
func (e *Engine) RunFromChannel(ctx context.Context, in <-chan interaction.Interaction) <-chan adapter.ReplayResult {
	filtered := FilterStream(in, e.filter)
	transformed := e.pipeline.ProcessStream(ctx, filtered)
	return e.scheduler.Run(ctx, transformed)
}
