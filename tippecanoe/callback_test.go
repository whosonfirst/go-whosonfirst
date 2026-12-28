package tippecanoe

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-ioutil"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-writer/v3"
)

// captureWriter records the bodies written to it by key.
type captureWriter struct {
	writer.Writer
	docs map[string]string
}

func (w *captureWriter) Write(ctx context.Context, key string, r io.ReadSeeker) (int64, error) {
	body, err := io.ReadAll(r)
	w.docs[key] = string(body)
	return int64(len(body)), err
}

const test_feature = `{"type":"Feature","properties":{"wof:id":101,"wof:parent_id":-1,"wof:name":"Test","wof:placetype":"locality","wof:repo":"test","edtf:cessation":"uuuu","src:geom":"test","wof:hierarchy":[{"locality_id":101}]},"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}`

const test_point = `{"type":"Feature","properties":{"wof:id":102},"geometry":{"type":"Point","coordinates":[0,0]}}`

const test_alt = `{"type":"Feature","properties":{"wof:id":101,"src:alt_label":"test"},"geometry":{"type":"Point","coordinates":[0,0]}}`

func TestIterwriterCallbackFuncBuilder(t *testing.T) {

	ctx := context.Background()

	write := func(opts *IterwriterCallbackFuncBuilderOptions, path string, body string) (map[string]string, error) {

		r, err := ioutil.NewReadSeekCloser(strings.NewReader(body))

		if err != nil {
			t.Fatal(err)
		}

		wr := &captureWriter{docs: make(map[string]string)}
		cb := IterwriterCallbackFuncBuilder(opts)

		err = cb(ctx, &iterate.Record{Path: path, Body: r}, wr)
		return wr.docs, err
	}

	docs, err := write(&IterwriterCallbackFuncBuilderOptions{AsSPR: true, AppendSPRProperties: []string{"properties.src:geom", "wof:hierarchy", "missing"}}, "101.geojson", test_feature)

	if err != nil {
		t.Fatal(err)
	}

	props := gjson.Get(docs["101/101.geojson"], "properties")

	if props.Get("mz:uri").String() == "" || props.Get("src:geom").String() != "test" || props.Get("wof:hierarchy.0.locality_id").Int() != 101 || props.Get("missing").Exists() {
		t.Fatalf("Unexpected SPR properties: %s", props.Raw)
	}

	docs, err = write(&IterwriterCallbackFuncBuilderOptions{RequirePolygon: true}, "102.geojson", test_point)

	if err != nil || len(docs) != 0 {
		t.Fatalf("Expected point to be skipped: %v %v", docs, err)
	}

	docs, err = write(&IterwriterCallbackFuncBuilderOptions{AsSPR: true}, "101-alt-test.geojson", test_alt)

	if err != nil || len(docs) != 0 {
		t.Fatalf("Expected alternate geometry to be skipped: %v %v", docs, err)
	}

	docs, err = write(&IterwriterCallbackFuncBuilderOptions{AsSPR: true, IncludeAltGeoms: true}, "101-alt-test.geojson", test_alt)

	if err != nil || docs["101/101-alt-test.geojson"] != test_alt {
		t.Fatalf("Expected alternate geometry to be written unchanged: %v %v", docs, err)
	}

	_, err = write(&IterwriterCallbackFuncBuilderOptions{AsSPR: true}, "102.geojson", test_point)

	if err == nil {
		t.Fatal("Expected SPR error")
	}

	docs, err = write(&IterwriterCallbackFuncBuilderOptions{AsSPR: true, Forgiving: true}, "102.geojson", test_point)

	if err != nil || len(docs) != 0 {
		t.Fatalf("Expected forgiving mode to skip record: %v %v", docs, err)
	}
}
