package transform

import (
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// HeaderTransform adds and removes request headers.
type HeaderTransform struct {
	Add    map[string]string
	Remove []string
}

// Name returns the transform identifier.
func (t *HeaderTransform) Name() string {
	return "header-manipulation"
}

// Apply manipulates request headers.
func (t *HeaderTransform) Apply(i interaction.Interaction) (interaction.Interaction, error) {
	out := i.Clone()
	if out.Request.Headers == nil {
		out.Request.Headers = make(map[string]string)
	}
	for _, key := range t.Remove {
		delete(out.Request.Headers, key)
	}
	for k, v := range t.Add {
		out.Request.Headers[k] = v
	}
	return out, nil
}
