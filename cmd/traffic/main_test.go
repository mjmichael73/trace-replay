package main

import (
	"os"
	"os/exec"
	"testing"
)

func TestMainBinary(t *testing.T) {
	if os.Getenv("TRAFFIC_INTEGRATION") != "1" {
		t.Skip("set TRAFFIC_INTEGRATION=1 to run")
	}
	out, err := exec.Command("go", "run", ".").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 {
		t.Fatal("expected output")
	}
}
