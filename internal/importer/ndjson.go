package importer

import (
	"context"
	"io"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// NDJSON imports native trace-replay NDJSON interaction files.
type NDJSON struct{}

// NewNDJSON creates an NDJSON importer.
func NewNDJSON() *NDJSON {
	return &NDJSON{}
}

// Name returns the importer identifier.
func (n *NDJSON) Name() string {
	return "ndjson"
}

// Import streams interactions from NDJSON input.
func (n *NDJSON) Import(ctx context.Context, reader io.Reader) (<-chan interaction.Interaction, error) {
	return interaction.StreamToChannel(ctx, reader)
}
