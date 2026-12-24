package bucket

import (
	"context"
	"fmt"
	"io"
	_ "log/slog"
	"path/filepath"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

func TestBucketIteratorParameters(t *testing.T) {

	abs_path, err := filepath.Abs("fixtures/data")

	if err != nil {
		t.Fatalf("Failed to derive absolute path for fixtures, %v", err)
	}

	// bucket-file rejects parameters it does not know about
	iter_uri := fmt.Sprintf("bucket-file://%s?include=properties.wof:id=.*&include_mode=ALL&_exclude=.*&_with_stats=false", abs_path)

	it, err := iterate.NewIterator(t.Context(), iter_uri)

	if err != nil {
		t.Fatalf("Failed to create bucket iterator, %v", err)
	}

	defer it.Close()

	for rec, err := range it.Iterate(t.Context(), ".") {

		if err != nil {
			t.Fatalf("Failed to walk filesystem, %v", err)
		}

		t.Fatalf("Expected _exclude to skip %s", rec.Path)
	}

	if it.Seen() != 37 {
		t.Fatalf("Expected 37 records to be read, but saw %d", it.Seen())
	}
}

func TestBucketIterator(t *testing.T) {

	ctx := context.Background()

	abs_path, err := filepath.Abs("fixtures/data")

	if err != nil {
		t.Fatalf("Failed to derive absolute path for fixtures, %v", err)
	}

	iter_uri := fmt.Sprintf("bucket-file://%s", abs_path)

	it, err := iterate.NewIterator(ctx, iter_uri)

	if err != nil {
		t.Fatalf("Failed to create bucket iterator, %v", err)
	}

	count := 0

	for rec, err := range it.Iterate(ctx, ".") {

		if err != nil {
			t.Fatalf("Failed to walk filesystem, %v", err)
			break
		}

		defer rec.Body.Close()

		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatalf("Failed to read body for %s, %v", rec.Path, err)
		}

		_, err = rec.Body.Seek(0, 0)

		if err != nil {
			t.Fatalf("Failed to rewind body for %s, %v", rec.Path, err)
		}

		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatalf("Failed second read body for %s, %v", rec.Path, err)
		}

		count += 1
	}

	expected := 37

	if count != expected {
		t.Fatalf("Expected %d records, but counted %d", expected, count)
	}

	err = it.Close()

	if err != nil {
		t.Fatalf("Failed to close iterator, %v", err)
	}
}
