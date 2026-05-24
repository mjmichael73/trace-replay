package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportHARCmd(t *testing.T) {
	har := `{
  "log": {
    "entries": [{
      "startedDateTime": "2026-01-15T10:00:00Z",
      "request": {"method": "GET", "url": "https://api.example.com/users", "headers": []},
      "response": {"status": 200, "headers": [], "content": {"mimeType": "json", "text": "{}"}}
    }]
  }
}`
	dir := t.TempDir()
	path := filepath.Join(dir, "session.har")
	if err := os.WriteFile(path, []byte(har), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"import", "har", path})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "http") {
		t.Fatalf("expected http interaction, got %s", buf.String())
	}
}
