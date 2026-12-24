package sql

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	gosql "database/sql"
)

// CreateDB opens and pings the database described by 'uri' (sql://{ENGINE}?dsn={DSN}), applies performance PRAGMAs if the
// engine is "sqlite3" and creates the "sources" and "catalog" tables if they don't exist. It returns the database and the engine name.
func CreateDB(ctx context.Context, uri string) (*gosql.DB, string, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, "", fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	dsn := q.Get("dsn")

	// scheme is assumed to be sql://
	engine := u.Host

	db, err := gosql.Open(engine, dsn)

	if err != nil {
		return nil, "", fmt.Errorf("Failed to open database, %v", err)
	}

	err = db.Ping()

	if err != nil {
		return nil, "", fmt.Errorf("Failed to ping database, %v", err)
	}

	if engine == "sqlite3" {

		pragma := []string{
			"PRAGMA JOURNAL_MODE=OFF",
			"PRAGMA SYNCHRONOUS=OFF",
			"PRAGMA LOCKING_MODE=EXCLUSIVE",
			// https://www.gaia-gis.it/gaia-sins/spatialite-cookbook/html/system.html
			"PRAGMA PAGE_SIZE=4096",
			"PRAGMA CACHE_SIZE=1000000",
		}

		for _, p := range pragma {

			_, err = db.ExecContext(ctx, p)

			if err != nil {
				return nil, "", fmt.Errorf("Failed to set '%s', %w", p, err)
			}
		}
	}

	// END OF put me in a package or something

	// START OF put me in a package or something

	// CHECK IF TABLES EXIST ALREADY...

	tables_sql := []string{
		"CREATE TABLE IF NOT EXISTS sources (id INTEGER, name TEXT PRIMARY KEY)",
		"CREATE TABLE IF NOT EXISTS catalog (id INTEGER PRIMARY KEY, repo_id INTEGER)",
	}

	for _, q := range tables_sql {

		_, err = db.ExecContext(ctx, q)

		if err != nil {
			return nil, "", fmt.Errorf("Failed to execute tables SQL '%s', %v", q, err)
		}
	}

	return db, engine, nil
}

// Executor runs statements against a database. It is implemented by both *sql.DB and *sql.Tx.
type Executor interface {
	ExecContext(context.Context, string, ...any) (gosql.Result, error)
	QueryRowContext(context.Context, string, ...any) *gosql.Row
}

// DefaultBatchSize is the number of writes a Batch groups in to one transaction.
const DefaultBatchSize int = 10000

// Batch groups writes in to transactions, which is much faster than committing each one. It is not safe
// for concurrent use.
type Batch struct {
	db    *gosql.DB
	size  int
	tx    *gosql.Tx
	count int
}

// NewBatch returns a Batch which commits to 'db' after every 'size' writes.
func NewBatch(db *gosql.DB, size int) *Batch {
	return &Batch{
		db:   db,
		size: size,
	}
}

// Executor returns the current transaction, starting one if necessary. Everything done while it is open,
// including reads, must use it.
func (b *Batch) Executor(ctx context.Context) (Executor, error) {

	if b.tx == nil {

		// Cancelling ctx must not roll back writes which have already been made
		tx, err := b.db.BeginTx(context.WithoutCancel(ctx), nil)

		if err != nil {
			return nil, fmt.Errorf("Failed to begin transaction, %w", err)
		}

		b.tx = tx
	}

	return b.tx, nil
}

// Wrote counts one write, committing the transaction if the batch is full.
func (b *Batch) Wrote() error {

	b.count++

	if b.count < b.size {
		return nil
	}

	return b.Commit()
}

// Commit commits the current transaction, if there is one.
func (b *Batch) Commit() error {

	if b.tx == nil {
		return nil
	}

	err := b.tx.Commit()

	b.tx = nil
	b.count = 0

	if err != nil {
		return fmt.Errorf("Failed to commit transaction, %w", err)
	}

	return nil
}

// AddToCatalog inserts a row mapping 'id' to 'repo_id' in the catalog table, updating the repo ID if 'id' already exists.
func AddToCatalog(ctx context.Context, db Executor, id int64, repo_id int64) error {

	q := "INSERT INTO catalog (id, repo_id) VALUES(?, ?) ON CONFLICT(id) DO UPDATE SET repo_id=? WHERE id=?"

	_, err := db.ExecContext(ctx, q, id, repo_id, repo_id, id)

	if err != nil {
		return fmt.Errorf("Failed to store %d, %w", id, err)
	}

	return nil
}

// GetSourceID returns the ID of 'repo_name' in the sources table. The boolean value is false if it isn't listed.
func GetSourceID(ctx context.Context, db Executor, repo_name string) (int64, bool, error) {

	var repo_id int64

	err := db.QueryRowContext(ctx, "SELECT id FROM sources WHERE name = ?", repo_name).Scan(&repo_id)

	switch {
	case errors.Is(err, gosql.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, fmt.Errorf("Failed to look up %s, %w", repo_name, err)
	default:
		return repo_id, true, nil
	}
}

// AddToSources inserts a row mapping 'repo_name' to 'repo_id' in the sources table, updating the ID if 'repo_name' already exists.
func AddToSources(ctx context.Context, db Executor, repo_name string, repo_id int64) error {

	q := "INSERT INTO sources (id, name) VALUES(?, ?) ON CONFLICT(name) DO UPDATE SET id=? WHERE name=?"
	_, err := db.ExecContext(ctx, q, repo_id, repo_name, repo_id, repo_name)

	if err != nil {
		return fmt.Errorf("Failed to store %s, %w", repo_name, err)
	}

	return nil
}
