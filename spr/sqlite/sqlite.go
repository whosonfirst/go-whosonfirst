package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/existential"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// SQLiteResults is a struct that implements the `spr.StandardPlacesResults`
// interface for returning a list of `spr.StandardPlacesResult` instances.
type SQLiteResults struct {
	// StandardPlacesResults is embedded to declare the interface; it is left nil.
	wof_spr.StandardPlacesResults `json:"-"`
	// Places are the list of `spr.StandardPlacesResult` instances contained by the struct.
	Places []wof_spr.StandardPlacesResult `json:"places"`
}

// Results returns a list of `spr.StandardPlacesResult` instances.
func (r *SQLiteResults) Results() []wof_spr.StandardPlacesResult {
	return r.Places
}

// SQLiteStandardPlacesResult is a struct that implements the `spr.StandardPlacesResult`
// interface for records stored in a SQLite database and which have been indexed in an spr table
// (see the database/sql/tables package).
type SQLiteStandardPlacesResult struct {
	// StandardPlacesResult is embedded to declare the interface; it is left nil.
	wof_spr.StandardPlacesResult `json:"-"`
	// WOFId is the Who's On First ID of the record.
	WOFId string `json:"wof:id"`
	// WOFParentId is the Who's On First ID of the record's parent.
	WOFParentId string `json:"wof:parent_id"`
	// WOFName is the name of the record.
	WOFName string `json:"wof:name"`
	// WOFCountry is the country code of the record.
	WOFCountry string `json:"wof:country"`
	// WOFPlacetype is the placetype of the record.
	WOFPlacetype string `json:"wof:placetype"`
	// MZLatitude is the latitude of the record's centroid.
	MZLatitude float64 `json:"mz:latitude"`
	// MZLongitude is the longitude of the record's centroid.
	MZLongitude float64 `json:"mz:longitude"`
	// MZMinLatitude is the minimum latitude of the record's bounding box.
	MZMinLatitude float64 `json:"mz:min_latitude"`
	// MZMinLongitude is the minimum longitude of the record's bounding box.
	MZMinLongitude float64 `json:"mz:min_longitude"`
	// MZMaxLatitude is the maximum latitude of the record's bounding box.
	MZMaxLatitude float64 `json:"mz:max_latitude"`
	// MZMaxLongitude is the maximum longitude of the record's bounding box.
	MZMaxLongitude float64 `json:"mz:max_longitude"`
	// MZIsCurrent is the "is current" existential flag value: 1, 0 or -1 (unknown).
	MZIsCurrent int64 `json:"mz:is_current"`
	// MZIsDeprecated is the "is deprecated" existential flag value: 1, 0 or -1 (unknown).
	MZIsDeprecated int64 `json:"mz:is_deprecated"`
	// MZIsCeased is the "is ceased" existential flag value: 1, 0 or -1 (unknown).
	MZIsCeased int64 `json:"mz:is_ceased"`
	// MZIsSuperseded is the "is superseded" existential flag value: 1, 0 or -1 (unknown).
	MZIsSuperseded int64 `json:"mz:is_superseded"`
	// MZIsSuperseding is the "is superseding" existential flag value: 1, 0 or -1 (unknown).
	MZIsSuperseding int64 `json:"mz:is_superseding"`
	// EDTFInception is the EDTF inception date string.
	EDTFInception string `json:"edtf:inception"`
	// EDTFCessation is the EDTF cessation date string.
	EDTFCessation string `json:"edtf:cessation"`
	// WOFSupersedes lists the IDs of the records that this record supersedes.
	WOFSupersedes []int64 `json:"wof:supersedes"`
	// WOFSupersededBy lists the IDs of the records that supersede this record.
	WOFSupersededBy []int64 `json:"wof:superseded_by"`
	// WOFBelongsTo lists the IDs of the record's ancestors.
	WOFBelongsTo []int64 `json:"wof:belongsto"`
	// WOFPath is the relative path of the record, derived from its ID.
	WOFPath string `json:"wof:path"`
	// WOFRepo is the name of the repository containing the record.
	WOFRepo string `json:"wof:repo"`
	// WOFLastModified is the Unix timestamp when the record was last modified.
	WOFLastModified int64 `json:"wof:lastmodified"`
}

// Id returns the wof:id.
func (spr *SQLiteStandardPlacesResult) Id() string {
	return spr.WOFId
}

// ParentId returns the wof:parent_id.
func (spr *SQLiteStandardPlacesResult) ParentId() string {
	return spr.WOFParentId
}

// Name returns the wof:name.
func (spr *SQLiteStandardPlacesResult) Name() string {
	return spr.WOFName
}

// Placetype returns the wof:placetype.
func (spr *SQLiteStandardPlacesResult) Placetype() string {
	return spr.WOFPlacetype
}

// Country returns the wof:country.
func (spr *SQLiteStandardPlacesResult) Country() string {
	return spr.WOFCountry
}

// Repo returns the wof:repo.
func (spr *SQLiteStandardPlacesResult) Repo() string {
	return spr.WOFRepo
}

