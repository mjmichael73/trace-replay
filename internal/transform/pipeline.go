package transform

import (
	"context"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// Pipeline chains transforms as middleware.
type Pipeline struct {
	transforms []Transform
}

// NewPipeline creates a transform pipeline.
func NewPipeline(transforms ...Transform) *Pipeline {
	return &Pipeline{transforms: transforms}
}

// Apply runs all transforms on an interaction.
func (p *Pipeline) Apply(i interaction.Interaction) (interaction.Interaction, error) {
	out := i
	for _, t := range p.transforms {
		updated, err := t.Apply(out)
		if err != nil {
			return out, err
		}
		out = updated
	}
	return out, nil
}

// ProcessStream applies the pipeline to a stream of interactions.
func (p *Pipeline) ProcessStream(ctx context.Context, in <-chan interaction.Interaction) <-chan interaction.Interaction {
	out := make(chan interaction.Interaction)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case i, ok := <-in:
				if !ok {
					return
				}
				updated, err := p.Apply(i)
				if err != nil {
					continue
				}
				select {
				case out <- updated:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}
