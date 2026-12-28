package tables

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/names/tags"
)

// SEARCH_TABLE_NAME is the name of the search table.
const SEARCH_TABLE_NAME string = "search"

// SearchTable is a full-text search table of Who's On First record names, grouped as all, preferred, variant and colloquial names.
type SearchTable struct {
	// stmts caches prepared statements for the current transaction.
	stmts stmtCache
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
	// use_rowid is true if the rowid of every row is its record ID. It is only ever true for SQLite.
	use_rowid bool
}

// NewSearchTableWithDatabase returns a new search table and creates it in db if necessary.
func NewSearchTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	t, err := NewSearchTable(ctx)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, err
	}

	return t, nil
}

// NewSearchTable returns a new search table without touching any database.
func NewSearchTable(ctx context.Context) (database_sql.Table, error) {

	t := SearchTable{
		name: SEARCH_TABLE_NAME,
	}

	return &t, nil
}

// InitializeTable creates the search table in db if it does not already exist. For SQLite it also determines
// whether rows can be replaced by rowid, which avoids scanning the whole table for every record.
func (t *SearchTable) InitializeTable(ctx context.Context, db *sql.DB) error {

	err := database_sql.CreateTableIfNecessary(ctx, db, t)

	if err != nil {
		return err
	}

	if database_sql.Driver(db) != database_sql.SQLITE_DRIVER {
		return nil
	}

	// Tables populated by earlier releases have rowids unrelated to the record ID
	q := fmt.Sprintf("SELECT 1 FROM %s WHERE rowid != CAST(id AS INTEGER) LIMIT 1", t.Name())

	var mismatch int
	err = db.QueryRowContext(ctx, q).Scan(&mismatch)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		t.use_rowid = true
	case err != nil:
		return database_sql.WrapError(t, fmt.Errorf("Failed to inspect rowids, %w", err))
	default:
		slog.Warn("Search table predates rowid keys, rebuild the database for faster indexing", "table", t.Name())
	}

	return nil
}

// Name returns the name of the search table.
func (t *SearchTable) Name() string {
	return t.name
}

// Schema returns the search table schema for the driver of db.
func (t *SearchTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, SEARCH_TABLE_NAME)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *SearchTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature replaces the row for record f with its placetype, existential flags and names grouped as all, preferred, variant
// and colloquial. Alt files are ignored.
func (t *SearchTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	if alt.IsAlt(f) {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	placetype, err := properties.Placetype(f)

	if err != nil {
		return MissingPropertyError(t, "placetype", err)
	}

	is_current, err := properties.IsCurrent(f)

	if err != nil {
		return MissingPropertyError(t, "is current", err)
	}

	is_ceased, err := properties.IsCeased(f)

	if err != nil {
		return MissingPropertyError(t, "is ceased", err)
	}

	is_deprecated, err := properties.IsDeprecated(f)

	if err != nil {
		return MissingPropertyError(t, "is deprecated", err)
	}

	is_superseded, err := properties.IsSuperseded(f)

	if err != nil {
		return MissingPropertyError(t, "is superseded", err)
	}

	names_all := make([]string, 0)
	names_preferred := make([]string, 0)
	names_variant := make([]string, 0)
	names_colloquial := make([]string, 0)

	name, err := properties.Name(f)

	if err != nil {
		return MissingPropertyError(t, "name", err)
	}

	names_all = append(names_all, name)
	names_preferred = append(names_preferred, name)

	for tag, names := range properties.Names(f) {

		lt, err := tags.NewLangTag(tag)

		if err != nil {
			return database_sql.WrapError(t, fmt.Errorf("Failed to create new lang tag for '%s', %w", tag, err))
		}

		possible := make([]string, 0)
		possible_map := make(map[string]bool)

		for _, n := range names {

			_, ok := possible_map[n]

			if !ok {
				possible_map[n] = true
			}
		}

		for n, _ := range possible_map {
			possible = append(possible, n)
		}

		for _, n := range possible {
			names_all = append(names_all, n)
		}

		switch lt.PrivateUse() {
		case "x_preferred":
			for _, n := range possible {
				names_preferred = append(names_preferred, n)
			}
		case "x_variant":
			for _, n := range possible {
				names_variant = append(names_variant, n)
			}
		case "x_colloquial":
			for _, n := range possible {
				names_colloquial = append(names_colloquial, n)
			}
		default:
			continue
		}
	}

	sql := fmt.Sprintf(`%s INTO %s (
		id, placetype,
		name, names_all, names_preferred, names_variant, names_colloquial,		
		is_current, is_ceased, is_deprecated, is_superseded
		) VALUES (
		?, ?,
		?, ?, ?, ?, ?,
		?, ?, ?, ?
		)`, replaceVerb(database_sql.Driver(db)), t.Name()) // ON CONFLICT DO BLAH BLAH BLAH

	args := []any{
		id, placetype,
		name, strings.Join(names_all, " "), strings.Join(names_preferred, " "), strings.Join(names_variant, " "), strings.Join(names_colloquial, " "),
		is_current.Flag(), is_ceased.Flag(), is_deprecated.Flag(), is_superseded.Flag(),
	}

	delete_col := "id"

	if t.use_rowid {

		delete_col = "rowid"

		sql = fmt.Sprintf(`INSERT INTO %s (
			rowid, id, placetype,
			name, names_all, names_preferred, names_variant, names_colloquial,
			is_current, is_ceased, is_deprecated, is_superseded
			) VALUES (
			?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?
			)`, t.Name())

		args = append([]any{id}, args...)
	}

	s, err := t.stmts.prepare(tx, fmt.Sprintf("DELETE FROM %s WHERE %s = ?", t.Name(), delete_col))

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	_, err = s.Exec(id)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	stmt, err := t.stmts.prepare(tx, sql)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	_, err = stmt.Exec(args...)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	return nil
}
