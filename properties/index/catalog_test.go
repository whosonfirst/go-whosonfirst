package index

import (
	"context"
	"sync"
	"testing"
)

func TestCatalogProperties(t *testing.T) {

	opts := &CatalogPropertiesOptions{
		Lookup: new(sync.Map),
	}

	err := CatalogProperties(context.Background(), opts, "../fixtures")

	if err != nil {
		t.Fatalf("Failed to catalog properties, %v", err)
	}

	_, ok := opts.Lookup.Load("wof:abbreviation")

	if !ok {
		t.Fatalf("Expected wof:abbreviation to be cataloged")
	}
}
