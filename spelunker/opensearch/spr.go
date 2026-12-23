package opensearch

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/common"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/existential"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// SpelunkerRecordSPR implements the `go-whosonfirst/v5/spr.StandardPlacesResult` interface for Who's On First records stored in an OpenSearch index.
type SpelunkerRecordSPR struct {
	// StandardPlacesResult is the embedded interface that `SpelunkerRecordSPR` satisfies; it is not assigned.
	wof_spr.StandardPlacesResult

	// The problem with this is that we can't use it with api/spr.go
	// endpoint if it is using the Spelunker interface GetSPRWithId
	// method.

	// props is the JSON-encoded properties of the indexed record.
	props []byte
}

// SpelunkerStandardPlacesResults implements the `go-whosonfirst/v5/spr.StandardPlacesResults` interface for Who's On First records stored in an OpenSearch index.
type SpelunkerStandardPlacesResults struct {
	// StandardPlacesResults is the embedded interface that `SpelunkerStandardPlacesResults` satisfies; it is not assigned.
	wof_spr.StandardPlacesResults
	// results is the list of records returned by Results.
	results []wof_spr.StandardPlacesResult
}

// Results returns the list of `go-whosonfirst/v5/spr.StandardPlacesResult` instances stored in 'r'.
func (r *SpelunkerStandardPlacesResults) Results() []wof_spr.StandardPlacesResult {
	return r.results
}

// NewSpelunkerStandardPlacesResults returns a new `go-whosonfirst/v5/spr.StandardPlacesResults` instance for 'results'.
func NewSpelunkerStandardPlacesResults(results []wof_spr.StandardPlacesResult) wof_spr.StandardPlacesResults {

	r := &SpelunkerStandardPlacesResults{
		results: results,
	}

	return r
}

// NewSpelunkerRecordSPR returns a new `go-whosonfirst/v5/spr.StandardPlacesResult` instance derived from 'props'.
// 'props' is not validated and the error is always nil.
func NewSpelunkerRecordSPR(props []byte) (wof_spr.StandardPlacesResult, error) {

	s := &SpelunkerRecordSPR{
		props: props,
	}

	return s, nil
}

// Id returns the unique ID of the place result.
func (s *SpelunkerRecordSPR) Id() string {
	return gjson.GetBytes(s.props, "wof:id").String()
}

// ParentId returns the unique parent ID of the place result.
func (s *SpelunkerRecordSPR) ParentId() string {
	return gjson.GetBytes(s.props, "wof:parent_id").String()
}

// Name returns the name of the place result.
func (s *SpelunkerRecordSPR) Name() string {
	return gjson.GetBytes(s.props, "wof:name").String()
}

// Placetype returns the Who's On First placetype of the place result.
func (s *SpelunkerRecordSPR) Placetype() string {
	return gjson.GetBytes(s.props, "wof:placetype").String()
}

// Country returns the two-letter country code of the place result.
func (s *SpelunkerRecordSPR) Country() string {
	return gjson.GetBytes(s.props, "wof:country").String()
}

// Repo returns the (Git) repository name where the source record for the place result is stored.
func (s *SpelunkerRecordSPR) Repo() string {
	return gjson.GetBytes(s.props, "wof:repo").String()
}

// Path returns the relative path for the Who's On First record associated with the place result.
func (s *SpelunkerRecordSPR) Path() string {

	id := gjson.GetBytes(s.props, "wof:id").Int()
	path, _ := uri.Id2RelPath(id)
	return path
}

// URI returns the same value as Path: a relative path rather than a fully-qualified URI.
func (s *SpelunkerRecordSPR) URI() string {
	return s.Path()
}

// Inception returns the EDTF inception date of the place result, or an unknown date if it can not be parsed.
func (s *SpelunkerRecordSPR) Inception() *edtf.EDTFDate {
	return s.edtfDate("edtf:inception")
}

// Cessation returns the EDTF cessation date of the place result, or an unknown date if it can not be parsed.
func (s *SpelunkerRecordSPR) Cessation() *edtf.EDTFDate {
	return s.edtfDate("edtf:cessation")
}

// Latitude returns the latitude for the principal centroid (typically "label") of the place result.
func (s *SpelunkerRecordSPR) Latitude() float64 {
	return gjson.GetBytes(s.props, "geom:latitude").Float()
}

// Longitude returns the longitude for the principal centroid (typically "label") of the place result.
func (s *SpelunkerRecordSPR) Longitude() float64 {
	return gjson.GetBytes(s.props, "geom:longitude").Float()
}

// MinLatitude returns the minimum latitude of the bounding box of the place result.
func (s *SpelunkerRecordSPR) MinLatitude() float64 {
	return s.bbox(1)
}

// MinLongitude returns the minimum longitude of the bounding box of the place result.
func (s *SpelunkerRecordSPR) MinLongitude() float64 {
	return s.bbox(0)
}

// MaxLatitude returns the maximum latitude of the bounding box of the place result.
func (s *SpelunkerRecordSPR) MaxLatitude() float64 {
	return s.bbox(3)
}

// MaxLongitude returns the maximum longitude of the bounding box of the place result.
func (s *SpelunkerRecordSPR) MaxLongitude() float64 {
	return s.bbox(2)
}

