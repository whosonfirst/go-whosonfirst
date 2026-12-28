package tables

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// SPR_TABLE_NAME is the name of the spr table.
const SPR_TABLE_NAME string = "spr"

// SPRTableOptions configures an SPRTable.
type SPRTableOptions struct {
	// IndexAltFiles enables indexing of alt geometry files.
	IndexAltFiles bool
}

// DefaultSPRTableOptions returns options that do not index alt files.
func DefaultSPRTableOptions() (*SPRTableOptions, error) {

	opts := SPRTableOptions{
		IndexAltFiles: false,
	}

	return &opts, nil
}

// SPRTable stores the standard places response (SPR) of Who's On First records.
type SPRTable struct {
	// stmts caches prepared statements for the current transaction.
	stmts stmtCache
	// Table is embedded to declare the database_sql.Table interface; it is left nil.
	database_sql.Table
	// FeatureTable is embedded to declare the FeatureTable interface; it is left nil.
	FeatureTable
	// name is the table name.
	name string
	// options controls which records are indexed.
	options *SPRTableOptions
}

// NewSPRTable returns a new spr table with default options without touching any database.
func NewSPRTable(ctx context.Context) (database_sql.Table, error) {

	opts, err := DefaultSPRTableOptions()

	if err != nil {
		return nil, err
	}

	return NewSPRTableWithOptions(ctx, opts)
}

// NewSPRTableWithOptions returns a new spr table configured by opts without touching any database.
func NewSPRTableWithOptions(ctx context.Context, opts *SPRTableOptions) (database_sql.Table, error) {

	t := SPRTable{
		name:    SPR_TABLE_NAME,
		options: opts,
	}

	return &t, nil
}

// NewSPRTableWithDatabase returns a new spr table with default options and creates it in db if necessary.
func NewSPRTableWithDatabase(ctx context.Context, db *sql.DB) (database_sql.Table, error) {

	opts, err := DefaultSPRTableOptions()

	if err != nil {
		return nil, err
	}

	return NewSPRTableWithDatabaseAndOptions(ctx, db, opts)
}

// NewSPRTableWithDatabaseAndOptions returns a new spr table configured by opts and creates it in db if necessary.
func NewSPRTableWithDatabaseAndOptions(ctx context.Context, db *sql.DB, opts *SPRTableOptions) (database_sql.Table, error) {

	t, err := NewSPRTableWithOptions(ctx, opts)

	if err != nil {
		return nil, err
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, err
	}

	return t, nil
}

// InitializeTable creates the spr table in db if it does not already exist.
func (t *SPRTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return database_sql.CreateTableIfNecessary(ctx, db, t)
}

// Name returns the name of the spr table.
func (t *SPRTable) Name() string {
	return t.name
}

// Schema returns the spr table schema for the driver of db.
func (t *SPRTable) Schema(db *sql.DB) (string, error) {
	return LoadSchema(db, SPR_TABLE_NAME)
}

// IndexRecord indexes i, which must be a []byte GeoJSON record, by calling IndexFeature. It panics if i is not a []byte.
func (t *SPRTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return t.IndexFeature(ctx, db, tx, i.([]byte))
}

// IndexFeature inserts or replaces the row for the SPR of record f, keyed by ID and alt label. Alt files are skipped unless IndexAltFiles is set.
func (t *SPRTable) IndexFeature(ctx context.Context, db *sql.DB, tx *sql.Tx, f []byte) error {

	is_alt := alt.IsAlt(f)

	if is_alt {

		if !t.options.IndexAltFiles {
			return nil
		}
	}

	alt_label, err := properties.AltLabel(f)

	if err != nil {
		return MissingPropertyError(t, "alt label", err)
	}

	var s spr.StandardPlacesResult

	if is_alt {

		_s, err := spr.WhosOnFirstAltSPR(f)

		if err != nil {
			return database_sql.WrapError(t, fmt.Errorf("Failed to generate SPR for alt geom, %w", err))
		}

		s = _s

	} else {

		_s, err := spr.WhosOnFirstSPR(f)

		if err != nil {
			return database_sql.WrapError(t, fmt.Errorf("Failed to SPR, %w", err))
		}

		s = _s

	}

	return t.insertSPR(tx, database_sql.Driver(db), s, is_alt, alt_label)
}

