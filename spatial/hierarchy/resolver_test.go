package hierarchy

import (
	"bytes"
	"context"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/whosonfirst/go-whosonfirst/v5/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/flags/existential"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// testSPR implements only the methods used by the resolver and `filter.FilterSPR`.
type testSPR struct {
	spr.StandardPlacesResult
	id         string
	placetype  string
	notCurrent bool
	deprecated int64
	superseded int64
}

func testFlag(i int64) flags.ExistentialFlag {
	fl, _ := existential.NewKnownUnknownFlag(i)
	return fl
}

func testDate() *edtf.EDTFDate {
	d, _ := parser.ParseString("2000-01-01")
	return d
}

func (s *testSPR) Id() string                           { return s.id }
func (s *testSPR) Placetype() string                    { return s.placetype }
func (s *testSPR) Path() string                         { return s.id + ".geojson" }
func (s *testSPR) Inception() *edtf.EDTFDate            { return testDate() }
func (s *testSPR) Cessation() *edtf.EDTFDate            { return testDate() }
func (s *testSPR) IsDeprecated() flags.ExistentialFlag  { return testFlag(s.deprecated) }
func (s *testSPR) IsCeased() flags.ExistentialFlag      { return testFlag(0) }
func (s *testSPR) IsSuperseded() flags.ExistentialFlag  { return testFlag(s.superseded) }
func (s *testSPR) IsSuperseding() flags.ExistentialFlag { return testFlag(0) }

func (s *testSPR) IsCurrent() flags.ExistentialFlag {

	if s.notCurrent {
		return testFlag(0)
	}

	return testFlag(1)
}

type testResults []spr.StandardPlacesResult

func (r testResults) Results() []spr.StandardPlacesResult { return r }

type testQuery struct {
	coord      orb.Point
	placetypes []string
}

// testDatabase treats every record as containing every point, subject to the query filters.
type testDatabase struct {
	database.SpatialDatabase
	records []*testSPR
	queries []testQuery
}

func (db *testDatabase) PointInPolygon(ctx context.Context, coord *orb.Point, fls ...spatial.Filter) (spr.StandardPlacesResults, error) {

	q := testQuery{coord: *coord}

	for _, pt := range fls[0].(*filter.SPRFilter).Placetypes {
		if pt.Placetype() != "" {
			q.placetypes = append(q.placetypes, pt.Placetype())
		}
	}

	db.queries = append(db.queries, q)

	results := testResults{}

	for _, r := range db.records {
		if filter.FilterSPR(fls[0], r) == nil {
			results = append(results, r)
		}
	}

	return results, nil
}

func newTestResolver(t *testing.T, db *testDatabase, skip bool) *PointInPolygonHierarchyResolver {

	t.Helper()

	r, err := NewPointInPolygonHierarchyResolver(context.Background(), &PointInPolygonHierarchyResolverOptions{
		Database:            db,
		SkipPlacetypeFilter: skip,
	})

	if err != nil {
		t.Fatalf("Failed to create resolver, %v", err)
	}

	return r
}

func testFeature(props string, geometry string) []byte {
	return fmt.Appendf(nil, `{"type":"Feature","properties":{%s},"geometry":%s}`, props, geometry)
}

func testRecord(placetype string) []byte {
	props := fmt.Sprintf(`"wof:id":1,"wof:placetype":"%s"`, placetype)
	return testFeature(props, `{"type":"Point","coordinates":[20,10]}`)
}

func resultIds(results []spr.StandardPlacesResult) []string {

	ids := []string{}

	for _, r := range results {
		ids = append(ids, r.Id())
	}

	return ids
}

func TestPointInPolygonCentroid(t *testing.T) {

	reversegeo := `"reversegeo:latitude":1,"reversegeo:longitude":2`
	lbl := `"lbl:latitude":3,"lbl:longitude":4`
	mps := `"mps:latitude":5,"mps:longitude":6`
	point := `{"type":"Point","coordinates":[20,10]}`

	tests := []struct {
		name     string
		props    string
		geometry string
		expected orb.Point // (longitude, latitude)
	}{
		{"reversegeo first", mps + "," + lbl + "," + reversegeo, point, orb.Point{2, 1}},
		{"then lbl", mps + "," + lbl, point, orb.Point{4, 3}},
		{"then mps", mps, point, orb.Point{6, 5}},
		{"incomplete pair is ignored", `"reversegeo:latitude":1,` + lbl, point, orb.Point{4, 3}},
		{"properties without geometry", lbl, `null`, orb.Point{4, 3}},
		{"point", "", point, orb.Point{20, 10}},
		{"multipoint", "", `{"type":"MultiPoint","coordinates":[[10,0],[30,4]]}`, orb.Point{20, 2}},
		{"polygon", "", `{"type":"Polygon","coordinates":[[[10,0],[30,0],[30,4],[10,4],[10,0]]]}`, orb.Point{20, 2}},
	}

	r := newTestResolver(t, &testDatabase{}, false)

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			pt, err := r.PointInPolygonCentroid(context.Background(), testFeature(tt.props, tt.geometry))

			if err != nil {
				t.Fatalf("Unexpected error, %v", err)
			}

			if planar.Distance(*pt, tt.expected) > 0.01 {
				t.Fatalf("Expected %v but got %v", tt.expected, *pt)
			}
		})
	}
}

