package geometry

import (
	"fmt"
	_ "log"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// DUMMY_ID is the ID used in the placeholder URIs created for flags.
const DUMMY_ID int64 = 0

// DUMMY_PREFIX is the prefix of randomly generated placeholder alternate geometry labels. Flags whose label
// has this prefix match any other alternate geometry flag regardless of label.
const DUMMY_PREFIX string = "dummy"

// charset is the set of characters used to generate random alternate geometry labels.
const charset = "abcdefghijklmnopqrstuvwxyz" +
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// seededRand is a random number generator seeded with the time the package was initialized.
var seededRand *rand.Rand = rand.New(
	rand.NewSource(time.Now().UnixNano()))

// AlternateGeometryFlag is an AlternateGeometryFlag derived from a Who's On First URI.
type AlternateGeometryFlag struct {
	// AlternateGeometryFlag is the embedded interface; it is left nil and its methods are implemented by the
	// enclosing struct.
	flags.AlternateGeometryFlag
	// is_alt records whether the flag refers to an alternate geometry.
	is_alt bool
	// label is the alternate geometry label, or an empty string if is_alt is false.
	label string
}

// DummyURI returns a placeholder URI for a non-alternate record ("0.geojson").
func DummyURI() string {
	return fmt.Sprintf("%d.geojson", DUMMY_ID)
}

// DummyAlternateGeometryURI returns a placeholder alternate geometry URI with a random "dummy-" label.
func DummyAlternateGeometryURI() string {
	alt_label := DummyAlternateURILabel()
	return DummyAlternateGeometryURIWithLabel(alt_label)
}

// DummyAlternateGeometryURIWithLabel returns a placeholder alternate geometry URI for 'label'.
func DummyAlternateGeometryURIWithLabel(label string) string {
	return fmt.Sprintf("%d-alt-%s.geojson", DUMMY_ID, label)
}

// DummyAlternateURILabel returns a random alternate geometry label prefixed with DUMMY_PREFIX.
func DummyAlternateURILabel() string {
	rand := stringWithCharset(12, charset)
	return fmt.Sprintf("%s-%s", DUMMY_PREFIX, rand)
}

// stringWithCharset returns a random string of 'length' characters drawn from 'charset'.
// See https://www.calhoun.io/creating-random-strings-in-go/
func stringWithCharset(length int, charset string) string {

	b := make([]byte, length)

	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}

	return string(b)
}

// NewIsAlternateGeometryFlagWithString parses 'bool_str' as a boolean and returns the flag from NewIsAlternateGeometryFlag,
// or an error if it can't be parsed.
func NewIsAlternateGeometryFlagWithString(bool_str string) (flags.AlternateGeometryFlag, error) {

	is_alt, err := strconv.ParseBool(bool_str)

	if err != nil {
		return nil, err
	}

	return NewIsAlternateGeometryFlag(is_alt)
}

// NewIsAlternateGeometryFlag returns a flag for whether a record is an alternate geometry. If 'is_alt' is true the
// flag has a random "dummy-" label that matches any alternate geometry flag.
func NewIsAlternateGeometryFlag(is_alt bool) (flags.AlternateGeometryFlag, error) {

	uri_str := DummyURI()

	if is_alt {
		uri_str = DummyAlternateGeometryURI()
	}

	return NewAlternateGeometryFlag(uri_str)
}

// NewAlternateGeometryFlagWithLabel returns an alternate geometry flag for the source 'label'.
func NewAlternateGeometryFlagWithLabel(label string) (flags.AlternateGeometryFlag, error) {

	uri_str := DummyAlternateGeometryURIWithLabel(label)
	return NewAlternateGeometryFlag(uri_str)
}

// NewAlternateGeometryFlagsWithLabelArray returns an alternate geometry flag for each of 'labels'.
func NewAlternateGeometryFlagsWithLabelArray(labels ...string) ([]flags.AlternateGeometryFlag, error) {

	uris := make([]string, len(labels))

	for i, label := range labels {
		uris[i] = DummyAlternateGeometryURIWithLabel(label)
	}

	return NewAlternateGeometryFlagsArray(uris...)
}

// NewAlternateGeometryFlagsArray returns a flag for each Who's On First URI in 'uris', or the first error encountered.
func NewAlternateGeometryFlagsArray(uris ...string) ([]flags.AlternateGeometryFlag, error) {

	alt_flags := make([]flags.AlternateGeometryFlag, 0)

	for _, uri_str := range uris {

		fl, err := NewAlternateGeometryFlag(uri_str)

		if err != nil {
			return nil, err
		}

		alt_flags = append(alt_flags, fl)
	}

	return alt_flags, nil
}

// NewAlternateGeometryFlag parses 'uri_str' as a Who's On First URI and returns a flag recording whether it is
// an alternate geometry and, if so, its label. It returns an error if the URI can't be parsed.
func NewAlternateGeometryFlag(uri_str string) (flags.AlternateGeometryFlag, error) {

	_, uri_args, err := uri.ParseURI(uri_str)

	if err != nil {
		return nil, err
	}

	is_alt := uri_args.IsAlternate
	alt_label := ""

	if is_alt {

		label, err := uri_args.AltGeom.String()

		if err != nil {
			return nil, err
		}

		alt_label = label
	}

	// check label against go-whosonfirst-sources here?

	f := AlternateGeometryFlag{
		is_alt: is_alt,
		label:  alt_label,
	}

	return &f, nil
}

// MatchesAny returns true if any of 'others' is equal to the flag. Flags are equal if they agree on being
// alternate geometries and have the same label, unless this flag's label has the DUMMY_PREFIX.
func (f *AlternateGeometryFlag) MatchesAny(others ...flags.AlternateGeometryFlag) bool {

	return slices.ContainsFunc(others, f.isEqual)
}

// MatchesAll returns true if all of 'others' are equal to the flag (or there are none); see MatchesAny.
func (f *AlternateGeometryFlag) MatchesAll(others ...flags.AlternateGeometryFlag) bool {

	matches := 0

	for _, o := range others {

		if f.isEqual(o) {
			matches += 1
		}

	}

	if matches == len(others) {
		return true
	}

	return false
}

// IsAlternateGeometry returns true if the flag was derived from an alternate geometry.
func (f *AlternateGeometryFlag) IsAlternateGeometry() bool {
	return f.is_alt
}

// Label returns the alternate geometry label, or an empty string if the flag is not an alternate geometry.
func (f *AlternateGeometryFlag) Label() string {
	return f.label
}

// String returns the alternate geometry label.
func (f *AlternateGeometryFlag) String() string {
	return f.Label()
}

// isEqual returns true if 'other' agrees with the flag on being an alternate geometry and has the same label.
// Labels are not compared if this flag's label has the DUMMY_PREFIX.
func (f *AlternateGeometryFlag) isEqual(other flags.AlternateGeometryFlag) bool {

	if f.IsAlternateGeometry() != other.IsAlternateGeometry() {
		return false
	}

	if !strings.HasPrefix(f.Label(), DUMMY_PREFIX) {

		if f.Label() != other.Label() {
			return false
		}
	}

	return true
}
