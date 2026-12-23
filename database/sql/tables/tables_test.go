package tables

import (
	"database/sql"
	"testing"

	database_sql "github.com/sfomuseum/go-database/sql"
	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

func TestPostgresSPRUpsert(t *testing.T) {
	// SQLite also supports this PostgreSQL ON CONFLICT statement and $N bindings.
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table, err := NewSPRTableWithDatabase(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, timestamp := range []int64{100, 200} {
		s := &spr.WOFStandardPlacesResult{WOFId: 123, WOFLastModified: timestamp}
		if err := table.(*SPRTable).insertSPR(tx, database_sql.POSTGRES_DRIVER, s, false, ""); err != nil {
			t.Fatal(err)
		}
	}
	var got int64
	if err := tx.QueryRow("SELECT lastmodified FROM spr WHERE id = '123'").Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 200 {
		t.Fatalf("lastmodified = %d, want 200", got)
	}
}

func TestRTreeReplaceVariant(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table, err := NewRTreeTableWithDatabaseAndOptions(ctx, db, &RTreeTableOptions{IndexAltFiles: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{
		`{"properties":{"wof:id":123},"geometry":{"type":"Polygon","coordinates":[[[1,1],[2,1],[2,2],[1,1]]]}}`,
		`{"properties":{"wof:id":123,"src:alt_label":"test"},"geometry":{"type":"MultiPolygon","coordinates":[[[[1,1],[2,1],[2,2],[1,1]]],[[[3,3],[4,3],[4,4],[3,3]]]]}}`,
		`{"properties":{"wof:id":123,"src:alt_label":"test"},"geometry":{"type":"Polygon","coordinates":[[[5,5],[6,5],[6,6],[5,5]]]}}`,
		`{"properties":{"wof:id":123},"geometry":{"type":"Point","coordinates":[1,1]}}`,
	} {
		if err := database_sql.IndexRecord(ctx, db, []byte(f), table); err != nil {
			t.Fatal(err)
		}
	}
	var count, min int
	if err := db.QueryRow("SELECT count(*), min(min_x) FROM rtree").Scan(&count, &min); err != nil {
		t.Fatal(err)
	}
	if count != 1 || min != 5 {
		t.Fatalf("Expected only replacement alternate polygon, got %d rows starting at %d", count, min)
	}
}

func TestNamesScriptAndRegion(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table, err := NewNamesTableWithDatabase(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	f := `{"properties":{"wof:id":123,"wof:placetype":"locality","wof:country":"US","name:eng_Latn_US_x_preferred":["Example"]},"geometry":{"type":"Point","coordinates":[0,0]}}`
	if err := database_sql.IndexRecord(ctx, db, []byte(f), table); err != nil {
		t.Fatal(err)
	}
	var script, region string
	if err := db.QueryRow("SELECT script, region FROM names WHERE id = 123").Scan(&script, &region); err != nil {
		t.Fatal(err)
	}
	if script != "Latn" || region != "US" {
		t.Fatalf("script=%q region=%q, want script=\"Latn\" region=\"US\"", script, region)
	}
}

func TestSupersedesMultipleRelations(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	table, err := NewSupersedesTableWithDatabase(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	f1 := `{"properties":{"wof:id":100,"wof:superseded_by":[200,201],"wof:supersedes":[50,51]},"geometry":{"type":"Point","coordinates":[0,0]}}`
	if err := database_sql.IndexRecord(ctx, db, []byte(f1), table); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow("SELECT count(*) FROM supersedes WHERE id = 100").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("got %d supersedes rows, want 4", count)
	}
	f2 := `{"properties":{"wof:id":100,"wof:superseded_by":[200]},"geometry":{"type":"Point","coordinates":[0,0]}}`
	if err := database_sql.IndexRecord(ctx, db, []byte(f2), table); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count(*) FROM supersedes WHERE id = 100").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("after reindex got %d supersedes rows, want 1", count)
	}
}

func TestLoadSchema(t *testing.T) {

	t.Skip()

	engines := []string{
		// "sqlite",
	}

	table_names := []string{
		ANCESTORS_TABLE_NAME,
		CONCORDANCES_TABLE_NAME,
		GEOJSON_TABLE_NAME,
		GEOMETRIES_TABLE_NAME,
		NAMES_TABLE_NAME,
		PROPERTIES_TABLE_NAME,
		RTREE_TABLE_NAME,
		SEARCH_TABLE_NAME,
		SPR_TABLE_NAME,
		SUPERSEDES_TABLE_NAME,
	}

	for _, e := range engines {

		var db *sql.DB

		for _, n := range table_names {

			_, err := LoadSchema(db, n)

			if err != nil {
				t.Fatalf("Failed to load %s table for %s database engine, %v", n, e, err)
			}
		}
	}
}
