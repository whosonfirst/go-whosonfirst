package cessate

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/sfomuseum/go-edtf/parser"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	go_reader "github.com/whosonfirst/go-reader/v2"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestCessateWithOptions(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	data_dir := filepath.Join(tmp, "data")
	err := os.MkdirAll(filepath.Join(data_dir, "100"), 0755)

	if err != nil {
		t.Fatalf("Failed to create data dir, %v", err)
	}

	body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Example",
			"wof:placetype": "venue",
			"wof:repo": "test",
			"src:geom": "unknown",
			"mz:is_current": 1,
			"edtf:cessation": ".."
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	err = os.WriteFile(filepath.Join(data_dir, "100", "100.geojson"), []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write fixture, %v", err)
	}

	r, err := go_reader.NewReader(ctx, "fs://"+data_dir)

	if err != nil {
		t.Fatalf("Failed to create reader, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+data_dir)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	dt, err := parser.ParseString("2026-01-15")

	if err != nil {
		t.Fatalf("Failed to parse EDTF date, %v", err)
	}

	opts := &CessateOptions{
		Reader:       r,
		Writer:       wr,
		Exporter:     ex,
		IDs:          []int64{100},
		Date:         dt,
		SupersededBy: []int64{200, 300},
	}

	err = CessateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("CessateWithOptions failed, %v", err)
	}

	updated, err := os.ReadFile(filepath.Join(data_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated record, %v", err)
	}

	got_date := gjson.GetBytes(updated, properties.PATH_EDTF_CESSATION).String()

	if got_date != "2026-01-15" {
		t.Fatalf("Expected edtf:cessation '2026-01-15', got '%s'", got_date)
	}

	got_current := gjson.GetBytes(updated, properties.PATH_MZ_ISCURRENT).Int()

	if got_current != 0 {
		t.Fatalf("Expected mz:is_current 0, got %d", got_current)
	}

	got_sb := properties.SupersededBy(updated)

	if !slices.Equal(got_sb, []int64{200, 300}) {
		t.Fatalf("Expected wof:superseded_by [200 300], got %v", got_sb)
	}
}