// Path returns the relative path of the record.
func (spr *SQLiteStandardPlacesResult) Path() string {
	return spr.WOFPath
}

// URI always returns an empty string.
func (spr *SQLiteStandardPlacesResult) URI() string {
	return ""
}

// Latitude returns the mz:latitude.
func (spr *SQLiteStandardPlacesResult) Latitude() float64 {
	return spr.MZLatitude
}

// Longitude returns the mz:longitude.
func (spr *SQLiteStandardPlacesResult) Longitude() float64 {
	return spr.MZLongitude
}

// MinLatitude returns the mz:min_latitude.
func (spr *SQLiteStandardPlacesResult) MinLatitude() float64 {
	return spr.MZMinLatitude
}

// MinLongitude returns the mz:min_longitude.
func (spr *SQLiteStandardPlacesResult) MinLongitude() float64 {
	return spr.MZMinLongitude
}

// MaxLatitude returns the mz:max_latitude.
func (spr *SQLiteStandardPlacesResult) MaxLatitude() float64 {
	return spr.MZMaxLatitude
}

// MaxLongitude returns the mz:max_longitude.
func (spr *SQLiteStandardPlacesResult) MaxLongitude() float64 {
	return spr.MZMaxLongitude
}

// IsCurrent returns the mz:is_current existential flag.
func (spr *SQLiteStandardPlacesResult) IsCurrent() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsCurrent)
}

// IsCeased returns the mz:is_ceased existential flag.
func (spr *SQLiteStandardPlacesResult) IsCeased() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsCeased)
}

// IsDeprecated returns the mz:is_deprecated existential flag.
func (spr *SQLiteStandardPlacesResult) IsDeprecated() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsDeprecated)
}

// IsSuperseded returns the mz:is_superseded existential flag.
func (spr *SQLiteStandardPlacesResult) IsSuperseded() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsSuperseded)
}

// Inception returns the parsed edtf:inception date, or nil if it can not be parsed.
func (spr *SQLiteStandardPlacesResult) Inception() *edtf.EDTFDate {

	d, err := parser.ParseString(spr.EDTFInception)

	if err != nil {
		return nil
	}

	return d
}

// Cessation returns the parsed edtf:cessation date, or nil if it can not be parsed.
func (spr *SQLiteStandardPlacesResult) Cessation() *edtf.EDTFDate {

	d, err := parser.ParseString(spr.EDTFCessation)

	if err != nil {
		return nil
	}

	return d
}

// IsSuperseding returns the mz:is_superseding existential flag.
func (spr *SQLiteStandardPlacesResult) IsSuperseding() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsSuperseding)
}

// SupersededBy returns the wof:superseded_by IDs.
func (spr *SQLiteStandardPlacesResult) SupersededBy() []int64 {
	return spr.WOFSupersededBy
}

// Supersedes returns the wof:supersedes IDs.
func (spr *SQLiteStandardPlacesResult) Supersedes() []int64 {
	return spr.WOFSupersedes
}

// BelongsTo returns the wof:belongsto IDs.
func (spr *SQLiteStandardPlacesResult) BelongsTo() []int64 {
	return spr.WOFBelongsTo
}

// LastModified returns the wof:lastmodified timestamp.
func (spr *SQLiteStandardPlacesResult) LastModified() int64 {
	return spr.WOFLastModified
}

// RetrieveSPR queries 'spr_table' for the record with ID 'id' and alt label 'alt_label' and returns it as a
// `StandardPlacesResult`. It returns an error if the row is missing, can not be scanned or has invalid values.
func RetrieveSPR(ctx context.Context, spr_db *sql.DB, spr_table database_sql.Table, id int64, alt_label string) (wof_spr.StandardPlacesResult, error) {

	args := []any{
		id,
		alt_label,
	}

	spr_q := fmt.Sprintf(`SELECT 
		id, parent_id, name, placetype,
		inception, cessation,
		country, repo,
		latitude, longitude,
		min_latitude, min_longitude,
		max_latitude, max_longitude,
		is_current, is_deprecated, is_ceased,is_superseded, is_superseding,
		supersedes, superseded_by, belongsto,
		is_alt, alt_label,
		lastmodified
	FROM %s WHERE id = ? AND alt_label = ?`, spr_table.Name())

	row := spr_db.QueryRowContext(ctx, spr_q, args...)
	return RetrieveSPRWithRow(ctx, row)
}

// RetrieveSPRWithRow scans 'row', which must contain the columns selected by RetrieveSPR in that order, into a `StandardPlacesResult`.
func RetrieveSPRWithRow(ctx context.Context, row *sql.Row) (wof_spr.StandardPlacesResult, error) {
	return retrieveSPRWithScanner(ctx, row)
}

// RetrieveSPRWithRows scans the current row of 'rows', which must contain the columns selected by RetrieveSPR in that order, into a `StandardPlacesResult`.
func RetrieveSPRWithRows(ctx context.Context, rows *sql.Rows) (wof_spr.StandardPlacesResult, error) {
	return retrieveSPRWithScanner(ctx, rows)
}

