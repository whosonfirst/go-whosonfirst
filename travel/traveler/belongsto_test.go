package traveler

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestBelongsToTraveler(t *testing.T) {

	ctx := context.Background()

	count := int32(0)
	expected := int32(3)

	cb := func(ctx context.Context, body []byte, id int64) error {
		atomic.AddInt32(&count, 1)
		return nil
	}

	california := int64(85688637)

	belongs := []int64{california}

	tr := BelongsToTraveler{
		Callback:    cb,
		IteratorURI: "repo://",
		BelongsTo:   belongs,
	}

	err := tr.Travel(ctx, "../fixtures")

	if err != nil {
		t.Fatalf("Failed to determine belongs to, %v", err)
	}

	if count != expected {
		t.Fatalf("Unexpected count, %d", count)
	}
}

func TestBelongsToTravelerPathCallbackAndOnce(t *testing.T) {

	ctx := context.Background()

	var seen_paths int32

	tr := BelongsToTraveler{
		PathCallback: func(ctx context.Context, path string, body []byte, id int64) error {
			if path == "" {
				t.Errorf("Expected non-empty path")
			}
			atomic.AddInt32(&seen_paths, 1)
			return nil
		},
		IteratorURI: "repo://",
		// Both California and North America appear in the same fixtures
		BelongsTo: []int64{85688637, 102191575},
		Once:      true,
	}

	err := tr.Travel(ctx, "../fixtures")

	if err != nil {
		t.Fatalf("Failed to determine belongs to, %v", err)
	}

	if seen_paths != 4 {
		t.Fatalf("Expected 4 unique records with Once=true, got %d", seen_paths)
	}
}
