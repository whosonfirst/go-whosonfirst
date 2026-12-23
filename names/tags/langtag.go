package tags

import (
	"errors"
	"fmt"
	"strings"

	"github.com/whosonfirst/go-rfc-5646"
	"github.com/whosonfirst/go-whosonfirst/v5/names"
)

// LangTag is an RFC 5646 language tag parsed into its component subtags.
type LangTag struct {
	// LanguageTag is the embedded interface; it is not set.
	rfc5646.LanguageTag
	// language is the language subtag, including any extended language subtags.
	language string
	// extlang is the extended language subtag.
	extlang string
	// script is the script subtag.
	script string
	// region is the region subtag.
	region string
	// variant is the last variant subtag.
	variant string
	// extension is the last extension subtag.
	extension string
	// privateuse is the private use sequence following other subtags.
	privateuse string
}

// Language returns the language subtag, including any extended language subtags.
func (lt *LangTag) Language() string {
	return lt.language
}

// ExtLang returns the extended language subtag.
func (lt *LangTag) ExtLang() string {
	return lt.extlang
}

// Script returns the script subtag.
func (lt *LangTag) Script() string {
	return lt.script
}

// Region returns the region subtag.
func (lt *LangTag) Region() string {
	return lt.region
}

// Variant returns the variant subtag; if there are several only the last is returned.
func (lt *LangTag) Variant() string {
	return lt.variant
}

// Extension returns the extension subtag; if there are several only the last is returned.
func (lt *LangTag) Extension() string {
	return lt.extension
}

// PrivateUse returns the private use subtag.
func (lt *LangTag) PrivateUse() string {
	return lt.privateuse
}

// String returns the non-empty subtags joined with underscores.
func (lt *LangTag) String() string {

	possible := []string{
		lt.Language(),
		lt.ExtLang(),
		lt.Script(),
		lt.Region(),
		lt.Variant(),
		lt.Extension(),
		lt.PrivateUse(),
	}

	actual := make([]string, 0)

	for _, p := range possible {

		if p != "" {
			actual = append(actual, p)
		}
	}

	return strings.Join(actual, "_")
}

// NewLangTag parses 't' using names.RE_LANGUAGETAG and returns the resulting language tag.
// It returns an error if 't' does not match. Grandfathered tags and tags consisting only of private use subtags match
// but yield a tag with empty subtags.
func NewLangTag(t string) (rfc5646.LanguageTag, error) {

	re := names.RE_LANGUAGETAG

	match := re.FindStringSubmatch(t)

	if len(match) == 0 {
		msg := fmt.Sprintf("Failed to parse language tag '%s'", t)
		return nil, errors.New(msg)
	}

	result := make(map[string]string)

	for i, name := range re.SubexpNames() {

		if i != 0 {
			result[name] = match[i]
		}
	}

	lt := LangTag{
		language:   result["language"],
		extlang:    result["extlang"],
		script:     result["script"],
		region:     result["region"],
		variant:    result["variant"],
		extension:  result["extension"],
		privateuse: result["privateuse"],
	}

	return &lt, nil
}
