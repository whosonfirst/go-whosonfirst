package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainRequiresSource(t *testing.T) {

	if os.Getenv("TEST_RUN_MAIN") == "1" {
		os.Args = []string{"wof-travel-id", "1"}
		main()
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=TestMainRequiresSource")
	cmd.Env = append(os.Environ(), "TEST_RUN_MAIN=1")

	out, err := cmd.CombinedOutput()

	if err == nil {
		t.Fatal("Expected a non-zero exit status")
	}

	if strings.Contains(string(out), "panic") || !strings.Contains(string(out), "-source") {
		t.Fatalf("Unexpected output: %s", out)
	}
}
