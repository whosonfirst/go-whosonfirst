package export

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	wof_id "github.com/whosonfirst/go-whosonfirst/v5/id"
)

// fuzzIdProvider returns a fixed ID so that exporting never calls out to a remote ID service.
type fuzzIdProvider struct{}

func (fuzzIdProvider) NewId(ctx context.Context) (int64, error) { return 1234567890, nil }

func (fuzzIdProvider) Close() error { return nil }

// FuzzExport (which uses a local ID provider rather than the network) checks that arbitrary input never panics and that exporting an exported
// record doesn't report any further changes.
func FuzzExport(f *testing.F) {

	fixtures, _ := filepath.Glob("fixtures/*.geojson")

	for _, path := range fixtures {

		body, err := os.ReadFile(path)

		if err != nil {
			f.Fatal(err)
		}

		f.Add(body)
	}

	f.Add([]byte(`{"type":"Feature","properties":{"wof:id":10,"wof:repo":"0","src:alt_label":"0"},"geometry":{"tYpe":"Point","CoordinAtes":[]}}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(``))
	f.Add([]byte(`{"type":"Feature","properties":{"wof:id":1},"geometry":{"type":"Point","coordinates":[0,0]}}`))

	f.Fuzz(func(t *testing.T, in []byte) {

		ctx := wof_id.ContextWithProvider(context.Background(), fuzzIdProvider{})

		_, out, err := Export(ctx, in)

		if err != nil {
			return
		}

		changed, again, err := Export(ctx, out)

		if err != nil {
			t.Fatalf("exported record can't be exported again: %v\n%s", err, out)
		}

		if changed || !bytes.Equal(out, again) {
			t.Fatalf("export is not idempotent (changed=%t)\nfirst:\n%s\nsecond:\n%s", changed, out, again)
		}
	})
}
