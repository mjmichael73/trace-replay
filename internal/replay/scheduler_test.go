package replay

import (
	"context"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

type mockAdapter struct{}

func (m *mockAdapter) Name() string { return interaction.ProtocolHTTP }
func (m *mockAdapter) Replay(ctx context.Context, i interaction.Interaction) (adapter.ReplayResult, error) {
	return adapter.ReplayResult{
		InteractionID: i.ID,
		Success:     true,
		Latency:     time.Millisecond,
	}, nil
}

func TestSchedulerRun(t *testing.T) {
	reg := adapter.NewRegistry()
	_ = reg.Register(&mockAdapter{})

	sched := NewScheduler(reg, SchedulerConfig{Concurrency: 2})
	in := make(chan interaction.Interaction, 3)
	for j := 0; j < 3; j++ {
		in <- interaction.Interaction{
			ID:       string(rune('a' + j)),
			Protocol: interaction.ProtocolHTTP,
		}
	}
	close(in)

	results := sched.Run(context.Background(), in)
	stats := CollectStats(results)
	if stats.Total != 3 {
		t.Fatalf("expected 3 results, got %d", stats.Total)
	}
	if stats.Successful != 3 {
		t.Fatalf("expected 3 successes, got %d", stats.Successful)
	}
}
