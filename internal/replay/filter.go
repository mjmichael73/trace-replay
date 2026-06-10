package replay

import (
	"strings"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

// Filter selects interactions matching criteria.
type Filter struct {
	Protocol  string
	Service   string
	Operation string
	Tags      map[string]string
}

// Match returns true if the interaction passes the filter.
func (f Filter) Match(i interaction.Interaction) bool {
	if f.Protocol != "" && i.Protocol != f.Protocol {
		return false
	}
	if f.Service != "" && i.Service != f.Service {
		return false
	}
	if f.Operation != "" && i.Operation != f.Operation {
		return false
	}
	for key, value := range f.Tags {
		tagKey := "tag"
		tagValue := value
		if parts := strings.SplitN(key, "=", 2); len(parts) == 2 {
			tagKey = parts[0]
			tagValue = parts[1]
		}
		metaVal, ok := i.Metadata[tagKey]
		if !ok {
			if tagKey == "tag" {
				metaVal, ok = i.Metadata["tag"]
			}
		}
		if !ok || metaVal != tagValue {
			// Support tag format tenant=abc in metadata
			for k, v := range i.Metadata {
				if k == tagKey && v == tagValue {
					ok = true
					break
				}
				if k == "tag" && v == key {
					ok = true
					break
				}
			}
			if !ok {
				return false
			}
		}
	}
	return true
}

// FilterStream applies filtering to an interaction stream.
func FilterStream(in <-chan interaction.Interaction, f Filter) <-chan interaction.Interaction {
	out := make(chan interaction.Interaction)
	go func() {
		defer close(out)
		for i := range in {
			if f.Match(i) {
				out <- i
			}
		}
	}()
	return out
}
