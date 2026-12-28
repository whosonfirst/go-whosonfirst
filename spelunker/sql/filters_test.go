package sql

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-pagination/countable"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_spr "github.com/whosonfirst/go-whosonfirst/v5/spr"
)

type testRecord struct {
	id         int
	country    string
	current    int
	deprecated int
	tags       string // JSON array, or "" for no wof:tags property
	nogeojson  bool
}

var testRecords = []testRecord{
	{id: 1, country: "CA", current: 1, tags: `["food","ice cream","a/b?c#d","it's \"q\"","café"]`},
	{id: 2, country: "US", current: 0, deprecated: 1, tags: `["food truck"]`},
	{id: 3, country: "CA", current: 1, tags: `["food"]`},
	{id: 4, country: "CA", current: 1},
	{id: 5, country: "CA", current: 1, nogeojson: true},
}

// newFilterSpelunker returns a spelunker in which every record is matched by every (unfiltered) query.
func newFilterSpelunker(t *testing.T) *SQLSpelunker {

	statements := []string{
		testSPRSchema,
		"CREATE TABLE search (id INTEGER, names_all TEXT)",
		"CREATE TABLE ancestors (id INTEGER, ancestor_id INTEGER)",
		"CREATE TABLE concordances (id INTEGER, other_id TEXT, other_source TEXT)",
		"CREATE TABLE geojson (id INTEGER, body TEXT, is_alt BOOLEAN, alt_label TEXT)",
	}

	for _, r := range testRecords {

		statements = append(statements,
			fmt.Sprintf(`INSERT INTO spr VALUES ('%d', -1, 'test', 'locality', '', '', '%s', 'test', 0, 0, 0, 0, 0, 0, %d, %d, 0, 0, 0, '', '', '', 0, '', %d)`,
				r.id, r.country, r.current, r.deprecated, time.Now().Unix()),
			fmt.Sprintf("INSERT INTO search VALUES (%d, 'test')", r.id),
			fmt.Sprintf("INSERT INTO ancestors VALUES (%d, 100)", r.id),
			fmt.Sprintf("INSERT INTO concordances VALUES (%d, '%d', 'wd:id')", r.id, r.id),
			// A second concordance so that records must be counted only once
			fmt.Sprintf("INSERT INTO concordances VALUES (%d, '%d', 'wd:other')", r.id, r.id),
		)

		if r.nogeojson {
			continue
		}

		tags := ""

		if r.tags != "" {
			tags = `,"wof:tags":` + r.tags
		}

		body := fmt.Sprintf(`{"type":"Feature","properties":{"wof:id":%d%s}}`, r.id, tags)

		statements = append(statements, fmt.Sprintf("INSERT INTO geojson VALUES (%d, '%s', 0, '')", r.id, strings.ReplaceAll(body, "'", "''")))
	}

	return newTestSpelunker(t, statements...)
}

func newTagFilter(t *testing.T, tag string) spelunker.Filter {

	f, err := spelunker.NewTagFilterFromString(context.Background(), tag)

	if err != nil {
		t.Fatalf("Failed to create tag filter for '%s', %v", tag, err)
	}

	return f
}

func newPagination(t *testing.T, per_page int64, page int64) pagination.Options {

	opts, err := countable.NewCountableOptions()

	if err != nil {
		t.Fatalf("Failed to create pagination options, %v", err)
	}

	opts.PerPage(per_page)
	opts.Pointer(page)

	return opts
}

func resultIds(rsp wof_spr.StandardPlacesResults) []string {

	ids := make([]string, 0)

	for _, r := range rsp.Results() {
		ids = append(ids, r.Id())
	}

	slices.Sort(ids)
	return ids
}

type queryPath struct {
	query func(*SQLSpelunker, pagination.Options, []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error)
	facet func(*SQLSpelunker, []spelunker.Filter, []*spelunker.Facet) ([]*spelunker.Faceting, error)
}

