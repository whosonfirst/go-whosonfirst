package create

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/tidwall/gjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
)

func TestCreateStub(t *testing.T) {

	ctx := context.Background()

	opts := &StubOptions{
		Name:      "Example Place",
		Placetype: "venue",
		Repo:      "test-repo",
		Latitude:  37.7749,
		Longitude: -122.4194,
		Properties: map[string]any{
			"properties.example:tag": "demo",
		},
	}

	body, err := CreateStub(ctx, opts)

	if err != nil {
		t.Fatalf("CreateStub failed, %v", err)
	}

	if gjson.GetBytes(body, properties.PATH_WOF_NAME).String() != "Example Place" {
		t.Fatalf("Unexpected wof:name: %s", gjson.GetBytes(body, properties.PATH_WOF_NAME).String())
	}

	if gjson.GetBytes(body, properties.PATH_WOF_PLACETYPE).String() != "venue" {
		t.Fatalf("Unexpected wof:placetype: %s", gjson.GetBytes(body, properties.PATH_WOF_PLACETYPE).String())
	}

	if gjson.GetBytes(body, properties.PATH_WOF_REPO).String() != "test-repo" {
		t.Fatalf("Unexpected wof:repo: %s", gjson.GetBytes(body, properties.PATH_WOF_REPO).String())
	}

	if gjson.GetBytes(body, properties.PATH_WOF_PARENTID).Int() != -1 {
		t.Fatalf("Expected default parent_id -1, got %d", gjson.GetBytes(body, properties.PATH_WOF_PARENTID).Int())
	}

	if gjson.GetBytes(body, properties.PATH_SRC_GEOM).String() != "unknown" {
		t.Fatalf("Expected default src:geom 'unknown', got %s", gjson.GetBytes(body, properties.PATH_SRC_GEOM).String())
	}

	if gjson.GetBytes(body, "properties.example:tag").String() != "demo" {
		t.Fatalf("Unexpected example:tag")
	}

	if gjson.GetBytes(body, properties.PATH_WOF_ID).Exists() {
		t.Fatalf("Expected unexported stub without wof:id when ID is 0")
	}
}

func TestCreateStubWithParent(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	parent_dir := filepath.Join(tmp, "100")
	err := os.MkdirAll(parent_dir, 0755)

	if err != nil {
		t.Fatalf("Failed to create parent dir, %v", err)
	}

	parent_body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Parent",
			"wof:placetype": "country",
			"wof:country": "CA",
			"wof:hierarchy": [{"country_id": 100}]
		},
		"geometry": {"type": "Point", "coordinates": [-73.5, 45.5]}
	}`

	err = os.WriteFile(filepath.Join(parent_dir, "100.geojson"), []byte(parent_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write parent fixture, %v", err)
	}

	parent_r, err := go_reader.NewReader(ctx, "fs://"+tmp)

	if err != nil {
		t.Fatalf("Failed to create parent reader, %v", err)
	}

	opts := &StubOptions{
		Name:         "Child",
		Placetype:    "venue",
		Repo:         "test-repo",
		ParentID:     100,
		ParentReader: parent_r,
	}

	body, err := CreateStub(ctx, opts)

	if err != nil {
		t.Fatalf("CreateStub failed, %v", err)
	}

	if properties.Country(body) != "CA" {
		t.Fatalf("Expected inherited country CA, got %s", properties.Country(body))
	}

	hiers := properties.Hierarchies(body)

	if len(hiers) != 1 || hiers[0]["country_id"] != 100 {
		t.Fatalf("Unexpected inherited hierarchies: %v", hiers)
	}
}
