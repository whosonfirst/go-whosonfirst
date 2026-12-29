package property

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestRenameWithOptions(t *testing.T) {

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

	body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Example",
			"wof:placetype": "venue",
			"wof:repo": "test",
			"src:geom": "unknown",
			"old:key": "hello"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	err = os.WriteFile(filepath.Join(src_dir, "100", "100.geojson"), []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write fixture, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+dst_dir)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &RenameOptions{
		IteratorURI: "directory://",
		Sources:     []string{src_dir},
		Exporter:    ex,
		Writer:      wr,
		OldProperty: "properties.old:key",
		NewProperty: "properties.new:key",
	}

	err = RenameWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("RenameWithOptions failed, %v", err)
	}

	updated, err := os.ReadFile(filepath.Join(dst_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated record, %v", err)
	}

	if gjson.GetBytes(updated, "properties.old:key").Exists() {
		t.Fatalf("Expected old:key to be deleted")
	}

	got := gjson.GetBytes(updated, "properties.new:key").String()

	if got != "hello" {
		t.Fatalf("Expected new:key to be 'hello', got '%s'", got)
	}
}
