package importer

import (
	"context"
	"io"
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

type stubImporter struct {
	name string
}

func (s *stubImporter) Name() string { return s.name }
func (s *stubImporter) Import(ctx context.Context, reader io.Reader) (<-chan interaction.Interaction, error) {
	ch := make(chan interaction.Interaction)
	close(ch)
	return ch, nil
}

func TestRegistryDuplicate(t *testing.T) {
	r := NewRegistry()
	if err := r.Register(&stubImporter{name: "test"}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(&stubImporter{name: "test"}); err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestRegistryGetMissing(t *testing.T) {
	r := NewRegistry()
	if _, err := r.Get("missing"); err == nil {
		t.Fatal("expected error for missing importer")
	}
}

func TestRegistryNames(t *testing.T) {
	r := DefaultRegistry()
	names := r.Names()
	if len(names) < 2 {
		t.Fatalf("expected at least 2 importers, got %d", len(names))
	}
}
