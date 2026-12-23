package flags

import (
	"fmt"
	"sort"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

// SEP_FRAGMENT separates the iterator URI from the list of iterator sources in an IteratorURIFlag value.
const SEP_FRAGMENT string = "#"

// SEP_PIPE separates multiple iterator sources.
const SEP_PIPE string = "|"

// SEP_SPACE separates the string representation of multiple flags in a MultiIteratorURIFlag.
const SEP_SPACE string = " "

// SEP_CSV separates multiple flag values in a MultiCSVIteratorURIFlag.
const SEP_CSV string = ","

// IteratorURIFlagDescription returns a string describing the use of the `IteratorURIFlag` flag.
func IteratorURIFlagDescription() string {

	modes := iterate.IteratorSchemes()
	sort.Strings(modes)

	valid_modes := strings.Join(modes, ", ")

	desc := fmt.Sprintf("URIs take the form of {ITERATOR_URI} + \"#\" + {PIPE-SEPARATED LIST OF ITERATOR SOURCES}. Where {ITERATOR_URI} is expected to be a registered whosonfirst/go-whosonfirst/v5/iterate iterator URI and {ITERATOR SOURCES} are valid input paths for that iterator. Supported whosonfirst/go-whosonfirst/v5/iterate iterator schemes are: %s.", valid_modes)

	return desc
}

// IteratorURIFlag parses a string in to components necessary for use with a `iterate.Iterator` instance.
// Flags are expected to take the form of:
//
//	{ITERATOR_URI_STRING} + "#" + {PIPE_SEPARATED_LIST_OF_ITERATOR_SOURCES}
//
// Where:
//
//   - `{ITERATOR_URI_STRING}` is a URI that can be passed to the `iterate.NewIterator` constructor.
//   - `{PIPE_SEPARATED_LIST_OF_ITERATOR_SOURCES}` is a list of one or more paths (URIs) to be passed to the `Iterator.Iterate` method.
type IteratorURIFlag struct {
	// iter_uri is the iterator URI.
	iter_uri string
	// iter_sources is the list of sources to be iterated.
	iter_sources []string
}

// Set parses 'value' in to components necessary for use with a `iterate.Iterator` instance.
// 'value' is expected to take the form of:
//
//	{ITERATOR_URI_STRING} + "#" + {PIPE_SEPARATED_LIST_OF_ITERATOR_SOURCES}
//
// Where:
//
//   - `{ITERATOR_URI_STRING}` is a URI that can be passed to the `iterate.NewIterator` constructor.
//   - `{PIPE_SEPARATED_LIST_OF_ITERATOR_SOURCES}` is a list of one or more paths (URIs) to be passed to the `Iterator.Iterate` method.
//
// It returns an error if 'value' does not contain exactly one "#" separator.
func (fl *IteratorURIFlag) Set(value string) error {

	parts := strings.Split(value, SEP_FRAGMENT)

	if len(parts) != 2 {
		return fmt.Errorf("Invalid iterator URI")
	}

	iter_uri := parts[0]
	iter_sources := strings.Split(parts[1], SEP_PIPE)

	if len(iter_sources) == 0 {
		return fmt.Errorf("Iterator URI missing sources")
	}

	fl.iter_uri = iter_uri
	fl.iter_sources = iter_sources

	return nil
}

// Key returns the value of the `{ITERATOR_URI_STRING}` string.
func (fl *IteratorURIFlag) Key() string {
	return fl.iter_uri
}

// Value returns the list of URIs defined in the `{PIPE_SEPARATED_LIST_OF_ITERATOR_SOURCES}` string.
func (fl *IteratorURIFlag) Value() any {
	return fl.iter_sources
}

// String returns value of the flag.
func (fl *IteratorURIFlag) String() string {

	str_sources := strings.Join(fl.iter_sources, SEP_PIPE)

	parts := []string{
		fl.iter_uri,
		str_sources,
	}

	return strings.Join(parts, SEP_FRAGMENT)
}

// MultiIteratorURIFlag is a flag that can hold multiple `IteratorURIFlag` instances.
type MultiIteratorURIFlag []*IteratorURIFlag

// Set parses 'value' as an IteratorURIFlag (see IteratorURIFlag.Set) and appends it to the list. It returns an error if parsing fails.
func (fl *MultiIteratorURIFlag) Set(value string) error {

	iter_fl := new(IteratorURIFlag)

	err := iter_fl.Set(value)

	if err != nil {
		return err
	}

	*fl = append(*fl, iter_fl)
	return nil
}

// Key returns an empty string; a MultiIteratorURIFlag has no single iterator URI.
func (fl *MultiIteratorURIFlag) Key() string {
	return ""
}

// Value returns the flag itself.
func (fl *MultiIteratorURIFlag) Value() any {
	return fl
}

// String returns the string representation of each flag, separated by SEP_SPACE.
func (fl *MultiIteratorURIFlag) String() string {

	str_flags := make([]string, len(*fl))

	for i, iter_fl := range *fl {
		str_flags[i] = iter_fl.String()
	}

	return strings.Join(str_flags, SEP_SPACE)
}

// AsMap returns a map of iterator URIs to their lists of sources. If more than one flag has the same
// iterator URI only the last one is kept.
func (fl *MultiIteratorURIFlag) AsMap() map[string][]string {

	iter_map := make(map[string][]string)

	for _, iter_fl := range *fl {

		iter_uri := iter_fl.Key()
		iter_sources := iter_fl.Value().([]string)

		iter_map[iter_uri] = iter_sources
	}

	return iter_map
}

// MultiCSVIteratorURIFlag is a flag that can hold multiple `IteratorURIFlag` instances
// defined using a single comma-separated string.
type MultiCSVIteratorURIFlag []*IteratorURIFlag

// Set splits 'value' on SEP_CSV and parses each part as an IteratorURIFlag (see IteratorURIFlag.Set), appending
// them to the list. It returns the first parsing error encountered.
func (fl *MultiCSVIteratorURIFlag) Set(value string) error {

	for str_fl := range strings.SplitSeq(value, SEP_CSV) {

		iter_fl := new(MultiIteratorURIFlag)

		err := iter_fl.Set(str_fl)

		if err != nil {
			return err
		}

		for _, iter_v_fl := range *iter_fl {
			*fl = append(*fl, iter_v_fl)
		}
	}

	return nil
}

// Key returns an empty string; a MultiCSVIteratorURIFlag has no single iterator URI.
func (fl *MultiCSVIteratorURIFlag) Key() string {
	return ""
}

// Value returns the flag itself.
func (fl *MultiCSVIteratorURIFlag) Value() any {
	return fl
}

// String returns the string representation of each flag, separated by SEP_CSV.
func (fl *MultiCSVIteratorURIFlag) String() string {

	str_flags := make([]string, len(*fl))

	for i, iter_fl := range *fl {
		str_flags[i] = iter_fl.String()
	}

	return strings.Join(str_flags, SEP_CSV)
}

// AsMap returns a map of iterator URIs to their lists of sources. If more than one flag has the same
// iterator URI only the last one is kept.
func (fl *MultiCSVIteratorURIFlag) AsMap() map[string][]string {

	iter_map := make(map[string][]string)

	for _, iter_fl := range *fl {

		iter_uri := iter_fl.Key()
		iter_sources := iter_fl.Value().([]string)

		iter_map[iter_uri] = iter_sources
	}

	return iter_map
}
