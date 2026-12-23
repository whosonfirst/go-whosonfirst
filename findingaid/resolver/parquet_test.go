package resolver

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/parquet-go/parquet-go"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer"
)

func TestParquetResolverNotFound(t *testing.T) {

	ctx := context.Background()

	path := filepath.Join(t.TempDir(), "findingaid.parquet")

	records := []producer.ParquetRecord{
		{Id: 1, Repo: "whosonfirst-data"},
	}

	err := parquet.WriteFile(path, records)

	if err != nil {
		t.Fatal(err)
	}

	r, err := NewParquetResolver(ctx, "parquet://"+path)

	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()

	_, err = r.GetRepo(ctx, 2)

	if err != ErrNotFound {
		t.Fatalf("Expected ErrNotFound but got %v", err)
	}
}

func TestParquetResolverMissingFile(t *testing.T) {

	path := filepath.Join(t.TempDir(), "missing.parquet")

	_, err := NewParquetResolver(context.Background(), "parquet://"+path)

	if err == nil {
		t.Fatal("Expected an error for a missing file")
	}
}
