package sql

import (
	"context"
	"testing"

	"github.com/aaronland/go-pagination/countable"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

func TestConcordanceCounts(t *testing.T) {

	ctx := context.Background()

	s := newTestSpelunker(t,
		testSPRSchema,
		testSPRInsert,
		"CREATE TABLE concordances (id INTEGER, other_id TEXT, other_source TEXT, lastmodified INTEGER)",
		"INSERT INTO concordances VALUES (1, 'a', 'gn:id', 0)",
		"INSERT INTO concordances VALUES (1, 'b', 'gn:other', 0)",
	)

	f, err := s.GetConcordances(ctx)

	if err != nil {
		t.Fatal(err)
	}

	if len(f.Results) != 1 || f.Results[0].Key != "gn" || f.Results[0].Count != 2 {
		t.Fatalf("Unexpected facets %v", f.Results)
	}

	pg_opts, err := countable.NewCountableOptions()

	if err != nil {
		t.Fatal(err)
	}

	_, pg, err := s.HasConcordance(ctx, pg_opts, "gn", "", "", nil)

	if err != nil {
		t.Fatal(err)
	}

	if pg.Total() != 1 {
		t.Fatalf("Expected one record, got %d", pg.Total())
	}
}

func TestSearchPunctuationAndDeprecatedFilter(t *testing.T) {

	ctx := context.Background()

	s := newTestSpelunker(t,
		testSPRSchema,
		testSPRInsert,
		"CREATE VIRTUAL TABLE search USING fts5(id, names_all)",
		"INSERT INTO search VALUES (1, 'St. Louis')",
	)

	pg_opts, err := countable.NewCountableOptions()

	if err != nil {
		t.Fatal(err)
	}

	for _, q := range []string{"St. Louis", `"st`, "lou*", "O'Brien-Smith (x)"} {

		_, _, err := s.Search(ctx, pg_opts, &spelunker.SearchOptions{Query: q}, nil)

		if err != nil {
			t.Fatalf("Search for %s failed, %v", q, err)
		}
	}

	f, err := spelunker.NewIsDeprecatedFilterFromString(ctx, "-1")

	if err != nil {
		t.Fatal(err)
	}

	where, _, err := s.assignFilters(nil, nil, []spelunker.Filter{f})

	if err != nil {
		t.Fatalf("Failed to assign filters, %v", err)
	}

	if len(where) != 1 || where[0] != "spr.is_deprecated = -1" {
		t.Fatalf("Unexpected filter %v", where)
	}
}
