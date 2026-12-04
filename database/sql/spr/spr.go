package spr

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/whosonfirst/go-whosonfirst/v4/flags"
	"github.com/whosonfirst/go-whosonfirst/v4/flags/existential"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v4/spr"
	"github.com/whosonfirst/go-whosonfirst/v4/uri"
)

// Results is a struct that implements the `whosonfirst/go-whosonfirst-spr.StandardPlacesResults`
// interface for returning a list of `StandardPlacesResults.StandardPlacesResults` instances.
type Results struct {
	wof_spr.StandardPlacesResults `json:",omitempty"`
	// Places are the list of `StandardPlacesResults.StandardPlacesResults` instances contained by the struct.
	Places []wof_spr.StandardPlacesResult `json:"places"`
}

// Results returns a list of `StandardPlacesResults.StandardPlacesResults` instances.
func (r *Results) Results() []wof_spr.StandardPlacesResult {
	return r.Places
}

// StandardPlacesResult is a struct that implements the `whosonfirst/go-whosonfirst-spr.StandardPlacesResult`
// interface for records stored in a  database and which have been indexed by the `whosonfirst/go-whosonfirst-sqlite-features`
// package.
type StandardPlacesResult struct {
	wof_spr.StandardPlacesResult `json:",omitempty"`
	WOFId                        string  `json:"wof:id"`
	WOFParentId                  string  `json:"wof:parent_id"`
	WOFName                      string  `json:"wof:name"`
	WOFCountry                   string  `json:"wof:country"`
	WOFPlacetype                 string  `json:"wof:placetype"`
	MZLatitude                   float64 `json:"mz:latitude"`
	MZLongitude                  float64 `json:"mz:longitude"`
	MZMinLatitude                float64 `json:"mz:min_latitude"`
	MZMinLongitude               float64 `json:"mz:min_longitude"`
	MZMaxLatitude                float64 `json:"mz:max_latitude"`
	MZMaxLongitude               float64 `json:"mz:max_longitude"`
	MZIsCurrent                  int64   `json:"mz:is_current"`
	MZIsDeprecated               int64   `json:"mz:is_deprecated"`
	MZIsCeased                   int64   `json:"mz:is_ceased"`
	MZIsSuperseded               int64   `json:"mz:is_superseded"`
	MZIsSuperseding              int64   `json:"mz:is_superseding"`
	EDTFInception                string  `json:"edtf:inception"`
	EDTFCessation                string  `json:"edtf:cessation"`
	WOFSupersedes                []int64 `json:"wof:supersedes"`
	WOFSupersededBy              []int64 `json:"wof:superseded_by"`
	WOFBelongsTo                 []int64 `json:"wof:belongsto"`
	WOFPath                      string  `json:"wof:path"`
	WOFRepo                      string  `json:"wof:repo"`
	WOFLastModified              int64   `json:"wof:lastmodified"`
}

// Id returns the wof:id of the record.
func (spr *StandardPlacesResult) Id() string {
	return spr.WOFId
}

// ParentId returns the wof:parent_id of the record.
func (spr *StandardPlacesResult) ParentId() string {
	return spr.WOFParentId
}

// Name returns the wof:name of the record.
func (spr *StandardPlacesResult) Name() string {
	return spr.WOFName
}

// Placetype returns the wof:placetype of the record.
func (spr *StandardPlacesResult) Placetype() string {
	return spr.WOFPlacetype
}

// Country returns the wof:country of the record.
func (spr *StandardPlacesResult) Country() string {
	return spr.WOFCountry
}

// Repo returns the wof:repo of the record.
func (spr *StandardPlacesResult) Repo() string {
	return spr.WOFRepo
}

// Path returns the relative path of the record's GeoJSON file, derived from its ID.
func (spr *StandardPlacesResult) Path() string {
	return spr.WOFPath
}

// URI always returns an empty string; no URI is stored for database-backed results.
func (spr *StandardPlacesResult) URI() string {
	return ""
}

// Latitude returns the mz:latitude of the record.
func (spr *StandardPlacesResult) Latitude() float64 {
	return spr.MZLatitude
}

// Longitude returns the mz:longitude of the record.
func (spr *StandardPlacesResult) Longitude() float64 {
	return spr.MZLongitude
}

// MinLatitude returns the mz:min_latitude of the record.
func (spr *StandardPlacesResult) MinLatitude() float64 {
	return spr.MZMinLatitude
}

// MinLongitude returns the mz:min_longitude of the record.
func (spr *StandardPlacesResult) MinLongitude() float64 {
	return spr.MZMinLongitude
}

// MaxLatitude returns the mz:max_latitude of the record.
func (spr *StandardPlacesResult) MaxLatitude() float64 {
	return spr.MZMaxLatitude
}

// MaxLongitude returns the mz:max_longitude of the record.
func (spr *StandardPlacesResult) MaxLongitude() float64 {
	return spr.MZMaxLongitude
}

// IsCurrent returns the mz:is_current value as an existential flag.
func (spr *StandardPlacesResult) IsCurrent() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsCurrent)
}

