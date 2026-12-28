package parquet

import (
	"path/filepath"
	"testing"

	parquet_go "github.com/parquet-go/parquet-go"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

func TestFindRecord(t *testing.T) {

	path := filepath.Join(t.TempDir(), "test.parquet")

	// The alternate geometry comes first so that matching on ID alone is not enough
	records := []Record{
		{Id: 1, URI: "1-alt-quattroshapes.geojson"},
		{Id: 1, URI: "1.geojson"},
	}

	err := parquet_go.WriteFile(path, records)

	if err != nil {
		t.Fatalf("Failed to write %s, %v", path, err)
	}

	alt, err := uri.NewAlternateURIArgsFromAltLabel("quattroshapes")

	if err != nil {
		t.Fatal(err)
	}

	tests := map[string][]*uri.URIArgs{
		"1.geojson":                   nil,
		"1-alt-quattroshapes.geojson": {alt},
	}

	for expected, args := range tests {

		rec, err := FindRecord(path, 1, args...)

		if err != nil {
			t.Fatalf("Failed to find %s, %v", expected, err)
		}

		if rec.URI != expected {
			t.Fatalf("Expected %s, got %s", expected, rec.URI)
		}
	}
}
