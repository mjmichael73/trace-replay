package graphqladapter

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestGraphQLAdapterReplay(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !contains(string(body), "GetUser") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":{"user":{"id":"1"}}}`))
	}))
	defer server.Close()

	adapter := New(Config{BaseURL: server.URL})
	result, err := adapter.Replay(context.Background(), interaction.Interaction{
		ID:        "1",
		Protocol:  interaction.ProtocolGraphQL,
		Operation: "GetUser",
		Request: interaction.Payload{
			Body: []byte(`{"query":"query GetUser { user { id } }","operationName":"GetUser"}`),
			Attributes: map[string]string{
				"url": server.URL,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("expected success, got %v", result)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