// queryPaths returns every query (and faceting) method which accepts filters. The full-text search
// paths are tested separately because they require FTS.
func queryPaths(t *testing.T) map[string]queryPath {

	ctx := context.Background()

	pt, err := placetypes.GetPlacetypeByName("locality")

	if err != nil {
		t.Fatalf("Failed to get placetype, %v", err)
	}

	return map[string]queryPath{
		"descendants": {
			func(s *SQLSpelunker, p pagination.Options, f []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
				return s.GetDescendants(ctx, p, 100, f)
			},
			func(s *SQLSpelunker, f []spelunker.Filter, fc []*spelunker.Facet) ([]*spelunker.Faceting, error) {
				return s.GetDescendantsFaceted(ctx, 100, f, fc)
			},
		},
		"placetype": {
			func(s *SQLSpelunker, p pagination.Options, f []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
				return s.HasPlacetype(ctx, p, pt, f)
			},
			func(s *SQLSpelunker, f []spelunker.Filter, fc []*spelunker.Facet) ([]*spelunker.Faceting, error) {
				return s.HasPlacetypeFaceted(ctx, pt, f, fc)
			},
		},
		"recent": {
			func(s *SQLSpelunker, p pagination.Options, f []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
				return s.GetRecent(ctx, p, time.Hour, f)
			},
			func(s *SQLSpelunker, f []spelunker.Filter, fc []*spelunker.Facet) ([]*spelunker.Faceting, error) {
				return s.GetRecentFaceted(ctx, time.Hour, f, fc)
			},
		},
		"nullisland": {
			func(s *SQLSpelunker, p pagination.Options, f []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
				return s.VisitingNullIsland(ctx, p, f)
			},
			func(s *SQLSpelunker, f []spelunker.Filter, fc []*spelunker.Facet) ([]*spelunker.Faceting, error) {
				return s.VisitingNullIslandFaceted(ctx, f, fc)
			},
		},
		"concordance": {
			func(s *SQLSpelunker, p pagination.Options, f []spelunker.Filter) (wof_spr.StandardPlacesResults, pagination.Results, error) {
				return s.HasConcordance(ctx, p, "wd", "", "", f)
			},
			func(s *SQLSpelunker, f []spelunker.Filter, fc []*spelunker.Facet) ([]*spelunker.Faceting, error) {
				return s.HasConcordanceFaceted(ctx, "wd", "", "", f, fc)
			},
		},
	}
}

