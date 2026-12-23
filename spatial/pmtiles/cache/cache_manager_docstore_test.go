package cache

import (
	"context"
	"testing"
	"time"

	"gocloud.dev/docstore/memdocstore"
)

func TestDocstoreCacheManagerKeepsUnexpiredRecords(t *testing.T) {

	ctx := context.Background()

	col, err := memdocstore.OpenCollection("Id", nil)

	if err != nil {
		t.Fatal(err)
	}

	opts := &DocstoreCacheManagerOptions{
		FeatureCollection: col,
		CacheTTL:          3,
	}

	m := NewDocstoreCacheManagerWithOptions(ctx, opts)
	defer m.Close()

	// This record will be about one second old at the first tick
	fc := &FeatureCache{
		Id:      "1",
		Created: time.Now().Unix() + 2,
		Body:    "{}",
	}

	err = col.Put(ctx, fc)

	if err != nil {
		t.Fatal(err)
	}

	time.Sleep(3500 * time.Millisecond)

	_, err = m.GetFeatureCache(ctx, "1")

	if err != nil {
		t.Fatalf("Unexpired record was pruned, %v", err)
	}
}
