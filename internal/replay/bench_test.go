package replay

import (
	"context"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func BenchmarkScheduler(b *testing.B) {
	reg := adapter.NewRegistry()
	_ = reg.Register(&mockAdapter{})
	sched := NewScheduler(reg, SchedulerConfig{Concurrency: 8})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		in := make(chan interaction.Interaction, 100)
		for j := 0; j < 100; j++ {
			in <- interaction.Interaction{
				ID:       "x",
				Protocol: interaction.ProtocolHTTP,
			}
		}
		close(in)
		CollectStats(sched.Run(context.Background(), in))
	}
}

type benchMockAdapter struct{}

func (m *benchMockAdapter) Name() string { return interaction.ProtocolHTTP }
func (m *benchMockAdapter) Replay(ctx context.Context, i interaction.Interaction) (adapter.ReplayResult, error) {
	return adapter.ReplayResult{InteractionID: i.ID, Success: true, Latency: time.Microsecond}, nil
}
