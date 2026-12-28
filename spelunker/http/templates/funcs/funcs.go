// Package funcs defines Spelunker-specific HTML template functions.
package funcs

import (
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/sources"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// NameForSource returns the full name for the source identified by the prefix of 'source', which may be in
// "prefix" or "prefix:predicate" form. If no matching source can be found the prefix itself is returned.
func NameForSource(source string) string {

	nspred := strings.Split(source, ":")
	prefix := nspred[0]

	src, err := sources.GetSourceByPrefix(prefix)

	if err != nil {
		return prefix
	}

	return src.Fullname
}

// FormatNumber returns the string-formatted value of 'i' using the `language.English` printer.
func FormatNumber(i int64) string {
	p := message.NewPrinter(language.English)
	return p.Sprintf("%d", i)
}

// AppendPagination sets the pagination query parameter 'k' to 'v' in 'uri', returning "#" if 'uri' can not be parsed.
func AppendPagination(uri string, k string, v any) string {

	u, err := url.Parse(uri)

	if err != nil {
		slog.Error("Failed to parse URI to append pagination", "uri", uri, "error", err)
		return "#"
	}

	q := u.Query()
	q.Set(k, fmt.Sprintf("%v", v))

	u.RawQuery = q.Encode()
	return u.String()
}

// IsAPlacetype returns 'pt' prefixed with 'a' or 'an'. "custom" yields "a custom placetype" and an empty
// string is returned unchanged.
func IsAPlacetype(pt string) string {

	if pt == "custom" {
		return "a custom placetype"
	}

	// https://github.com/whosonfirst/go-whosonfirst/v5/spelunker-httpd/issues/46

	vowels := []string{
		"a", "e", "i", "o", "u",
	}

	if pt == "" {
		return ""
	}

	first := pt[0]

	if slices.Contains(vowels, string(first)) {
		return fmt.Sprintf("an %s", pt)
	} else {
		return fmt.Sprintf("a %s", pt)
	}
}
