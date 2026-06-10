package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestReplayCmd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer server.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "interactions.ndjson")
	var file bytes.Buffer
	w := interaction.NewStreamWriter(&file)
	_ = w.Write(interaction.Interaction{
		ID:        "1",
		Timestamp: time.Now(),
		Protocol:  interaction.ProtocolHTTP,
		Request: interaction.Payload{
			Attributes: map[string]string{
				"method": "GET",
				"url":    server.URL + "/test",
			},
		},
	})
	if err := os.WriteFile(path, file.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRoot()
	stderr := new(bytes.Buffer)
	root.SetErr(stderr)
	root.SetArgs([]string{
		"replay",
		"--input", path,
		"--target", server.URL,
		"--concurrency", "1",
	})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !contains(stderr.String(), "OK") {
		t.Fatalf("expected OK in stderr, got %s", stderr.String())
	}
}

func TestReplayCmdMissingFlags(t *testing.T) {
	root := NewRoot()
	root.SetArgs([]string{"replay"})
	if err := root.Execute(); err == nil {
		t.Fatal("expected error for missing flags")
	}
}
