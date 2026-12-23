package emit

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmitCSV(t *testing.T) {

	ctx := context.Background()
	record := "../../iterate/fixtures/data/151/183/838/5/1511838385.geojson"

	cmd, err := NewEmitCommand(ctx, "emit")

	if err != nil {
		t.Fatalf("Failed to create command, %v", err)
	}

	stdout := os.Stdout

	defer func() {
		os.Stdout = stdout
	}()

	f, err := os.Create(filepath.Join(t.TempDir(), "out.csv"))

	if err != nil {
		t.Fatalf("Failed to create output file, %v", err)
	}

	defer f.Close()

	os.Stdout = f

	err = cmd.Run(ctx, []string{"-format", "csv", "-iterator-uri", "file://", record, record})

	os.Stdout = stdout

	if err != nil {
		t.Fatalf("Failed to emit CSV, %v", err)
	}

	body, err := os.ReadFile(f.Name())

	if err != nil {
		t.Fatalf("Failed to read output, %v", err)
	}

	lines := strings.Split(strings.TrimSpace(string(body)), "\n")

	if len(lines) != 3 || !strings.Contains(lines[0], "wof:id") || lines[1] != lines[2] {
		t.Fatalf("Unexpected CSV output: %q", body)
	}
}
