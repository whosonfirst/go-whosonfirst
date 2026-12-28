package opensearch

import (
	"encoding/json/v2"
	"slices"
	"testing"
	"time"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

type testFilter struct {
	scheme string
	value  any
}

func (f testFilter) Scheme() string {
	return f.scheme
}

func (f testFilter) Value() any {
	return f.value
}

const hostile = `a"b\c*d?e"}}],{` + "\n"

func assertJSON(t *testing.T, label string, q string) {

	t.Helper()

	var v any

	if err := json.Unmarshal([]byte(q), &v); err != nil {
		t.Fatalf("%s: invalid JSON, %v: %s", label, err, q)
	}
}

// Every query which incorporates user input must remain valid JSON with that input as a single value.
func TestQueriesEscapeInput(t *testing.T) {

	s := &OpenSearchSpelunker{}

	filters := []spelunker.Filter{
		testFilter{"placetype", hostile},
		testFilter{"placetypealt", hostile},
		testFilter{"country", hostile},
		testFilter{"iscurrent", hostile},
		testFilter{"isdeprecated", hostile},
	}

	facets := []*spelunker.Facet{spelunker.NewFacet("country")}
	search := &spelunker.SearchOptions{Query: hostile}

	queries := map[string]string{
		"search":              s.searchQuery(search, filters),
		"search faceted":      s.searchFacetedQuery(search, filters, facets),
		"placetype":           s.hasPlacetypeQuery(hostile, filters),
		"placetype faceted":   s.hasPlacetypeFacetedQuery(hostile, filters, facets),
		"alt placetype":       s.hasAlternatePlacetypeQuery(hostile, filters),
		"concordance":         s.hasConcordanceQuery(hostile, hostile, hostile, filters),
		"concordance faceted": s.hasConcordanceFacetedQuery(hostile, hostile, hostile, filters, facets),
		"null island":         s.visitingNullIslandQuery(filters),
		"descendants":         s.descendantsQuery(1, filters),
		"recent":              s.getRecentQuery(time.Hour, filters),
	}

	for label, q := range queries {

		assertJSON(t, label, q)

		if n := gjson.Get(q, "query.bool.must.#").Int(); n != 6 {
			t.Fatalf("%s: unexpected number of clauses %d, %s", label, n, q)
		}

		if v := gjson.Get(q, `query.bool.must.#.term.wof:country|0`).String(); v != hostile {
			t.Fatalf("%s: unexpected country %q", label, v)
		}
	}
}

func TestConcordanceWildcards(t *testing.T) {

	s := &OpenSearchSpelunker{}
	path := `query.wildcard.wof:concordances_machinetags\.keyword.value`

	q := s.hasConcordanceQuery(`g*n`, `i?d`, `a"b\c`, nil)
	assertJSON(t, "wildcards", q)

	if v := gjson.Get(q, path).String(); v != `g\*n:i\?d=a"b\\c` {
		t.Fatalf("Unexpected pattern %s", v)
	}

	q = s.hasConcordanceQuery("gn", "", nil, nil)

	if v := gjson.Get(q, path).String(); v != `gn:*=*` {
		t.Fatalf("Unexpected pattern %s", v)
	}

	q = s.hasConcordanceQuery("", "", "", nil)

	if !gjson.Get(q, "query.match_none").Exists() {
		t.Fatalf("Expected match_none, %s", q)
	}
}

// Unsupported filters are currently ignored rather than rejected, including tags.
func TestUnsupportedFilters(t *testing.T) {

	s := &OpenSearchSpelunker{}

	q := s.hasPlacetypeQuery("locality", []spelunker.Filter{
		testFilter{spelunker.TAG_FILTER_SCHEME, "food"},
		testFilter{hostile, hostile},
	})

	assertJSON(t, "unsupported", q)

	if n := gjson.Get(q, "query.bool.must.#").Int(); n != 1 {
		t.Fatalf("Unexpected clauses, %s", q)
	}
}

func TestUnsupportedFacets(t *testing.T) {

	s := &OpenSearchSpelunker{}

	tests := map[string]struct {
		facets   []string
		expected []string
	}{
		"mixed":       {[]string{hostile, "country", "bogus", "iscurrent"}, []string{"country", "iscurrent"}},
		"unsupported": {[]string{"bogus", hostile}, []string{}},
		"none":        {nil, []string{}},
	}

	for label, tt := range tests {

		facets := make([]*spelunker.Facet, 0)

		for _, f := range tt.facets {
			facets = append(facets, spelunker.NewFacet(f))
		}

		q := s.matchAllFacetedQuery(facets)
		assertJSON(t, label, q)

		names := make([]string, 0)

		for k := range gjson.Get(q, "aggs").Map() {
			names = append(names, k)
		}

		slices.Sort(names)

		if !slices.Equal(names, tt.expected) {
			t.Fatalf("%s: unexpected aggregations %v", label, names)
		}
	}
}
