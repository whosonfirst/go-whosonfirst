package custom

import (
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
)

// CustomStringFlag is a CustomFlag whose value is a string; flags match if their strings are equal.
type CustomStringFlag struct {
	// CustomFlag is the embedded interface; it is left nil and its methods are implemented by CustomStringFlag.
	flags.CustomFlag
	// value is the string value of the flag.
	value string
}

// NewCustomCustomStringFlag returns a new CustomFlag for 'value'. The error is always nil.
func NewCustomCustomStringFlag(value string) (flags.CustomFlag, error) {

	fl := &CustomStringFlag{
		value: value,
	}

	return fl, nil
}

// MatchesAny returns true if any of 'others' has the same string value.
func (fl *CustomStringFlag) MatchesAny(others ...flags.CustomFlag) bool {

	for _, o := range others {

		if fl.String() == o.String() {
			return true
		}

	}

	return false
}

// MatchesAll returns true if all of 'others' have the same string value (or there are none).
func (fl *CustomStringFlag) MatchesAll(others ...flags.CustomFlag) bool {

	matches := 0

	for _, o := range others {

		if fl.String() == o.String() {
			matches += 1
		}

	}

	if matches == len(others) {
		return true
	}

	return false
}

// String returns the flag's string value.
func (fl *CustomStringFlag) String() string {
	return fl.value
}