// bbox returns the value at 'idx' of the "min_x,min_y,max_x,max_y" `geom:bbox` property,
// or 0 if the property is missing or malformed.
func (s *SpelunkerRecordSPR) bbox(idx int) float64 {

	parts := strings.Split(gjson.GetBytes(s.props, "geom:bbox").String(), ",")

	if len(parts) != 4 {
		return 0
	}

	v, err := strconv.ParseFloat(strings.TrimSpace(parts[idx]), 64)

	if err != nil {
		return 0
	}

	return v
}

// IsCurrent returns the Who's On First "existential" flag denoting whether the place result is "current" or not,
// derived from the "mz:is_current" property. A missing property is treated as 0 (not current).
func (s *SpelunkerRecordSPR) IsCurrent() flags.ExistentialFlag {
	fl_i := gjson.GetBytes(s.props, "mz:is_current").Int()
	return s.existentialFlag(fl_i)
}

// IsCeased returns the Who's On First "existential" flag denoting whether the place result is "ceased" or not,
// derived from the "edtf:cessation" property.
func (s *SpelunkerRecordSPR) IsCeased() flags.ExistentialFlag {

	fl_i := int64(0)

	r := gjson.GetBytes(s.props, "edtf:cessation")

	if r.Exists() {

		switch r.String() {
		case edtf.UNKNOWN, edtf.UNKNOWN_2012:
			fl_i = -1
		case edtf.OPEN, edtf.OPEN_2012:
			fl_i = 0
		default:
			fl_i = 1
		}
	}

	return s.existentialFlag(fl_i)
}

// IsDeprecated returns the Who's On First "existential" flag denoting whether the place result is deprecated
// (has a non-empty "edtf:deprecated" property) or not.
func (s *SpelunkerRecordSPR) IsDeprecated() flags.ExistentialFlag {

	fl_i := int64(0)

	r := gjson.GetBytes(s.props, "edtf:deprecated")

	if r.Exists() && r.String() != "" {
		fl_i = 1
	}

	return s.existentialFlag(fl_i)
}

// IsSuperseded returns the Who's On First "existential" flag denoting whether the place result has been superseded.
func (s *SpelunkerRecordSPR) IsSuperseded() flags.ExistentialFlag {

	fl_i := int64(0)

	if len(s.SupersededBy()) > 0 {
		fl_i = 1
	}

	return s.existentialFlag(fl_i)
}

// IsSuperseding returns the Who's On First "existential" flag denoting whether the place result supersedes other records.
func (s *SpelunkerRecordSPR) IsSuperseding() flags.ExistentialFlag {

	fl_i := int64(0)

	if len(s.Supersedes()) > 0 {
		fl_i = 1
	}

	return s.existentialFlag(fl_i)
}

// SupersededBy returns the list of Who's On First IDs that supersede the place result.
func (s *SpelunkerRecordSPR) SupersededBy() []int64 {

	return s.gatherIds("wof:superseded_by")
}

// Supersedes returns the list of Who's On First IDs that are superseded by the place result.
func (s *SpelunkerRecordSPR) Supersedes() []int64 {

	return s.gatherIds("wof:supersedes")
}

// BelongsTo returns the list of Who's On First IDs that are ancestors of the place result.
func (s *SpelunkerRecordSPR) BelongsTo() []int64 {

	return s.gatherIds("wof:belongsto")
}

// LastModified returns the Unix timestamp indicating when the place result was last modified.
func (s *SpelunkerRecordSPR) LastModified() int64 {

	return gjson.GetBytes(s.props, "wof:lastmodified").Int()
}

// edtfDate parses the EDTF date string in the property 'path', returning an unknown date on failure.
func (s *SpelunkerRecordSPR) edtfDate(path string) *edtf.EDTFDate {

	str_dt := gjson.GetBytes(s.props, path).String()
	dt, err := parser.ParseString(str_dt)

	if err != nil {
		slog.Error("Failed to parse date", "id", s.Id(), "path", path, "date", str_dt, "error", err)
		return s.unknownEDTF()
	}

	return dt
}

// unknownEDTF returns an `edtf.EDTFDate` representing an unknown date.
func (s *SpelunkerRecordSPR) unknownEDTF() *edtf.EDTFDate {

	sp := common.UnknownDateSpan()

	d := &edtf.EDTFDate{
		Start:   sp.Start,
		End:     sp.End,
		EDTF:    edtf.UNKNOWN,
		Level:   -1,
		Feature: "Unknown",
	}

	return d
}

// existentialFlag returns the existential flag for 'fl_i', or a null flag if one can not be created.
func (s *SpelunkerRecordSPR) existentialFlag(fl_i int64) flags.ExistentialFlag {

	fl, err := existential.NewKnownUnknownFlag(fl_i)

	if err != nil {
		fl, _ = existential.NewNullFlag()
	}

	return fl
}

// gatherIds returns the list of integer IDs in the property 'path', which is empty if the property is missing.
func (s *SpelunkerRecordSPR) gatherIds(path string) []int64 {

	ids := make([]int64, 0)

	r := gjson.GetBytes(s.props, path)

	if !r.Exists() {
		return ids
	}

	ra := r.Array()
	count := len(ra)

	if count == 0 {
		return ids
	}

	ids = make([]int64, count)

	for idx, a := range ra {
		ids[idx] = a.Int()
	}

	return ids
}
