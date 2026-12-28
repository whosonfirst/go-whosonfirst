package http

import (
	"testing"
)

func TestApplyPrefix(t *testing.T) {

	uris := DefaultURIs()

	err := uris.ApplyPrefix("/prefix")

	if err != nil {
		t.Fatalf("Failed to apply prefix, %v", err)
	}

	if uris.GeoJSON != "/prefix/id/{id}/geojson" {
		t.Fatalf("Unexpected GeoJSON URI, %s", uris.GeoJSON)
	}
}