func TestPointInPolygonCentroidConcavePolygon(t *testing.T) {

	// A "U" shape whose bounding box center is not inside it
	poly := orb.Polygon{{{0, 0}, {10, 0}, {10, 10}, {8, 10}, {8, 2}, {2, 2}, {2, 10}, {0, 10}, {0, 0}}}
	body := testFeature("", `{"type":"Polygon","coordinates":[[[0,0],[10,0],[10,10],[8,10],[8,2],[2,2],[2,10],[0,10],[0,0]]]}`)

	r := newTestResolver(t, &testDatabase{}, false)

	pt, err := r.PointInPolygonCentroid(context.Background(), body)

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if !planar.PolygonContains(poly, *pt) {
		t.Fatalf("Expected %v to be inside the polygon", *pt)
	}
}

func TestPointInPolygonCentroidErrors(t *testing.T) {

	tests := map[string][]byte{
		"null geometry":    testFeature("", `null`),
		"missing geometry": []byte(`{"type":"Feature","properties":{}}`),
		"unsupported type": testFeature("", `{"type":"LineString","coordinates":[[0,0],[1,1]]}`),
	}

	r := newTestResolver(t, &testDatabase{}, false)

	for name, body := range tests {

		t.Run(name, func(t *testing.T) {

			_, err := r.PointInPolygonCentroid(context.Background(), body)

			if err == nil {
				t.Fatal("Expected an error")
			}
		})
	}
}

func TestPointInPolygonContext(t *testing.T) {

	macrohood := &testSPR{id: "macrohood", placetype: "macrohood"}
	borough := &testSPR{id: "borough", placetype: "borough"}
	locality := &testSPR{id: "locality", placetype: "locality"}
	county := &testSPR{id: "county", placetype: "county"}
	region := &testSPR{id: "region", placetype: "region"}

	tests := []struct {
		name       string
		records    []*testSPR
		parents    []string
		candidates []string
		queries    int
	}{
		{"most specific parent wins", []*testSPR{region, locality, borough, macrohood}, []string{"macrohood"}, []string{"macrohood"}, 1},
		{"next parent in preference order", []*testSPR{region, locality, borough}, []string{"borough"}, []string{"borough"}, 1},
		{"nearest ancestor", []*testSPR{region, county}, []string{}, []string{"county"}, 2},
		{"nothing", nil, []string{}, []string{}, 2},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			db := &testDatabase{records: tt.records}
			r := newTestResolver(t, db, false)

			c, err := r.PointInPolygonContext(context.Background(), nil, testRecord("neighbourhood"))

			if err != nil {
				t.Fatalf("Unexpected error, %v", err)
			}

			if !c.ParentsEvaluated {
				t.Fatal("Expected parents to be evaluated")
			}

			if !slices.Equal(resultIds(c.Parents), tt.parents) {
				t.Fatalf("Expected parents %v but got %v", tt.parents, resultIds(c.Parents))
			}

			if !slices.Equal(resultIds(c.Candidates), tt.candidates) {
				t.Fatalf("Expected candidates %v but got %v", tt.candidates, resultIds(c.Candidates))
			}

			if len(db.queries) != tt.queries {
				t.Fatalf("Expected %d queries but got %d", tt.queries, len(db.queries))
			}

			for _, q := range db.queries {
				if q.coord != (orb.Point{20, 10}) {
					t.Fatalf("Expected query for longitude 20, latitude 10 but got %v", q.coord)
				}
			}

			if tt.queries == 2 {

				for _, pt := range db.queries[1].placetypes {
					if slices.Contains(db.queries[0].placetypes, pt) {
						t.Fatalf("Placetype '%s' was queried twice", pt)
					}
				}
			}
		})
	}
}

