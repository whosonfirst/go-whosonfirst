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
