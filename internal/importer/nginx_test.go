package importer

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

var sampleNginxCombined = strings.Join([]string{
	`192.168.1.10 - - [15/Jan/2026:10:00:00 +0000] "GET /users?page=2 HTTP/1.1" 200 1234 "https://example.com/" "Mozilla/5.0"`,
	`203.0.113.5 - alice [15/Jan/2026:10:00:05 +0000] "POST /login HTTP/2.0" 302 0 "-" "curl/8.0.1"`,
}, "\n")

const sampleNginxCommon = `10.0.0.1 - - [15/Jan/2026:10:00:00 +0000] "GET /health HTTP/1.1" 204 -`

func collect(t *testing.T, imp *Nginx, input string) []interaction.Interaction {
	t.Helper()
	ch, err := imp.Import(context.Background(), strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	var out []interaction.Interaction
	for i := range ch {
		out = append(out, i)
	}
	return out
}

func TestNginxImportCombined(t *testing.T) {
	got := collect(t, NewNginx(), sampleNginxCombined)
	if len(got) != 2 {
		t.Fatalf("expected 2 interactions, got %d", len(got))
	}

	first := got[0]
	if first.Protocol != interaction.ProtocolHTTP {
		t.Fatalf("expected http protocol, got %s", first.Protocol)
	}
	if first.Operation != "GET /users" {
		t.Fatalf("unexpected operation: %s", first.Operation)
	}
	if first.ID != "nginx-0" {
		t.Fatalf("unexpected id: %s", first.ID)
	}
	if first.Request.Attributes["remote_addr"] != "192.168.1.10" {
		t.Fatalf("unexpected remote_addr: %s", first.Request.Attributes["remote_addr"])
	}
	if first.Request.Attributes["http_version"] != "HTTP/1.1" {
		t.Fatalf("unexpected http_version: %s", first.Request.Attributes["http_version"])
	}
	if first.Request.Headers["User-Agent"] != "Mozilla/5.0" {
		t.Fatalf("unexpected user-agent: %s", first.Request.Headers["User-Agent"])
	}
	if first.Request.Headers["Referer"] != "https://example.com/" {
		t.Fatalf("unexpected referer: %s", first.Request.Headers["Referer"])
	}
	if first.Response.Attributes["status"] != "200" {
		t.Fatalf("unexpected status: %s", first.Response.Attributes["status"])
	}
	if first.Response.Attributes["body_bytes"] != "1234" {
		t.Fatalf("unexpected body_bytes: %s", first.Response.Attributes["body_bytes"])
	}

	wantTS := time.Date(2026, time.January, 15, 10, 0, 0, 0, time.UTC)
	if !first.Timestamp.Equal(wantTS) {
		t.Fatalf("unexpected timestamp: %s", first.Timestamp)
	}

	second := got[1]
	if second.Operation != "POST /login" {
		t.Fatalf("unexpected operation: %s", second.Operation)
	}
	if second.Response.Attributes["status"] != "302" {
		t.Fatalf("unexpected status: %s", second.Response.Attributes["status"])
	}
	if _, ok := second.Request.Headers["Referer"]; ok {
		t.Fatalf("expected no referer header for '-'")
	}
	if second.Request.Headers["User-Agent"] != "curl/8.0.1" {
		t.Fatalf("unexpected user-agent: %s", second.Request.Headers["User-Agent"])
	}
}

// TestNginxBodyLimitation documents that nginx logs carry no bodies.
func TestNginxBodyLimitation(t *testing.T) {
	got := collect(t, NewNginx(), sampleNginxCombined)
	for _, i := range got {
		if len(i.Request.Body) != 0 {
			t.Fatalf("expected empty request body, got %q", i.Request.Body)
		}
		if i.Response != nil && len(i.Response.Body) != 0 {
			t.Fatalf("expected empty response body, got %q", i.Response.Body)
		}
	}
}

func TestNginxImportCommon(t *testing.T) {
	got := collect(t, NewNginx(), sampleNginxCommon)
	if len(got) != 1 {
		t.Fatalf("expected 1 interaction, got %d", len(got))
	}
	i := got[0]
	if i.Operation != "GET /health" {
		t.Fatalf("unexpected operation: %s", i.Operation)
	}
	if i.Response.Attributes["status"] != "204" {
		t.Fatalf("unexpected status: %s", i.Response.Attributes["status"])
	}
	if i.Response.Attributes["body_bytes"] != "0" {
		t.Fatalf("unexpected body_bytes: %s", i.Response.Attributes["body_bytes"])
	}
	if len(i.Request.Headers) != 0 {
		t.Fatalf("expected no headers for common format, got %v", i.Request.Headers)
	}
}

func TestNginxSkipsMalformedLines(t *testing.T) {
	input := strings.Join([]string{
		"",
		"this is not a valid log line",
		`10.0.0.1 - - [15/Jan/2026:10:00:00 +0000] "GET /ok HTTP/1.1" 200 5`,
		`10.0.0.2 - - [bad-time] "GET /still-parses HTTP/1.1" 200 5`,
		`10.0.0.3 - - [15/Jan/2026:10:00:00 +0000] "GET /bad HTTP/1.1" notanumber 5`,
	}, "\n")

	got := collect(t, NewNginx(), input)
	if len(got) != 2 {
		t.Fatalf("expected 2 valid interactions, got %d", len(got))
	}
	if got[0].Operation != "GET /ok" {
		t.Fatalf("unexpected first operation: %s", got[0].Operation)
	}
	if got[1].Operation != "GET /still-parses" {
		t.Fatalf("unexpected second operation: %s", got[1].Operation)
	}
	if got[1].Timestamp.IsZero() {
		t.Fatalf("expected fallback timestamp for unparseable time")
	}
}

func TestNginxContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	imp := NewNginx()
	ch, err := imp.Import(ctx, strings.NewReader(sampleNginxCombined))
	if err != nil {
		t.Fatal(err)
	}
	for range ch {
	}
}

func TestNginxRegistry(t *testing.T) {
	r := DefaultRegistry()
	imp, err := r.Get("nginx")
	if err != nil {
		t.Fatal(err)
	}
	if imp.Name() != "nginx" {
		t.Fatalf("unexpected name: %s", imp.Name())
	}
}
