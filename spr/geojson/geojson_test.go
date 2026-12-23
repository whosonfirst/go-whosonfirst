package geojson

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/whosonfirst/go-reader/v2"
)

func TestAsFeatureCollectionWithJSON(t *testing.T) {

	ctx := context.Background()

	root, err := filepath.Abs("../../iterate/fixtures/data")

	if err != nil {
		t.Fatalf("Failed to derive fixtures path, %v", err)
	}

	r, err := reader.NewReader(ctx, "fs://"+root)

	if err != nil {
		t.Fatalf("Failed to create reader, %v", err)
	}

	var buf bytes.Buffer

	opts := &AsFeatureCollectionOptions{
		Reader: r,
		Writer: &buf,
		JSONPathResolver: func(ctx context.Context, body []byte) ([]string, error) {
			return []string{"151/183/838/5/1511838385.geojson"}, nil
		},
	}

	err = AsFeatureCollectionWithJSON(ctx, nil, opts)

	if err != nil {
		t.Fatalf("Failed to write FeatureCollection, %v", err)
	}

	if !bytes.Contains(buf.Bytes(), []byte("FeatureCollection")) || !bytes.Contains(buf.Bytes(), []byte("1511838385")) {
		t.Fatalf("Unexpected output: %s", buf.String())
	}
}
