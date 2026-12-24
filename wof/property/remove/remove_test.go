package remove

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
)

const test_record = `{"type":"Feature","properties":{"wof:id":1,"wof:name":"Test","wof:placetype":"locality","wof:country":"CA","wof:repo":"test","wof:parent_id":-1,"src:geom":"test","test:a":1,"test:list":[{"x":1,"y":2},{"x":3,"y":4}]},"geometry":{"type":"Point","coordinates":[1,2]}}`

// run invokes the command on a temporary record named 'fname' and returns the written record, or nil if none was written.
func run(t *testing.T, fname string, paths ...string) ([]byte, error) {

	t.Helper()

	// The multi-value flag is a package variable which accumulates between calls
	properties = nil

	source := t.TempDir()
	target := t.TempDir()

	err := os.WriteFile(filepath.Join(source, fname), []byte(test_record), 0644)

	if err != nil {
		t.Fatal(err)
	}

	args := []string{"-iterator-uri", "directory://", "-writer-uri", "fs://" + target}

	for _, p := range paths {
		args = append(args, "-property", p)
	}

	err = (&RemovePropertyCommand{}).Run(context.Background(), append(args, source))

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

	body, err := run(t, "1.geojson", "properties.test:a", "properties.test:list.#.x")

	if err != nil {
		t.Fatal(err)
	}

	for _, p := range []string{"properties.test:a", "properties.test:list.0.x", "properties.test:list.1.x"} {

		if gjson.GetBytes(body, p).Exists() {
			t.Errorf("%s was not removed", p)
		}
	}

	if got := gjson.GetBytes(body, "properties.test:list.#.y").String(); got != "[2,4]" {
		t.Errorf("sibling values = %s", got)
	}
}

func TestRunNoWrite(t *testing.T) {

	tests := map[string]struct {
		fname string
		path  string
	}{
		"missing property": {"1.geojson", "properties.nope"},
		"missing array":    {"1.geojson", "properties.nope.#.x"},
		"alternate file":   {"1-alt-test.geojson", "properties.test:a"},
	}

	for name, tt := range tests {

		t.Run(name, func(t *testing.T) {

			body, err := run(t, tt.fname, tt.path)

			if err != nil {
				t.Fatal(err)
			}

			if body != nil {
				t.Errorf("record was written: %s", body)
			}
		})
	}
}

func TestRunNestedArrayPath(t *testing.T) {

	_, err := run(t, "1.geojson", "properties.a.#.b.#.c")

	if err == nil {
		t.Error("expected an error for more than one '.#.'")
	}
}