// IsCeased returns the mz:is_ceased value as an existential flag.
func (spr *StandardPlacesResult) IsCeased() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsCeased)
}

// IsDeprecated returns the mz:is_deprecated value as an existential flag.
func (spr *StandardPlacesResult) IsDeprecated() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsDeprecated)
}

// IsSuperseded returns the mz:is_superseded value as an existential flag.
func (spr *StandardPlacesResult) IsSuperseded() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsSuperseded)
}

// Inception parses and returns the edtf:inception date, or nil if it can not be parsed.
func (spr *StandardPlacesResult) Inception() *edtf.EDTFDate {

	d, err := parser.ParseString(spr.EDTFInception)

	if err != nil {
		return nil
	}

	return d
}

// Cessation parses and returns the edtf:cessation date, or nil if it can not be parsed.
func (spr *StandardPlacesResult) Cessation() *edtf.EDTFDate {

	d, err := parser.ParseString(spr.EDTFCessation)

	if err != nil {
		return nil
	}

	return d
}

// IsSuperseding returns the mz:is_superseding value as an existential flag.
func (spr *StandardPlacesResult) IsSuperseding() flags.ExistentialFlag {
	return existentialFlag(spr.MZIsSuperseding)
}

// SupersededBy returns the wof:superseded_by IDs of the record.
func (spr *StandardPlacesResult) SupersededBy() []int64 {
	return spr.WOFSupersededBy
}

// Supersedes returns the wof:supersedes IDs of the record.
func (spr *StandardPlacesResult) Supersedes() []int64 {
	return spr.WOFSupersedes
}

// BelongsTo returns the wof:belongsto IDs of the record.
func (spr *StandardPlacesResult) BelongsTo() []int64 {
	return spr.WOFBelongsTo
}

// LastModified returns the wof:lastmodified timestamp of the record.
func (spr *StandardPlacesResult) LastModified() int64 {
	return spr.WOFLastModified
}

// RetrieveSPR queries spr_table in spr_db for the row matching id and alt_label and returns it as a StandardPlacesResult.
// It returns an error if there is no matching row or the row can not be scanned or parsed.
func RetrieveSPR(ctx context.Context, spr_db *sql.DB, spr_table database_sql.Table, id int64, alt_label string) (wof_spr.StandardPlacesResult, error) {

	args := []any{
		id,
		alt_label,
	}

	// supersedes and superseding need to be added here pending
	// https://github.com/whosonfirst/go-whosonfirst-sqlite-features/issues/14

	db_driver := database_sql.Driver(spr_db)

	var q string

	switch db_driver {
	case database_sql.POSTGRES_DRIVER:

		q = fmt.Sprintf(`SELECT 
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
		FROM %s WHERE id = $1 AND alt_label = $2`, spr_table.Name())

	default:

		q = fmt.Sprintf(`SELECT 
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
	}

	row := spr_db.QueryRowContext(ctx, q, args...)
	return RetrieveSPRWithRow(ctx, row)
}

// RetrieveSPRWithRow scans row, which must have been selected with the columns used by RetrieveSPR, into a StandardPlacesResult.
func RetrieveSPRWithRow(ctx context.Context, row *sql.Row) (wof_spr.StandardPlacesResult, error) {
	return retrieveSPRWithScanner(ctx, row)
}

// RetrieveSPRWithRows scans the current row of rows, which must have been selected with the columns used by RetrieveSPR,
// into a StandardPlacesResult. The caller is responsible for calling rows.Next.
func RetrieveSPRWithRows(ctx context.Context, rows *sql.Rows) (wof_spr.StandardPlacesResult, error) {
	return retrieveSPRWithScanner(ctx, rows)
}

// We go to the trouble of all this indirection because neither *sql.Row or *sql.Rows implement
// the sql.Scanner interface.
// The latter expects: Scan(src interface{}) error
// But the former pxpect: Scan(src ...interface{}) error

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

	var inception string
	var cessation string

	var country string
	var repo string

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

	// supersedes and superseding and belongsto need to be added here pending
	// https://github.com/whosonfirst/go-whosonfirst-sqlite-features/issues/14

	var str_supersedes string
	var str_superseded_by string
	var str_belongs_to string

	var is_alt bool
	var alt_label string

	var lastmodified int64

	// supersedes and superseding need to be added here pending
	// https://github.com/whosonfirst/go-whosonfirst-sqlite-features/issues/14

	var scanner_err error

	switch scanner.(type) {
	case *sql.Rows:

		scanner_err = scanner.(*sql.Rows).Scan(
			&spr_id, &parent_id, &name, &placetype,
			&inception, &cessation,
			&country, &repo,
			&latitude, &longitude,
			&min_latitude, &max_latitude, &min_longitude, &max_longitude,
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
			&min_latitude, &max_latitude, &min_longitude, &max_longitude,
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

	path, err := uri.Id2RelPath(id)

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

	s := &StandardPlacesResult{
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

func existentialFlag(i int64) flags.ExistentialFlag {
	fl, _ := existential.NewKnownUnknownFlag(i)
	return fl
}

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
