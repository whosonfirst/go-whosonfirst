package database

import (
	"testing"

	"github.com/paulmach/orb"
)

func TestRTreeAltFiles(t *testing.T) {

	ctx := t.Context()

	db, err := NewSpatialDatabase(ctx, "rtree://?index_alt_files=true")

	if err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	// Two polygons so that there is more than one rtree entry per geometry
	geom := `"geometry":{"type":"MultiPolygon","coordinates":[[[[0,0],[2,0],[2,2],[0,2],[0,0]]],[[[0,0],[3,0],[3,3],[0,3],[0,0]]]]}`

	records := []string{
		`{"type":"Feature","properties":{"wof:id":101,"wof:name":"main","wof:placetype":"locality","wof:parent_id":-1,"wof:country":"US","wof:repo":"test","src:geom":"test"},` + geom + `}`,
		`{"type":"Feature","properties":{"wof:id":101,"src:alt_label":"test","src:geom":"test","wof:repo":"test"},` + geom + `}`,
	}

	for _, body := range records {

		err := db.IndexFeature(ctx, []byte(body))

		if err != nil {
			t.Fatalf("Failed to index record, %v", err)
		}
	}

	for range 20 {

		rsp, err := db.PointInPolygon(ctx, &orb.Point{1, 1})

		if err != nil {
			t.Fatalf("Failed to query database, %v", err)
		}

		count := len(rsp.Results())

		if count != 1 {
			t.Fatalf("Expected one result, got %d", count)
		}
	}
}
