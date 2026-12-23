package rebuild

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func TestRebuildContinuesAfterSkippedRecord(t *testing.T) {

	ctx := context.Background()

	source, err := os.ReadFile("../../../export/fixtures/no-changes.geojson")

	if err != nil {
		t.Fatalf("Failed to read fixture, %v", err)
	}

	writeRecord := func(root string, id int, parent_id int, region_id int) {

		body := source

		for k, v := range map[string]int{"id": id, "properties.wof:id": id, "properties.wof:parent_id": parent_id, "properties.wof:hierarchy.0.region_id": region_id} {

			body, err = sjson.SetBytes(body, k, v)

			if err != nil {
				t.Fatalf("Failed to set %s, %v", k, err)
			}
		}

		path := filepath.Join(root, fmt.Sprintf("%d", id), fmt.Sprintf("%d.geojson", id))

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("Failed to create directory, %v", err)
		}

		if err := os.WriteFile(path, body, 0644); err != nil {
			t.Fatalf("Failed to write %s, %v", path, err)
		}
	}

	data := t.TempDir()
	parents := t.TempDir()
	out := t.TempDir()

	writeRecord(data, 101, -1, 1)
	writeRecord(data, 102, 103, 1)
	writeRecord(parents, 103, -1, 2)

	cmd := &RebuildHierarchyCommand{}

	err = cmd.Run(ctx, []string{"-iterator-uri", "directory://", "-parent-reader-uri", "fs://" + parents, "-writer-uri", "fs://" + out, data})

	if err != nil {
		t.Fatalf("Failed to rebuild hierarchies, %v", err)
	}

	body, err := os.ReadFile(filepath.Join(out, "102", "102.geojson"))

	if err != nil {
		t.Fatalf("Expected record following the skipped record to be written, %v", err)
	}

	if gjson.GetBytes(body, "properties.wof:lastmodified").Int() <= 1595538790 {
		t.Fatalf("Expected wof:lastmodified to be updated")
	}
}
