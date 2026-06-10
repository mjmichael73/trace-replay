package importer

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestNDJSONImport(t *testing.T) {
	var buf bytes.Buffer
	w := interaction.NewStreamWriter(&buf)
	_ = w.Write(interaction.Interaction{
		ID:        "1",
		Timestamp: time.Now(),
		Protocol:  interaction.ProtocolHTTP,
	})

	imp := NewNDJSON()
	ch, err := imp.Import(context.Background(), &buf)
	if err != nil {
		t.Fatal(err)
	}

	count := 0
	for i := range ch {
		if i.ID != "1" {
			t.Fatalf("expected id 1, got %s", i.ID)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("expected 1 interaction, got %d", count)
	}
}
