package replay

import (
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestFilterMatch(t *testing.T) {
	f := Filter{
		Protocol:  interaction.ProtocolHTTP,
		Service:   "api.example.com",
		Operation: "GET /users",
		Tags:      map[string]string{"tenant=abc": ""},
	}

	match := interaction.Interaction{
		Protocol:  interaction.ProtocolHTTP,
		Service:   "api.example.com",
		Operation: "GET /users",
		Metadata:  map[string]string{"tag": "tenant=abc"},
	}
	if !f.Match(match) {
		t.Fatal("expected match")
	}

	noMatch := interaction.Interaction{
		Protocol: interaction.ProtocolGraphQL,
	}
	if f.Match(noMatch) {
		t.Fatal("expected no match")
	}
}
