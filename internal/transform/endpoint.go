package transform

import (
	"strings"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// EndpointRewriteTransform rewrites URLs and hosts in interaction attributes.
type EndpointRewriteTransform struct {
	From string
	To   string
}

// Name returns the transform identifier.
func (t *EndpointRewriteTransform) Name() string {
	return "endpoint-rewrite"
}

// Apply rewrites endpoint references.
func (t *EndpointRewriteTransform) Apply(i interaction.Interaction) (interaction.Interaction, error) {
	if t.From == "" {
		return i, nil
	}
	out := i.Clone()
	if url, ok := out.Request.Attributes["url"]; ok {
		out.Request.Attributes["url"] = strings.ReplaceAll(url, t.From, t.To)
	}
	if out.Service != "" {
		out.Service = strings.ReplaceAll(out.Service, t.From, t.To)
	}
	return out, nil
}
