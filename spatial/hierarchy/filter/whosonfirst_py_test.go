package filter

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"reflect"
	"testing"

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

func TestWhosOnFirstCallback(t *testing.T) {

	ctx := context.Background()
	cb := WhosOnFirstUpdateCallback()

	feature := func(pt, extra string) []byte {
		return []byte(fmt.Sprintf(`{"properties":{"wof:id":100,"wof:placetype":%q,"wof:parent_id":-1%s}}`, pt, extra))
	}

	run := func(t *testing.T, r mapReader, body []byte, possible []spr.StandardPlacesResult) map[string]any {
		res, err := WhosOnFirstSPRResultsFunc(ctx, r, body, possible)
		if err != nil {
			t.Fatal(err)
		}
		out, err := cb(ctx, r, res)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	t.Run("none", func(t *testing.T) {
		out := run(t, mapReader{}, feature("neighbourhood", ""), nil)
		if out["properties.wof:parent_id"] != PARENT_ID_UNKNOWN {
			t.Fatalf("parent %v", out["properties.wof:parent_id"])
		}
		h := out["properties.wof:hierarchy"].([]map[string]int64)
		if len(h) != 1 || h[0]["neighbourhood_id"] != 100 || h[0]["country_id"] != -1 {
			t.Fatalf("hierarchy %v", h)
		}
	})

	t.Run("one", func(t *testing.T) {
		r := mapReader{}
		c := candidate(t, r, 7, "US", `[{"locality_id":7,"country_id":1}]`)
		out := run(t, r, feature("neighbourhood", ""), []spr.StandardPlacesResult{c})
		if out["properties.wof:parent_id"] != int64(7) || out["properties.wof:country"] != "US" {
			t.Fatalf("got %v", out)
		}
		want := []map[string]int64{{"locality_id": 7, "country_id": 1, "neighbourhood_id": 100, "region_id": -1}}
		got := out["properties.wof:hierarchy"].([]map[string]int64)
		if got[0]["neighbourhood_id"] != 100 || got[0]["locality_id"] != 7 || got[0]["country_id"] != 1 {
			t.Fatalf("got %v want %v", got, want)
		}
	})

	t.Run("many", func(t *testing.T) {
		r := mapReader{}
		a := candidate(t, r, 7, "US", `[{"county_id":1}]`)
		b := candidate(t, r, 8, "US", `[{"county_id":2}]`)
		for pt, want := range map[string]int64{"neighbourhood": -1, "venue": -3, "locality": -4} {
			out := run(t, r, feature(pt, ""), []spr.StandardPlacesResult{a, b})
			if out["properties.wof:parent_id"] != want {
				t.Fatalf("%s: parent %v want %d", pt, out["properties.wof:parent_id"], want)
			}
			if h := out["properties.wof:hierarchy"].([]map[string]int64); len(h) != 2 || h[0][pt+"_id"] != 100 || h[1]["county_id"] != 2 {
				t.Fatalf("%s: hierarchy %v", pt, h)
			}
			if _, ok := out["properties.wof:country"]; ok {
				t.Fatal("country set for multiple candidates")
			}
		}
	})

	t.Run("controlled", func(t *testing.T) {
		r := mapReader{}
		c := candidate(t, r, 7, "US", `[{"locality_id":7}]`)
		possible := []spr.StandardPlacesResult{c}

		if out := run(t, r, feature("neighbourhood", `,"wof:controlled":["wof:parent_id","wof:hierarchy"]`), possible); out != nil {
			t.Fatalf("expected no update, got %v", out)
		}

		body := []byte(`{"properties":{"wof:id":100,"wof:placetype":"venue","wof:parent_id":-3,"wof:controlled":["wof:parent_id"]}}`)
		out := run(t, r, body, possible)
		if _, ok := out["properties.wof:parent_id"]; ok || out["properties.wof:hierarchy"] == nil {
			t.Fatalf("expected hierarchy only, got %v", out)
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		if _, err := cb(ctx, mapReader{}, nil); err == nil {
			t.Fatal("expected error")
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