// retrieveSPRWithScanner scans 'scanner', which must be a *sql.Row or *sql.Rows, into a `StandardPlacesResult`.
//
// We go to the trouble of all this indirection because neither *sql.Row nor *sql.Rows implement
// the sql.Scanner interface, which expects Scan(src any) error rather than Scan(dest ...any) error.
func retrieveSPRWithScanner(ctx context.Context, scanner any) (wof_spr.StandardPlacesResult, error) {

	switch scanner.(type) {
	case *sql.Row, *sql.Rows:
		// pass
	default:
		return nil, fmt.Errorf("Unsupported scanner")
	}

	var spr_id string
	var parent_id string
	var name string
	var placetype string
	var country string
	var repo string

	var inception string
	var cessation string

	var latitude float64
	var longitude float64
	var min_latitude float64
	var max_latitude float64
	var min_longitude float64
	var max_longitude float64

	var is_current int64
	var is_deprecated int64
	var is_ceased int64
	var is_superseded int64
	var is_superseding int64

	// These are stored as comma-separated lists of IDs
	var str_supersedes string
	var str_superseded_by string
	var str_belongs_to string

	// Postgres stores this as a boolean, SQLite and MySQL as 0 or 1
	var is_alt bool
	var alt_label string

	var lastmodified int64

	var scanner_err error

	switch scanner.(type) {
	case *sql.Rows:

		scanner_err = scanner.(*sql.Rows).Scan(
			&spr_id, &parent_id, &name, &placetype,
			&inception, &cessation,
			&country, &repo,
			&latitude, &longitude,
			&min_latitude, &min_longitude, &max_latitude, &max_longitude,
			&is_current, &is_deprecated, &is_ceased, &is_superseded, &is_superseding,
			&str_supersedes, &str_superseded_by, &str_belongs_to,
			&is_alt, &alt_label,
			&lastmodified,
		)

	default:

		scanner_err = scanner.(*sql.Row).Scan(
			&spr_id, &parent_id, &name, &placetype,
			&inception, &cessation,
			&country, &repo,
			&latitude, &longitude,
			&min_latitude, &min_longitude, &max_latitude, &max_longitude,
			&is_current, &is_deprecated, &is_ceased, &is_superseded, &is_superseding,
			&str_supersedes, &str_superseded_by, &str_belongs_to,
			&is_alt, &alt_label,
			&lastmodified,
		)
	}

	if scanner_err != nil {
		return nil, scanner_err
	}

	id, err := strconv.ParseInt(spr_id, 10, 64)

	if err != nil {
		return nil, err
	}

	uri_args := uri.NewDefaultURIArgs()

	if alt_label != "" {

		uri_args, err = uri.NewAlternateURIArgsFromAltLabel(alt_label)

		if err != nil {
			return nil, err
		}
	}

	path, err := uri.Id2RelPath(id, uri_args)

	if err != nil {
		return nil, err
	}

	_, err = parser.ParseString(inception)

	if err != nil {
		return nil, err
	}

	_, err = parser.ParseString(cessation)

	if err != nil {
		return nil, err
	}

	supersedes, err := stringToInt64(str_supersedes)

	if err != nil {
		return nil, err
	}

	superseded_by, err := stringToInt64(str_superseded_by)

	if err != nil {
		return nil, err
	}

	belongs_to, err := stringToInt64(str_belongs_to)

	if err != nil {
		return nil, err
	}

	s := &SQLiteStandardPlacesResult{
		WOFId:           spr_id,
		WOFParentId:     parent_id,
		WOFName:         name,
		WOFCountry:      country,
		WOFPlacetype:    placetype,
		MZLatitude:      latitude,
		MZLongitude:     longitude,
		MZMinLatitude:   min_latitude,
		MZMaxLatitude:   max_latitude,
		MZMinLongitude:  min_longitude,
		MZMaxLongitude:  max_longitude,
		MZIsCurrent:     is_current,
		MZIsDeprecated:  is_deprecated,
		MZIsCeased:      is_ceased,
		MZIsSuperseded:  is_superseded,
		MZIsSuperseding: is_superseding,
		WOFSupersedes:   supersedes,
		WOFSupersededBy: superseded_by,
		WOFBelongsTo:    belongs_to,
		WOFPath:         path,
		WOFRepo:         repo,
		WOFLastModified: lastmodified,
		EDTFInception:   inception,
		EDTFCessation:   cessation,
	}

	return s, nil
}

// existentialFlag returns the existential flag for 'i'; values other than 0 and 1 are unknown.
func existentialFlag(i int64) flags.ExistentialFlag {
	fl, _ := existential.NewKnownUnknownFlag(i)
	return fl
}

// stringToInt64 parses a comma-separated list of integers. A blank string yields an empty slice.
func stringToInt64(str string) ([]int64, error) {

	str = strings.Trim(str, " ")

	if str == "" {
		return []int64{}, nil
	}

	parts := strings.Split(str, ",")
	ints := make([]int64, len(parts))

	for idx, s := range parts {

		i, err := strconv.ParseInt(s, 10, 64)

		if err != nil {
			return nil, err
		}

		ints[idx] = i
	}

	return ints, nil
}
