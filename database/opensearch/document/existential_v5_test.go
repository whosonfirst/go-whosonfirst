package document

import (
	"testing"

	"github.com/tidwall/gjson"
)

func TestV5Lifecycle(t *testing.T) {

	tests := []struct {
		fields             string
		ceased, deprecated int64
	}{
		{``, -1, 0},
		{`,"edtf:cessation":"","edtf:deprecated":""`, -1, -1},
		{`,"edtf:cessation":"uuuu","edtf:deprecated":"u"`, -1, -1},
		{`,"edtf:cessation":"u","edtf:deprecated":"-"`, -1, 0},
		{`,"edtf:cessation":".."`, 0, 0},
		{`,"edtf:cessation":"1995-06-01","edtf:deprecated":"2020"`, 1, 1},
	}

	for _, test := range tests {

		props := `{"wof:id":42,"wof:placetype":"venue"` + test.fields + `}`
		body := []byte(`{"properties":` + props + `,"geometry":null}`)
		doc, err := PrepareSpelunkerV5Document(t.Context(), body)

		if err != nil {
			t.Fatalf("%s: %v", props, err)
		}

		expected := map[string]int64{
			"mz:is_ceased":      test.ceased,
			"mz:is_deprecated":  test.deprecated,
			"mz:is_superseded":  0,
			"mz:is_superseding": 0,
			"mz:is_alt":         0,
		}

		assertInts(t, doc, "", expected)

		current := gjson.GetBytes(doc, "mz:is_current")
		label := gjson.GetBytes(doc, "alt_label")

		if current.Exists() || label.Exists() {
			t.Fatalf("Invented a declaration for %s", props)
		}
	}
}

func TestV5SourceDeclarations(t *testing.T) {

	tests := []struct {
		fields                  string
		superseded, superseding int64
	}{
		{`"wof:supersedes":[],"wof:superseded_by":[]`, 0, 0},
		{`"wof:supersedes":["2"]`, 0, 1},
		{`"wof:superseded_by":[9,"10"]`, 1, 0},
		{`"wof:supersedes":[2],"wof:superseded_by":["10"]`, 1, 1},
	}

	for _, test := range tests {

		body := []byte(`{"wof:id":3,"wof:placetype":"venue","mz:is_current":1,` + test.fields + `}`)
		doc, err := AppendSpelunkerV5Properties(t.Context(), body)

		if err != nil {
			t.Fatal(err)
		}

		expected := map[string]int64{
			"mz:is_current":     1,
			"mz:is_superseded":  test.superseded,
			"mz:is_superseding": test.superseding,
		}

		assertInts(t, doc, "", expected)

		keys := []string{"wof:supersedes", "wof:superseded_by"}

		for _, key := range keys {

			before := gjson.GetBytes(body, key)
			after := gjson.GetBytes(doc, key)

			if before.Raw != after.Raw {
				t.Fatalf("Changed %s", key)
			}
		}
	}
}

func TestV5ConflictingFields(t *testing.T) {

	tests := []string{
		`"src:alt_label":"one","wof:alt_label":"two"`,
		`"src:alt_label":42`,
		`"mz:is_superseded":1`,
		`"wof:is_superseded":0`,
		`"wof:is_ceased":null`,
		`"alt_label":"not-a-source-label"`,
	}

	for _, fields := range tests {

		body := []byte(`{"wof:id":1,"wof:placetype":"venue",` + fields + `}`)
		_, err := AppendSpelunkerV5Properties(t.Context(), body)

		if err == nil {
			t.Fatalf("Accepted conflicting fields %s", fields)
		}
	}
}
