package transform

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestLoadConfigAndFromConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "transform.yaml")
	content := `
rewrite:
  endpoint:
    from: prod.example.com
    to: staging.example.com
headers:
  remove:
    - Authorization
  add:
    X-Test: "true"
replace:
  - path: $.customer.email
    value: test@example.com
`
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	p := FromConfig(cfg)
	out, err := p.Apply(interaction.Interaction{
		Service: "prod.example.com",
		Request: interaction.Payload{
			Headers: map[string]string{"Authorization": "x"},
			Body:    []byte(`{"customer":{"email":"a@b.com"}}`),
			Attributes: map[string]string{"url": "https://prod.example.com/api"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Service != "staging.example.com" {
		t.Fatal("endpoint rewrite failed")
	}
	if _, ok := out.Request.Headers["Authorization"]; ok {
		t.Fatal("header should be removed")
	}
	if out.Request.Headers["X-Test"] != "true" {
		t.Fatal("header add failed")
	}
}

func TestProcessStream(t *testing.T) {
	p := NewPipeline(&EndpointRewriteTransform{From: "a", To: "b"})
	in := make(chan interaction.Interaction, 1)
	in <- interaction.Interaction{Service: "a"}
	close(in)
	out := p.ProcessStream(context.Background(), in)
	i := <-out
	if i.Service != "b" {
		t.Fatal("stream transform failed")
	}
}
