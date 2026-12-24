package http

import (
	"context"
	go_http "net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

func newQueryRequest(params url.Values) *go_http.Request {
	return httptest.NewRequest(go_http.MethodGet, "/?"+params.Encode(), nil)
}

func TestFiltersFromRequest(t *testing.T) {

	ctx := context.Background()

	req := newQueryRequest(url.Values{
		"placetype":    {"locality"},
		"country":      {"CA"},
		"tag":          {`ice cream/"a?b#c"`},
		"iscurrent":    {"-1"},
		"isdeprecated": {"0"},
		"unknown":      {"ignored"},
	})

	filters, err := FiltersFromRequest(ctx, req, DefaultFilterParams())

	if err != nil {
		t.Fatalf("Failed to derive filters, %v", err)
	}

	expected := map[string]any{
		"placetype":    "locality",
		"country":      "CA",
		"tag":          `ice cream/"a?b#c"`,
		"iscurrent":    -1,
		"isdeprecated": 0,
	}

	if len(filters) != len(expected) {
		t.Fatalf("Unexpected number of filters, %d", len(filters))
	}

	for _, f := range filters {

		if f.Value() != expected[f.Scheme()] {
			t.Errorf("Unexpected value for %s filter, %v", f.Scheme(), f.Value())
		}
	}

	filters, err = FiltersFromRequest(ctx, newQueryRequest(url.Values{"tag": {""}, "placetype": {""}}), DefaultFilterParams())

	if err != nil || len(filters) != 0 {
		t.Fatalf("Expected empty parameters to be skipped, %v %v", filters, err)
	}
}

func TestFiltersFromRequestInvalid(t *testing.T) {

	ctx := context.Background()

	tests := []url.Values{
		{"placetype": {"airport"}},
		{"placetype": {"locality region"}},
		{"iscurrent": {"2"}},
		{"iscurrent": {"true"}},
		{"isdeprecated": {"-2"}},
		{"isdeprecated": {"1&flag=0"}},
		{"country": {"C A"}},
		{"tag": {"\xff"}},
	}

	for _, params := range tests {

		_, err := FiltersFromRequest(ctx, newQueryRequest(params), DefaultFilterParams())

		if err == nil {
			t.Errorf("Expected an error for %v", params)
		}
	}

	_, err := FiltersFromRequest(ctx, newQueryRequest(nil), []string{"placetype", "bogus"})

	if err == nil {
		t.Fatal("Expected an error for an unsupported parameter name")
	}
}

func TestFacetsFromRequest(t *testing.T) {

	ctx := context.Background()
	supported := []string{"placetype", "country"}

	tests := []struct {
		query    url.Values
		params   []string
		expected string // "" if an error is expected
	}{
		{url.Values{"facet": {"country"}}, supported, "country"},
		{url.Values{"facet": {"country", "placetype"}}, supported, "country"},
		{url.Values{"facet": {"anything"}}, nil, "anything"},
		{url.Values{"facet": {"repo"}}, supported, ""},
		{url.Values{"facet": {"Country"}}, supported, ""},
		{url.Values{"facet": {"country,placetype"}}, supported, ""},
		{url.Values{"facet": {""}}, supported, ""},
		{url.Values{"facet": {"\xff"}}, supported, ""},
		{nil, nil, ""},
	}

	for _, tt := range tests {

		var facets []*spelunker.Facet

		facets, err := FacetsFromRequest(ctx, newQueryRequest(tt.query), tt.params)

		if tt.expected == "" {

			if err == nil {
				t.Errorf("Expected an error for %v", tt.query)
			}

			continue
		}

		if err != nil {
			t.Errorf("Failed to derive facets for %v, %v", tt.query, err)
		} else if len(facets) != 1 || facets[0].Property != tt.expected {
			t.Errorf("Unexpected facets for %v, %v", tt.query, facets)
		}
	}
}
