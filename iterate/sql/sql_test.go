package sql

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestSQLIteratorStreamsAndStops(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "records.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE geojson (id INTEGER, body TEXT);
		WITH RECURSIVE ids(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM ids WHERE n < 100)
		INSERT INTO geojson SELECT n, '{}' FROM ids`)
	if err != nil {
		t.Fatal(err)
	}
	it, err := NewSQLIterator(ctx, "sql://sqlite?processes=2")
	if err != nil {
		t.Fatal(err)
	}
	defer it.Close()
	for rec, err := range it.Iterate(ctx, path) {
		if err != nil {
			t.Fatal(err)
		}
		rec.Body.Close()
		if it.Seen() > 3 {
			t.Fatalf("Read %d rows before delivering the first", it.Seen())
		}
		break
	}
	if it.Seen() == 0 || len(it.(*SQLIterator).throttle) != 2 {
		t.Fatal("Expected a record and both worker permits returned after early stop")
	}
	count := 0
	for rec, err := range it.Iterate(ctx, path) {
		if err != nil {
			t.Fatal(err)
		}
		rec.Body.Close()
		count++
	}
	if count != 100 {
		t.Fatalf("Got %d records after restarting, want 100", count)
	}
}