// Each of the filters accepted by the HTTP layer, in every query path.
func TestFilters(t *testing.T) {

	ctx := context.Background()
	s := newFilterSpelunker(t)

	filter := func(cb func(context.Context, string) (spelunker.Filter, error), v string) spelunker.Filter {

		f, err := cb(ctx, v)

		if err != nil {
			t.Fatalf("Failed to create filter for '%s', %v", v, err)
		}

		return f
	}

	tests := map[string]struct {
		filters  []spelunker.Filter
		expected []string
	}{
		"none":          {nil, []string{"1", "2", "3", "4", "5"}},
		"placetype":     {[]spelunker.Filter{filter(spelunker.NewPlacetypeFilterFromString, "region")}, []string{}},
		"country":       {[]spelunker.Filter{filter(spelunker.NewCountryFilterFromString, "US")}, []string{"2"}},
		"iscurrent":     {[]spelunker.Filter{filter(spelunker.NewIsCurrentFilterFromString, "0")}, []string{"2"}},
		"deprecated":    {[]spelunker.Filter{filter(spelunker.NewIsDeprecatedFilterFromString, "1")}, []string{"2"}},
		"notdeprecated": {[]spelunker.Filter{filter(spelunker.NewIsDeprecatedFilterFromString, "0")}, []string{"1", "3", "4", "5"}},
		"tag":           {[]spelunker.Filter{newTagFilter(t, "food")}, []string{"1", "3"}},
		"tag spaces":    {[]spelunker.Filter{newTagFilter(t, "ice cream")}, []string{"1"}},
		"tag uri chars": {[]spelunker.Filter{newTagFilter(t, "a/b?c#d")}, []string{"1"}},
		"tag quotes":    {[]spelunker.Filter{newTagFilter(t, `it's "q"`)}, []string{"1"}},
		"tag unicode":   {[]spelunker.Filter{newTagFilter(t, "café")}, []string{"1"}},
		"tag prefix":    {[]spelunker.Filter{newTagFilter(t, "foo")}, []string{}},
		"tag wildcard":  {[]spelunker.Filter{newTagFilter(t, "%")}, []string{}},
		"tag injection": {[]spelunker.Filter{newTagFilter(t, "' OR 1=1 --")}, []string{}},
		"two tags":      {[]spelunker.Filter{newTagFilter(t, "food"), newTagFilter(t, "café")}, []string{"1"}},
		"combined": {[]spelunker.Filter{
			filter(spelunker.NewCountryFilterFromString, "CA"),
			newTagFilter(t, "food"),
			filter(spelunker.NewIsCurrentFilterFromString, "1"),
		}, []string{"1", "3"}},
	}

	facets := []*spelunker.Facet{spelunker.NewFacet("country")}

	for path_name, path := range queryPaths(t) {

		for name, tt := range tests {

			t.Run(path_name+"/"+name, func(t *testing.T) {

				rsp, pg, err := path.query(s, newPagination(t, 10, 1), tt.filters)

				if err != nil {
					t.Fatalf("Failed to query, %v", err)
				}

				if ids := resultIds(rsp); !slices.Equal(ids, tt.expected) {
					t.Fatalf("Unexpected results %v, expected %v", ids, tt.expected)
				}

				if pg.Total() != int64(len(tt.expected)) {
					t.Fatalf("Unexpected total %d, expected %d", pg.Total(), len(tt.expected))
				}

				facetings, err := path.facet(s, tt.filters, facets)

				if err != nil {
					t.Fatalf("Failed to facet, %v", err)
				}

				total := int64(0)

				for _, c := range facetings[0].Results {
					total += c.Count
				}

				if total != int64(len(tt.expected)) {
					t.Fatalf("Unexpected facet count %d, expected %d", total, len(tt.expected))
				}
			})
		}
	}
}

func TestPaginationCounts(t *testing.T) {

	s := newFilterSpelunker(t)

	filtered := []spelunker.Filter{newTagFilter(t, "food")}

	for path_name, path := range queryPaths(t) {

		for _, filters := range [][]spelunker.Filter{nil, filtered} {

			total := int64(5)

			if filters != nil {
				total = 2
			}

			// The last page, and one past it
			for _, page := range []int64{total, total + 1} {

				rsp, pg, err := path.query(s, newPagination(t, 1, page), filters)

				if err != nil {
					t.Fatalf("%s: failed to query page %d, %v", path_name, page, err)
				}

				expected := 1

				if page > total {
					expected = 0
				}

				if len(rsp.Results()) != expected || pg.Total() != total || pg.Pages() != total {
					t.Fatalf("%s page %d: unexpected results %d, total %d, pages %d", path_name, page, len(rsp.Results()), pg.Total(), pg.Pages())
				}
			}
		}
	}
}

func TestHasConcordanceValues(t *testing.T) {

	ctx := context.Background()
	s := newFilterSpelunker(t)

	country, err := spelunker.NewCountryFilterFromString(ctx, "CA")

	if err != nil {
		t.Fatalf("Failed to create filter, %v", err)
	}

	for _, filters := range [][]spelunker.Filter{nil, {country}} {

		// An empty value matches any value
		rsp, _, err := s.HasConcordance(ctx, newPagination(t, 10, 1), "wd", "id", "", filters)

		if err != nil {
			t.Fatalf("Failed to query with empty value, %v", err)
		}

		expected := 5

		if filters != nil {
			expected = 4
		}

		if len(rsp.Results()) != expected {
			t.Fatalf("Unexpected results for empty value, %v", resultIds(rsp))
		}

		// A nil value is compared as NULL, which matches nothing
		rsp, pg, err := s.HasConcordance(ctx, newPagination(t, 10, 1), "wd", "id", nil, filters)

		if err != nil {
			t.Fatalf("Failed to query with nil value, %v", err)
		}

		if len(rsp.Results()) != 0 || pg.Total() != 0 {
			t.Fatalf("Unexpected results for nil value, %v", resultIds(rsp))
		}
	}

	if _, _, err := s.HasConcordance(ctx, nil, "", "", "1", nil); err == nil {
		t.Fatal("Expected an error without a namespace or predicate")
	}
}

