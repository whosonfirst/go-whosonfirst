package resolver

import (
	"context"
	"path/filepath"
	"testing"
)

func TestParquetResolverMissingFile(t *testing.T) {

	path := filepath.Join(t.TempDir(), "missing.parquet")

	_, err := NewParquetResolver(context.Background(), "parquet://"+path)

	if err == nil {
		t.Fatal("Expected an error for a missing file")
	}
}
