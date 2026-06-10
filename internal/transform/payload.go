package transform

import (
	"fmt"
	"strings"

	"github.com/tidwall/sjson"
	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// PayloadReplaceTransform mutates JSON payload bodies at configured paths.
type PayloadReplaceTransform struct {
	Rules []ReplaceRule
}

// Name returns the transform identifier.
func (t *PayloadReplaceTransform) Name() string {
	return "payload-replace"
}

// Apply replaces values in JSON request bodies.
func (t *PayloadReplaceTransform) Apply(i interaction.Interaction) (interaction.Interaction, error) {
	if len(i.Request.Body) == 0 || len(t.Rules) == 0 {
		return i, nil
	}
	out := i.Clone()
	body := string(out.Request.Body)
	for _, rule := range t.Rules {
		path := rule.Path
		path = strings.TrimPrefix(path, "$.")
		path = strings.TrimPrefix(path, "$")
		updated, err := sjson.Set(body, path, rule.Value)
		if err != nil {
			return out, fmt.Errorf("replace path %s: %w", rule.Path, err)
		}
		body = updated
	}
	out.Request.Body = []byte(body)
	return out, nil
}
