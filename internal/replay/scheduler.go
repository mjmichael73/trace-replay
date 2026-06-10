package replay

import (
	"context"
	"sync"
	"time"

	"github.com/traffic-dev/trace-replay/internal/adapter"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
	"golang.org/x/time/rate"
)

// SchedulerConfig controls replay concurrency and rate limiting.
type SchedulerConfig struct {
	Concurrency int
	Rate        float64 // requests per second, 0 = unlimited
}

// Scheduler dispatches interactions to protocol adapters.
type Scheduler struct {
	registry *adapter.Registry
	config   SchedulerConfig
	limiter  *rate.Limiter
}

// NewScheduler creates a replay scheduler.
func NewScheduler(registry *adapter.Registry, cfg SchedulerConfig) *Scheduler {
	s := &Scheduler{
		registry: registry,
		config:   cfg,
	}
	if cfg.Rate > 0 {
		s.limiter = rate.NewLimiter(rate.Limit(cfg.Rate), int(cfg.Rate)+1)
	}
	return s
}

// Run executes replay for all interactions in the input channel.
func (s *Scheduler) Run(ctx context.Context, in <-chan interaction.Interaction) <-chan adapter.ReplayResult {
	results := make(chan adapter.ReplayResult)
	concurrency := s.config.Concurrency
	if concurrency <= 0 {
		concurrency = 1
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)

	go func() {
		defer close(results)
		for i := range in {
			if ctx.Err() != nil {
				return
			}
			if s.limiter != nil {
				if err := s.limiter.Wait(ctx); err != nil {
					return
				}
			}

			sem <- struct{}{}
			wg.Add(1)
			go func(inter interaction.Interaction) {
				defer wg.Done()
				defer func() { <-sem }()
				result := s.replayOne(ctx, inter)
				select {
				case results <- result:
				case <-ctx.Done():
				}
			}(i)
		}
		wg.Wait()
	}()
	return results
}

func (s *Scheduler) replayOne(ctx context.Context, i interaction.Interaction) adapter.ReplayResult {
	a, err := s.registry.Get(i.Protocol)
	if err != nil {
		return adapter.ReplayResult{
			InteractionID: i.ID,
			Protocol:      i.Protocol,
			Success:       false,
			Error:         err.Error(),
		}
	}
	result, err := a.Replay(ctx, i)
	if err != nil && result.Error == "" {
		result.Error = err.Error()
	}
	result.Protocol = i.Protocol
	return result
}

// Stats aggregates replay results.
type Stats struct {
	Total      int
	Successful int
	Failed     int
	TotalLatency time.Duration
}

// CollectStats aggregates results from a channel.
func CollectStats(results <-chan adapter.ReplayResult) Stats {
	var stats Stats
	for r := range results {
		stats.Total++
		if r.Success {
			stats.Successful++
		} else {
			stats.Failed++
		}
		stats.TotalLatency += r.Latency
	}
	return stats
}
