package export

import (
	"context"
	"os"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

func TestExportEditedCanonicalRecord(t *testing.T) {

	ctx := context.Background()

	ex, err := NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	source, err := os.ReadFile("fixtures/no-changes.geojson")

	if err != nil {
		t.Fatalf("Failed to read fixture, %v", err)
	}

	_, canonical, err := ex.Export(ctx, source)

	if err != nil {
		t.Fatalf("Failed to export fixture, %v", err)
	}

	old_body, err := sjson.SetBytes(canonical, "properties.wof:lastmodified", 100)

	if err != nil {
		t.Fatalf("Failed to set lastmodified, %v", err)
	}

	changed, _, err := ExportEdited(ctx, ex, old_body, old_body)

	if err != nil || changed {
		t.Fatalf("Expected unedited record to be unchanged, changed: %t, error: %v", changed, err)
	}

	new_body, err := sjson.SetBytes(old_body, "properties.wof:name", "Edited")

	if err != nil {
		t.Fatalf("Failed to set name, %v", err)
	}

	changed, body, err := ExportEdited(ctx, ex, old_body, new_body)

	if err != nil || !changed {
		t.Fatalf("Expected edited record to be changed, changed: %t, error: %v", changed, err)
	}

	if gjson.GetBytes(body, "properties.wof:lastmodified").Int() <= 100 {
		t.Fatalf("Expected wof:lastmodified to be updated")
	}

	invalid_body, err := sjson.DeleteBytes(old_body, "properties.wof:placetype")

	if err != nil {
		t.Fatalf("Failed to delete placetype, %v", err)
	}

	_, _, err = ExportEdited(ctx, ex, old_body, invalid_body)

	if err == nil {
		t.Fatalf("Expected invalid edited record to fail")
	}
}

func TestExportNullGeometry(t *testing.T) {

	ctx := context.Background()

	ex, err := NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	source, err := os.ReadFile("fixtures/no-changes.geojson")

	if err != nil {
		t.Fatalf("Failed to read fixture, %v", err)
	}

	body, err := sjson.SetRawBytes(source, "geometry", []byte("null"))

	if err != nil {
		t.Fatalf("Failed to set geometry, %v", err)
	}

	_, _, err = ex.Export(ctx, body)

	if err == nil {
		t.Fatalf("Expected null geometry to return an error")
	}
}
