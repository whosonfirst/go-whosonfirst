package clone

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tidwall/gjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestCloneWithOptionsSupersedes(t *testing.T) {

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
			"wof:name": "Original",
			"wof:placetype": "venue",
			"wof:repo": "test",
			"src:geom": "unknown",
			"mz:is_current": 1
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

	opts := &CloneOptions{
		Reader:     r,
		Writer:     wr,
		Exporter:   ex,
		SourceID:   100,
		NewID:      200,
		Supersedes: true,
	}

	err = opts.StringProperties.Set("properties.wof:name=Replacement")

	if err != nil {
		t.Fatalf("Failed to set string property, %v", err)
	}

	err = opts.IntProperties.Set("properties.test:count=42")

	if err != nil {
		t.Fatalf("Failed to set int property, %v", err)
	}

	err = opts.FloatProperties.Set("properties.test:score=3.5")

	if err != nil {
		t.Fatalf("Failed to set float property, %v", err)
	}

	new_id, err := CloneWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("CloneWithOptions failed, %v", err)
	}

	if new_id != 200 {
		t.Fatalf("Expected new ID 200, got %d", new_id)
	}

	updated_src, err := os.ReadFile(filepath.Join(data_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated source, %v", err)
	}

	if gjson.GetBytes(updated_src, properties.PATH_MZ_ISCURRENT).Int() != 0 {
		t.Fatalf("Expected source mz:is_current to be 0")
	}

	if !slices.Equal(properties.SupersededBy(updated_src), []int64{200}) {
		t.Fatalf("Expected source wof:superseded_by [200], got %v", properties.SupersededBy(updated_src))
	}

	cloned, err := os.ReadFile(filepath.Join(data_dir, "200", "200.geojson"))

	if err != nil {
		t.Fatalf("Failed to read cloned record, %v", err)
	}

	if gjson.GetBytes(cloned, "properties.wof:name").String() != "Replacement" {
		t.Fatalf("Unexpected cloned wof:name")
	}

	if gjson.GetBytes(cloned, "properties.test:count").Int() != 42 {
		t.Fatalf("Unexpected cloned test:count")
	}

	if gjson.GetBytes(cloned, "properties.test:score").Float() != 3.5 {
		t.Fatalf("Unexpected cloned test:score")
	}

	if !slices.Equal(properties.Supersedes(cloned), []int64{100}) {
		t.Fatalf("Expected clone wof:supersedes [100], got %v", properties.Supersedes(cloned))
	}
}
