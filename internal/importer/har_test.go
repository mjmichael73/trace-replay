package importer

import (
	"context"
	"strings"
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

const sampleHAR = `{
  "log": {
    "entries": [
      {
        "startedDateTime": "2026-01-15T10:00:00Z",
        "request": {
          "method": "GET",
          "url": "https://api.example.com/users",
          "headers": [{"name": "Host", "value": "api.example.com"}]
        },
        "response": {
          "status": 200,
          "headers": [],
          "content": {"mimeType": "application/json", "text": "{\"ok\":true}"}
        }
      },
      {
        "startedDateTime": "2026-01-15T10:01:00Z",
        "request": {
          "method": "POST",
          "url": "https://api.example.com/graphql",
          "headers": [],
          "postData": {
            "mimeType": "application/json",
            "text": "{\"query\":\"query GetUser { user { id } }\",\"operationName\":\"GetUser\"}"
          }
        },
        "response": {
          "status": 200,
          "headers": [],
          "content": {"mimeType": "application/json", "text": "{\"data\":{}}"
          }
        }
      }
    ]
  }
}`

func TestHARImportHTTP(t *testing.T) {
	imp := NewHAR()
	ch, err := imp.Import(context.Background(), strings.NewReader(sampleHAR))
	if err != nil {
		t.Fatal(err)
	}

	var httpCount, gqlCount int
	for i := range ch {
		switch i.Protocol {
		case interaction.ProtocolHTTP:
			httpCount++
			if i.Service != "api.example.com" {
				t.Fatalf("unexpected service: %s", i.Service)
			}
		case interaction.ProtocolGraphQL:
			gqlCount++
			if i.Operation != "GetUser" {
				t.Fatalf("expected operation GetUser, got %s", i.Operation)
			}
		}
	}
	if httpCount != 1 {
		t.Fatalf("expected 1 http interaction, got %d", httpCount)
	}
	if gqlCount != 1 {
		t.Fatalf("expected 1 graphql interaction, got %d", gqlCount)
	}
}

func TestHARRegistry(t *testing.T) {
	r := DefaultRegistry()
	if _, err := r.Get("har"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get("ndjson"); err != nil {
		t.Fatal(err)
	}
}
