package sqlite

import (
	"testing"

	"github.com/paulmach/orb"
)

func TestAltFilesAndDuplicates(t *testing.T) {

	ctx := t.Context()

	db, err := NewSQLiteSpatialDatabase(ctx, "sqlite://sqlite?dsn={tmp}&index_alt_files=true")

	if err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	defer db.Disconnect(ctx)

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

	rsp, err := db.PointInPolygon(ctx, &orb.Point{1, 1})

	if err != nil {
		t.Fatalf("Failed to query database, %v", err)
	}

	// One result for the record and one for its alt geometry
	count := len(rsp.Results())

	if count != 2 {
		t.Fatalf("Expected two results, got %d", count)
	}
}