// The search paths need an FTS table, with the column types the indexer uses.
func TestSearchTagFilter(t *testing.T) {

	ctx := context.Background()
	s := newFilterSpelunker(t)

	for _, q := range []string{
		"DROP TABLE search",
		"CREATE VIRTUAL TABLE search USING fts5(id, names_all)",
		"INSERT INTO search VALUES (1, 'test'), (2, 'test'), (3, 'other'), (4, 'test')",
	} {
		if _, err := s.db.Exec(q); err != nil {
			t.Fatalf("Failed to execute '%s', %v", q, err)
		}
	}

	opts := &spelunker.SearchOptions{Query: "test"}
	filters := []spelunker.Filter{newTagFilter(t, "food")}

	rsp, pg, err := s.Search(ctx, newPagination(t, 10, 1), opts, filters)

	if err != nil {
		t.Fatalf("Failed to search, %v", err)
	}

	if ids := resultIds(rsp); !slices.Equal(ids, []string{"1"}) || pg.Total() != 1 {
		t.Fatalf("Unexpected search results %v, %d", ids, pg.Total())
	}

	facetings, err := s.SearchFaceted(ctx, opts, filters, []*spelunker.Facet{spelunker.NewFacet("country")})

	if err != nil {
		t.Fatalf("Failed to facet search, %v", err)
	}

	counts := facetings[0].Results

	if len(counts) != 1 || counts[0].Key != "CA" || counts[0].Count != 1 {
		t.Fatalf("Unexpected facet counts %v", counts)
	}
}

// There are no MySQL or PostgreSQL servers to test against so only the generated SQL is checked.
func TestTagConditionSQL(t *testing.T) {

	expected := map[string]string{
		"sqlite3":  `EXISTS (SELECT 1 FROM geojson, json_each(geojson.body, '$.properties."wof:tags"') AS wof_tags WHERE geojson.id = CAST(spr.id AS INTEGER) AND wof_tags.value = ?)`,
		"mysql":    `EXISTS (SELECT 1 FROM geojson WHERE geojson.id = CAST(spr.id AS UNSIGNED) AND JSON_CONTAINS(CONVERT(geojson.body USING utf8mb4), JSON_QUOTE(?), '$.properties."wof:tags"'))`,
		"postgres": `EXISTS (SELECT 1 FROM geojson WHERE geojson.id = CAST(spr.id AS BIGINT) AND (CAST(geojson.body AS jsonb) -> 'properties' -> 'wof:tags') @> to_jsonb(CAST(? AS text)))`,
	}

	tag := `x' "y"`

	for engine, condition := range expected {

		s := &SQLSpelunker{engine: engine}

		where, args, err := s.assignFilters(nil, nil, []spelunker.Filter{newTagFilter(t, tag)})

		if err != nil {
			t.Fatalf("%s: failed to assign filters, %v", engine, err)
		}

		if len(where) != 1 || where[0] != condition {
			t.Fatalf("%s: unexpected condition, %v", engine, where)
		}

		if len(args) != 1 || args[0] != tag {
			t.Fatalf("%s: unexpected args, %v", engine, args)
		}
	}

	s := &SQLSpelunker{engine: "duckdb"}

	if _, _, err := s.assignFilters(nil, nil, []spelunker.Filter{newTagFilter(t, tag)}); err == nil {
		t.Fatal("Expected an error for an unsupported engine")
	}
}
