package writer

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
)

func TestGraphSchemaOptIn(t *testing.T) {

	for _, schema := range []string{"", "&schema=v5"} {
		server := httptest.NewServer(http.HandlerFunc(func(rsp http.ResponseWriter, req *http.Request) {
			body, err := io.ReadAll(req.Body)

			if err != nil {
				t.Error(err)
				return
			}
			doc := gjson.ParseBytes(body)
			if schema == "" {
				if doc.Get("graph_is_principal").Exists() || doc.Get("hierarchy_ids").Exists() {
					t.Error("Default writer unexpectedly added graph fields")
				}
			} else if !doc.Get("graph_is_principal").Bool() || doc.Get("hierarchy_ids").Raw != "[0,9007199254740993]" ||
				doc.Get("wof:hierarchy.0.region_id").Raw != "9007199254740993" || doc.Get("geom:type").String() != "Point" {
				t.Errorf("Unexpected v5 document: %s", body)
			}
			rsp.Header().Set("Content-Type", "application/json")
			fmt.Fprint(rsp, `{"result":"created"}`)
		}))
		defer server.Close()

		uri := "opensearch://" + server.Listener.Addr().String() + "/places?bulk-index=false" + schema
		wr, err := NewOpensearchV2Writer(t.Context(), uri)

		if err != nil {
			t.Fatal(err)
		}
		body := `{"properties":{"wof:id":42,"wof:placetype":"venue","wof:belongsto":[8],
			"wof:hierarchy":[{"region_id":9007199254740993,"venue_id":42},{"planet_id":0,"county_id":-1}]},
			"geometry":{"type":"Point","coordinates":[1,2]}}`
		_, err = wr.Write(t.Context(), "42.geojson", strings.NewReader(body))
		close_err := wr.Close(t.Context())

		if err != nil || close_err != nil {
			t.Fatalf("Write: %v, close: %v", err, close_err)
		}
	}
}
