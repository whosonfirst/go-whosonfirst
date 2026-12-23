package date

/*

This package is not stable yet. Specifically:

* There is no way to define custom ranges (inner, outer) or operations (contains, intersects)
* As of this writing everything is (outer, intersects)
* Open-ended queries (things like 2020/ or 2020/.. or /2019) don't work - this is caused by
  the describeRange method returning nil (if a edtf.Timestamp is nil) and the various methods
  for operating on dates returning nil in kind. This isn't a feature, it just hasn't been
  attended to yet

*/

import (
	"slices"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
)

// CONTAINS is a matching mode where the flag's range must contain the other range.
const CONTAINS int = 0

// INTERSECTS is a matching mode where the flag's range need only overlap the other range.
const INTERSECTS int = 1

// INNER is a boundary type that compares the inner range (see InnerRange) of dates.
const INNER int = 0

// OUTER is a boundary type that compares the outer range (see OuterRange) of dates.
const OUTER int = 1

// EDTFDateFlag is a DateFlag backed by an EDTF date. Flags created by this package match using
// the INTERSECTS mode and OUTER boundary.
type EDTFDateFlag struct {
	// DateFlag is the embedded interface; it is left nil and its methods are implemented by EDTFDateFlag.
	flags.DateFlag
	// date is the parsed EDTF date.
	date *edtf.EDTFDate
	// mode is the matching mode, CONTAINS or INTERSECTS.
	mode int
	// boundary is the range to compare, INNER or OUTER.
	boundary int
}

// NewEDTFDateFlagsArray returns a flag for each EDTF string in 'names', or the first error encountered.
func NewEDTFDateFlagsArray(names ...string) ([]flags.DateFlag, error) {

	pt_flags := make([]flags.DateFlag, 0)

	for _, name := range names {

		fl, err := NewEDTFDateFlag(name)

		if err != nil {
			return nil, err
		}

		pt_flags = append(pt_flags, fl)
	}

	return pt_flags, nil
}

// NewEDTFDateFlag parses 'edtf_str' as an EDTF date and returns a flag for it, or an error if parsing fails.
func NewEDTFDateFlag(edtf_str string) (flags.DateFlag, error) {

	d, err := parser.ParseString(edtf_str)

	if err != nil {
		return nil, err
	}

	return NewEDTFDateFlagWithDate(d)
}

// NewEDTFDateFlagWithDate returns a flag for the EDTF date 'd'. The error is always nil.
func NewEDTFDateFlagWithDate(d *edtf.EDTFDate) (flags.DateFlag, error) {

	fl := EDTFDateFlag{
		date:     d,
		mode:     INTERSECTS,
		boundary: OUTER,
	}

	return &fl, nil
}

// InnerRange returns the Unix timestamps of the upper bound of the date's start and the lower bound of its end.
// Either value is nil if the corresponding timestamp is open or unknown.
func (fl *EDTFDateFlag) InnerRange() (*int64, *int64) {

	start_ts := fl.date.Start.Upper.Timestamp
	end_ts := fl.date.End.Lower.Timestamp

	return fl.describeRange(start_ts, end_ts)
}

// OuterRange returns the Unix timestamps of the lower bound of the date's start and the upper bound of its end.
// Either value is nil if the corresponding timestamp is open or unknown.
func (fl *EDTFDateFlag) OuterRange() (*int64, *int64) {

	start_ts := fl.date.Start.Lower.Timestamp
	end_ts := fl.date.End.Upper.Timestamp

	return fl.describeRange(start_ts, end_ts)
}

// describeRange returns the Unix timestamps of 'start_ts' and 'end_ts', using nil for either that is nil.
func (fl *EDTFDateFlag) describeRange(start_ts *edtf.Timestamp, end_ts *edtf.Timestamp) (*int64, *int64) {

	if start_ts != nil && end_ts != nil {
		start := start_ts.Unix()
		end := end_ts.Unix()
		return &start, &end
	}

	if start_ts != nil {
		start := start_ts.Unix()
		return &start, nil
	}

	if end_ts != nil {
		end := end_ts.Unix()
		return nil, &end
	}

	return nil, nil
}

