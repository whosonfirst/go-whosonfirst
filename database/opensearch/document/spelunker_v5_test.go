package document

import (
	"reflect"
	"slices"
	"testing"

	"github.com/tidwall/gjson"
)

func TestSpelunkerV5Enrichments(t *testing.T) {

	body := []byte(`{"type":"Feature","geometry":{"type":"Point","coordinates":[1,2]},
		"properties":{"wof:id":42,"wof:placetype":"venue","mz:is_current":0,"edtf:cessation":"1995",
		"wof:hierarchy":[{"gallery_id":3,"venue_id":42},{"gallery_id":3,"planet_id":0,"region_id":-1}],
		"wof:belongsto":[8],"name:eng_x_preferred":["Example"],"example:source":"original"}}`)
	old, err := PrepareSpelunkerV2Document(t.Context(), body)

	if err != nil {
		t.Fatal(err)
	}

	doc, err := PrepareSpelunkerV5Document(t.Context(), body)

	if err != nil {
		t.Fatal(err)
	}

	fields := gjson.ParseBytes(doc).Map()
	old_fields := gjson.ParseBytes(old).Map()

	for key, value := range old_fields {

		if key == "translations" {

			// The enrichment collects translation keys from an unordered map.
			before := stringsAt(old, key)
			after := stringsAt(doc, key)

			if !slices.Equal(before, after) {
				t.Error("Changed translation keys")
			}
			continue
		}

		before := value.Value()
		after := fields[key].Value()

		if !reflect.DeepEqual(after, before) {
			t.Errorf("Changed v2 field %s", key)
		}
	}

	if fields["hierarchy_ids"].Raw != "[0,3]" || !fields["graph_is_principal"].Bool() {
		t.Fatalf("Unexpected graph fields: %s", doc)
	}
}

func TestSpelunkerV5AlternateLabels(t *testing.T) {

	tests := map[string]bool{
		`"src:alt_label":"other"`:                         false,
		`"wof:alt_label":"other"`:                         false,
		`"src:alt_label":"other","wof:alt_label":"other"`: false,
		`"src:alt_label":"","wof:alt_label":null`:         true,
	}

	for label, principal := range tests {

		body := []byte(`{"wof:id":9007199254740993,"wof:placetype":"venue",` + label + `}`)
		doc, err := AppendSpelunkerV5Properties(t.Context(), body)

		if err != nil {
			t.Fatal(err)
		}

		id := gjson.GetBytes(doc, "wof:id")
		is_principal := gjson.GetBytes(doc, "graph_is_principal")

		if id.Raw != "9007199254740993" {
			t.Errorf("Lost ID precision for %s", label)
		}

		if !is_principal.Exists() || is_principal.Bool() != principal {
			t.Errorf("Unexpected principal flag for %s", label)
		}

		if principal {
			continue
		}

		alt_label := gjson.GetBytes(doc, "alt_label")
		is_alt := gjson.GetBytes(doc, "mz:is_alt")

		if alt_label.String() != "other" || is_alt.Int() != 1 {
			t.Errorf("Missing normalized alternate fields for %s", label)
		}
	}
}
