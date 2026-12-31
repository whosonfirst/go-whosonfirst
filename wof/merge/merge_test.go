package merge

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	go_reader "github.com/whosonfirst/go-reader/v2"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestMergeCSVWithOptions(t *testing.T) {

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
			"wof:name": "Old Name",
			"wof:placetype": "venue",
			"wof:repo": "test",
			"src:geom": "unknown"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	err = os.WriteFile(filepath.Join(data_dir, "100", "100.geojson"), []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write fixture, %v", err)
	}

	csv_path := filepath.Join(tmp, "updates.csv")
	csv_body := "wof:id,wof:name,sfo:level\n100,New Name,2\n"

	err = os.WriteFile(csv_path, []byte(csv_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write csv, %v", err)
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

	opts := &CSVOptions{
		Reader:       r,
		Writer:       wr,
		Exporter:     ex,
		LookupKey:    "wof:id",
		StringFields: []string{"wof:name"},
		IntFields:    []string{"sfo:level"},
		Paths:        []string{csv_path},
	}

	err = MergeCSVWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("MergeCSVWithOptions failed, %v", err)
	}

	updated, err := os.ReadFile(filepath.Join(data_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated record, %v", err)
	}

	if gjson.GetBytes(updated, "properties.wof:name").String() != "New Name" {
		t.Fatalf("Unexpected wof:name: %s", gjson.GetBytes(updated, "properties.wof:name").String())
	}

	if gjson.GetBytes(updated, "properties.sfo:level").Int() != 2 {
		t.Fatalf("Unexpected sfo:level: %d", gjson.GetBytes(updated, "properties.sfo:level").Int())
	}
}

func TestMergeFeatureCollectionWithOptions(t *testing.T) {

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
			"wof:name": "Old Name",
			"wof:placetype": "venue",
			"wof:repo": "test",
			"src:geom": "unknown",
			"ext:code": "ABC"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	err = os.WriteFile(filepath.Join(data_dir, "100", "100.geojson"), []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write fixture, %v", err)
	}

	fc_path := filepath.Join(tmp, "updates.geojson")
	fc_body := `{
		"type": "FeatureCollection",
		"features": [{
			"type": "Feature",
			"properties": {
				"ext:code": "ABC",
				"wof:name": "Updated Name"
			},
			"geometry": {"type": "Point", "coordinates": [-122.4, 37.7]}
		}]
	}`

	err = os.WriteFile(fc_path, []byte(fc_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write featurecollection, %v", err)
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

	opts := &FeatureCollectionOptions{
		Reader:            r,
		Writer:            wr,
		Exporter:          ex,
		LookupKey:         "properties.ext:code",
		LookupIteratorURI: "directory://",
		LookupSources:     []string{data_dir},
		CopyPaths:         []string{"geometry", "properties.wof:name"},
		Paths:             []string{fc_path},
	}

	err = MergeFeatureCollectionWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("MergeFeatureCollectionWithOptions failed, %v", err)
	}

	updated, err := os.ReadFile(filepath.Join(data_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated record, %v", err)
	}

	if gjson.GetBytes(updated, "properties.wof:name").String() != "Updated Name" {
		t.Fatalf("Unexpected wof:name: %s", gjson.GetBytes(updated, "properties.wof:name").String())
	}

	if gjson.GetBytes(updated, "geometry.coordinates.0").Float() != -122.4 {
		t.Fatalf("Unexpected longitude: %v", gjson.GetBytes(updated, "geometry.coordinates.0").Float())
	}
}
