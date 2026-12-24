package findingaid

import (
	"context"
	"math"
	"testing"
)

func TestGetRepoID(t *testing.T) {

	ctx := context.Background()

	a, _, err := GetRepo(ctx, "test-repo-id-a")

	if err != nil {
		t.Fatal(err)
	}

	b, _, err := GetRepo(ctx, "test-repo-id-b")

	if err != nil {
		t.Fatal(err)
	}

	// Snowflake IDs, unlike Brooklyn Integers, don't fit in 32 bits
	if a.Id <= math.MaxInt32 || b.Id <= math.MaxInt32 || a.Id == b.Id {
		t.Fatalf("Unexpected IDs: %d, %d", a.Id, b.Id)
	}

	again, exists, err := GetRepo(ctx, "test-repo-id-a")

	if err != nil || !exists || again.Id != a.Id {
		t.Fatalf("Expected the same ID again, got %v, %t, %v", again, exists, err)
	}
}
