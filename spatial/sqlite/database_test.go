package sqlite

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"strconv"
	"testing"

	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/wkt"
	"github.com/paulmach/orb/geojson"
	sql_spr "github.com/whosonfirst/go-whosonfirst/v5/database/sql/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
	sqlite_spr "github.com/whosonfirst/go-whosonfirst/v5/spr/sqlite"
)

// 1360521545

func TestIntersectsQuery(t *testing.T) {

	ctx := context.Background()

	database_uri := "sqlite://sqlite?dsn=fixtures/sfomuseum-architecture.db"

	db, err := database.NewSpatialDatabase(ctx, database_uri)

	if err != nil {
		t.Fatalf("Failed to create new spatial database, %v", err)
	}

	defer db.Close(ctx)

	t2 := int64(1360521545)

	r, err := db.Read(ctx, strconv.FormatInt(t2, 10))

	if err != nil {
		t.Fatalf("Failed to read data for %d, %v", t2, err)
	}

	defer r.Close()

	body, err := io.ReadAll(r)

	if err != nil {
		t.Fatalf("Failed to read record for %d, %v", t2, err)
	}

	f, err := geojson.UnmarshalFeature(body)

	if err != nil {
		t.Fatalf("Failed to unmarshal feature for %d, %v", t2, 344)
	}

	geom := f.Geometry

	rsp, err := db.Intersects(ctx, geom)

	if err != nil {
		t.Fatalf("Failed to perform intersects query, %v", err)
	}

	// Compare against exact intersections without the R-tree candidate filter.
	rows, err := db.(*SQLiteSpatialDatabase).db.QueryContext(ctx, "SELECT wof_id, geometry FROM rtree")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	want := make(map[string]int)
	for rows.Next() {
		var id, text string
		if err := rows.Scan(&id, &text); err != nil {
			t.Fatal(err)
		}
		poly, err := wkt.UnmarshalPolygon(text)
		if err != nil {
			t.Fatal(err)
		}
		// The fixture contains invalid rings, which the spatial index skips.
		if ok, err := geo.Intersects(poly, geom); err == nil && ok {
			// One result per feature, however many of its polygons match
			want[id] = 1
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	got := make(map[string]int)
	for _, result := range rsp.Results() {
		got[result.Id()]++
	}
	if len(want) == 0 || !maps.Equal(got, want) {
		t.Fatalf("Intersections differ from full scan: got %d distinct IDs, want %d", len(got), len(want))
	}
}

func TestRTreeOverlap(t *testing.T) {
	ctx := t.Context()
	store, err := NewSQLiteSpatialDatabase(ctx, "sqlite://sqlite?dsn=:memory:")
	if err != nil {
		t.Fatal(err)
	}
	db := store.(*SQLiteSpatialDatabase)
	defer db.Close(ctx)
	_, err = db.db.Exec(`INSERT INTO rtree (min_x, max_x, min_y, max_y, wof_id, is_alt, alt_label, geometry)
		VALUES (1,3,6,8,101,0,'','')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		rect orb.Bound
		want int
	}{
		{"enclosed", orb.Bound{Min: orb.Point{0, 5}, Max: orb.Point{4, 9}}, 1},
		{"surrounding", orb.Bound{Min: orb.Point{1.5, 7}, Max: orb.Point{2, 7.5}}, 1},
		{"partial", orb.Bound{Min: orb.Point{2, 7}, Max: orb.Point{4, 9}}, 1},
		{"corner", orb.Bound{Min: orb.Point{3, 8}, Max: orb.Point{4, 9}}, 1},
		{"disjoint x", orb.Bound{Min: orb.Point{4, 6}, Max: orb.Point{5, 8}}, 0},
		{"disjoint y", orb.Bound{Min: orb.Point{1, 3}, Max: orb.Point{3, 5}}, 0},
	} {
		rows, err := db.getIntersectsByRect(ctx, &tc.rect)
		if err != nil || len(rows) != tc.want {
			t.Errorf("%s: got %d candidates, want %d, error: %v", tc.name, len(rows), tc.want, err)
		}
	}
}

func TestReindexGeometryAndCache(t *testing.T) {
	ctx := t.Context()
	store, err := NewSQLiteSpatialDatabase(ctx, "sqlite://sqlite?dsn=:memory:")
	if err != nil {
		t.Fatal(err)
	}
	db := store.(*SQLiteSpatialDatabase)
	defer db.Close(ctx)
	db.db.SetMaxOpenConns(1)
	body, err := os.ReadFile("fixtures/101737491.geojson")
	if err != nil {
		t.Fatal(err)
	}
	index := func(id int64, name string, bounds orb.Bound) {
		t.Helper()
		f, err := geojson.UnmarshalFeature(body)
		if err != nil {
			t.Fatal(err)
		}
		f.ID = id
		f.Properties["wof:id"] = id
		f.Properties["wof:name"] = name
		f.Geometry = bounds.ToPolygon()
		data, err := f.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		if err := db.IndexFeature(ctx, data); err != nil {
			t.Fatal(err)
		}
	}
	first := orb.Bound{Min: orb.Point{1, 1}, Max: orb.Point{3, 4}}
	second := orb.Bound{Min: orb.Point{5, 6}, Max: orb.Point{8, 9}}
	const id = 101737491
	index(id, "before", first)
	if _, err := db.retrieveSPR(ctx, "101737491"); err != nil {
		t.Fatal(err)
	}
	index(id, "after", second)
	index(id, "after", second)
	old := first.Center()
	results, err := db.PointInPolygon(ctx, &old)
	if err != nil || len(results.Results()) != 0 {
		t.Fatalf("Old polygon still matches: %v, %v", results, err)
	}
	point := second.Center()
	results, err = db.PointInPolygon(ctx, &point)
	if err != nil || len(results.Results()) != 1 {
		t.Fatalf("Expected one replacement: %v, %v", results, err)
	}
	if r := results.Results()[0]; r.Name() != "after" || r.MaxLatitude() != 9 || r.MinLongitude() != 5 {
		t.Fatalf("Stale or incorrect SPR: %s, max latitude %v", r.Name(), r.MaxLatitude())
	}
	r, err := sql_spr.RetrieveSPR(ctx, db.db, db.spr_table, id, "")
	if err != nil {
		t.Fatal(err)
	}
	if r.MinLongitude() != 5 || r.MaxLatitude() != 9 {
		t.Fatalf("SQL bounds: min longitude %v, max latitude %v", r.MinLongitude(), r.MaxLatitude())
	}
	index(id+1, "overlap", second)
	for _, err := range db.PointInPolygonWithIterator(ctx, &point) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}
	if err := db.RemoveFeature(ctx, "101737491"); err != nil {
		t.Fatal(err)
	}
	if _, ok := db.gocache.Get("101737491"); ok {
		t.Fatal("Removed record still cached")
	}

	altKey := "101737491-alt-test"
	db.gocache.Set(altKey, &sqlite_spr.SQLiteStandardPlacesResult{}, -1)
	altBody := `{"properties":{"wof:id":101737491,"wof:name":"alt","src:alt_label":"test","src:geom":"test"},"geometry":{"type":"Polygon","coordinates":[[[5,6],[8,6],[8,9],[5,9],[5,6]]]}}`
	if err := db.IndexFeature(ctx, []byte(altBody)); err != nil {
		t.Fatal(err)
	}
	if _, ok := db.gocache.Get(altKey); ok {
		t.Fatalf("Reindexed alt record %q still cached", altKey)
	}
}

func TestPointInPolygonQuery(t *testing.T) {

	ctx := context.Background()

	database_uri := "sqlite://sqlite?dsn=fixtures/sfomuseum-architecture.db"

	expected := int64(1947304591) // This test may fail if sfomuseum-data/sfomuseum-data-architecture is updated and there is a "newer" T2

	lat := 37.616951
	lon := -122.383747

	db, err := database.NewSpatialDatabase(ctx, database_uri)

	if err != nil {
		t.Fatalf("Failed to create new spatial database, %v", err)
	}

	defer db.Close(ctx)

	c, err := geo.NewCoordinate(lon, lat)

	if err != nil {
		t.Fatalf("Failed to create new coordinate, %v", err)
	}

	i, err := filter.NewSPRInputs()

	if err != nil {
		t.Fatalf("Failed to create SPR inputs, %v", err)
	}

	i.IsCurrent = []int64{1}
	i.Placetypes = []string{"wing"}

	f, err := filter.NewSPRFilterFromInputs(i)

	if err != nil {
		t.Fatalf("Failed to create SPR filter from inputs, %v", err)
	}

	for range 50 {
		spr, err := db.PointInPolygon(ctx, c, f)

		if err != nil {
			t.Fatalf("Failed to perform point in polygon query, %v", err)
		}

		results := spr.Results()
		count := len(results)

		if count != 1 {
			t.Fatalf("Expected 1 result but got %d", count)
		}

		first := results[0]

		if first.Id() != strconv.FormatInt(expected, 10) {

			t.Fatalf("Expected %d but got %s", expected, first.Id())
		}

	}
}

func TestRemoveFeature(t *testing.T) {

	ctx := context.Background()

	database_uri := "sqlite://sqlite?dsn=:memory:"

	db, err := database.NewSpatialDatabase(ctx, database_uri)

	if err != nil {
		t.Fatalf("Failed to create new spatial database, %v", err)
	}

	defer db.Close(ctx)

	id := 101737491
	lat := 46.852675
	lon := -71.330873

	test_data := fmt.Sprintf("fixtures/%d.geojson", id)

	fh, err := os.Open(test_data)

	if err != nil {
		t.Fatalf("Failed to open %s, %v", test_data, err)
	}

	defer fh.Close()

	body, err := io.ReadAll(fh)

	if err != nil {
		t.Fatalf("Failed to read %s, %v", test_data, err)
	}

	err = db.IndexFeature(ctx, body)

	if err != nil {
		t.Fatalf("Failed to index %s, %v", test_data, err)
	}

	c, err := geo.NewCoordinate(lon, lat)

	if err != nil {
		t.Fatalf("Failed to create new coordinate, %v", err)
	}

	spr, err := db.PointInPolygon(ctx, c)

	if err != nil {
		t.Fatalf("Failed to perform point in polygon query, %v", err)
	}

	results := spr.Results()
	count := len(results)

	if count != 1 {
		t.Fatalf("Expected 1 result but got %d", count)
	}

	err = db.RemoveFeature(ctx, "101737491")

	if err != nil {
		t.Fatalf("Failed to remove %s, %v", test_data, err)
	}

	spr, err = db.PointInPolygon(ctx, c)

	if err != nil {
		t.Fatalf("Failed to perform point in polygon query, %v", err)
	}

	results = spr.Results()
	count = len(results)

	if count != 0 {
		t.Fatalf("Expected 0 results but got %d", count)
	}
}
