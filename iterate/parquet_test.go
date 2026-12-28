package iterate

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

func TestParquetIteratorPaths(t *testing.T) {

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.parquet")

	wr, err := parquet.NewWriter(ctx, path)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	// 0 is a valid WOF ID
	_, err = wr.Write([]*parquet.Record{
		{Id: 0, Properties: []byte(`{"wof:id":0}`), Geometry: []byte{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{Id: 1511838385, Properties: []byte(`{"wof:id":1511838385}`), Geometry: []byte{1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	})

	if err != nil {
		t.Fatalf("Failed to write records, %v", err)
	}

	err = wr.Close()

	if err != nil {
		t.Fatalf("Failed to close writer, %v", err)
	}

	it, err := NewParquetIterator(ctx, "parquet://")

	if err != nil {
		t.Fatalf("Failed to create iterator, %v", err)
	}

	paths := make([]string, 0)

	for rec, err := range it.Iterate(ctx, path) {

		if err != nil {
			t.Fatalf("Iterator yielded an error, %v", err)
		}

		paths = append(paths, rec.Path)
		rec.Body.Close()
	}

	expected := []string{"0/0.geojson", "151/183/838/5/1511838385.geojson"}

	if !slices.Equal(paths, expected) {
		t.Fatalf("Unexpected paths: %v", paths)
	}
}

func TestNewParquetIteratorInvalidLimits(t *testing.T) {

	ctx := context.Background()

	for _, q := range []string{"timeout=nope", "timeout=-1s", "max-bytes=x", "max-bytes=-1"} {

		if _, err := NewParquetIterator(ctx, "parquet://?"+q); err == nil {
			t.Fatalf("Expected error for %s", q)
		}
	}
}

func TestParquetIteratorRemoteLimits(t *testing.T) {

	ctx := context.Background()

	big := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("x", 100)))
	}))
	defer big.Close()

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer slow.Close()

	missing := httptest.NewServer(http.NotFoundHandler())
	defer missing.Close()

	tests := []struct {
		iter_uri string
		target   string
	}{
		{"parquet://?max-bytes=10", big.URL},
		{"parquet://?timeout=50ms", slow.URL},
		{"parquet://", missing.URL},
	}

	for _, tc := range tests {

		it, err := NewParquetIterator(ctx, tc.iter_uri)

		if err != nil {
			t.Fatalf("Failed to create iterator for %s, %v", tc.iter_uri, err)
		}

		var got error

		for _, err := range it.Iterate(ctx, tc.target) {

			if err != nil {
				got = err
				break
			}
		}

		if got == nil {
			t.Fatalf("Expected error for %s", tc.iter_uri)
		}
	}
}
