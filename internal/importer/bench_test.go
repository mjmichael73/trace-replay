package importer

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func BenchmarkNDJSONImport(b *testing.B) {
	var buf bytes.Buffer
	w := interaction.NewStreamWriter(&buf)
	for i := 0; i < 1000; i++ {
		_ = w.Write(interaction.Interaction{
			ID:        "id",
			Timestamp: time.Now(),
			Protocol:  interaction.ProtocolHTTP,
		})
	}

	imp := NewNDJSON()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ch, err := imp.Import(context.Background(), bytes.NewReader(buf.Bytes()))
		if err != nil {
			b.Fatal(err)
		}
		count := 0
		for range ch {
			count++
		}
		if count != 1000 {
			b.Fatalf("expected 1000, got %d", count)
		}
	}
}
