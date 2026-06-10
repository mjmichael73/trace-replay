package interaction

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"
)

func TestStreamWriterReader(t *testing.T) {
	var buf bytes.Buffer
	w := NewStreamWriter(&buf)
	i := Interaction{
		ID:        "1",
		Timestamp: time.Unix(0, 0).UTC(),
		Protocol:  ProtocolHTTP,
		Request:   Payload{Body: []byte("hello")},
	}
	if err := w.Write(i); err != nil {
		t.Fatal(err)
	}

	r := NewStreamReader(&buf)
	got, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "1" {
		t.Fatalf("expected id 1, got %s", got.ID)
	}
}

func TestStreamToChannel(t *testing.T) {
	var buf bytes.Buffer
	w := NewStreamWriter(&buf)
	for j := 0; j < 3; j++ {
		_ = w.Write(Interaction{
			ID:        fmtID(j),
			Timestamp: time.Now(),
			Protocol:  ProtocolHTTP,
		})
	}

	ch, err := StreamToChannel(context.Background(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for range ch {
		count++
	}
	if count != 3 {
		t.Fatalf("expected 3 interactions, got %d", count)
	}
}

func fmtID(n int) string {
	return string(rune('a' + n))
}

func TestStreamReaderMultipleLinesWithJSONBody(t *testing.T) {
	input := `{"id":"1","timestamp":"2026-01-15T10:00:00Z","protocol":"http","request":{}}
{"id":"2","timestamp":"2026-01-15T10:01:00Z","protocol":"graphql","request":{"body":"{\"query\":\"GetUser\"}"}}`
	r := NewStreamReader(bytes.NewReader([]byte(input)))
	first, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != "1" {
		t.Fatalf("expected id 1, got %s", first.ID)
	}
	second, err := r.Read()
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != "2" {
		t.Fatalf("expected id 2, got %s", second.ID)
	}
}

func TestStreamReaderEOF(t *testing.T) {
	r := NewStreamReader(bytes.NewReader(nil))
	_, err := r.Read()
	if err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}
