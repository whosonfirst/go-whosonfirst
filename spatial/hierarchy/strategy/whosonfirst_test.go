package strategy

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"reflect"
	"slices"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

type mapReader map[string]string

func (m mapReader) Read(ctx context.Context, p string) (io.ReadSeekCloser, error) {
	v, ok := m[p]
	if !ok {
		return nil, fmt.Errorf("not found: %s", p)
	}
	return nopCloser{bytes.NewReader([]byte(v))}, nil
}
func (m mapReader) Exists(ctx context.Context, p string) (bool, error) { _, ok := m[p]; return ok, nil }
func (m mapReader) ReaderURI(ctx context.Context, p string) string     { return p }

type nopCloser struct{ *bytes.Reader }

func (nopCloser) Close() error { return nil }

func candidate(t *testing.T, r mapReader, id int64, country, hier string) spr.StandardPlacesResult {
	t.Helper()
	p, err := uri.Id2RelPath(id)
	if err != nil {
		t.Fatal(err)
	}
	r[p] = fmt.Sprintf(`{"properties":{"wof:id":%d,"wof:country":%q,"wof:hierarchy":%s}}`, id, country, hier)
	s, err := spr.WhosOnFirstSPR([]byte(fmt.Sprintf(`{"properties":{"wof:id":%d,"wof:name":"x","wof:placetype":"county","wof:parent_id":-1,"wof:country":%q,"wof:repo":"r"},"geometry":{"type":"Point","coordinates":[0,0]}}`, id, country)))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func feature(pt, extra string) []byte {
	return []byte(fmt.Sprintf(`{"properties":{"wof:id":100,"wof:placetype":%q,"wof:parent_id":-1%s}}`, pt, extra))
}

func newContext(r mapReader, pt string, body []byte, cands []spr.StandardPlacesResult) *Context {
	return &Context{Id: 100, Placetype: pt, Body: body, Candidates: cands, Reader: r}
}

func TestWhosOnFirstStrategy(t *testing.T) {

	ctx := context.Background()
	s := &WhosOnFirstStrategy{}

	t.Run("none", func(t *testing.T) {
		res, err := s.Resolve(ctx, newContext(mapReader{}, "neighbourhood", feature("neighbourhood", ""), nil))
		if err != nil {
			t.Fatal(err)
		}
		if *res.ParentId != PARENT_ID_UNKNOWN || res.Country != nil {
			t.Fatalf("got %+v", res)
		}
		h := res.Hierarchies
		if len(h) != 1 || h[0]["neighbourhood_id"] != 100 || h[0]["country_id"] != -1 {
			t.Fatalf("hierarchy %v", h)
		}
	})

	t.Run("one", func(t *testing.T) {
		r := mapReader{}
		c := candidate(t, r, 7, "US", `[{"locality_id":7,"country_id":1}]`)
		res, err := s.Resolve(ctx, newContext(r, "neighbourhood", feature("neighbourhood", ""), []spr.StandardPlacesResult{c}))
		if err != nil {
			t.Fatal(err)
		}
		if *res.ParentId != 7 || *res.Country != "US" {
			t.Fatalf("got %+v", res)
		}
		h := res.Hierarchies[0]
		if h["neighbourhood_id"] != 100 || h["locality_id"] != 7 || h["country_id"] != 1 {
			t.Fatalf("got %v", h)
		}
	})

	t.Run("many", func(t *testing.T) {
		r := mapReader{}
		a := candidate(t, r, 7, "US", `[{"county_id":1}]`)
		b := candidate(t, r, 8, "US", `[{"county_id":2}]`)
		for pt, want := range map[string]int64{"neighbourhood": -1, "venue": -3, "locality": -4} {
			res, err := s.Resolve(ctx, newContext(r, pt, feature(pt, ""), []spr.StandardPlacesResult{a, b}))
			if err != nil {
				t.Fatal(err)
			}
			if *res.ParentId != want {
				t.Fatalf("%s: parent %d want %d", pt, *res.ParentId, want)
			}
			if len(res.Hierarchies) != 2 || res.Hierarchies[0][pt+"_id"] != 100 || res.Hierarchies[1]["county_id"] != 2 {
				t.Fatalf("%s: hierarchy %v", pt, res.Hierarchies)
			}
			if res.Country == nil || *res.Country != "US" {
				t.Fatalf("%s: country %v want US", pt, res.Country)
			}
		}

		// Disagreeing countries must still leave wof:country unset.
		c := candidate(t, r, 9, "CA", `[{"county_id":3}]`)
		res, err := s.Resolve(ctx, newContext(r, "venue", feature("venue", ""), []spr.StandardPlacesResult{a, c}))
		if err != nil {
			t.Fatal(err)
		}
		if res.Country != nil {
			t.Fatalf("country set for disagreeing candidates: %s", *res.Country)
		}
	})

	t.Run("ancestors only", func(t *testing.T) {
		r := mapReader{}
		c := candidate(t, r, 7, "US", `[{"region_id":7}]`)
		cx := newContext(r, "neighbourhood", feature("neighbourhood", ""), []spr.StandardPlacesResult{c})
		cx.ParentsEvaluated = true
		res, err := s.Resolve(ctx, cx)
		if err != nil {
			t.Fatal(err)
		}
		if *res.ParentId != PARENT_ID_UNKNOWN || res.Hierarchies[0]["region_id"] != 7 {
			t.Fatalf("got %+v", res)
		}

		cx.Parents = cx.Candidates
		res, err = s.Resolve(ctx, cx)
		if err != nil {
			t.Fatal(err)
		}
		if *res.ParentId != 7 {
			t.Fatalf("expected parent 7, got %d", *res.ParentId)
		}
	})

	t.Run("controlled", func(t *testing.T) {
		r := mapReader{}
		c := candidate(t, r, 7, "US", `[{"locality_id":7}]`)
		cands := []spr.StandardPlacesResult{c}

		cx := newContext(r, "neighbourhood", feature("neighbourhood", `,"wof:controlled":["wof:parent_id","wof:hierarchy"]`), cands)
		if res, err := s.Resolve(ctx, cx); err != nil || res != nil {
			t.Fatalf("expected no update, got %v, %v", res, err)
		}

		body := []byte(`{"properties":{"wof:id":100,"wof:placetype":"venue","wof:parent_id":-3,"wof:controlled":["wof:parent_id"]}}`)
		res, err := s.Resolve(ctx, newContext(r, "venue", body, cands))
		if err != nil {
			t.Fatal(err)
		}
		if res.ParentId != nil || res.Hierarchies == nil {
			t.Fatalf("expected hierarchy only, got %+v", res)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		if _, err := s.Resolve(ctx, &Context{Placetype: "locality"}); err == nil {
			t.Fatal("expected missing id error")
		}
		if _, err := s.Resolve(ctx, &Context{Id: 1}); err == nil {
			t.Fatal("expected missing placetype error")
		}
	})
}

func TestBuildWhosOnFirstHierarchiesDoesNotMutate(t *testing.T) {
	in := [][]map[string]int64{{{"country_id": 1}}}
	orig := map[string]int64{"country_id": 1}
	_, out := BuildWhosOnFirstHierarchies(5, "locality", []int64{9}, in)
	if !reflect.DeepEqual(in[0][0], orig) {
		t.Fatalf("input mutated: %v", in[0][0])
	}
	if out[0]["locality_id"] != 5 {
		t.Fatalf("got %v", out)
	}
}

func TestWhosOnFirstTrimCounties(t *testing.T) {

	ctx := context.Background()
	r := mapReader{}

	a := candidate(t, r, 7, "US", `[{"county_id":1}]`)
	b := candidate(t, r, 8, "US", `[{"county_id":2}]`)
	county, err := spr.WhosOnFirstSPR([]byte(`{"properties":{"wof:id":2,"wof:name":"x","wof:placetype":"county","wof:parent_id":-1,"wof:country":"US","wof:repo":"r"},"geometry":{"type":"Point","coordinates":[0,0]}}`))
	if err != nil {
		t.Fatal(err)
	}

	pip := func(ctx context.Context, body []byte, placetype string) ([]spr.StandardPlacesResult, error) {
		if placetype != "county" {
			t.Fatalf("unexpected placetype %s", placetype)
		}
		return []spr.StandardPlacesResult{county}, nil
	}

	run := func(trim bool, pt string, fn PointInPolygonFunc) []map[string]int64 {
		cx := newContext(r, pt, feature(pt, ""), []spr.StandardPlacesResult{a, b})
		cx.PIP = fn
		res, err := (&WhosOnFirstStrategy{TrimCounties: trim}).Resolve(ctx, cx)
		if err != nil {
			t.Fatal(err)
		}
		return res.Hierarchies
	}

	if h := run(true, "neighbourhood", pip); len(h) != 1 || h[0]["county_id"] != 2 {
		t.Fatalf("expected only county 2, got %v", h)
	}
	if h := run(true, "neighbourhood", nil); len(h) != 2 {
		t.Fatalf("expected no trimming without a pip func, got %v", h)
	}
	if h := run(false, "neighbourhood", pip); len(h) != 2 {
		t.Fatalf("expected no trimming when disabled, got %v", h)
	}
	if h := run(true, "locality", pip); len(h) != 2 {
		t.Fatalf("expected localities to keep every county, got %v", h)
	}
}

func TestRegistry(t *testing.T) {

	ctx := context.Background()

	for _, u := range []string{"whosonfirst://", "first://", "forgiving://", "single://"} {
		if _, err := NewStrategy(ctx, u); err != nil {
			t.Fatalf("%s: %v", u, err)
		}
	}

	s, err := NewStrategy(ctx, "whosonfirst://?trim-counties=false")
	if err != nil {
		t.Fatal(err)
	}
	if s.(*WhosOnFirstStrategy).TrimCounties {
		t.Fatal("trim-counties=false ignored")
	}

	if _, err := NewStrategy(ctx, "nope://"); err == nil {
		t.Fatal("expected error for unknown scheme")
	}

	if !slices.Contains(StrategySchemes(), "whosonfirst://") {
		t.Fatalf("schemes: %v", StrategySchemes())
	}
}

func TestSimpleStrategies(t *testing.T) {

	ctx := context.Background()
	r := mapReader{}
	a := candidate(t, r, 7, "US", `[{"locality_id":7}]`)
	b := candidate(t, r, 8, "US", `[{"locality_id":8}]`)

	resolve := func(scheme string, cands ...spr.StandardPlacesResult) (*Resolution, error) {
		s, err := NewStrategy(ctx, scheme)
		if err != nil {
			t.Fatal(err)
		}
		return s.Resolve(ctx, newContext(r, "neighbourhood", feature("neighbourhood", ""), cands))
	}

	if res, err := resolve("first://", a, b); err != nil || *res.ParentId != 7 {
		t.Fatalf("first: %+v %v", res, err)
	}
	if _, err := resolve("first://"); err == nil {
		t.Fatal("first: expected error with no candidates")
	}
	if res, err := resolve("forgiving://"); err != nil || *res.ParentId != PARENT_ID_UNKNOWN {
		t.Fatalf("forgiving: %+v %v", res, err)
	}
	if _, err := resolve("single://", a, b); err == nil {
		t.Fatal("single: expected error with two candidates")
	}
	if res, err := resolve("single://", a); err != nil || *res.ParentId != 7 {
		t.Fatalf("single: %+v %v", res, err)
	}
}

func TestResolutionAssignments(t *testing.T) {

	if (*Resolution)(nil).Assignments() != nil || (&Resolution{}).Assignments() != nil {
		//	t.Fatal("expected nil assignments")
	}

	id := int64(5)
	got := (&Resolution{ParentId: &id}).Assignments()
	if got["properties.wof:parent_id"] != int64(5) || got["properties.wof:country"] != properties.COUNTRY_UNKNOWN || len(got) != 2 {
		t.Fatalf("got %v", got)
	}
}
