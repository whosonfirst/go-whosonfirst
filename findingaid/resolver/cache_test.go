package resolver

import (
	"context"
	"testing"
	"time"
)

// countingResolver knows about positive IDs and counts how often it is asked.
type countingResolver struct {
	Resolver
	calls map[int64]int
}

func (r *countingResolver) GetRepo(ctx context.Context, id int64) (string, error) {

	r.calls[id]++

	if id < 0 {
		return "", ErrNotFound
	}

	return "repo", nil
}

func TestCacheResolver(t *testing.T) {

	ctx := context.Background()

	c, err := NewResolver(ctx, "cache://?size=2&ttl=1h&resolver=null-cache-test://")

	if err == nil {
		t.Fatal("Expected an error for an unknown resolver")
	}

	counter := &countingResolver{calls: make(map[int64]int)}

	MustRegisterResolver(ctx, "counting", func(ctx context.Context, uri string) (Resolver, error) {
		return counter, nil
	})

	c, err = NewResolver(ctx, "cache://?size=2&ttl=1h&resolver=counting://")

	if err != nil {
		t.Fatal(err)
	}

	// 1 is cached, 2 is evicted by 3 because 1 was used more recently, -1 is never cached
	for _, id := range []int64{1, 2, 1, 3, 1, 2, -1, -1} {
		c.GetRepo(ctx, id)
	}

	for id, expected := range map[int64]int{1: 1, 2: 2, 3: 1, -1: 2} {

		if counter.calls[id] != expected {
			t.Errorf("Expected %d calls for %d, got %d", expected, id, counter.calls[id])
		}
	}

	c.(*CacheResolver).ttl = time.Nanosecond

	c.GetRepo(ctx, 4)
	time.Sleep(time.Millisecond)
	c.GetRepo(ctx, 4)

	if counter.calls[4] != 2 {
		t.Errorf("Expected an expired entry to be looked up again")
	}
}
