package observability

import (
	"context"
	"testing"
)

func TestInitAndRecord(t *testing.T) {
	p, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p.PipelineEnter(ctx)
	p.RecordReplay(ctx, "id-1", "http", true, 12.5)
	p.RecordImport(ctx, 10, "ndjson")
	p.PipelineLeave(ctx)
}
