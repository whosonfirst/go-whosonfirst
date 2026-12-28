package open

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenDoesNotInterpretPath(t *testing.T) {

	dir := t.TempDir()
	marker := filepath.Join(dir, "pwned")

	path := "x; touch " + marker

	if err := open("true", path); err != nil {
		t.Fatalf("Failed to open, %v", err)
	}

	if _, err := os.Stat(marker); err == nil {
		t.Fatalf("Shell metacharacters in path were executed")
	}
}

func TestOpenPassesPathToEditor(t *testing.T) {

	dir := t.TempDir()
	out := filepath.Join(dir, "out")

	if err := open(`printf '%s' "$1" > `+out+`; :`, "a b;c"); err != nil {
		t.Fatalf("Failed to open, %v", err)
	}

	b, err := os.ReadFile(out)

	if err != nil {
		t.Fatalf("Failed to read output, %v", err)
	}

	if string(b) != "a b;c" {
		t.Fatalf("Unexpected path '%s'", string(b))
	}
}
