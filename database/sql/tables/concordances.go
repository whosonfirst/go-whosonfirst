package tables

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// CONCORDANCES_TABLE_NAME is the name of the concordances table.
const CONCORDANCES_TABLE_NAME string = "concordances"

// ConcordancesTable indexes the `wof:concordances` of Who's On First records.
type ConcordancesTable struct {
	// stmts caches prepared statements for the current transaction.
	stmts stmtCache
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
}

// ConcordancesRow is a row in the concordances table.
type ConcordancesRow struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// OtherID is the identifier of the record in the other source.
	OtherID string
	// OtherSource is the name of the other source.
	OtherSource string
	// LastModified is the Unix timestamp when the record was last modified.
	LastModified int64
}

// NewConcordancesTableWithDatabase returns a new concordances table and creates it in db if necessary.
func NewConcordancesTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	t, err := NewConcordancesTable(ctx)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, database_sql.InitializeTableError(t, err)
	}

	return t, nil
}

// NewConcordancesTable returns a new concordances table without touching any database.
func NewConcordancesTable(ctx context.Context) (database_sql.Table, error) {

	t := ConcordancesTable{
		name: CONCORDANCES_TABLE_NAME,
	}

	return &t, nil
}

// Name returns the name of the concordances table.
func (t *ConcordancesTable) Name() string {
	return t.name
}

// Schema returns the concordances table schema for the driver of db.
func (t *ConcordancesTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, CONCORDANCES_TABLE_NAME)
}

// InitializeTable creates the concordances table in db if it does not already exist.
func (t *ConcordancesTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *ConcordancesTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature replaces the rows for the record f with one row per entry in its `wof:concordances`. Alt files are ignored.
func (t *ConcordancesTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	if alt.IsAlt(f) {
		return nil
	}

	db_driver := database_sql.Driver(db)

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	var delete_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:
		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, t.Name())
	default:
		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, t.Name())
	}

	stmt, err := t.stmts.prepare(tx, delete_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	_, err = stmt.Exec(id)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	concordances := properties.Concordances(f)
	lastmod := properties.LastModified(f)

	for other_source, other_id := range concordances {

		// other_id is stored as text. Format numbers so they aren't written as "12345.0" or in scientific notation.
		if n, ok := other_id.(float64); ok {
			other_id = strconv.FormatFloat(n, 'f', -1, 64)
		}

		var insert_q string

		switch db_driver {
		case database_sql.POSTGRES_DRIVER:

			insert_q = fmt.Sprintf(`INSERT INTO %s (
				id, other_id, other_source, lastmodified
			) VALUES (
			  	 $1, $2, $3, $4
			) ON CONFLICT(id, other_source) DO UPDATE SET
				other_id = EXCLUDED.other_id,
				lastmodified = EXCLUDED.lastmodified`, t.Name())

		default:

			insert_q = fmt.Sprintf(`%s INTO %s (
				id, other_id, other_source, lastmodified
			) VALUES (
			  	 ?, ?, ?, ?
			)`, replaceVerb(db_driver), t.Name())
		}

		stmt, err := t.stmts.prepare(tx, insert_q)

		if err != nil {
			return database_sql.PrepareStatementError(t, err)
		}

		_, err = stmt.Exec(id, other_id, other_source, lastmod)

		if err != nil {
			return database_sql.ExecuteStatementError(t, err)
		}
	}

	return nil
}
