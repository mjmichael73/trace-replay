package adapter

import (
	"context"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// ReplayResult captures the outcome of replaying an interaction.
type ReplayResult struct {
	InteractionID string
	Protocol      string
	Success       bool
	Latency       time.Duration
	StatusCode    int
	Error         string
	Response      *interaction.Payload
}

// ProtocolAdapter replays canonical interactions against a target system.
type ProtocolAdapter interface {
	Name() string
	Replay(ctx context.Context, interaction interaction.Interaction) (ReplayResult, error)
}
