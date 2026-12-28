package filter

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/whosonfirst/go-sanitize"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/date"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/existential"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
)

// sanitizeOpts are the options used to sanitize input strings.
var sanitizeOpts *sanitize.Options

func init() {
	sanitizeOpts = sanitize.DefaultOptions()
}

// SPRInputs defines the string and integer values used to create an SPRFilter with NewSPRFilterFromInputs.
type SPRInputs struct {
	// Placetypes are placetype names; each may be a comma-separated list.
	Placetypes []string
	// IsCurrent are the accepted "is current" existential flag values.
	IsCurrent []int64
	// IsCeased are the accepted "is ceased" existential flag values.
	IsCeased []int64
	// IsDeprecated are the accepted "is deprecated" existential flag values.
	IsDeprecated []int64
	// IsSuperseded are the accepted "is superseded" existential flag values.
	IsSuperseded []int64
	// IsSuperseding are the accepted "is superseding" existential flag values.
	IsSuperseding []int64
	// Geometries selects the geometries to match: "all", "alt" (or "alternate") or "default". Only the first value is used.
	Geometries []string
	// AlternateGeometries are alternate geometry labels; each may be a comma-separated list.
	AlternateGeometries []string
	// InceptionDate is an EDTF date string to match inception dates against.
	InceptionDate string
	// CessationDate is an EDTF date string to match cessation dates against.
	CessationDate string
}

// SPRFilter is a spatial.Filter that tests SPR properties against collections of flags.
type SPRFilter struct {
	// Filter is embedded to satisfy the interface; it is never set.
	spatial.Filter
	// Placetypes are the accepted placetype flags.
	Placetypes []flags.PlacetypeFlag
	// Current are the accepted "is current" flags.
	Current []flags.ExistentialFlag
	// Deprecated are the accepted "is deprecated" flags.
	Deprecated []flags.ExistentialFlag
	// Ceased are the accepted "is ceased" flags.
	Ceased []flags.ExistentialFlag
	// Superseded are the accepted "is superseded" flags.
	Superseded []flags.ExistentialFlag
	// Superseding are the accepted "is superseding" flags.
	Superseding []flags.ExistentialFlag
	// AlternateGeometry determines whether alternate and/or default geometries are accepted.
	AlternateGeometry flags.AlternateGeometryFlag
	// AlternateGeometries are the accepted alternate geometry labels.
	AlternateGeometries []flags.AlternateGeometryFlag
	// InceptionDate is the flag that inception dates are matched against.
	InceptionDate flags.DateFlag
	// CessationDate is the flag that cessation dates are matched against.
	CessationDate flags.DateFlag
}

// MatchesInception returns true if the inception date flag matches the filter's inception date.
func (f *SPRFilter) MatchesInception(fl flags.DateFlag) bool {

	return f.InceptionDate.MatchesAny(fl)
}

// MatchesCessation returns true if the cessation date flag matches the filter's cessation date.
func (f *SPRFilter) MatchesCessation(fl flags.DateFlag) bool {

	return f.CessationDate.MatchesAny(fl)
}