// insertSPR inserts or replaces the row for 's' and 'alt_label' within 'tx', using the SQL dialect of 'db_driver'.
func (t *SPRTable) insertSPR(tx *sql.Tx, db_driver string, s spr.StandardPlacesResult, is_alt bool, alt_label string) error {
	var insert_q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		insert_q = fmt.Sprintf(`INSERT INTO %s (
			id, parent_id, name, placetype,
			inception, cessation,
			country, repo,
			latitude, longitude,
			min_latitude, min_longitude,
			max_latitude, max_longitude,
			is_current, is_deprecated, is_ceased,
			is_superseded, is_superseding,
			superseded_by, supersedes, belongsto,
			is_alt, alt_label,
			lastmodified
		) VALUES (
			$1, $2, $3, $4,
			$5, $6,
			$7, $8,
                        $9, $10,
			$11, $12,
			$13, $14,
			$15, $16, $17,
			$18, $19, $20,
			$21, $22,
			$23, $24,
			$25
		) ON CONFLICT(id, alt_label) DO UPDATE SET
			parent_id=EXCLUDED.parent_id,
			name=EXCLUDED.name,
			placetype=EXCLUDED.placetype,
			inception=EXCLUDED.inception,
			cessation=EXCLUDED.cessation,
			country=EXCLUDED.country,
			repo=EXCLUDED.repo,
			latitude=EXCLUDED.latitude,
			longitude=EXCLUDED.longitude,
			min_latitude=EXCLUDED.min_latitude,
			min_longitude=EXCLUDED.min_longitude,
			max_latitude=EXCLUDED.max_latitude,
			max_longitude=EXCLUDED.max_longitude,
			is_current=EXCLUDED.is_current,
			is_deprecated=EXCLUDED.is_deprecated,
			is_ceased=EXCLUDED.is_ceased,
			is_superseded=EXCLUDED.is_superseded,
			is_superseding=EXCLUDED.is_superseding,
			superseded_by=EXCLUDED.superseded_by,
			supersedes=EXCLUDED.supersedes,
			belongsto=EXCLUDED.belongsto,
			is_alt=EXCLUDED.is_alt,
			lastmodified=EXCLUDED.lastmodified`, t.Name())

	default:

		insert_q = fmt.Sprintf(`%s INTO %s (
			id, parent_id, name, placetype,
			inception, cessation,
			country, repo,
			latitude, longitude,
			min_latitude, min_longitude,
			max_latitude, max_longitude,
			is_current, is_deprecated, is_ceased,
			is_superseded, is_superseding,
			superseded_by, supersedes, belongsto,
			is_alt, alt_label,
			lastmodified
			) VALUES (
			?, ?, ?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?,
			?, ?, ?,
			?, ?, ?,
			?, ?,
			?, ?,
			?
			)`, replaceVerb(db_driver), t.Name())
	}

	superseded_by := int64ToString(s.SupersededBy())
	supersedes := int64ToString(s.Supersedes())
	belongs_to := int64ToString(s.BelongsTo())

	str_inception := ""
	str_cessation := ""

	inception := s.Inception()
	cessation := s.Cessation()

	if inception != nil {
		str_inception = inception.String()
	}

	if cessation != nil {
		str_cessation = cessation.String()
	}

	args := []any{
		s.Id(), s.ParentId(), s.Name(), s.Placetype(),
		str_inception, str_cessation,
		s.Country(), s.Repo(),
		s.Latitude(), s.Longitude(),
		s.MinLatitude(), s.MinLongitude(),
		s.MaxLatitude(), s.MaxLongitude(),
		s.IsCurrent().Flag(), s.IsDeprecated().Flag(), s.IsCeased().Flag(),
		s.IsSuperseded().Flag(), s.IsSuperseding().Flag(),
		superseded_by, supersedes, belongs_to,
		is_alt, alt_label,
		s.LastModified(),
	}

	stmt, err := t.stmts.prepare(tx, insert_q)

	if err != nil {
		return database_sql.PrepareStatementError(t, err)
	}

	_, err = stmt.Exec(args...)

	if err != nil {
		return database_sql.ExecuteStatementError(t, err)
	}

	return nil
}

// int64ToString returns 'ints' as a comma-separated string.
func int64ToString(ints []int64) string {

	str_ints := make([]string, len(ints))

	for idx, i := range ints {
		str_ints[idx] = strconv.FormatInt(i, 10)
	}

	return strings.Join(str_ints, ",")
}
