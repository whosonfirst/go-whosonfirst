package iterate

import (
	"context"
	"testing"
)

func TestIteratorsStopWhenCancelled(t *testing.T) {

	tests := map[string]string{
		"filelist://":          "fixtures/data.txt",
		"featurecollection://": "fixtures/collection.geojson",
	}

	for iterator_uri, source := range tests {

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var it Iterator
		var err error

		if iterator_uri == "filelist://" {
			it, err = NewFileListIterator(ctx, iterator_uri)
		} else {
			it, err = NewFeatureCollectionIterator(ctx, iterator_uri)
		}

		if err != nil {
			t.Fatalf("Failed to create iterator for %s, %v", iterator_uri, err)
		}

		count := 0

		for rec, err := range it.Iterate(ctx, source) {

			if err != nil {
				t.Fatalf("Failed to iterate %s, %v", source, err)
			}

			rec.Body.Close()
			count += 1

			cancel()
		}

		if count != 1 {
			t.Fatalf("Expected iteration of %s to stop after one record, got %d", source, count)
		}
	}
}
