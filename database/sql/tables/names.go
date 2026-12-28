package tables

import (
	"context"
	"database/sql"
	"fmt"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/names/tags"
)

// NAMES_TABLE_NAME is the name of the names table.
const NAMES_TABLE_NAME string = "names"

// NamesTable indexes the names (`name:*` properties) of Who's On First records, split into language tag components.
type NamesTable struct {
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
}

// NamesRow is a row in the names table.
type NamesRow struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// Placetype is the placetype of the record.
	Placetype string
	// Country is the country code of the record.
	Country string
	// Language is the language subtag of the name's language tag.
	Language string
	// ExtLang is the extended language subtag of the name's language tag.
	ExtLang string
	// Script is the script subtag of the name's language tag.
	Script string
	// Region is the region subtag of the name's language tag.
	Region string
	// Variant is the variant subtag of the name's language tag.
	Variant string
	// Extension is the extension subtag of the name's language tag.
	Extension string
	// PrivateUse is the private use subtag of the name's language tag, for example "x_preferred".
	PrivateUse string
	// Name is a single name value.
	Name string
	// LastModified is the Unix timestamp when the record was last modified.
	LastModified int64
}

// NewNamesTableWithDatabase returns a new names table and creates it in db if necessary.
func NewNamesTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	t, err := NewNamesTable(ctx)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, database_sql.InitializeTableError(t, err)
	}

	return t, nil
}

// NewNamesTable returns a new names table without touching any database.
func NewNamesTable(ctx context.Context) (database_sql.Table, error) {

	t := NamesTable{
		name: NAMES_TABLE_NAME,
	}

	return &t, nil
}

// Name returns the name of the names table.
func (t *NamesTable) Name() string {
	return t.name
}

// Schema returns the names table schema for the driver of db.
func (t *NamesTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, NAMES_TABLE_NAME)
}

// InitializeTable creates the names table in db if it does not already exist.
func (t *NamesTable) InitializeTable(ctx context.Context, db *sql.DB) error {

	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *NamesTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature replaces the rows for the record f with one row per name value in its `name:*` properties. Alt files are ignored.
func (t *NamesTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	if alt.IsAlt(f) {
		return nil
	}

	id, err := properties.Id(f)

	if err != nil {
		return MissingPropertyError(t, "id", err)
	}

	pt, err := properties.Placetype(f)

	if err != nil {
		return MissingPropertyError(t, "placetype", err)
	}

	co := properties.Country(f)

	lastmod := properties.LastModified(f)
	names := properties.Names(f)

	db_driver := database_sql.Driver(db)

	var delete_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:
		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = $1`, t.Name())
	default:
		delete_q = fmt.Sprintf(`DELETE FROM %s WHERE id = ?`, t.Name())
	}

	stmt, err := tx.Prepare(delete_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	defer stmt.Close()

	_, err = stmt.Exec(id)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	for tag, names := range names {

		lt, err := tags.NewLangTag(tag)

		if err != nil {
			return database_sql.WrapError(t, fmt.Errorf("Failed to create new language tag for '%s', %w", tag, err))
		}

		for _, n := range names {

			var insert_q string

			switch db_driver {
			case database_sql.POSTGRES_DRIVER:

				insert_q = fmt.Sprintf(`INSERT INTO %s (
	    				id, placetype, country,
					language, extlang,
					script, region, variant,
	    				extension, privateuse,
					name,
	    				lastmodified
				) VALUES (
	    		  		$1, $2, $3,
					$4, $5,
					$6, $7, $8,
					$9, $10,
					$11,
					$12
				)`, t.Name())

			default:

				insert_q = fmt.Sprintf(`INSERT INTO %s (
	    				id, placetype, country,
					language, extlang,
					script, region, variant,
	    				extension, privateuse,
					name,
	    				lastmodified
				) VALUES (
	    		  		?, ?, ?,
					?, ?,
					?, ?, ?,
					?, ?,
					?,
					?
				)`, t.Name())
			}

			stmt, err := tx.Prepare(insert_q)

			if err != nil {
				return database_sql.PrepareStatementError(t, err)
			}

			defer stmt.Close()

			_, err = stmt.Exec(id, pt, co, lt.Language(), lt.ExtLang(), lt.Script(), lt.Region(), lt.Variant(), lt.Extension(), lt.PrivateUse(), n, lastmod)

			if err != nil {
				return database_sql.ExecuteStatementError(t, err)
			}

		}
	}

	return nil
}
