package format

import (
	"bytes"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"
)

// FuzzFormatBytes checks that arbitrary input never panics and that anything which
// formats produces valid JSON that is stable when formatted again.
func FuzzFormatBytes(f *testing.F) {

	fixtures, _ := filepath.Glob("fixtures/*.geojson")

	for _, path := range fixtures {

		body, err := os.ReadFile(path)

		if err != nil {
			f.Fatal(err)
		}

		f.Add(body)
	}

	f.Add([]byte(`{"type":"Feature","id":1,"properties":{},"geometry":{"type":"Point","coordinates":[0,0]}}`))
	f.Add([]byte(`{"type":"Feature","properties":null,"geometry":null}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))

	f.Fuzz(func(t *testing.T, in []byte) {

		out, err := FormatBytes(in)

		if err != nil {
			return
		}

		var v any

		if err := json.Unmarshal(out, &v); err != nil {
			t.Fatalf("formatted output is not valid JSON: %v\n%s", err, out)
		}

		again, err := FormatBytes(out)

		if err != nil {
			t.Fatalf("formatted output can't be formatted again: %v\n%s", err, out)
		}

		if !bytes.Equal(out, again) {
			t.Fatalf("formatting is not idempotent\nfirst:\n%s\nsecond:\n%s", out, again)
		}
	})
}
