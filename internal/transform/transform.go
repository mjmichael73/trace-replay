package transform

import (
	"github.com/traffic-dev/traffic/pkg/interaction"
)

// Transform mutates an interaction in the pipeline.
type Transform interface {
	Name() string
	Apply(i interaction.Interaction) (interaction.Interaction, error)
}
