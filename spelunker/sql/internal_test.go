package sql

import (
	"context"
	db_sql "database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/aaronland/go-pagination/countable"
	_ "modernc.org/sqlite"
)

func newTestSpelunker(t *testing.T, statements ...string) *SQLSpelunker {

	db, err := db_sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	t.Cleanup(func() { db.Close() })

	for _, q := range statements {

		_, err := db.Exec(q)

		if err != nil {
			t.Fatalf("Failed to execute '%s', %v", q, err)
		}
	}

	return &SQLSpelunker{engine: "sqlite", db: db}
}

const testSPRSchema = `CREATE TABLE spr (
	id TEXT, parent_id INTEGER, name TEXT, placetype TEXT,
	inception TEXT, cessation TEXT, country TEXT, repo TEXT,
	latitude REAL, longitude REAL,
	min_latitude REAL, min_longitude REAL, max_latitude REAL, max_longitude REAL,
	is_current INTEGER, is_deprecated INTEGER, is_ceased INTEGER, is_superseded INTEGER, is_superseding INTEGER,
	superseded_by TEXT, supersedes TEXT, belongsto TEXT,
	is_alt TINYINT, alt_label TEXT, lastmodified INTEGER
)`

const testSPRInsert = `INSERT INTO spr VALUES ('1', -1, 'test', 'locality', '', '', 'CA', 'test', 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, '', '', '', 0, '', 0)`

// Results must never be silently lost, however the query goroutines are scheduled.
func TestQueryResultsAreNotLost(t *testing.T) {

	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(0))

	ctx := context.Background()

	s := newTestSpelunker(t,
		testSPRSchema,
		testSPRInsert,
		"CREATE TABLE search (id INTEGER, names_all TEXT)",
		"INSERT INTO search VALUES (1, 'test')",
		"CREATE TABLE ancestors (id INTEGER, ancestor_id INTEGER)",
		"INSERT INTO ancestors VALUES (1, 2)",
	)

	pg_opts, err := countable.NewCountableOptions()

	if err != nil {
		t.Fatalf("Failed to create pagination options, %v", err)
	}

	for i := range 3000 {

		runtime.GOMAXPROCS(1 + i%4)

		label := fmt.Sprintf("iteration %d", i)

		rsp, pg, err := s.querySPR(ctx, nil, "placetype = ?", "locality")

		if err != nil || rsp == nil || pg == nil || len(rsp.Results()) != 1 {
			t.Fatalf("querySPR %s: %v %v %v", label, rsp, pg, err)
		}

		rsp, pg, err = s.querySearch(ctx, pg_opts, "names_all = ?", "test")

		if err != nil || rsp == nil || pg == nil || len(rsp.Results()) != 1 {
			t.Fatalf("querySearch %s: %v %v %v", label, rsp, pg, err)
		}

		rsp, pg, err = s.GetDescendants(ctx, pg_opts, 2, nil)

		if err != nil || rsp == nil || pg == nil || len(rsp.Results()) != 1 {
			t.Fatalf("GetDescendants %s: %v %v %v", label, rsp, pg, err)
		}
	}
}

// Without any matching IDs the spr table must not be queried (with "IN ()").
func TestEmptyIDList(t *testing.T) {

	ctx := context.Background()

	// There is deliberately no spr table
	s := newTestSpelunker(t,
		"CREATE TABLE search (id INTEGER, names_all TEXT)",
		"CREATE TABLE concordances (id INTEGER, other_id TEXT, other_source TEXT)",
		"INSERT INTO concordances VALUES (1, 'x', 'wd:id')",
	)

	pg_opts, err := countable.NewCountableOptions()

	if err != nil {
		t.Fatalf("Failed to create pagination options, %v", err)
	}

	rsp, pg, err := s.querySearch(ctx, pg_opts, "names_all = ?", "nothing")

	if err != nil {
		t.Fatalf("Failed to search, %v", err)
	}

	if len(rsp.Results()) != 0 || pg.Total() != 0 {
		t.Fatalf("Unexpected search results %d, %d", len(rsp.Results()), pg.Total())
	}

	// A page past the last result
	pg_opts.Pointer(int64(5))

	rsp, pg, err = s.HasConcordance(ctx, pg_opts, "wd", "id", "x", nil)

	if err != nil {
		t.Fatalf("Failed to query concordance, %v", err)
	}

	if len(rsp.Results()) != 0 || pg.Total() != 1 {
		t.Fatalf("Unexpected concordance results %d, %d", len(rsp.Results()), pg.Total())
	}
}
