// Package sql queries an existing experimental Who's On First graph database.
package sql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

// Database issues read-only queries against the four graph tables.
type Database struct {
	conn   *sql.DB
	driver string
	owned  bool
}

// NewDatabase opens a sql:// URI. The caller must close the returned database.
func NewDatabase(ctx context.Context, uri string) (*Database, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse graph database URI, %w", err)
	}
	if u.Scheme != "sql" || u.Query().Get("dsn") == "" {
		return nil, fmt.Errorf("Expected sql://ENGINE?dsn=DSN")
	}

	var conn *sql.DB

	if u.Host == "sqlite" {
		// The bulk indexer's OpenWithURI sets journal_mode=OFF. Never change
		// journal settings or create an empty file when opening a viewer.
		dsn := u.Query().Get("dsn")

		if !strings.HasPrefix(dsn, "file:") {
			path, err := filepath.Abs(dsn)

			if err != nil {
				return nil, fmt.Errorf("Failed to resolve SQLite path, %w", err)
			}

			dsn = (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String()
		}

		file, parse_err := url.Parse(dsn)

		if parse_err != nil {
			return nil, fmt.Errorf("Failed to parse SQLite DSN, %w", parse_err)
		}

		query := file.Query()
		query.Set("mode", "ro")
		file.RawQuery = query.Encode()
		conn, err = sql.Open("sqlite", file.String())
	} else {
		conn, err = database_sql.OpenWithURI(ctx, uri)
	}

	if err != nil {
		return nil, fmt.Errorf("Failed to open graph database, %w", err)
	}

	db, err := NewDatabaseWithConnection(ctx, conn)

	if err != nil {
		return nil, errors.Join(err, conn.Close())
	}

	db.owned = true
	return db, nil
}

// NewDatabaseWithConnection borrows conn. It checks the schema, not index freshness.
func NewDatabaseWithConnection(ctx context.Context, conn *sql.DB) (*Database, error) {

	if conn == nil {
		return nil, fmt.Errorf("Missing SQL connection")
	}

	db := &Database{conn: conn, driver: database_sql.Driver(conn)}

	switch db.driver {
	case database_sql.SQLITE_DRIVER, database_sql.MYSQL_DRIVER, database_sql.POSTGRES_DRIVER:
	default:
		return nil, fmt.Errorf("Unsupported graph database driver %s", db.driver)
	}

	for _, query := range []string{
		"SELECT id, parent_id, is_alt FROM spr",
		"SELECT id, body, is_alt FROM geojson",
		"SELECT id, ancestor_id FROM ancestors",
		"SELECT id, superseded_id, superseded_by_id FROM supersedes",
	} {
		rows, err := conn.QueryContext(ctx, query+" WHERE 1=0")

		if err != nil {
			return nil, fmt.Errorf("Failed graph schema check (%s); index with -graph-tables, %w", query, err)
		}

		err = rows.Close()

		if err != nil {
			return nil, fmt.Errorf("Failed to close schema query, %w", err)
		}
	}

	return db, nil
}

// Close releases only connections opened by NewDatabase.
func (db *Database) Close() error {

	if db.owned {
		return db.conn.Close()
	}

	return nil
}

func (db *Database) bind(query string) string {

	if db.driver == database_sql.POSTGRES_DRIVER {
		for n := 1; strings.Contains(query, "?"); n++ {
			query = strings.Replace(query, "?", fmt.Sprintf("$%d", n), 1)
		}
	}

	return query
}

// GetFeature returns the principal feature, never an alternate geometry.
func (db *Database) GetFeature(ctx context.Context, id int64) ([]byte, error) {

	var body []byte
	q := db.bind("SELECT body FROM geojson WHERE id = ? AND is_alt = FALSE")
	err := db.conn.QueryRowContext(ctx, q, id).Scan(&body)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, graph.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("Failed to read feature %d, %w", id, err)
	}

	return body, nil
}

func (db *Database) GetRecord(ctx context.Context, id int64) (*graph.Record, error) {

	body, err := db.GetFeature(ctx, id)

	if err != nil {
		return nil, err
	}

	return graph.NewRecordFromFeature(body)
}

const childFilter = "parent_id = ? AND parent_id >= 0 AND is_alt = FALSE"

func (db *Database) CountChildren(ctx context.Context, id int64) (int64, error) {

	var count int64
	q := db.bind("SELECT COUNT(*) FROM spr WHERE " + childFilter)
	err := db.conn.QueryRowContext(ctx, q, id).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("Failed to count children of %d, %w", id, err)
	}

	return count, nil
}

func (db *Database) GetChildren(ctx context.Context, id int64, page graph.Page) ([]*graph.Record, error) {

	// spr.id is text, while geojson.id is numeric.
	cast := "BIGINT"

	if db.driver == database_sql.MYSQL_DRIVER {
		cast = "SIGNED"
	}

	q := fmt.Sprintf("SELECT CAST(id AS %s) AS place_id FROM spr WHERE %s", cast, childFilter)
	return db.records(ctx, q, id, page)
}

func (db *Database) GetMembers(ctx context.Context, id int64, page graph.Page) ([]*graph.Record, error) {

	q := "SELECT id AS place_id FROM ancestors WHERE ancestor_id = ? AND ancestor_id >= 0 AND id <> ancestor_id"
	return db.records(ctx, q, id, page)
}

func (db *Database) records(ctx context.Context, selection string, id int64, page graph.Page) (records []*graph.Record, err error) {

	err = page.Validate()

	if err != nil {
		return nil, err
	}

	// Page identifiers before fetching bodies. A missing principal feature
	// indicates an incomplete index and must not silently shorten the page.
	q := db.bind(`SELECT g.body FROM (` + selection + ` ORDER BY place_id LIMIT ? OFFSET ?) AS p
		LEFT JOIN geojson g ON g.id = p.place_id AND g.is_alt = FALSE ORDER BY p.place_id`)
	rows, err := db.conn.QueryContext(ctx, q, id, page.Limit, page.Offset)

	if err != nil {
		return nil, fmt.Errorf("Failed to query relationships for %d, %w", id, err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	for rows.Next() {
		var body []byte
		err = rows.Scan(&body)

		if err != nil {
			return nil, fmt.Errorf("Failed to scan relationship for %d, %w", id, err)
		}

		rec, err := graph.NewRecordFromFeature(body)

		if err != nil {
			return nil, fmt.Errorf("Failed to read related feature for %d, %w", id, err)
		}

		records = append(records, rec)
	}

	return records, rows.Err()
}

func (db *Database) GetSupersessionDeclarations(ctx context.Context, id int64) (out []graph.SupersessionDeclaration, err error) {

	q := db.bind(`SELECT id, superseded_id, superseded_by_id FROM supersedes
		WHERE superseded_id = ? OR superseded_by_id = ?
		ORDER BY id, superseded_id, superseded_by_id`)
	rows, err := db.conn.QueryContext(ctx, q, id, id)

	if err != nil {
		return nil, fmt.Errorf("Failed to query supersession for %d, %w", id, err)
	}
	defer func() {
		err = errors.Join(err, rows.Close())
	}()

	for rows.Next() {
		var d graph.SupersessionDeclaration
		err = rows.Scan(&d.ID, &d.SupersededID, &d.SupersededByID)

		if err != nil {
			return nil, fmt.Errorf("Failed to scan supersession for %d, %w", id, err)
		}

		out = append(out, d)
	}

	return out, rows.Err()
}