func TestDeprecatedCandidates(t *testing.T) {

	ctx := context.Background()

	db := &testDatabase{records: []*testSPR{
		{id: "deprecated", placetype: "neighbourhood", deprecated: 1},
		{id: "locality", placetype: "locality"},
		{id: "unknown", placetype: "locality", deprecated: -1},
	}}

	r := newTestResolver(t, db, false)

	// The deprecated neighbourhood must not stop the search before the locality
	c, err := r.PointInPolygonContext(ctx, nil, testRecord("campus"))

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if !slices.Equal(resultIds(c.Candidates), []string{"locality", "unknown"}) {
		t.Fatalf("Unexpected candidates %v", resultIds(c.Candidates))
	}

	rsp, err := c.PIP(ctx, testRecord("campus"), "neighbourhood")

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if len(rsp) != 0 {
		t.Fatalf("Unexpected results %v", resultIds(rsp))
	}

	// Callers can still ask for deprecated records
	c, err = r.PointInPolygonContext(ctx, &filter.SPRInputs{IsDeprecated: []int64{1}}, testRecord("campus"))

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if !slices.Equal(resultIds(c.Candidates), []string{"deprecated"}) {
		t.Fatalf("Unexpected candidates %v", resultIds(c.Candidates))
	}
}

func TestStrategyCandidateOptions(t *testing.T) {

	ctx := context.Background()

	db := &testDatabase{records: []*testSPR{
		{id: "superseded", placetype: "locality", superseded: 1, notCurrent: true},
		{id: "not-current", placetype: "locality", notCurrent: true},
		{id: "deprecated", placetype: "locality", deprecated: 1, notCurrent: true},
		{id: "current", placetype: "locality"},
	}}

	r := newTestResolver(t, db, false)

	tests := map[string][]string{
		"":                          {"current"},
		"?include-superseded=true":  {"superseded", "current"},
		"?include-not-current=true": {"not-current", "current"},
		"?include-superseded=true&include-not-current=true": {"superseded", "not-current", "current"},
	}

	for _, scheme := range []string{"whosonfirst://", "first://", "forgiving://", "single://"} {

		for query, expected := range tests {

			s, err := strategy.NewStrategy(ctx, scheme+query)

			if err != nil {
				t.Fatalf("Failed to create strategy, %v", err)
			}

			inputs := s.(strategy.InputsFilter).FilterInputs(nil)
			c, err := r.PointInPolygonContext(ctx, inputs, testRecord("neighbourhood"))

			if err != nil {
				t.Fatalf("Unexpected error, %v", err)
			}

			if !slices.Equal(resultIds(c.Candidates), expected) {
				t.Fatalf("Expected %v for %s%s but got %v", expected, scheme, query, resultIds(c.Candidates))
			}
		}

		_, err := strategy.NewStrategy(ctx, scheme+"?include-superseded=maybe")

		if err == nil {
			t.Fatalf("Expected an error for %s", scheme)
		}
	}

	// The resolver applies the options of the strategy it is given
	s, err := strategy.NewStrategy(ctx, "first://?include-not-current=true")

	if err != nil {
		t.Fatalf("Failed to create strategy, %v", err)
	}

	var candidates []string

	spy := struct {
		strategy.InputsFilter
		strategy.Strategy
	}{
		s.(strategy.InputsFilter),
		strategy.StrategyFunc(func(ctx context.Context, c *strategy.Context) (*strategy.Resolution, error) {
			candidates = resultIds(c.Candidates)
			return nil, nil
		}),
	}

	_, err = r.ResolveHierarchy(ctx, nil, spy, testRecord("neighbourhood"))

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if !slices.Equal(candidates, []string{"not-current", "current"}) {
		t.Fatalf("Unexpected candidates %v", candidates)
	}
}

