package repo

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestReExportWithOptions(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	src_dir := filepath.Join(tmp, "src")
	dst_dir := filepath.Join(tmp, "dst")

	err := os.MkdirAll(filepath.Join(src_dir, "100"), 0755)

	if err != nil {
		t.Fatalf("Failed to create src dir, %v", err)
	}

	err = os.MkdirAll(dst_dir, 0755)

	if err != nil {
		t.Fatalf("Failed to create dst dir, %v", err)
	}

	// Missing wof:created, wof:lastmodified, geom:*, etc. so export will modify it.
	record_body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Example",
			"wof:placetype": "venue",
			"wof:repo": "test",
			"src:geom": "unknown"
		},
		"geometry": {"type": "Point", "coordinates": [-122.4, 37.7]}
	}`

	alt_body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"src:alt_label": "custom"
		},
		"geometry": {"type": "Point", "coordinates": [-122.5, 37.8]}
	}`

	err = os.WriteFile(filepath.Join(src_dir, "100", "100.geojson"), []byte(record_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write record fixture, %v", err)
	}

	err = os.WriteFile(filepath.Join(src_dir, "100", "100-alt-custom.geojson"), []byte(alt_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write alt fixture, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+dst_dir)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &ReExportOptions{
		IteratorURI:   "directory://",
		Sources:       []string{src_dir},
		Exporter:      ex,
		Writer:        wr,
		SkipAlt:       true,
		OnlyIfChanged: true,
	}

	err = ReExportWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("ReExportWithOptions failed, %v", err)
	}

	exported, err := os.ReadFile(filepath.Join(dst_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read exported record, %v", err)
	}

	if !gjson.GetBytes(exported, "properties.wof:lastmodified").Exists() {
		t.Fatalf("Expected wof:lastmodified to be populated by export")
	}

	_, alt_err := os.Stat(filepath.Join(dst_dir, "100", "100-alt-custom.geojson"))

	if alt_err == nil {
		t.Fatalf("Expected alternate geometry record to be skipped")
	}

	// Re-exporting the already-exported record with OnlyIfChanged=true should not fail.
	dst2_dir := filepath.Join(tmp, "dst2")
	err = os.MkdirAll(dst2_dir, 0755)

	if err != nil {
		t.Fatalf("Failed to create dst2 dir, %v", err)
	}

	wr2, err := go_writer.NewWriter(ctx, "fs://"+dst2_dir)

	if err != nil {
		t.Fatalf("Failed to create second writer, %v", err)
	}

	opts2 := &ReExportOptions{
		IteratorURI:   "directory://",
		Sources:       []string{dst_dir},
		Exporter:      ex,
		Writer:        wr2,
		SkipAlt:       true,
		OnlyIfChanged: true,
	}

	err = ReExportWithOptions(ctx, opts2)

	if err != nil {
		t.Fatalf("Second ReExportWithOptions failed, %v", err)
	}
}
