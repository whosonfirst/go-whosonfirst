package spelunker

import (
	"context"
	"fmt"
	"net/url"
)

// TAG_FILTER_SCHEME defines the URI scheme for `TagFilter` implementation of the `Filter` interface.
const TAG_FILTER_SCHEME string = "tag"

// TagFilter implements the `Filter` interface for filtering results by tag.
type TagFilter struct {
	// Filter is the embedded interface that `TagFilter` satisfies; it is not assigned.
	Filter
	// tag is the tag value to filter by.
	tag string
}

// NewTagFilterFromString derives a new `Filter` implementation for filtering results whose tag value is 't'.
// 't' is used verbatim; it may contain spaces and characters which are not valid in a URI.
func NewTagFilterFromString(ctx context.Context, t string) (Filter, error) {

	f := &TagFilter{
		tag: t,
	}

	return f, nil
}

// NewTagFilter derives a new `Filter` implementation for filtering results whose tag value is encoded in 'uri'
// which is expected to take the form of:
//
//	tag://{TAG}
//
// {TAG} is read as the host component of 'uri' so use NewTagFilterFromString for arbitrary tags.
func NewTagFilter(ctx context.Context, uri string) (Filter, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	t := u.Host

	f := &TagFilter{
		tag: t,
	}

	return f, nil
}

// Scheme returns the value of `TAG_FILTER_SCHEME`.
func (f *TagFilter) Scheme() string {
	return TAG_FILTER_SCHEME
}

// Value returns the tag value (string) that results should be filtered by.
func (f *TagFilter) Value() any {
	return f.tag
}
