package resolver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func TestParquetResolverURIParameter(t *testing.T) {

	ctx := context.Background()

	dir := t.TempDir()
	path := filepath.Join(dir, "findingaid.parquet")

	err := parquet.WriteFile(path, []producer.ParquetRecord{{Id: 1, Repo: "whosonfirst-data"}})

	if err != nil {
		t.Fatal(err)
	}

	s := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer s.Close()

	for _, uri := range []string{path, s.URL + "/findingaid.parquet"} {

		r, err := NewResolver(ctx, "parquet://?uri="+url.QueryEscape(uri))

		if err != nil {
			t.Fatalf("Failed to create resolver for %s, %v", uri, err)
		}

		defer r.Close()

		repo, err := r.GetRepo(ctx, 1)

		if err != nil || repo != "whosonfirst-data" {
			t.Fatalf("Unexpected result for %s: '%s', %v", uri, repo, err)
		}
	}

	_, err = NewResolver(ctx, "parquet://?uri="+url.QueryEscape(s.URL+"/missing.parquet"))

	if err == nil {
		t.Fatal("Expected an error for a missing remote file")
	}
}

func TestParquetResolverMissingFile(t *testing.T) {

	path := filepath.Join(t.TempDir(), "missing.parquet")

	_, err := NewParquetResolver(context.Background(), "parquet://"+path)

	if err == nil {
		t.Fatal("Expected an error for a missing file")
	}
}
