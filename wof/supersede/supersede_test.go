package supersede

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func TestSupersedeExisting(t *testing.T) {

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

	cmd := &SupersedeCommand{}

	err = cmd.Run(ctx, []string{"-superseding-id", "101", "-superseding-reader-uri", "fs://" + root, old_path})

	if err == nil {
		t.Fatalf("Expected missing -superseding-writer-uri to fail")
	}

	body, err := os.ReadFile(old_path)

	if err != nil || string(body) != string(source) {
		t.Fatalf("Expected old record to be untouched, %v", err)
	}

	err = cmd.Run(ctx, []string{"-superseding-id", "101", "-superseding-reader-uri", "fs://" + root, "-superseding-writer-uri", "fs://" + root, old_path})

	if err != nil {
		t.Fatalf("Failed to supersede record, %v", err)
	}

	body, err = os.ReadFile(old_path)

	if err != nil {
		t.Fatalf("Failed to read old record, %v", err)
	}

	if gjson.GetBytes(body, "properties.wof:superseded_by.0").Int() != 101 {
		t.Fatalf("Expected old record to be superseded by 101")
	}

	body, err = os.ReadFile(new_path)

	if err != nil {
		t.Fatalf("Failed to read superseding record, %v", err)
	}

	if gjson.GetBytes(body, "properties.wof:supersedes.0").Int() != 39312189 {
		t.Fatalf("Expected superseding record to supersede 39312189")
	}

	if gjson.GetBytes(body, "properties.wof:lastmodified").Int() <= 1595538790 {
		t.Fatalf("Expected wof:lastmodified to be updated")
	}
}
