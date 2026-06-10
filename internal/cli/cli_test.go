package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/traffic-dev/trace-replay/pkg/interaction"
)

func TestVersionCmd(t *testing.T) {
	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !contains(buf.String(), CommandName) {
		t.Fatalf("expected version output, got %s", buf.String())
	}
}

func TestValidateCmd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "interactions.ndjson")
	var file bytes.Buffer
	w := interaction.NewStreamWriter(&file)
	_ = w.Write(interaction.Interaction{
		ID:        "1",
		Timestamp: time.Now(),
		Protocol:  interaction.ProtocolHTTP,
	})
	if err := os.WriteFile(path, file.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"validate", path})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !contains(buf.String(), "validated") {
		t.Fatalf("expected validation output, got %s", buf.String())
	}
}

func TestImportNDJSONCmd(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "interactions.ndjson")
	var file bytes.Buffer
	w := interaction.NewStreamWriter(&file)
	_ = w.Write(interaction.Interaction{
		ID:        "1",
		Timestamp: time.Now(),
		Protocol:  interaction.ProtocolHTTP,
	})
	if err := os.WriteFile(path, file.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRoot()
	buf := new(bytes.Buffer)
	root.SetOut(buf)
	root.SetArgs([]string{"import", "ndjson", path})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !contains(buf.String(), "http") {
		t.Fatalf("expected imported interaction, got %s", buf.String())
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