// HasPlacetypes returns true if the placetype flag matches any of the filter's placetypes.
func (f *SPRFilter) HasPlacetypes(fl flags.PlacetypeFlag) bool {

	for _, p := range f.Placetypes {

		if p.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// IsCurrent returns true if the flag matches any of the filter's "is current" flags.
func (f *SPRFilter) IsCurrent(fl flags.ExistentialFlag) bool {

	for _, e := range f.Current {

		if e.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// IsDeprecated returns true if the flag matches any of the filter's "is deprecated" flags.
func (f *SPRFilter) IsDeprecated(fl flags.ExistentialFlag) bool {

	for _, e := range f.Deprecated {

		if e.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// IsCeased returns true if the flag matches any of the filter's "is ceased" flags.
func (f *SPRFilter) IsCeased(fl flags.ExistentialFlag) bool {

	for _, e := range f.Ceased {

		if e.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// IsSuperseded returns true if the flag matches any of the filter's "is superseded" flags.
func (f *SPRFilter) IsSuperseded(fl flags.ExistentialFlag) bool {

	for _, e := range f.Superseded {

		if e.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// IsSuperseding returns true if the flag matches any of the filter's "is superseding" flags.
func (f *SPRFilter) IsSuperseding(fl flags.ExistentialFlag) bool {

	for _, e := range f.Superseding {

		if e.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// IsAlternateGeometry returns true if the flag matches the filter's AlternateGeometry flag.
func (f *SPRFilter) IsAlternateGeometry(fl flags.AlternateGeometryFlag) bool {

	return f.AlternateGeometry.MatchesAny(fl)
}

// HasAlternateGeometry returns true if the flag matches any of the filter's AlternateGeometries flags.
func (f *SPRFilter) HasAlternateGeometry(fl flags.AlternateGeometryFlag) bool {

	for _, a := range f.AlternateGeometries {

		if a.MatchesAny(fl) {
			return true
		}
	}

	return false
}

// NewSPRInputs returns a new SPRInputs with all fields empty. The error is always nil.
func NewSPRInputs() (*SPRInputs, error) {

	i := SPRInputs{
		Placetypes:          make([]string, 0),
		IsCurrent:           make([]int64, 0),
		IsDeprecated:        make([]int64, 0),
		IsCeased:            make([]int64, 0),
		IsSuperseded:        make([]int64, 0),
		IsSuperseding:       make([]int64, 0),
		Geometries:          make([]string, 0),
		AlternateGeometries: make([]string, 0),
		InceptionDate:       "",
		CessationDate:       "",
	}

	return &i, nil
}

// NewSPRFilter returns a new SPRFilter whose flags are all "null" flags and so match any value.
func NewSPRFilter() (*SPRFilter, error) {

	null_pt, _ := placetypes.NewNullFlag()
	null_ex, _ := existential.NewNullFlag()
	null_alt, _ := geometry.NewNullAlternateGeometryFlag()
	null_dt, _ := date.NewNullDateFlag()

	col_pt := []flags.PlacetypeFlag{null_pt}
	col_ex := []flags.ExistentialFlag{null_ex}
	col_alt := []flags.AlternateGeometryFlag{null_alt}

	f := SPRFilter{
		Placetypes:          col_pt,
		Current:             col_ex,
		Deprecated:          col_ex,
		Ceased:              col_ex,
		Superseded:          col_ex,
		Superseding:         col_ex,
		AlternateGeometry:   null_alt,
		AlternateGeometries: col_alt,
		InceptionDate:       null_dt,
		CessationDate:       null_dt,
	}

	return &f, nil
}

// NewSPRFilterFromInputs returns a new filter using the non-empty values in "inputs"; empty values match anything.
// It returns an error if any value cannot be parsed in to a flag.
func NewSPRFilterFromInputs(inputs *SPRInputs) (spatial.Filter, error) {

	f, err := NewSPRFilter()

	if err != nil {
		return nil, err
	}

	if len(inputs.Placetypes) != 0 {

		possible, err := placetypeFlags(inputs.Placetypes)

		if err != nil {
			return nil, err
		}

		f.Placetypes = possible
	}

	if inputs.InceptionDate != "" {

		fl, err := date.NewEDTFDateFlag(inputs.InceptionDate)

		if err != nil {
			return nil, err
		}

		f.InceptionDate = fl
	}

	if inputs.CessationDate != "" {

		fl, err := date.NewEDTFDateFlag(inputs.CessationDate)

		if err != nil {
			return nil, err
		}

		f.CessationDate = fl
	}

	if len(inputs.IsCurrent) != 0 {

		possible, err := existentialFlags(inputs.IsCurrent)

		if err != nil {
			return nil, err
		}

		f.Current = possible
	}

	if len(inputs.IsDeprecated) != 0 {

		possible, err := existentialFlags(inputs.IsDeprecated)

		if err != nil {
			return nil, err
		}

		f.Deprecated = possible
	}

	if len(inputs.IsCeased) != 0 {

		possible, err := existentialFlags(inputs.IsCeased)

		if err != nil {
			return nil, err
		}

		f.Ceased = possible
	}

	if len(inputs.IsSuperseded) != 0 {

		possible, err := existentialFlags(inputs.IsSuperseded)

		if err != nil {
			return nil, err
		}

		f.Superseded = possible
	}

	if len(inputs.IsSuperseding) != 0 {

		possible, err := existentialFlags(inputs.IsSuperseding)

		if err != nil {
			return nil, err
		}

		f.Superseding = possible
	}

	if len(inputs.Geometries) != 0 {

		geoms := inputs.Geometries[0]

		switch geoms {
		case "all":
			// pass
		case "alt", "alternate":

			af, err := geometry.NewIsAlternateGeometryFlag(true)

			if err != nil {
				return nil, fmt.Errorf("Failed to create alternate geometry flag, %v", err)
			}

			f.AlternateGeometry = af

		case "default":

			af, err := geometry.NewIsAlternateGeometryFlag(false)

			if err != nil {
				return nil, fmt.Errorf("Failed to create alternate geometry flag, %v", err)
			}

			f.AlternateGeometry = af

		default:
			return nil, fmt.Errorf("Invalid geometries flag, '%v'", geoms)
		}

	}

	if len(inputs.AlternateGeometries) != 0 {

		possible, err := hasAlternateGeometryFlags(inputs.AlternateGeometries)

		if err != nil {
			return nil, err
		}

		f.AlternateGeometries = possible
	}

	return f, nil
}

// dateFlags returns an EDTF date flag for each date in the comma-separated lists in inputs.
func dateFlags(inputs []string) ([]flags.DateFlag, error) {

	possible := make([]flags.DateFlag, 0)

	for _, raw := range inputs {

		candidates, err := stringList(raw, ",")

		if err != nil {
			return nil, err
		}

		for _, edtf_str := range candidates {

			fl, err := date.NewEDTFDateFlag(edtf_str)

			if err != nil {
				return nil, err
			}

			possible = append(possible, fl)
		}
	}

	return possible, nil
}

// placetypeFlags returns a placetype flag for each name in the comma-separated lists in inputs.
func placetypeFlags(inputs []string) ([]flags.PlacetypeFlag, error) {

	possible := make([]flags.PlacetypeFlag, 0)

	for _, raw := range inputs {

		candidates, err := stringList(raw, ",")

		if err != nil {
			return nil, err
		}

		for _, pt := range candidates {

			fl, err := placetypes.NewPlacetypeFlag(pt)

			if err != nil {
				return nil, err
			}

			possible = append(possible, fl)
		}
	}

	return possible, nil
}

// existentialFlags returns a "known unknown" existential flag for each value in inputs.
func existentialFlags(inputs []int64) ([]flags.ExistentialFlag, error) {

	possible := make([]flags.ExistentialFlag, 0)

	for _, i := range inputs {

		fl, err := existential.NewKnownUnknownFlag(i)

		if err != nil {
			return nil, err
		}

		possible = append(possible, fl)
	}

	return possible, nil
}

// hasAlternateGeometryFlags returns an alternate geometry flag for each label in the comma-separated lists in input.
func hasAlternateGeometryFlags(input []string) ([]flags.AlternateGeometryFlag, error) {

	possible := make([]flags.AlternateGeometryFlag, 0)

	for _, raw := range input {

		candidates, err := stringList(raw, ",")

		if err != nil {
			return nil, err
		}

		for _, alt_label := range candidates {

			uri_str := geometry.DummyAlternateGeometryURIWithLabel(alt_label)

			fl, err := geometry.NewAlternateGeometryFlag(uri_str)

			if err != nil {
				return nil, err
			}

			possible = append(possible, fl)
		}
	}

	return possible, nil
}

// stringList sanitizes raw and splits it on sep, trimming spaces and omitting empty elements.
func stringList(raw string, sep string) ([]string, error) {

	str, err := sanitize.SanitizeString(raw, sanitizeOpts)

	if err != nil {
		return nil, err
	}

	str_list := make([]string, 0)

	str = strings.Trim(str, " ")

	for str_i := range strings.SplitSeq(str, sep) {

		str_i = strings.Trim(str_i, " ")

		if str_i == "" {
			continue
		}

		str_list = append(str_list, str_i)
	}

	return str_list, nil
}

// int64List is like stringList but parses each element as a base 10 integer.
func int64List(raw string, sep string) ([]int64, error) {

	str, err := sanitize.SanitizeString(raw, sanitizeOpts)

	if err != nil {
		return nil, err
	}

	int64_list := make([]int64, 0)

	str = strings.Trim(str, " ")

	for str_i := range strings.SplitSeq(str, sep) {

		str_i = strings.Trim(str_i, " ")

		if str_i == "" {
			continue
		}

		i, err := strconv.ParseInt(str_i, 10, 64)

		if err != nil {
			return nil, err
		}

		int64_list = append(int64_list, i)
	}

	return int64_list, nil
}
