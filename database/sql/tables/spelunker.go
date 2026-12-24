package tables

import (
	"context"
	"database/sql"
	"fmt"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/document"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

// SPELUNKER_TABLE_NAME is the name of the spelunker table.
const SPELUNKER_TABLE_NAME string = "spelunker"

// SpelunkerTableOptions configures a SpelunkerTable.
type SpelunkerTableOptions struct {
	// IndexAltFiles enables indexing of alt geometry files.
	IndexAltFiles bool
	// AllowMissingSourceGeom permits records with no source property, which is then stored as "unknown".
	AllowMissingSourceGeom bool
}

// DefaultSpelunkerTableOptions returns options that do not index alt files and allow missing source properties.
func DefaultSpelunkerTableOptions() (*SpelunkerTableOptions, error) {

	opts := SpelunkerTableOptions{
		IndexAltFiles:          false,
		AllowMissingSourceGeom: true,
	}

	return &opts, nil
}

// SpelunkerTable stores the documents used by the Who's On First spelunker.
type SpelunkerTable struct {
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
	// options controls which records are indexed and how.
	options *SpelunkerTableOptions
}

// NewSpelunkerTableWithDatabase returns a new spelunker table with default options and creates it in db if necessary.
func NewSpelunkerTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	opts, err := DefaultSpelunkerTableOptions()

	if err != nil {
		return nil, err
	}

	return NewSpelunkerTableWithDatabaseAndOptions(ctx, db, opts)
}

// NewSpelunkerTableWithDatabaseAndOptions returns a new spelunker table configured by opts and creates it in db if necessary.
func NewSpelunkerTableWithDatabaseAndOptions(ctx context.Context, db *sql.DB, opts *SpelunkerTableOptions) (database_sql.Table, error) {

	t, err := NewSpelunkerTableWithOptions(ctx, opts)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, err
	}

	return t, nil
}

// NewSpelunkerTable returns a new spelunker table with default options without touching any database.
func NewSpelunkerTable(ctx context.Context) (database_sql.Table, error) {

	opts, err := DefaultSpelunkerTableOptions()

	if err != nil {
		return nil, err
	}

	return NewSpelunkerTableWithOptions(ctx, opts)
}

// NewSpelunkerTableWithOptions returns a new spelunker table configured by opts without touching any database.
func NewSpelunkerTableWithOptions(ctx context.Context, opts *SpelunkerTableOptions) (database_sql.Table, error) {

	t := SpelunkerTable{
		name:    SPELUNKER_TABLE_NAME,
		options: opts,
	}

	return &t, nil
}

// Name returns the name of the spelunker table.
func (t *SpelunkerTable) Name() string {
	return t.name
}

// Schema returns the spelunker table schema for the driver of db.
func (t *SpelunkerTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, SPELUNKER_TABLE_NAME)
}

// InitializeTable creates the spelunker table in db if it does not already exist.
func (t *SpelunkerTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *SpelunkerTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature inserts or replaces the spelunker document for record f, keyed by ID and alt label. Alt files are skipped unless IndexAltFiles is set.
func (t *SpelunkerTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	is_alt := alt.IsAlt(f)

	if is_alt && !t.options.IndexAltFiles {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	source, err := properties.Source(f)

	if err != nil {

		if !t.options.AllowMissingSourceGeom {
			return MissingPropertyError(t, "source", err)
		}

		source = "unknown"
	}

	alt_label, err := properties.AltLabel(f)

	if err != nil {
		return MissingPropertyError(t, "alt label", err)
	}

	lastmod := properties.LastModified(f)

	doc, err := document.PrepareSpelunkerV2Document(ctx, f)

	if err != nil {
		return fmt.Errorf("Failed to prepare spelunker document, %w", err)
	}

	db_driver := database_sql.Driver(db)

	var insert_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		insert_q = fmt.Sprintf(`INSERT INTO %s (
			id, body, source, is_alt, alt_label, lastmodified
		) VALUES (
			$1, $2, $3, $4, $5, $6
		) ON CONFLICT (id, alt_label) DO UPDATE SET
			body = EXCLUDED.body,
			source = EXCLUDED.source,
			is_alt = EXCLUDED.is_alt,
			lastmodified = EXCLUDED.lastmodified`, t.Name())

	default:

		insert_q = fmt.Sprintf(`%s INTO %s (
			id, body, source, is_alt, alt_label, lastmodified
		) VALUES (
			?, ?, ?, ?, ?, ?
		)`, replaceVerb(db_driver), t.Name())
	}

	stmt, err := tx.Prepare(insert_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	defer stmt.Close()

	str_doc := string(doc)

	_, err = stmt.Exec(id, str_doc, source, is_alt, alt_label, lastmod)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	return nil
}
