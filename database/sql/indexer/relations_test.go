package indexer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	database_sql "github.com/sfomuseum/go-database/sql"
	wof_tables "github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	_ "modernc.org/sqlite"
)

type testReader struct {
	// records is keyed by relative path
	records map[string]string
	reads   []string
}

type nopSeekCloser struct {
	*strings.Reader
}

func (nopSeekCloser) Close() error {
	return nil
}

func (r *testReader) Read(ctx context.Context, path string) (io.ReadSeekCloser, error) {

	r.reads = append(r.reads, path)

	body, ok := r.records[path]

	if !ok {
		return nil, errors.New("not found")
	}

	return nopSeekCloser{strings.NewReader(body)}, nil
}

func (r *testReader) Exists(ctx context.Context, path string) (bool, error) {
	_, ok := r.records[path]
	return ok, nil
}

func (r *testReader) ReaderURI(ctx context.Context, path string) string {
	return path
}

func testFeature(id int, extra string) string {
	return fmt.Sprintf(`{"type":"Feature","properties":{"wof:id":%d,"src:geom":"test"%s},"geometry":{"type":"Point","coordinates":[0,0]}}`, id, extra)
}

func newRelationsDatabase(t *testing.T) (*sql.DB, []database_sql.Table) {

	db, err := sql.Open("sqlite", ":memory:")

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	// Each connection to ":memory:" is a separate database
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })

	geojson_t, err := wof_tables.NewGeoJSONTableWithDatabase(context.Background(), db)

	if err != nil {
		t.Fatalf("Failed to create geojson table, %v", err)
	}

	return db, []database_sql.Table{geojson_t}
}

func indexedIds(t *testing.T, db *sql.DB) []int {

	rows, err := db.Query("SELECT id FROM geojson ORDER BY id")

	if err != nil {
		t.Fatalf("Failed to query IDs, %v", err)
	}

	defer rows.Close()

	ids := make([]int, 0)

	for rows.Next() {

		var id int

		if err := rows.Scan(&id); err != nil {
			t.Fatalf("Failed to scan ID, %v", err)
		}

		ids = append(ids, id)
	}

	return ids
}

func TestIndexRelationsFunc(t *testing.T) {

	ctx := context.Background()
	db, tables := newRelationsDatabase(t)

	err := database_sql.IndexRecord(ctx, db, []byte(testFeature(3, "")), tables...)

	if err != nil {
		t.Fatalf("Failed to index record, %v", err)
	}

	r := &testReader{
		records: map[string]string{
			"1/1.geojson": testFeature(1, ""),
			"2/2.geojson": testFeature(2, ""),
			"4/4.geojson": testFeature(4, ""),
		},
	}

	cb := IndexRelationsFuncWithOptions(&IndexRelationsFuncOptions{Reader: r, Strict: true})

	body := []byte(testFeature(100, `,"wof:belongsto":[1,-1,0,3],"wof:involves":[2,1,-4],"wof:depicts":[4]`))

	for range 2 {

		if err := cb(ctx, db, tables, body); err != nil {
			t.Fatalf("Failed to index relations, %v", err)
		}
	}

	slices.Sort(r.reads)

	// Negative, zero and already-indexed IDs are never read and each of the others is read once
	if !slices.Equal(r.reads, []string{"1/1.geojson", "2/2.geojson", "4/4.geojson"}) {
		t.Fatalf("Unexpected reads, %v", r.reads)
	}

	if ids := indexedIds(t, db); !slices.Equal(ids, []int{1, 2, 3, 4}) {
		t.Fatalf("Unexpected IDs, %v", ids)
	}
}

func TestIndexURIsCancelled(t *testing.T) {

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	path := filepath.Join(t.TempDir(), "100.geojson")

	if err := os.WriteFile(path, []byte(testFeature(100, "")), 0644); err != nil {
		t.Fatal(err)
	}

	db, tables := newRelationsDatabase(t)

	idx, err := NewIndexer(&IndexerOptions{
		DB:     db,
		Tables: tables,
		LoadRecordFunc: func(context.Context, string, io.ReadSeeker, ...any) (any, error) {
			cancel()
			return nil, nil
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	err = idx.IndexURIs(ctx, "file://", path)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Expected a cancelled run to fail, %v", err)
	}
}

func TestIndexRelationsFuncMissingRecords(t *testing.T) {

	ctx := context.Background()
	body := []byte(testFeature(100, `,"wof:belongsto":[1]`))

	for _, strict := range []bool{true, false} {

		t.Run(fmt.Sprintf("strict=%t", strict), func(t *testing.T) {

			db, tables := newRelationsDatabase(t)
			r := &testReader{}

			cb := IndexRelationsFuncWithOptions(&IndexRelationsFuncOptions{Reader: r, Strict: strict})

			err := cb(ctx, db, tables, body)

			if strict != (err != nil) {
				t.Fatalf("Unexpected error, %v", err)
			}

			if ids := indexedIds(t, db); len(ids) != 0 {
				t.Fatalf("Unexpected IDs, %v", ids)
			}
		})
	}
}
