package cli

import "testing"

func TestCommandName(t *testing.T) {
	if CommandName != "trace-replay" {
		t.Fatalf("expected CommandName trace-replay, got %s", CommandName)
	}
}
