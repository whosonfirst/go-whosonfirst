package sql_test

import (
	"cmp"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/document"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/schema/v5"
	graph_opensearch "github.com/whosonfirst/go-whosonfirst/v5/x/graph/opensearch"
)

// Exercise the shared contract through the real HTTP client and document preparers.
func openSearchFixture(t *testing.T, features [][]byte, version int) *graph_opensearch.Database {

	t.Helper()
	schema, err := v5.FS.ReadFile("mappings.spelunker.json")

	if err != nil {
		t.Fatal(err)
	}
	mapping := gjson.GetBytes(schema, "mappings").Raw
	prepare := document.PrepareSpelunkerV5Document

	if version == 2 {
		prepare = document.PrepareSpelunkerV2Document
		// A v2 index after dynamic mapping, including a string supersession ID.
		mapping = `{"properties":{
			"wof:id":{"type":"long"},"wof:parent_id":{"type":"long"},
			"wof:supersedes":{"type":"text","fields":{"keyword":{"type":"keyword","ignore_above":256}}},
			"wof:superseded_by":{"type":"long"},
			"src:alt_label":{"type":"text","fields":{"keyword":{"type":"keyword"}}},
			"wof:alt_label":{"type":"keyword"},
			"wof:hierarchy":{"properties":{"region_id":{"type":"long"},"gallery_id":{"type":"keyword"},"venue_id":{"type":"long"}}}
		}}`
	}

	docs := make([]gjson.Result, 0, len(features)+2)
	alt := []byte(`{"properties":{"wof:id":2,"src:alt_label":"other","wof:parent_id":0,"wof:placetype":"venue","wof:supersedes":[42]},"geometry":null}`)
	legacy := []byte(`{"properties":{"wof:id":3,"wof:alt_label":"other","wof:parent_id":0,"wof:placetype":"venue","wof:hierarchy":[{"gallery_id":9}]},"geometry":null}`)

	for _, feature := range append(slices.Clone(features), alt, legacy) {
		doc, err := prepare(t.Context(), feature)

		if err != nil {
			t.Fatal(err)
		}
		docs = append(docs, gjson.ParseBytes(doc))
	}

	server := httptest.NewServer(http.HandlerFunc(func(rsp http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/places/_mapping" {
			rsp.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(rsp, `{"places":{"mappings":%s}}`, mapping)
			return
		}
		body, err := io.ReadAll(req.Body)

		if err != nil || req.URL.Path != "/places/_search" {
			t.Errorf("Unexpected search request %s: %v", req.URL, err)
			http.Error(rsp, "Bad request", 400)
			return
		}

		search := gjson.ParseBytes(body)
		query := search.Get("query")
		if version == 2 && strings.Contains(query.Raw, `"wof:supersedes"`) {
			t.Error("Queried analyzed supersession text instead of its keyword field")
		}
		matches := make([]gjson.Result, 0)

		for _, doc := range docs {
			if matchesQuery(doc, query) {
				matches = append(matches, doc)
			}
		}
		size := int(search.Get("size").Int())
		if size > 0 {
			if search.Get("sort.0.wof:id").String() != "asc" {
				t.Error("Missing numeric ID sort")
			}
			slices.SortFunc(matches, func(a, b gjson.Result) int {
				return cmp.Compare(a.Get("wof:id").Int(), b.Get("wof:id").Int())
			})
		} else if !search.Get("track_total_hits").Bool() {
			t.Error("Expected exact count")
		}

		start := min(int(search.Get("from").Int()), len(matches))
		hits := make([]string, 0)
		for _, doc := range matches[start:min(start+size, len(matches))] {
			hits = append(hits, `{"_source":`+doc.Raw+`}`)
		}
		rsp.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(rsp, `{"hits":{"total":{"relation":"eq","value":%d},"hits":[%s]}}`, len(matches), strings.Join(hits, ","))
	}))
	t.Cleanup(server.Close)

	db, err := graph_opensearch.NewDatabase(t.Context(), "opensearch://"+server.Listener.Addr().String()+"/places")

	if err != nil {
		t.Fatal(err)
	}
	caps := db.Capabilities()
	if caps.HierarchyIDs != (version == 5) || caps.PrincipalField != (version == 5) || caps.NumericSupersedes != (version == 5) {
		t.Fatalf("Unexpected v%d capabilities %+v", version, caps)
	}
	if version == 2 {
		caps.HierarchyPaths[0] = "changed"
	}
	return db
}

func matchesQuery(doc, query gjson.Result) bool {

	if query.Get("exists.field").Exists() {
		value := doc.Get(query.Get("exists.field").String())
		return value.Exists() && value.Type != gjson.Null
	}
	if query.Get("bool").Exists() {
		for _, excluded := range query.Get("bool.must_not").Array() {
			if matchesQuery(doc, excluded) {
				return false
			}
		}
		for _, filter := range query.Get("bool.filter").Array() {
			if !matchesQuery(doc, filter) {
				return false
			}
		}
		for _, candidate := range query.Get("bool.should").Array() {
			if matchesQuery(doc, candidate) {
				return true
			}
		}
		return !query.Get("bool.should").Exists()
	}
	for field, want := range query.Get("term").Map() {
		field = strings.TrimSuffix(field, ".keyword")
		field = strings.Replace(field, "wof:hierarchy.", "wof:hierarchy.#.", 1)
		for _, value := range doc.Get(field).Array() {
			if value.String() == want.String() {
				return true
			}
		}
	}
	return false
}
