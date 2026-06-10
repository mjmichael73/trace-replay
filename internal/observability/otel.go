package observability

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/trace"
)

const instrumentationName = "github.com/traffic-dev/trace-replay"

// Provider bundles OpenTelemetry tracing and metrics.
type Provider struct {
	tracer         trace.Tracer
	meter          metric.Meter
	replayTotal    metric.Int64Counter
	replaySuccess  metric.Int64Counter
	replayFailed   metric.Int64Counter
	replayLatency  metric.Float64Histogram
	importTotal    metric.Int64Counter
	pipelineActive metric.Int64UpDownCounter
}

// Init initializes OpenTelemetry with Prometheus metrics export.
func Init() (*Provider, error) {
	exporter, err := prometheus.New()
	if err != nil {
		return nil, fmt.Errorf("prometheus exporter: %w", err)
	}

	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(exporter))
	otel.SetMeterProvider(provider)

	meter := provider.Meter(instrumentationName)
	tracer := otel.Tracer(instrumentationName)

	replayTotal, err := meter.Int64Counter("trace_replay.replay.total",
		metric.WithDescription("Total replay attempts"))
	if err != nil {
		return nil, err
	}
	replaySuccess, err := meter.Int64Counter("trace_replay.replay.success",
		metric.WithDescription("Successful replays"))
	if err != nil {
		return nil, err
	}
	replayFailed, err := meter.Int64Counter("trace_replay.replay.failed",
		metric.WithDescription("Failed replays"))
	if err != nil {
		return nil, err
	}
	replayLatency, err := meter.Float64Histogram("trace_replay.replay.latency_ms",
		metric.WithDescription("Replay latency in milliseconds"))
	if err != nil {
		return nil, err
	}
	importTotal, err := meter.Int64Counter("trace_replay.import.total",
		metric.WithDescription("Total imported interactions"))
	if err != nil {
		return nil, err
	}
	pipelineActive, err := meter.Int64UpDownCounter("trace_replay.pipeline.active",
		metric.WithDescription("Active pipeline operations"))
	if err != nil {
		return nil, err
	}

	return &Provider{
		tracer:         tracer,
		meter:          meter,
		replayTotal:    replayTotal,
		replaySuccess:  replaySuccess,
		replayFailed:   replayFailed,
		replayLatency:  replayLatency,
		importTotal:    importTotal,
		pipelineActive: pipelineActive,
	}, nil
}

// RecordReplay records replay metrics and trace span.
func (p *Provider) RecordReplay(ctx context.Context, interactionID, protocol string, success bool, latencyMs float64) {
	ctx, span := p.tracer.Start(ctx, "replay",
		trace.WithAttributes(
			attribute.String("interaction.id", interactionID),
			attribute.String("protocol", protocol),
			attribute.Bool("success", success),
		),
	)
	defer span.End()

	p.replayTotal.Add(ctx, 1, metric.WithAttributes(attribute.String("protocol", protocol)))
	if success {
		p.replaySuccess.Add(ctx, 1, metric.WithAttributes(attribute.String("protocol", protocol)))
	} else {
		p.replayFailed.Add(ctx, 1, metric.WithAttributes(attribute.String("protocol", protocol)))
	}
	p.replayLatency.Record(ctx, latencyMs, metric.WithAttributes(attribute.String("protocol", protocol)))
}

// RecordImport records import metrics.
func (p *Provider) RecordImport(ctx context.Context, count int64, importer string) {
	p.importTotal.Add(ctx, count, metric.WithAttributes(attribute.String("importer", importer)))
}

// PipelineEnter marks pipeline activity start.
func (p *Provider) PipelineEnter(ctx context.Context) {
	p.pipelineActive.Add(ctx, 1)
}

// PipelineLeave marks pipeline activity end.
func (p *Provider) PipelineLeave(ctx context.Context) {
	p.pipelineActive.Add(ctx, -1)
}
