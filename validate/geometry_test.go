package validate

import "testing"

func TestValidateGeometry(t *testing.T) {

	valid := []string{
		`{}`,
		`{"geometry":null}`,
		`{"geometry":{"type":"Point","coordinates":[1,2]}}`,
		`{"geometry":{"type":"LineString","coordinates":[[0,0],[1,1]]}}`,
		`{"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}`,
		`{"geometry":{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[1,1],[0,0]]]]}}`,
		`{"geometry":{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[1,2]}]}}`,
	}

	invalid := []string{
		`{"geometry":{"type":"Point","coordinates":[]}}`,
		`{"geometry":{"tYpe":"Point","CoordinAtes":[]}}`,
		`{"geometry":{}}`,
		`{"geometry":{"Type":"Point","coordinates":[1,2]}}`,
		`{"geometry":{"type":"Point"}}`,
		`{"geometry":{"type":"Point","coordinates":null}}`,
		`{"geometry":{"type":"Point","coordinates":[1]}}`,
		`{"geometry":{"type":"Point","coordinates":[1,2,3]}}`,
		`{"geometry":{"type":"Point","coordinates":["a","b"]}}`,
		`{"geometry":{"type":"LineString","coordinates":[[0,0],[]]}}`,
		`{"geometry":{"type":"Polygon","coordinates":[[[0,0],[1]]]}}`,
		`{"geometry":{"type":"MultiPolygon","coordinates":[[[[0,0],[1,0],[]]]]}}`,
		`{"geometry":{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[]}]}}`,
		`{"geometry":{"type":"Polygon","coordinates":[]}}`,
		`{"geometry":{"type":"Polygon","coordinates":[[]]}}`,
		`{"geometry":{"type":"MultiPoint","coordinates":[]}}`,
		`{"geometry":{"type":"GeometryCollection","geometries":[]}}`,
		`not json`,
	}

	for _, s := range valid {

		if err := ValidateGeometry([]byte(s)); err != nil {
			t.Errorf("Expected %s to be valid, got %v", s, err)
		}
	}

	for _, s := range invalid {

		if err := ValidateGeometry([]byte(s)); err == nil {
			t.Errorf("Expected %s to be invalid", s)
		}
	}
}
