package ensure

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/tidwall/gjson"
)

const test_record = `{"type":"Feature","properties":{"wof:id":1,"wof:name":"Test","wof:placetype":"locality","wof:country":"CA","wof:repo":"test","wof:parent_id":-1,"src:geom":"test","test:source":"abc","test:number":7},"geometry":{"type":"Point","coordinates":[1,2]}}`

// run invokes the command on a temporary copy of test_record and returns the written record, or nil if none was written.
func run(t *testing.T, args ...string) ([]byte, error) {

	t.Helper()

	// The multi-value flags are package variables which accumulate between calls
	str_properties, int_properties, float_properties, bool_properties = nil, nil, nil, nil
	geom_property = multi.KeyValueStringFlag{}

	source := t.TempDir()
	target := t.TempDir()

	err := os.WriteFile(filepath.Join(source, "1.geojson"), []byte(test_record), 0644)

	if err != nil {
		t.Fatal(err)
	}

	args = append([]string{"-iterator-uri", "directory://", "-writer-uri", "fs://" + target}, args...)
	args = append(args, source)

	err = (&EnsurePropertyCommand{}).Run(context.Background(), args)

	if err != nil {
		return nil, err
	}

	body, err := os.ReadFile(filepath.Join(target, "1", "1.geojson"))

	if os.IsNotExist(err) {
		return nil, nil
	}

	return body, err
}

func TestRun(t *testing.T) {

	geom_file := filepath.Join(t.TempDir(), "geom.geojson")

	err := os.WriteFile(geom_file, []byte(`{"type":"Feature","properties":{},"geometry":{"type":"Point","coordinates":[3,4]}}`), 0644)

	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		args []string
		path string
		want string
	}{
		{"typed values", []string{"-int-property", "properties.test:int=5"}, "properties.test:int", `5`},
		{"boolean", []string{"-boolean-property", "properties.test:bool=true"}, "properties.test:bool", `true`},
		{"string from property", []string{"-string-property", "properties.test:copy=x", "-string-property-from", "properties.test:source"}, "properties.test:copy", `"abc"`},
		{"int from property", []string{"-int-property", "properties.test:copy=0", "-int-property-from", "properties.test:number"}, "properties.test:copy", `7`},
		{"wkt geometry", []string{"-geometry-property", "wkt=POINT(3 4)"}, "geometry.coordinates.0", `3`},
		{"geojson geometry", []string{"-geometry-property", `geojson={"type":"Point","coordinates":[3,4]}`}, "geometry.coordinates.1", `4`},
		{"file geometry", []string{"-geometry-property", "file=" + geom_file}, "geometry.coordinates.0", `3`},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			body, err := run(t, tt.args...)

			if err != nil {
				t.Fatal(err)
			}

			if got := gjson.GetBytes(body, tt.path).Raw; got != tt.want {
				t.Errorf("%s = %s, want %s", tt.path, got, tt.want)
			}
		})
	}
}

func TestRunUnchanged(t *testing.T) {

	body, err := run(t, "-int-property", "properties.test:number=7")

	if err != nil {
		t.Fatal(err)
	}

	if body != nil {
		t.Errorf("unchanged record was written: %s", body)
	}
}

func TestRunErrors(t *testing.T) {

	tests := map[string][]string{
		"missing source":    {"-string-property", "properties.a=x", "-string-property-from", "properties.nope"},
		"wrong source type": {"-int-property", "properties.a=0", "-int-property-from", "properties.test:source"},
		"bad geometry":      {"-geometry-property", "wkt=nope"},
		"unknown geometry":  {"-geometry-property", "nope=1"},
	}

	for name, args := range tests {

		t.Run(name, func(t *testing.T) {

			body, err := run(t, args...)

			if err == nil || body != nil {
				t.Errorf("expected an error and no write, got err=%v body=%s", err, body)
			}
		})
	}
}
