package httpadapter

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/traffic-dev/traffic/pkg/interaction"
)

func TestHTTPAdapterReplay(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "payload" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	adapter := New(Config{BaseURL: server.URL})
	result, err := adapter.Replay(context.Background(), interaction.Interaction{
		ID:       "1",
		Protocol: interaction.ProtocolHTTP,
		Request: interaction.Payload{
			Body: []byte("payload"),
			Attributes: map[string]string{
				"method": http.MethodPost,
				"url":    server.URL + "/test",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.Success {
		t.Fatalf("expected success, got status %d error %s", result.StatusCode, result.Error)
	}
	if string(result.Response.Body) != "ok" {
		t.Fatalf("unexpected response: %s", result.Response.Body)
	}
}
