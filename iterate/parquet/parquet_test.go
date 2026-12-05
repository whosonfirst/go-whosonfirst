package parquet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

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
