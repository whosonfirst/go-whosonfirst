package document

import (
	"context"
	"slices"
	"testing"

	"github.com/tidwall/gjson"
)

// forBothShapes runs cb against 'props' as a bare (Spelunker) document and nested in a GeoJSON Feature.
// 'prefix' is the gjson path under which the properties are found.
func forBothShapes(t *testing.T, props string, cb func(t *testing.T, body []byte, prefix string)) {

	t.Run("bare", func(t *testing.T) {
		cb(t, []byte(props), "")
	})

	t.Run("feature", func(t *testing.T) {
		cb(t, []byte(`{"type":"Feature","properties":`+props+`}`), "properties.")
	})
}

func stringsAt(body []byte, path string) []string {

	values := make([]string, 0)

	for _, v := range gjson.GetBytes(body, path).Array() {
		values = append(values, v.String())
	}

	slices.Sort(values)
	return values
}

func assertInts(t *testing.T, body []byte, prefix string, expected map[string]int64) {

	t.Helper()

	for k, v := range expected {

		rsp := gjson.GetBytes(body, prefix+k)

		if !rsp.Exists() || rsp.Int() != v {
			t.Errorf("Unexpected value for %s: '%s', expected %d (%s)", k, rsp.Raw, v, body)
		}
	}
}

func TestAppendNameStats(t *testing.T) {

	props := `{
		"name:eng_x_preferred": ["Montreal"],
		"name:eng_x_colloquial": ["MTL", "Mount Royal"],
		"name:fra_x_variant": ["Ville-Marie"],
		"name:fra_x_colloquial": ["La Metropole"],
		"name:und": ["ignored"]
	}`

	forBothShapes(t, props, func(t *testing.T, body []byte, prefix string) {

		body, err := AppendNameStats(context.Background(), body)

		if err != nil {
			t.Fatalf("Failed to append name stats, %v", err)
		}

		assertInts(t, body, prefix, map[string]int64{
			"counts:names_total":      5,
			"counts:names_preferred":  1,
			"counts:names_variant":    1,
			"counts:names_colloquial": 3,
			"counts:names_languages":  2,
		})

		expected := []string{"eng", "eng_x_colloquial", "eng_x_preferred", "fra", "fra_x_colloquial", "fra_x_variant"}

		if got := stringsAt(body, prefix+"translations"); !slices.Equal(got, expected) {
			t.Fatalf("Unexpected translations, %v", got)
		}
	})
}

func TestAppendNameStatsWithoutNames(t *testing.T) {

	forBothShapes(t, `{"wof:name":"x"}`, func(t *testing.T, body []byte, prefix string) {

		body, err := AppendNameStats(context.Background(), body)

		if err != nil {
			t.Fatalf("Failed to append name stats, %v", err)
		}

		assertInts(t, body, prefix, map[string]int64{
			"counts:names_total":      0,
			"counts:names_colloquial": 0,
			"counts:names_languages":  0,
		})

		if rsp := gjson.GetBytes(body, prefix+"translations"); rsp.Raw != "[]" {
			t.Fatalf("Unexpected translations, %s", rsp.Raw)
		}
	})
}

func TestAppendExistentialDetails(t *testing.T) {

	tests := map[string]struct {
		props      string
		deprecated int64
		ceased     int64
	}{
		"no dates":            {`{}`, 0, 0},
		"deprecated":          {`{"edtf:deprecated":"2019-01-01"}`, 1, 0},
		"ceased":              {`{"edtf:cessation":"2019"}`, 0, 1},
		"unknown dates":       {`{"edtf:deprecated":"","edtf:cessation":""}`, 0, 0},
		"unknown 2012 dates":  {`{"edtf:deprecated":"uuuu","edtf:cessation":"uuuu"}`, 0, 0},
		"open cessation":      {`{"edtf:cessation":".."}`, 0, 0},
		"open 2012 cessation": {`{"edtf:cessation":"open"}`, 0, 0},
	}

	for name, tt := range tests {

		t.Run(name, func(t *testing.T) {

			forBothShapes(t, tt.props, func(t *testing.T, body []byte, prefix string) {

				body, err := AppendExistentialDetails(context.Background(), body)

				if err != nil {
					t.Fatalf("Failed to append existential details, %v", err)
				}

				assertInts(t, body, prefix, map[string]int64{
					"mz:is_deprecated": tt.deprecated,
					"mz:is_ceased":     tt.ceased,
				})
			})
		})
	}
}

