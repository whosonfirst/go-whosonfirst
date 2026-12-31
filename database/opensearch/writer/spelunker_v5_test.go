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

func TestV5ConflictingLabelsBeforeAlternateSkip(t *testing.T) {

	uri := "opensearch://localhost:9200/places?bulk-index=false&schema=v5"
	wr, err := NewOpensearchV2Writer(t.Context(), uri)

	if err != nil {
		t.Fatal(err)
	}

	body := `{"properties":{"wof:id":42,"src:alt_label":"one","wof:alt_label":"two"},"geometry":null}`
	reader := strings.NewReader(body)
	_, err = wr.Write(t.Context(), "42.geojson", reader)
	close_err := wr.Close(t.Context())

	if close_err != nil {
		t.Fatal(close_err)
	}

	if err == nil {
		t.Fatal("Skipped alternate before checking for conflicting labels")
	}

	if !strings.Contains(err.Error(), "Conflicting") {
		t.Fatalf("Expected label conflict, got %v", err)
	}
}

func TestGraphSchemaOptIn(t *testing.T) {

	schemas := []string{"", "&schema=v5"}

	for _, schema := range schemas {

		handler := func(rsp http.ResponseWriter, req *http.Request) {

			body, err := io.ReadAll(req.Body)

			if err != nil {
				t.Error(err)
				return
			}

			doc := gjson.ParseBytes(body)
			principal := doc.Get("graph_is_principal")
			ancestors := doc.Get("hierarchy_ids")

			if schema == "" {

				if principal.Exists() || ancestors.Exists() {
					t.Error("Default writer unexpectedly added graph fields")
				}
			} else {

				region := doc.Get("wof:hierarchy.0.region_id")
				geometry := doc.Get("geom:type")

				if !principal.Bool() || geometry.String() != "Point" {
					t.Errorf("Expected a principal point feature: %s", body)
				}

				if region.Raw != "9007199254740993" || ancestors.Raw != "[0,9007199254740993]" {
					t.Errorf("Lost hierarchy ID precision: %s", body)
				}
			}

			rsp.Header().Set("Content-Type", "application/json")
			fmt.Fprint(rsp, `{"result":"created"}`)
		}

		server := httptest.NewServer(http.HandlerFunc(handler))
		defer server.Close()

		address := server.Listener.Addr()
		uri := "opensearch://" + address.String() + "/places?bulk-index=false" + schema
		wr, err := NewOpensearchV2Writer(t.Context(), uri)

		if err != nil {
			t.Fatal(err)
		}

		body := `{"properties":{"wof:id":42,"wof:placetype":"venue","wof:belongsto":[8],
			"wof:hierarchy":[{"region_id":9007199254740993,"venue_id":42},{"planet_id":0,"county_id":-1}]},
			"geometry":{"type":"Point","coordinates":[1,2]}}`

		reader := strings.NewReader(body)
		_, err = wr.Write(t.Context(), "42.geojson", reader)
		close_err := wr.Close(t.Context())

		if err != nil || close_err != nil {
			t.Fatalf("Write: %v, close: %v", err, close_err)
		}
	}
}
