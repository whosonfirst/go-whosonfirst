package parquet

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sfom_parquet "github.com/sfomuseum/go-parquet"
)

func TestNewWriterOverwrite(t *testing.T) {

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.parquet")

	err := os.WriteFile(path, []byte(strings.Repeat("x", 64*1024)), 0644)

	if err != nil {
		t.Fatal(err)
	}

	wr, err := NewWriter(ctx, path)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	_, err = wr.Write([]*Record{{Id: 1, Placetype: "locality"}})

	if err != nil {
		t.Fatalf("Failed to write record, %v", err)
	}

	err = wr.Close()

	if err != nil {
		t.Fatalf("Failed to close writer, %v", err)
	}

	rec, err := sfom_parquet.FindRecordById[*Record, int64](path, 1)

	if err != nil {
		t.Fatalf("Failed to read overwritten file, %v", err)
	}

	if rec.Placetype != "locality" {
		t.Fatalf("Unexpected placetype: %s", rec.Placetype)
	}
}
