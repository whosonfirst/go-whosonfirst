package create

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	_ "github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestCreateInteractive(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+tmp)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &CreateOptions{
		NewID:     12345,
		Latitude:  37.7749,
		Longitude: -122.4194,
		Exporter:  ex,
		Writer:    wr,
		Input:     strings.NewReader("Stub Place\nvenue\ntest-repo\n\n"),
		Output:    io.Discard,
	}

	id, err := CreateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	if id != 12345 {
		t.Fatalf("Expected ID 12345, got %d", id)
	}

	body, err := os.ReadFile(filepath.Join(tmp, "123", "45", "12345.geojson"))

	if err != nil {
		t.Fatalf("Failed to read created record, %v", err)
	}

	if gjson.GetBytes(body, properties.PATH_WOF_NAME).String() != "Stub Place" {
		t.Fatalf("Unexpected wof:name: %s", gjson.GetBytes(body, properties.PATH_WOF_NAME).String())
	}

	if gjson.GetBytes(body, properties.PATH_WOF_PLACETYPE).String() != "venue" {
		t.Fatalf("Unexpected wof:placetype: %s", gjson.GetBytes(body, properties.PATH_WOF_PLACETYPE).String())
	}

	if gjson.GetBytes(body, properties.PATH_WOF_REPO).String() != "test-repo" {
		t.Fatalf("Unexpected wof:repo: %s", gjson.GetBytes(body, properties.PATH_WOF_REPO).String())
	}

	pid, err := properties.ParentId(body)

	if err != nil || pid != -1 {
		t.Fatalf("Expected default parent_id -1, got %d (err=%v)", pid, err)
	}
}

func TestCreateNonInteractiveMissingRequired(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+tmp)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &CreateOptions{
		NewID:          12345,
		Placetype:      "venue",
		Repo:           "test-repo",
		Exporter:       ex,
		Writer:         wr,
		NonInteractive: true,
	}

	_, err = CreateWithOptions(ctx, opts)

	if err == nil {
		t.Fatal("Expected error when -name is missing in non-interactive mode")
	}
}

func TestCreateWithSpatialDatabase(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn={tmp}")

	if err != nil {
		t.Fatalf("Failed to create sqlite spatial database, %v", err)
	}

	defer db.Disconnect(ctx)

	parent_feature := []byte(`{
		"id": 85922583,
		"type": "Feature",
		"properties": {
			"wof:id": 85922583,
			"wof:name": "SoMa",
			"wof:placetype": "neighbourhood",
			"wof:country": "US",
			"wof:repo": "test",
			"wof:parent_id": -1,
			"wof:hierarchy": [{"locality_id": 85922583, "neighbourhood_id": 85922583}],
			"src:geom": "unknown",
			"edtf:inception": "..",
			"edtf:cessation": "..",
			"mz:is_current": 1
		},
		"geometry": {
			"type": "Polygon",
			"coordinates": [[
				[-122.5, 37.7],
				[-122.3, 37.7],
				[-122.3, 37.85],
				[-122.5, 37.85],
				[-122.5, 37.7]
			]]
		}
	}`)

	err = db.IndexFeature(ctx, parent_feature)

	if err != nil {
		t.Fatalf("Failed to index parent feature, %v", err)
	}

	resolver_opts := &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: db,
	}

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, resolver_opts)

	if err != nil {
		t.Fatalf("Failed to create hierarchy resolver, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+tmp)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &CreateOptions{
		Name:           "SF Venue",
		Placetype:      "venue",
		Repo:           "test-repo",
		NewID:          54321,
		Latitude:       37.7749,
		Longitude:      -122.4194,
		Resolver:       resolver,
		Exporter:       ex,
		Writer:         wr,
		NonInteractive: true,
	}

	id, err := CreateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	if id != 54321 {
		t.Fatalf("Expected ID 54321, got %d", id)
	}

	body, err := os.ReadFile(filepath.Join(tmp, "543", "21", "54321.geojson"))

	if err != nil {
		t.Fatalf("Failed to read created record, %v", err)
	}

	pid, err := properties.ParentId(body)

	if err != nil || pid != 85922583 {
		t.Fatalf("Expected resolved parent_id 85922583, got %d (err=%v)", pid, err)
	}

	if properties.Country(body) != "US" {
		t.Fatalf("Expected resolved country US, got %s", properties.Country(body))
	}

	hiers := properties.Hierarchies(body)

	if len(hiers) != 1 || hiers[0]["locality_id"] != 85922583 || hiers[0]["venue_id"] != 54321 {
		t.Fatalf("Unexpected resolved hierarchies: %v", hiers)
	}
}
