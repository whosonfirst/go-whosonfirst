package date

import (
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
)

// NullDateFlag is a DateFlag with no date range that matches everything.
type NullDateFlag struct {
	// DateFlag is the embedded interface; it is left nil and its methods are implemented by NullDateFlag.
	flags.DateFlag
}

// NewNullDateFlag returns a new NullDateFlag. The error is always nil.
func NewNullDateFlag() (flags.DateFlag, error) {
	fl := NullDateFlag{}
	return &fl, nil
}

// InnerRange always returns nil, nil.
func (fl *NullDateFlag) InnerRange() (*int64, *int64) {
	return nil, nil
}

// OuterRange always returns nil, nil.
func (fl *NullDateFlag) OuterRange() (*int64, *int64) {
	return nil, nil
}

// MatchesAny always returns true.
func (fl *NullDateFlag) MatchesAny(others ...flags.DateFlag) bool {
	return true
}

// MatchesAll always returns true.
func (fl *NullDateFlag) MatchesAll(others ...flags.DateFlag) bool {
	return true
}

// String returns an empty string.
func (fl *NullDateFlag) String() string {
	return ""
}
