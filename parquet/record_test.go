package parquet

import (
	"testing"
)

func TestRecordURI(t *testing.T) {

	tests := map[string]string{
		`"wof:id":1`: "1.geojson",
		`"wof:id":1,"src:alt_label":"quattroshapes"`:              "1-alt-quattroshapes.geojson",
		`"wof:id":1,"src:alt_label":"quattroshapes-display-full"`: "1-alt-quattroshapes-display-full.geojson",
	}

	for props, expected := range tests {

		body := `{"type":"Feature","properties":{` + props + `},"geometry":{"type":"Point","coordinates":[0,0]}}`

		rec, err := RecordFromGeoJSONBytes([]byte(body))

		if err != nil {
			t.Fatal(err)
		}

		if rec.URI != expected {
			t.Fatalf("Expected URI %s, got %s", expected, rec.URI)
		}
	}
}

func TestRecordFromGeoJSONBytesUnexpectedTypes(t *testing.T) {

	tests := map[string]string{
		"string wof:id":        `"wof:id":"12345"`,
		"string wof:parent_id": `"wof:id":12345,"wof:parent_id":"85669283"`,
		"numeric placetype":    `"wof:id":12345,"wof:placetype":99`,
		"numeric country":      `"wof:id":12345,"wof:country":1`,
		"numeric alt_label":    `"wof:id":12345,"src:alt_label":1`,
		"missing wof:id":       `"wof:name":"No ID"`,
	}

	for name, props := range tests {

		body := `{"type":"Feature","properties":{` + props + `},"geometry":{"type":"Point","coordinates":[0,0]}}`

		_, err := RecordFromGeoJSONBytes([]byte(body))

		if err == nil {
			t.Fatalf("Expected error for %s, got nil", name)
		}
	}
}
