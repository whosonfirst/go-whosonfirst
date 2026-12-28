package strategy

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
)

// InputsFilter is optionally implemented by a Strategy that changes which records the resolver accepts as candidates.
type InputsFilter interface {
	// FilterInputs returns the query filters to use in place of 'inputs', which may be nil and must not be modified.
	FilterInputs(inputs *filter.SPRInputs) *filter.SPRInputs
}

// CandidateOptions implements `InputsFilter` for the built-in strategies. By default the resolver excludes superseded
// records and records which are not current. Custom strategies may embed it.
type CandidateOptions struct {
	// IncludeSuperseded allows superseded records to be candidates, whether or not they are current.
	IncludeSuperseded bool
	// IncludeNotCurrent allows records which are not current to be candidates. Deprecated and superseded records are
	// still excluded.
	IncludeNotCurrent bool
}

// newCandidateOptions reads the `include-superseded` and `include-not-current` query parameters of 'uri'.
func newCandidateOptions(uri string) (CandidateOptions, error) {

	opts := CandidateOptions{}

	u, err := url.Parse(uri)

	if err != nil {
		return opts, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	params := map[string]*bool{
		"include-superseded":  &opts.IncludeSuperseded,
		"include-not-current": &opts.IncludeNotCurrent,
	}

	for name, target := range params {

		if !q.Has(name) {
			continue
		}

		v, err := strconv.ParseBool(q.Get(name))

		if err != nil {
			return opts, fmt.Errorf("Invalid %s value, %w", name, err)
		}

		*target = v
	}

	return opts, nil
}

// FilterInputs implements `InputsFilter`. Flags already set in 'inputs' take precedence over the options.
func (o CandidateOptions) FilterInputs(inputs *filter.SPRInputs) *filter.SPRInputs {

	f := filter.SPRInputs{}

	if inputs != nil {
		f = *inputs
	}

	if o.IncludeSuperseded && len(f.IsSuperseded) == 0 {
		f.IsSuperseded = []int64{-1, 0, 1}
	}

	if o.IncludeNotCurrent && len(f.IsCurrent) == 0 {
		f.IsCurrent = []int64{-1, 0, 1}
	}

	return &f
}
