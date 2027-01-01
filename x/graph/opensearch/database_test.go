package opensearch

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/database/opensearch/schema/v5"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

func serveMapping(t *testing.T, next http.HandlerFunc) http.Handler {

	t.Helper()
	body, err := v5.FS.ReadFile("mappings.spelunker.json")

	if err != nil {
		t.Fatal(err)
	}
	return http.HandlerFunc(func(rsp http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/places/_mapping" {
			rsp.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(rsp, `{"places":{"mappings":%s}}`, gjson.GetBytes(body, "mappings").Raw)
			return
		}
		next(rsp, req)
	})
}

func TestIncompatibleMappings(t *testing.T) {

	for _, fields := range []string{
		`"wof:id":{"type":"keyword"}`,
		`"wof:id":{"type":"long","doc_values":false}`,
		`"wof:id":{"type":"long"},"wof:parent_id":{"type":"text"}`,
		`"wof:id":{"type":"long"},"wof:supersedes":{"type":"float"}`,
		`"wof:id":{"type":"long"},"wof:hierarchy":{"enabled":false}`,
		`"wof:id":{"type":"long"},"wof:hierarchy":{"properties":{"venue_id":{"type":"text"}}}`,
		`"wof:id":{"type":"long"},"hierarchy_ids":{"type":"long"}`,
		`"wof:id":{"type":"long"},"graph_is_principal":{"type":"boolean"}`,
	} {
		db := &Database{}
		err := db.configure(gjson.Parse(`{"properties":{` + fields + `}}`))

		if err == nil {
			t.Errorf("Accepted incompatible mappings %s", fields)
		}
	}
}

func TestSearchAfter(t *testing.T) {

	const first int64 = 9007199254740993
	server := httptest.NewServer(serveMapping(t, func(rsp http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)

		if err != nil {
			t.Error(err)
			return
		}
		rsp.Header().Set("Content-Type", "application/json")
		if gjson.GetBytes(body, "size").Int() == 0 {
			fmt.Fprint(rsp, `{"hits":{"total":{"relation":"eq","value":0},"hits":[]}}`)
			return
		}

		start, end := first, first+1000
		cursor := gjson.GetBytes(body, "search_after.0")
		if cursor.Exists() {
			start = cursor.Int() + 1
			if start < first+1000 || start > first+10000 || (start-first)%1000 != 0 {
				t.Errorf("Incorrect cursor %s", cursor.Raw)
				http.Error(rsp, "Invalid cursor", 400)
				return
			}
			end = start + 1
			if gjson.GetBytes(body, "query.bool.filter.1.term.wof:parent_id").Exists() && start < first+10000 {
				end = start + 1000
			}
		}
		fmt.Fprint(rsp, `{"hits":{"hits":[`)
		for id := start; id < end; id++ {
			if id > start {
				fmt.Fprint(rsp, ",")
			}
			fmt.Fprintf(rsp, `{"_source":{"wof:id":%d,"wof:supersedes":[2,2,3]}}`, id)
		}
		fmt.Fprint(rsp, `]}}`)
	}))
	defer server.Close()

	db, err := NewDatabase(t.Context(), "opensearch://"+server.Listener.Addr().String()+"/places")

	if err != nil {
		t.Fatal(err)
	}
	claims, err := db.GetSupersessionDeclarations(t.Context(), 2)

	if err != nil || len(claims) != 1001 || claims[1000].ID != first+1000 {
		t.Fatalf("Expected 1001 distinct declarations, got %d: %v", len(claims), err)
	}

	page, err := db.GetChildren(t.Context(), 0, graph.Page{Offset: 10000, Limit: 1})
	if err != nil || len(page) != 1 || page[0].ID != first+10000 {
		t.Fatalf("Unexpected deep page %v: %v", page, err)
	}
}

func TestRejectIncompleteIndex(t *testing.T) {

	for _, response := range []string{
		`{"hits":{"total":{"relation":"eq","value":1}}}`,
		`{"timed_out":true,"hits":{"total":{"relation":"eq","value":0}}}`,
		`{"_shards":{"failed":1},"hits":{"total":{"relation":"eq","value":0}}}`,
	} {
		server := httptest.NewServer(serveMapping(t, func(rsp http.ResponseWriter, req *http.Request) {
			rsp.Header().Set("Content-Type", "application/json")
			fmt.Fprint(rsp, response)
		}))
		_, err := NewDatabase(t.Context(), "opensearch://"+server.Listener.Addr().String()+"/places")
		server.Close()

		if err == nil {
			t.Errorf("Accepted incomplete index: %s", response)
		}
	}
}
