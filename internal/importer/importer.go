package importer

import (
	"context"
	"io"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// Importer converts external formats into canonical interaction streams.
type Importer interface {
	Name() string
	Import(ctx context.Context, reader io.Reader) (<-chan interaction.Interaction, error)
}