func TestAppendEDTFRanges(t *testing.T) {

	forBothShapes(t, `{"edtf:inception":"2019-01-02","edtf:cessation":".."}`, func(t *testing.T, body []byte, prefix string) {

		body, err := AppendEDTFRanges(context.Background(), body)

		if err != nil {
			t.Fatalf("Failed to append ranges, %v", err)
		}

		// 2019-01-02T00:00:00Z to 2019-01-02T23:59:59Z
		assertInts(t, body, prefix, map[string]int64{
			"date:inception_outer_start": 1546387200,
			"date:inception_outer_end":   1546473599,
		})

		if gjson.GetBytes(body, prefix+"date:cessation_outer_start").Exists() {
			t.Fatalf("Did not expect cessation ranges for an open date, %s", body)
		}
	})

	t.Run("unknown", func(t *testing.T) {

		for _, props := range []string{`{}`, `{"edtf:inception":"uuuu","edtf:cessation":""}`} {

			body, err := AppendEDTFRanges(context.Background(), []byte(props))

			if err != nil {
				t.Fatalf("Failed to append ranges for %s, %v", props, err)
			}

			if string(body) != props {
				t.Fatalf("Expected %s to be unchanged, got %s", props, body)
			}
		}
	})

	t.Run("invalid", func(t *testing.T) {

		_, err := AppendEDTFRanges(context.Background(), []byte(`{"edtf:inception":"last tuesday"}`))

		if err == nil {
			t.Fatal("Expected an error for an invalid date")
		}
	})
}

func TestAppendConcordances(t *testing.T) {

	forBothShapes(t, `{"wof:concordances":{"gn:id":123,"wd:id":"Q340"}}`, func(t *testing.T, body []byte, prefix string) {

		body, err := AppendConcordancesStats(context.Background(), body)

		if err != nil {
			t.Fatalf("Failed to append concordance stats, %v", err)
		}

		body, err = AppendConcordancesMachineTags(context.Background(), body)

		if err != nil {
			t.Fatalf("Failed to append concordance machine tags, %v", err)
		}

		assertInts(t, body, prefix, map[string]int64{"counts:concordances_total": 2})

		if got := stringsAt(body, prefix+"wof:concordances_sources"); !slices.Equal(got, []string{"gn:id", "wd:id"}) {
			t.Fatalf("Unexpected sources, %v", got)
		}

		if got := stringsAt(body, prefix+"wof:concordances_machinetags"); !slices.Equal(got, []string{"gn:id=123", "wd:id=Q340"}) {
			t.Fatalf("Unexpected machine tags, %v", got)
		}
	})
}

func TestAppendPlacetypeDetails(t *testing.T) {

	forBothShapes(t, `{"wof:placetype":"locality","wof:placetype_alt":["town"]}`, func(t *testing.T, body []byte, prefix string) {

		body, err := AppendPlacetypeDetails(context.Background(), body)

		if err != nil {
			t.Fatalf("Failed to append placetype details, %v", err)
		}

		if gjson.GetBytes(body, prefix+"wof:placetype_id").Int() == 0 {
			t.Fatalf("Missing placetype ID, %s", body)
		}

		if got := stringsAt(body, prefix+"wof:placetype_names"); !slices.Equal(got, []string{"locality", "town"}) {
			t.Fatalf("Unexpected placetype names, %v", got)
		}
	})

	if _, err := AppendPlacetypeDetails(context.Background(), []byte(`{"properties":{}}`)); err == nil {
		t.Fatal("Expected an error for a missing placetype")
	}
}

// Both the Feature wrapper and the geometry are required to derive a v2 document.
func TestPrepareSpelunkerV2Document(t *testing.T) {

	body := []byte(`{"type":"Feature","properties":{"wof:placetype":"locality","edtf:deprecated":"2020","name:eng_x_colloquial":["x"]},"geometry":{"type":"Point","coordinates":[0,0]}}`)

	doc, err := PrepareSpelunkerV2Document(context.Background(), body)

	if err != nil {
		t.Fatalf("Failed to prepare document, %v", err)
	}

	assertInts(t, doc, "", map[string]int64{"mz:is_deprecated": 1, "counts:names_colloquial": 1})

	if gjson.GetBytes(doc, "geom:type").String() != "Point" {
		t.Fatalf("Unexpected geom:type, %s", doc)
	}

	if _, err := PrepareSpelunkerV2Document(context.Background(), []byte(`{"wof:placetype":"locality"}`)); err == nil {
		t.Fatal("Expected an error for a document without properties")
	}
}