func TestSharedInputsNotMutated(t *testing.T) {

	ctx := context.Background()

	for _, skip := range []bool{false, true} {

		t.Run(fmt.Sprintf("skip placetype filter %t", skip), func(t *testing.T) {

			db := &testDatabase{records: []*testSPR{
				{id: "old", placetype: "region", notCurrent: true},
				{id: "current", placetype: "region"},
			}}

			r := newTestResolver(t, db, skip)

			inputs := &filter.SPRInputs{Placetypes: []string{"venue"}, IsCurrent: []int64{1}}
			expected := &filter.SPRInputs{Placetypes: []string{"venue"}, IsCurrent: []int64{1}}

			c, err := r.PointInPolygonContext(ctx, inputs, testRecord("locality"))

			if err != nil {
				t.Fatalf("Unexpected error, %v", err)
			}

			// With the placetype filter skipped 'inputs.Placetypes' is the caller's filter and excludes everything
			want := []string{"current"}

			if skip {
				want = []string{}
			}

			if !slices.Equal(resultIds(c.Candidates), want) {
				t.Fatalf("Expected candidates %v but got %v", want, resultIds(c.Candidates))
			}

			_, err = c.PIP(ctx, testRecord("locality"), "county")

			if err != nil {
				t.Fatalf("Unexpected error, %v", err)
			}

			if !reflect.DeepEqual(inputs, expected) {
				t.Fatalf("Inputs were modified: %v", inputs)
			}
		})
	}
}

func TestSkipPlacetypeFilter(t *testing.T) {

	db := &testDatabase{records: []*testSPR{
		{id: "venue", placetype: "venue"},
		{id: "region", placetype: "region"},
	}}

	r := newTestResolver(t, db, true)

	// No wof:placetype property is required
	body := testFeature(`"wof:id":1`, `{"type":"Point","coordinates":[20,10]}`)

	c, err := r.PointInPolygonContext(context.Background(), nil, body)

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if c.ParentsEvaluated || len(c.Parents) != 0 {
		t.Fatalf("Expected parents not to be evaluated")
	}

	if !slices.Equal(resultIds(c.Candidates), []string{"venue", "region"}) {
		t.Fatalf("Unexpected candidates %v", resultIds(c.Candidates))
	}

	if len(db.queries) != 1 || len(db.queries[0].placetypes) != 0 {
		t.Fatalf("Expected a single query without placetypes, got %v", db.queries)
	}
}

func TestResolveAndUpdateNilResolution(t *testing.T) {

	r := newTestResolver(t, &testDatabase{}, false)
	body := testRecord("locality")

	s := strategy.StrategyFunc(func(context.Context, *strategy.Context) (*strategy.Resolution, error) {
		return nil, nil
	})

	changed, new_body, err := r.ResolveAndUpdate(context.Background(), nil, s, body)

	if err != nil {
		t.Fatalf("Unexpected error, %v", err)
	}

	if changed || !bytes.Equal(body, new_body) {
		t.Fatalf("Expected body to be unchanged, got %s", new_body)
	}
}
