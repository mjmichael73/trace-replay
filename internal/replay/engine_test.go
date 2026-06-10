package replay

import (
	"bytes"
	"context"
	"testing"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestEngineRun(t *testing.T) {
	reg := adapter.NewRegistry()
	_ = reg.Register(&mockAdapter{})

	var buf bytes.Buffer
	w := interaction.NewStreamWriter(&buf)
	_ = w.Write(interaction.Interaction{
		ID:       "1",
		Protocol: interaction.ProtocolHTTP,
	})

	engine := NewEngine(reg, EngineConfig{
		Scheduler: SchedulerConfig{Concurrency: 1},
	})

	results, err := engine.Run(context.Background(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	stats := CollectStats(results)
	if stats.Total != 1 {
		t.Fatalf("expected 1 result, got %d", stats.Total)
	}
}
