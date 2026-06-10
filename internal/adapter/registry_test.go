package adapter

import (
	"context"
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

type stubAdapter struct {
	name string
}

func (s *stubAdapter) Name() string { return s.name }
func (s *stubAdapter) Replay(ctx context.Context, i interaction.Interaction) (ReplayResult, error) {
	return ReplayResult{InteractionID: i.ID, Success: true}, nil
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(&stubAdapter{name: "http"}); err != nil {
		t.Fatal(err)
	}
	a, err := r.Get("http")
	if err != nil {
		t.Fatal(err)
	}
	result, err := a.Replay(context.Background(), interaction.Interaction{ID: "x"})
	if err != nil || !result.Success {
		t.Fatal("expected successful replay")
	}
	names := r.Names()
	if len(names) != 1 {
		t.Fatalf("expected 1 name, got %d", len(names))
	}
}

func TestRegistryDuplicate(t *testing.T) {
	r := NewRegistry()
	_ = r.Register(&stubAdapter{name: "http"})
	if err := r.Register(&stubAdapter{name: "http"}); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestRegistryGetMissing(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Get("missing"); err == nil {
		t.Fatal("expected error")
	}
}
