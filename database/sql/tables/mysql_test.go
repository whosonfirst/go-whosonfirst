package tables

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	database_sql "github.com/sfomuseum/go-database/sql"
)

// Set WOF_TEST_MYSQL_DSN (for example "root@unix(/tmp/mysql.sock)/") to run. The test creates, and drops, its own database.
func TestMySQLIndexReplace(t *testing.T) {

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

	admin, err := sql.Open("mysql", cfg.FormatDSN())

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	t.Cleanup(func() { admin.Close() })

	cfg.DBName = fmt.Sprintf("wof_test_%d", time.Now().UnixNano())

	if _, err := admin.Exec("CREATE DATABASE " + cfg.DBName); err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	t.Cleanup(func() { admin.Exec("DROP DATABASE " + cfg.DBName) })

	db, err := sql.Open("mysql", cfg.FormatDSN())

	if err != nil {
		t.Fatalf("Failed to open database, %v", err)
	}

	t.Cleanup(func() { db.Close() })

	ctx := context.Background()

	body := []byte(`{"type":"Feature","properties":{"wof:id":101,"wof:name":"Test","wof:placetype":"locality","wof:parent_id":100,"wof:country":"CA","wof:repo":"test","wof:lastmodified":1700000000,"wof:concordances":{"wd:id":"Q1"},"wof:hierarchy":[{"locality_id":101}],"wof:supersedes":[99],"wof:superseded_by":[],"wof:belongsto":[100],"name:eng_x_preferred":["Test"],"geom:latitude":1,"geom:longitude":2,"mz:is_current":1},"bbox":[2,1,2,1],"geometry":{"type":"Point","coordinates":[2,1]}}`)

	constructors := []func(context.Context, *sql.DB) (database_sql.Table, error){
		NewAncestorsTableWithDatabase,
		NewConcordancesTableWithDatabase,
		NewGeoJSONTableWithDatabase,
		NewGeometriesTableWithDatabase,
		NewNamesTableWithDatabase,
		NewPropertiesTableWithDatabase,
		NewSearchTableWithDatabase,
		NewSpelunkerTableWithDatabase,
		NewSPRTableWithDatabase,
		NewSupersedesTableWithDatabase,
		NewWhosonfirstTableWithDatabase,
	}

	for _, constructor := range constructors {

		table, err := constructor(ctx, db)

		if err != nil {
			t.Fatalf("Failed to create table, %v", err)
		}

		var counts [2]int

		for i := range counts {

			tx, err := db.Begin()

			if err != nil {
				t.Fatalf("Failed to begin transaction, %v", err)
			}

			if err := table.IndexRecord(ctx, db, tx, body); err != nil {
				tx.Rollback()
				t.Fatalf("Failed to index %s, %v", table.Name(), err)
			}

			if err := tx.Commit(); err != nil {
				t.Fatalf("Failed to commit, %v", err)
			}

			if err := db.QueryRow("SELECT COUNT(*) FROM " + table.Name()).Scan(&counts[i]); err != nil {
				t.Fatalf("Failed to count %s, %v", table.Name(), err)
			}
		}

		if counts[0] == 0 || counts[0] != counts[1] {
			t.Errorf("Unexpected row counts for %s, %v", table.Name(), counts)
		}
	}
}
