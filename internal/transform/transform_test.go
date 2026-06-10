package transform

import (
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestEndpointRewrite(t *testing.T) {
	tf := &EndpointRewriteTransform{From: "prod.example.com", To: "staging.example.com"}
	i := interaction.Interaction{
		Service: "prod.example.com",
		Request: interaction.Payload{
			Attributes: map[string]string{"url": "https://prod.example.com/api"},
		},
	}
	out, err := tf.Apply(i)
	if err != nil {
		t.Fatal(err)
	}
	if out.Service != "staging.example.com" {
		t.Fatalf("expected staging host, got %s", out.Service)
	}
	if out.Request.Attributes["url"] != "https://staging.example.com/api" {
		t.Fatalf("unexpected url: %s", out.Request.Attributes["url"])
	}
}

func TestHeaderTransform(t *testing.T) {
	tf := &HeaderTransform{
		Add:    map[string]string{"X-Test": "true"},
		Remove: []string{"Authorization"},
	}
	i := interaction.Interaction{
		Request: interaction.Payload{
			Headers: map[string]string{"Authorization": "secret", "Accept": "json"},
		},
	}
	out, err := tf.Apply(i)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := out.Request.Headers["Authorization"]; ok {
		t.Fatal("Authorization should be removed")
	}
	if out.Request.Headers["X-Test"] != "true" {
		t.Fatal("X-Test header missing")
	}
}

func TestPayloadReplace(t *testing.T) {
	tf := &PayloadReplaceTransform{
		Rules: []ReplaceRule{{Path: "$.customer.email", Value: "test@example.com"}},
	}
	i := interaction.Interaction{
		Request: interaction.Payload{
			Body: []byte(`{"customer":{"email":"real@example.com"}}`),
		},
	}
	out, err := tf.Apply(i)
	if err != nil {
		t.Fatal(err)
	}
	if string(out.Request.Body) != `{"customer":{"email":"test@example.com"}}` {
		t.Fatalf("unexpected body: %s", out.Request.Body)
	}
}

func TestPipeline(t *testing.T) {
	p := NewPipeline(
		&EndpointRewriteTransform{From: "prod", To: "staging"},
		&HeaderTransform{Add: map[string]string{"X-Env": "test"}},
	)
	out, err := p.Apply(interaction.Interaction{
		Service: "prod",
		Request: interaction.Payload{Attributes: map[string]string{"url": "https://prod/api"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Service != "staging" {
		t.Fatal("endpoint rewrite failed in pipeline")
	}
	if out.Request.Headers["X-Env"] != "test" {
		t.Fatal("header transform failed in pipeline")
	}
}
