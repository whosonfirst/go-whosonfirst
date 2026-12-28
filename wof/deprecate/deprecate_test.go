package supersede

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func TestDeprecateSupersededBy(t *testing.T) {

	ctx := context.Background()

	source, err := os.ReadFile("../../export/fixtures/no-changes.geojson")

	if err != nil {
		t.Fatalf("Failed to read fixture, %v", err)
	}

	other, err := sjson.SetBytes(source, "id", 101)

	if err != nil {
		t.Fatalf("Failed to set id, %v", err)
	}

	other, err = sjson.SetBytes(other, "properties.wof:id", 101)

	if err != nil {
		t.Fatalf("Failed to set wof:id, %v", err)
	}

	root := t.TempDir()
	old_path := filepath.Join(root, "39312189.geojson")
	new_path := filepath.Join(root, "101", "101.geojson")

	if err := os.MkdirAll(filepath.Dir(new_path), 0755); err != nil {
		t.Fatalf("Failed to create directory, %v", err)
	}

	for path, body := range map[string][]byte{old_path: source, new_path: other} {

		if err := os.WriteFile(path, body, 0644); err != nil {
			t.Fatalf("Failed to write %s, %v", path, err)
		}
	}

	cmd := &DeprecateCommand{}

	err = cmd.Run(ctx, []string{"-superseded-by-id", "101", "-superseded-by-reader-uri", "fs://" + root, old_path})

	if err == nil {
		t.Fatalf("Expected missing -superseded-by-writer-uri to fail")
	}

	err = cmd.Run(ctx, []string{"-superseded-by-id", "101", "-superseded-by-reader-uri", "fs://" + root, "-superseded-by-writer-uri", "fs://" + root, old_path})

	if err != nil {
		t.Fatalf("Failed to deprecate record, %v", err)
	}

	body, err := os.ReadFile(new_path)

	if err != nil {
		t.Fatalf("Failed to read superseding record, %v", err)
	}

	if gjson.GetBytes(body, "properties.wof:supersedes.0").Int() != 39312189 {
		t.Fatalf("Expected superseding record to supersede 39312189")
	}
}
