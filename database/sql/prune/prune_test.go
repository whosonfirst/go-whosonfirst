package prune

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
)

func TestPruneTablesWithIterator(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rtree, err := tables.NewRTreeTableWithDatabase(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO rtree (id, min_x, max_x, min_y, max_y, wof_id)
		VALUES (101,0,1,0,1,303), (1,0,1,0,1,101), (2,0,1,0,1,101), (3,0,1,0,1,202)`)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for _, name := range []string{"101.geojson", "202.geojson"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := PruneTablesWithIterator(ctx, "directory://", dir, db, rtree); err != nil {
		t.Fatal(err)
	}
	var count, id int
	if err := db.QueryRow("SELECT count(*), min(wof_id) FROM rtree").Scan(&count, &id); err != nil {
		t.Fatal(err)
	}
	if count != 1 || id != 303 {
		t.Fatalf("Expected only 303 to remain, got %d rows starting with %d", count, id)
	}

	missing, err := tables.NewSPRTable(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := PruneTables(ctx, db, rtree, missing); err == nil {
		t.Fatal("Expected error deleting from missing table")
	}
	if db.Stats().InUse != 0 {
		t.Fatal("Failed transaction still holds connection")
	}
	if err := db.QueryRow("SELECT wof_id FROM rtree").Scan(&id); err != nil || id != 303 {
		t.Fatalf("Delete was not rolled back: %d, %v", id, err)
	}
}