// MatchesAny returns true if the flag's outer range intersects the outer range of any of 'others'.
// Flags with open-ended ranges never match.
func (fl *EDTFDateFlag) MatchesAny(others ...flags.DateFlag) bool {

	return slices.ContainsFunc(others, fl.matches)
}

// MatchesAll returns true if the flag's outer range intersects the outer range of every one of 'others' (or there are none).
// Flags with open-ended ranges never match.
func (fl *EDTFDateFlag) MatchesAll(others ...flags.DateFlag) bool {

	matches := 0

	for _, o := range others {

		if fl.matches(o) {
			matches += 1
		}

	}

	if matches == len(others) {
		return true
	}

	return false
}

// matches compares the flag with 'o' according to the flag's boundary and mode.
func (fl *EDTFDateFlag) matches(o flags.DateFlag) bool {

	switch fl.boundary {
	case INNER:
		switch fl.mode {
		case INTERSECTS:
			return fl.intersectsInner(o)
		default:
			return fl.containsInner(o)
		}
	default:
		switch fl.mode {
		case INTERSECTS:
			return fl.intersectsOuter(o)
		default:
			return fl.containsOuter(o)
		}
	}
}

// containsInner returns true if the flag's inner range contains that of 'o'. It returns false if any bound is nil.
func (fl *EDTFDateFlag) containsInner(o flags.DateFlag) bool {

	start, end := fl.InnerRange()
	o_start, o_end := o.InnerRange()

	if start == nil || end == nil {
		return false
	}

	if o_start == nil || o_end == nil {
		return false
	}

	return fl.contains(*start, *end, *o_start, *o_end)
}

// containsOuter returns true if the flag's outer range contains that of 'o'. It returns false if any bound is nil.
func (fl *EDTFDateFlag) containsOuter(o flags.DateFlag) bool {

	start, end := fl.OuterRange()
	o_start, o_end := o.OuterRange()

	if start == nil || end == nil {
		return false
	}

	if o_start == nil || o_end == nil {
		return false
	}

	return fl.contains(*start, *end, *o_start, *o_end)
}

// contains returns true if the range 'start' to 'end' encloses the range 'o_start' to 'o_end' (bounds are inclusive).
func (fl *EDTFDateFlag) contains(start int64, end int64, o_start int64, o_end int64) bool {

	if start > o_start {
		return false
	}

	if end < o_end {
		return false
	}

	return true
}

// intersectsInner returns true if the flag's inner range overlaps that of 'o'. It returns false if any bound is nil.
func (fl *EDTFDateFlag) intersectsInner(o flags.DateFlag) bool {

	start, end := fl.InnerRange()
	o_start, o_end := o.InnerRange()

	if start == nil || end == nil {
		return false
	}

	if o_start == nil || o_end == nil {
		return false
	}

	return fl.intersects(*start, *end, *o_start, *o_end)
}

// intersectsOuter returns true if the flag's outer range overlaps that of 'o'. It returns false if any bound is nil.
func (fl *EDTFDateFlag) intersectsOuter(o flags.DateFlag) bool {

	start, end := fl.OuterRange()
	o_start, o_end := o.OuterRange()

	if start == nil || end == nil {
		return false
	}

	if o_start == nil || o_end == nil {
		return false
	}

	return fl.intersects(*start, *end, *o_start, *o_end)
}

// intersects returns true if the range 'start' to 'end' overlaps the range 'o_start' to 'o_end' (bounds are inclusive).
func (fl *EDTFDateFlag) intersects(start int64, end int64, o_start int64, o_end int64) bool {

	if o_start > end {
		return false
	}

	if o_end < start {
		return false
	}

	return true
}

// String returns the flag's EDTF string.
func (fl *EDTFDateFlag) String() string {
	return fl.date.EDTF
}
