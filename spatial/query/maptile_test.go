package query

import (
	"slices"
	"testing"
)

func TestMapTileSpatialQuery(t *testing.T) {

	tests := []struct {
		tile Tile
		ok   bool
	}{
		{Tile{Zoom: 0, X: 0, Y: 0}, true},
		{Tile{Zoom: 1, X: 0, Y: 1}, true},
		{Tile{Zoom: 1, X: 2, Y: 0}, false},
		{Tile{Zoom: 1, X: 0, Y: 2}, false},
		{Tile{Zoom: 32}, false},
	}

	for _, tt := range tests {

		q := &MapTileSpatialQuery{Tile: &tt.tile}

		if _, err := q.MapTile(); (err == nil) != tt.ok {
			t.Errorf("Unexpected result for %+v, %v", tt.tile, err)
		}
	}

	q := &MapTileSpatialQuery{IsSuperseding: []int64{1}}

	if !slices.Equal(q.SpatialQuery().IsSuperseding, q.IsSuperseding) {
		t.Error("Expected IsSuperseding to be copied")
	}
}
