package reader

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestReaderExists(t *testing.T) {

	ctx := context.Background()

	r, err := NewReader(ctx, "")

	if err != nil {
		t.Fatal(err)
	}

	present := filepath.Join(t.TempDir(), "present.geojson")

	err = os.WriteFile(present, []byte("{}"), 0644)

	if err != nil {
		t.Fatal(err)
	}

	tests := map[string]bool{
		present:              true,
		present + ".missing": false,
		STDIN:                true,
	}

	for path, expected := range tests {

		exists, err := r.Exists(ctx, path)

		if err != nil {
			t.Fatalf("Failed to check %s, %v", path, err)
		}

		if exists != expected {
			t.Fatalf("Unexpected result for %s, %t", path, exists)
		}
	}
}
