package sql

import (
	"context"
	db_sql "database/sql"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

// Set WOF_TEST_MYSQL_DSN (for example "root@unix(/tmp/mysql.sock)/") to run. The test creates, and drops, its own database.
func TestMySQLSearch(t *testing.T) {

	dsn := os.Getenv("WOF_TEST_MYSQL_DSN")

	if dsn == "" {
		t.Skip("WOF_TEST_MYSQL_DSN is not set")
	}

	cfg, err := mysql.ParseDSN(dsn)

	if err != nil {
		t.Fatalf("Failed to parse DSN, %v", err)
	}

	cfg.MultiStatements = true
	cfg.DBName = ""

	admin, err := db_sql.Open("mysql", cfg.FormatDSN())

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	t.Cleanup(func() { admin.Close() })

	cfg.DBName = fmt.Sprintf("wof_test_%d", time.Now().UnixNano())

	if _, err := admin.Exec("CREATE DATABASE " + cfg.DBName); err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	t.Cleanup(func() { admin.Exec("DROP DATABASE " + cfg.DBName) })

	db, err := db_sql.Open("mysql", cfg.FormatDSN())

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	t.Cleanup(func() { db.Close() })

	ctx := context.Background()

	constructors := []func(context.Context, *db_sql.DB) (database_sql.Table, error){
		tables.NewSPRTableWithDatabase,
		tables.NewSearchTableWithDatabase,
	}

	names := []string{"San Francisco", "Isle of Man", "St. John's", "Montréal", "Stratford-upon-Avon", "San Jose"}

	for _, constructor := range constructors {

		table, err := constructor(ctx, db)

		if err != nil {
			t.Fatalf("Failed to create table, %v", err)
		}

		tx, err := db.Begin()

		if err != nil {
			t.Fatalf("Failed to begin transaction, %v", err)
		}

		for i, name := range names {

			country := "US"

			if i%2 == 0 {
				country = "CA"
			}

			body := fmt.Sprintf(`{"type":"Feature","properties":{"wof:id":%d,"wof:name":"%s","wof:placetype":"locality","wof:parent_id":-1,"wof:country":"%s","wof:repo":"test","geom:latitude":1,"geom:longitude":2},"bbox":[2,1,2,1],"geometry":{"type":"Point","coordinates":[2,1]}}`, i+1, name, country)

			if err := table.IndexRecord(ctx, db, tx, []byte(body)); err != nil {
				t.Fatalf("Failed to index %s, %v", table.Name(), err)
			}
		}

		if err := tx.Commit(); err != nil {
			t.Fatalf("Failed to commit, %v", err)
		}
	}

	s := &SQLSpelunker{engine: "mysql", db: db}

	tests := map[string][]string{
		"francisco":           {"1"},
		"san francisco":       {"1"},
		"san":                 {"1", "6"},
		"fran*":               {"1"},
		"isle of man":         {"2"},
		"st. john's":          {"3"},
		"montréal":            {"4"},
		"Stratford-upon-Avon": {"5"},
		"stratford-up*":       {"5"},
		`"san" +jose -x (`:    {"6"},
		`"san" jose`:          {"6"},
		"the san francisco":   {"1"},
		"nowhere":             {},
		"":                    {},
	}

	for query, expected := range tests {

		opts := &spelunker.SearchOptions{Query: query}
		rsp, pg, err := s.Search(ctx, newPagination(t, 10, 1), opts, nil)

		if err != nil {
			t.Errorf("Failed to search for '%s', %v", query, err)
			continue
		}

		ids := resultIds(rsp)
		slices.Sort(ids)

		if !slices.Equal(ids, expected) || pg.Total() != int64(len(expected)) {
			t.Errorf("Unexpected results for '%s', %v (%d)", query, ids, pg.Total())
		}
	}

	country, err := spelunker.NewCountryFilterFromString(ctx, "CA")

	if err != nil {
		t.Fatalf("Failed to create filter, %v", err)
	}

	opts := &spelunker.SearchOptions{Query: "san"}
	rsp, _, err := s.Search(ctx, newPagination(t, 10, 1), opts, []spelunker.Filter{country})

	if err != nil {
		t.Fatalf("Failed to search with filter, %v", err)
	}

	if ids := resultIds(rsp); !slices.Equal(ids, []string{"1"}) {
		t.Errorf("Unexpected filtered results %v", ids)
	}

	for _, filters := range [][]spelunker.Filter{nil, {country}} {

		facetings, err := s.SearchFaceted(ctx, opts, filters, []*spelunker.Facet{spelunker.NewFacet("country")})

		if err != nil {
			t.Fatalf("Failed to facet search, %v", err)
		}

		// "san" matches one record in each country
		if len(facetings[0].Results) != 2-len(filters) {
			t.Errorf("Unexpected facets %v", facetings[0].Results)
		}
	}
}
