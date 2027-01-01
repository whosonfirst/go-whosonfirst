package create

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/wkb"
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

func TestCreateWithSpatialDatabaseGeneratesID(t *testing.T) {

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
		Name:           "SF Venue Auto ID",
		Placetype:      "venue",
		Repo:           "test-repo",
		Latitude:       37.7749,
		Longitude:      -122.4194,
		Resolver:       resolver,
		Exporter:       ex,
		Writer:         wr,
		NonInteractive: true,
	}

	created_id, err := CreateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	if created_id <= 0 {
		t.Fatalf("Expected generated positive ID, got %d", created_id)
	}
}

func TestCreateEDTFAndIsCurrent(t *testing.T) {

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

	// Defaults when flags are omitted in non-interactive mode.
	default_opts := &CreateOptions{
		Name:           "Default Temporal",
		Placetype:      "venue",
		Repo:           "test-repo",
		NewID:          67890,
		Latitude:       37.7749,
		Longitude:      -122.4194,
		Exporter:       ex,
		Writer:         wr,
		NonInteractive: true,
	}

	_, err = CreateWithOptions(ctx, default_opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	default_body, err := os.ReadFile(filepath.Join(tmp, "678", "90", "67890.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	if gjson.GetBytes(default_body, "properties.edtf:inception").String() != "" {
		t.Fatalf("Expected default edtf:inception empty, got %q", gjson.GetBytes(default_body, "properties.edtf:inception").String())
	}

	if gjson.GetBytes(default_body, "properties.edtf:cessation").String() != ".." {
		t.Fatalf("Expected default edtf:cessation '..', got %q", gjson.GetBytes(default_body, "properties.edtf:cessation").String())
	}

	if gjson.GetBytes(default_body, "properties.mz:is_current").Int() != 1 {
		t.Fatalf("Expected default mz:is_current 1, got %d", gjson.GetBytes(default_body, "properties.mz:is_current").Int())
	}

	// Explicit values via interactive prompts, including mz:is_current = 0.
	prompt_opts := &CreateOptions{
		Name:      "Historical Place",
		Placetype: "venue",
		Repo:      "test-repo",
		NewID:     67891,
		Latitude:  37.7749,
		Longitude: -122.4194,
		Exporter:  ex,
		Writer:    wr,
		Input:     strings.NewReader("\n1990-01-01\n2005-12-31\n0\n"),
		Output:    io.Discard,
	}

	_, err = CreateWithOptions(ctx, prompt_opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	prompt_body, err := os.ReadFile(filepath.Join(tmp, "678", "91", "67891.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	if gjson.GetBytes(prompt_body, "properties.edtf:inception").String() != "1990-01-01" {
		t.Fatalf("Unexpected edtf:inception: %q", gjson.GetBytes(prompt_body, "properties.edtf:inception").String())
	}

	if gjson.GetBytes(prompt_body, "properties.edtf:cessation").String() != "2005-12-31" {
		t.Fatalf("Unexpected edtf:cessation: %q", gjson.GetBytes(prompt_body, "properties.edtf:cessation").String())
	}

	if gjson.GetBytes(prompt_body, "properties.mz:is_current").Int() != 0 {
		t.Fatalf("Unexpected mz:is_current: %d", gjson.GetBytes(prompt_body, "properties.mz:is_current").Int())
	}
}

func TestCreateMultipleHierarchiesSelection(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	db, err := database.NewSpatialDatabase(ctx, "sqlite://sqlite?dsn={tmp}")

	if err != nil {
		t.Fatalf("Failed to create sqlite spatial database, %v", err)
	}

	defer db.Disconnect(ctx)

	parent_1 := []byte(`{
		"id": 1001,
		"type": "Feature",
		"properties": {
			"wof:id": 1001,
			"wof:name": "Neighborhood One",
			"wof:placetype": "neighbourhood",
			"wof:country": "US",
			"wof:repo": "test",
			"wof:parent_id": -1,
			"wof:hierarchy": [{"country_id": 85633793, "locality_id": 85922583, "neighbourhood_id": 1001}],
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

	parent_2 := []byte(`{
		"id": 1002,
		"type": "Feature",
		"properties": {
			"wof:id": 1002,
			"wof:name": "Neighborhood Two",
			"wof:placetype": "neighbourhood",
			"wof:country": "US",
			"wof:repo": "test",
			"wof:parent_id": -1,
			"wof:hierarchy": [{"country_id": 85633793, "locality_id": 85922583, "neighbourhood_id": 1002}],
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

	parents := [][]byte{parent_1, parent_2}

	for _, p := range parents {
		err = db.IndexFeature(ctx, p)

		if err != nil {
			t.Fatalf("Failed to index parent feature, %v", err)
		}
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

	var prompt_out bytes.Buffer
	pick_opts := &CreateOptions{
		Name:         "Ambiguous Venue",
		Placetype:    "venue",
		Repo:         "test-repo",
		NewID:        77771,
		Latitude:     37.7749,
		Longitude:    -122.4194,
		InceptionSet: true,
		CessationSet: true,
		IsCurrentSet: true,
		Resolver:     resolver,
		Exporter:     ex,
		Writer:       wr,
		Input:        strings.NewReader("1\ny\n"),
		Output:       &prompt_out,
	}

	_, err = CreateWithOptions(ctx, pick_opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	prompt_text := prompt_out.String()
	venue_idx := strings.Index(prompt_text, "venue_id=")
	hood_idx := strings.Index(prompt_text, "neighbourhood_id=")
	loc_idx := strings.Index(prompt_text, "locality_id=")
	country_idx := strings.Index(prompt_text, "country_id=")

	if venue_idx < 0 || hood_idx < venue_idx || loc_idx < hood_idx || country_idx < loc_idx {
		t.Fatalf("Expected ground-up hierarchy order in prompt, got:\n%s", prompt_text)
	}

	picked_body, err := os.ReadFile(filepath.Join(tmp, "777", "71", "77771.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	picked_hiers := properties.Hierarchies(picked_body)

	if len(picked_hiers) != 1 {
		t.Fatalf("Expected 1 selected hierarchy, got %d: %v", len(picked_hiers), picked_hiers)
	}

	pid, err := properties.ParentId(picked_body)

	if err != nil || (pid != 1001 && pid != 1002) {
		t.Fatalf("Expected derived positive parent_id 1001 or 1002, got %d (err=%v)", pid, err)
	}

	ctrl := gjson.GetBytes(picked_body, "properties.wof:controlled").Array()

	if len(ctrl) != 1 || ctrl[0].String() != "wof:hierarchy" {
		t.Fatalf("Expected wof:controlled to contain wof:hierarchy, got %v", ctrl)
	}

	// Default choice 0 keeps all resolved hierarchies and does not add wof:controlled.
	keep_opts := &CreateOptions{
		Name:         "Default Ambiguous Venue",
		Placetype:    "venue",
		Repo:         "test-repo",
		NewID:        77772,
		Latitude:     37.7749,
		Longitude:    -122.4194,
		InceptionSet: true,
		CessationSet: true,
		IsCurrentSet: true,
		Resolver:     resolver,
		Exporter:     ex,
		Writer:       wr,
		Input:        strings.NewReader("0\n"),
		Output:       io.Discard,
	}

	_, err = CreateWithOptions(ctx, keep_opts)

	if err != nil {
		t.Fatalf("CreateWithOptions failed, %v", err)
	}

	keep_body, err := os.ReadFile(filepath.Join(tmp, "777", "72", "77772.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	keep_hiers := properties.Hierarchies(keep_body)

	if len(keep_hiers) != 2 {
		t.Fatalf("Expected both hierarchies to be preserved, got %d: %v", len(keep_hiers), keep_hiers)
	}
}

func TestCreateWithExplicitGeometry(t *testing.T) {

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

	// GeoJSON from file overrides latitude/longitude and prompts for src:geom.
	geom_file := filepath.Join(tmp, "point.geojson")
	geom_data := `{"type":"Point","coordinates":[-122.4192,37.7793]}`
	err = os.WriteFile(geom_file, []byte(geom_data), 0600)

	if err != nil {
		t.Fatal(err)
	}

	var prompt_out bytes.Buffer
	gj_opts := &CreateOptions{
		Name:             "GeoJSON Place",
		Placetype:        "venue",
		Repo:             "test-repo",
		NewID:            88801,
		ParentIDSet:      true,
		Latitude:         0.0,
		Longitude:        0.0,
		Geometry:         geom_file,
		GeometryFormat:   "geojson",
		ExplicitGeometry: true,
		InceptionSet:     true,
		CessationSet:     true,
		IsCurrentSet:     true,
		Exporter:         ex,
		Writer:           wr,
		Input:            strings.NewReader("manual-trace\n"),
		Output:           &prompt_out,
	}

	_, err = CreateWithOptions(ctx, gj_opts)

	if err != nil {
		t.Fatalf("GeoJSON create failed, %v", err)
	}

	if !strings.Contains(prompt_out.String(), "src:geom [unknown]:") {
		t.Fatalf("Expected src:geom prompt, got %q", prompt_out.String())
	}

	gj_body, err := os.ReadFile(filepath.Join(tmp, "888", "01", "88801.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	if gjson.GetBytes(gj_body, "geometry.coordinates.0").Float() != -122.4192 {
		t.Fatalf("Expected geometry override, got %s", gjson.GetBytes(gj_body, "geometry").Raw)
	}

	if gjson.GetBytes(gj_body, "properties.src:geom").String() != "manual-trace" {
		t.Fatalf("Expected src:geom manual-trace, got %q", gjson.GetBytes(gj_body, "properties.src:geom").String())
	}

	// WKT from STDIN ("-").
	wkt_opts := &CreateOptions{
		Name:           "WKT Place",
		Placetype:      "venue",
		Repo:           "test-repo",
		NewID:          88802,
		Geometry:       "-",
		GeometryFormat: "wkt",
		Exporter:       ex,
		Writer:         wr,
		Input:          strings.NewReader("POINT(-122.40 37.78)\n"),
		NonInteractive: true,
	}

	_, err = CreateWithOptions(ctx, wkt_opts)

	if err != nil {
		t.Fatalf("WKT create failed, %v", err)
	}

	wkt_body, err := os.ReadFile(filepath.Join(tmp, "888", "02", "88802.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	if gjson.GetBytes(wkt_body, "geometry.coordinates.0").Float() != -122.40 {
		t.Fatalf("Unexpected WKT geometry: %s", gjson.GetBytes(wkt_body, "geometry").Raw)
	}

	// WKB from file.
	wkb_bytes, err := wkb.Marshal(orb.Point{-122.45, 37.75})

	if err != nil {
		t.Fatal(err)
	}

	wkb_file := filepath.Join(tmp, "point.wkb")
	err = os.WriteFile(wkb_file, wkb_bytes, 0600)

	if err != nil {
		t.Fatal(err)
	}

	wkb_opts := &CreateOptions{
		Name:           "WKB Place",
		Placetype:      "venue",
		Repo:           "test-repo",
		NewID:          88803,
		Geometry:       wkb_file,
		GeometryFormat: "wkb",
		Exporter:       ex,
		Writer:         wr,
		NonInteractive: true,
	}

	_, err = CreateWithOptions(ctx, wkb_opts)

	if err != nil {
		t.Fatalf("WKB create failed, %v", err)
	}

	wkb_body, err := os.ReadFile(filepath.Join(tmp, "888", "03", "88803.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	if gjson.GetBytes(wkb_body, "geometry.coordinates.0").Float() != -122.45 {
		t.Fatalf("Unexpected WKB geometry: %s", gjson.GetBytes(wkb_body, "geometry").Raw)
	}

	// Unsupported format is rejected.
	bad_opts := &CreateOptions{
		Name:           "Bad Format",
		Placetype:      "venue",
		Repo:           "test-repo",
		NewID:          88804,
		Geometry:       geom_file,
		GeometryFormat: "gml",
		Exporter:       ex,
		Writer:         wr,
		NonInteractive: true,
	}

	_, err = CreateWithOptions(ctx, bad_opts)

	if err == nil {
		t.Fatal("Expected unsupported geometry format to fail")
	}
}
