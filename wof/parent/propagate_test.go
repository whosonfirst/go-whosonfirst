package parent

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/aaronland/go-json-query"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	go_reader "github.com/whosonfirst/go-reader/v2"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

type memoryWriter struct {
	mu      sync.Mutex
	records map[string][]byte
}

func newMemoryWriter() *memoryWriter {

	w := &memoryWriter{
		records: make(map[string][]byte),
	}

	return w
}

func (w *memoryWriter) Write(ctx context.Context, path string, r io.ReadSeeker) (int64, error) {

	body, err := io.ReadAll(r)

	if err != nil {
		return 0, err
	}

	w.mu.Lock()
	w.records[path] = body
	w.mu.Unlock()

	return int64(len(body)), nil
}

func (w *memoryWriter) WriterURI(ctx context.Context, path string) string {
	return path
}

func (w *memoryWriter) Flush(ctx context.Context) error {
	return nil
}

func (w *memoryWriter) Close(ctx context.Context) error {
	return nil
}

func (w *memoryWriter) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}

func writeFixture(t *testing.T, path string, body string) {

	t.Helper()

	dir := filepath.Dir(path)
	err := os.MkdirAll(dir, 0755)

	if err != nil {
		t.Fatalf("Failed to create dir %s, %v", dir, err)
	}

	err = os.WriteFile(path, []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write fixture %s, %v", path, err)
	}
}

func TestPropagateWithGeometryAndAltSkip(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	parent_dir := filepath.Join(tmp, "parent")
	parent_body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Parent Country",
			"wof:placetype": "country",
			"wof:country": "CA",
			"wof:parent_id": -1,
			"wof:hierarchy": [{"country_id": 100}]
		},
		"geometry": {"type": "Point", "coordinates": [-73.5, 45.5]}
	}`
	writeFixture(t, filepath.Join(parent_dir, "100", "100.geojson"), parent_body)

	target_dir := filepath.Join(tmp, "target")
	child_body := `{
		"id": 200,
		"type": "Feature",
		"properties": {
			"wof:id": 200,
			"wof:name": "Child Region",
			"wof:placetype": "region",
			"wof:country": "XX",
			"wof:parent_id": 999,
			"wof:repo": "test",
			"src:geom": "unknown",
			"wof:hierarchy": [{"country_id": 999, "region_id": 200}],
			"wof:belongsto": [999]
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`
	alt_body := `{
		"id": 200,
		"type": "Feature",
		"properties": {
			"wof:id": 200,
			"src:alt_label": "custom"
		},
		"geometry": {"type": "Point", "coordinates": [1.0, 1.0]}
	}`
	writeFixture(t, filepath.Join(target_dir, "200", "200.geojson"), child_body)
	writeFixture(t, filepath.Join(target_dir, "200", "200-alt-custom.geojson"), alt_body)

	parent_r, err := go_reader.NewReader(ctx, "fs://"+parent_dir)

	if err != nil {
		t.Fatalf("Failed to create parent reader, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	mem_wr := newMemoryWriter()
	var wr go_writer.Writer = mem_wr

	opts := &PropagateOptions{
		ParentReader: parent_r,
		ParentID:     100,
		IteratorURI:  "directory://",
		Sources:      []string{target_dir},
		Exporter:     ex,
		Writer:       wr,
		Geometry:     true,
		Descendants:  false,
	}

	err = PropagateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("PropagateWithOptions failed, %v", err)
	}

	if len(mem_wr.records) != 1 {
		t.Fatalf("Expected 1 written record (alt skipped), got %d", len(mem_wr.records))
	}

	updated, ok := mem_wr.records["200/200.geojson"]

	if !ok {
		t.Fatalf("Expected record at 200/200.geojson, got keys: %v", mem_wr.records)
	}

	pid, err := properties.ParentId(updated)

	if err != nil || pid != 100 {
		t.Fatalf("Expected wof:parent_id 100, got %d (err=%v)", pid, err)
	}

	country := properties.Country(updated)

	if country != "CA" {
		t.Fatalf("Expected wof:country CA, got %s", country)
	}

	hiers := properties.Hierarchies(updated)

	if len(hiers) != 1 || hiers[0]["country_id"] != 100 || hiers[0]["region_id"] != 200 {
		t.Fatalf("Unexpected hierarchies: %v", hiers)
	}

	lon := gjson.GetBytes(updated, "geometry.coordinates.0").Float()

	if lon != -73.5 {
		t.Fatalf("Expected propagated longitude -73.5, got %v", lon)
	}
}

func TestPropagateControlled(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	parent_dir := filepath.Join(tmp, "parent")
	parent_body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Parent Country",
			"wof:placetype": "country",
			"wof:country": "CA",
			"wof:parent_id": -1,
			"wof:controlled": ["wof:hierarchy", "wof:parent_id"],
			"wof:hierarchy": [{"country_id": 100}]
		},
		"geometry": {"type": "Point", "coordinates": [-73.5, 45.5]}
	}`
	writeFixture(t, filepath.Join(parent_dir, "100", "100.geojson"), parent_body)

	repo_dir := filepath.Join(tmp, "repo")
	data_dir := filepath.Join(repo_dir, "data")

	region_body := `{
		"id": 200,
		"type": "Feature",
		"properties": {
			"wof:id": 200,
			"wof:name": "Region",
			"wof:placetype": "region",
			"wof:country": "XX",
			"wof:parent_id": 999,
			"wof:repo": "test",
			"src:geom": "unknown",
			"wof:hierarchy": [{"country_id": 999, "region_id": 200}],
			"wof:belongsto": [999]
		},
		"geometry": {"type": "Point", "coordinates": [-73.6, 45.6]}
	}`
	locality_body := `{
		"id": 300,
		"type": "Feature",
		"properties": {
			"wof:id": 300,
			"wof:name": "Locality",
			"wof:placetype": "locality",
			"wof:country": "XX",
			"wof:parent_id": 200,
			"wof:repo": "test",
			"src:geom": "unknown",
			"wof:hierarchy": [{"country_id": 999, "region_id": 200, "locality_id": 300}],
			"wof:belongsto": [999, 200]
		},
		"geometry": {"type": "Point", "coordinates": [-73.7, 45.7]}
	}`
	writeFixture(t, filepath.Join(data_dir, "200", "200.geojson"), region_body)
	writeFixture(t, filepath.Join(data_dir, "300", "300.geojson"), locality_body)

	parent_r, err := go_reader.NewReader(ctx, "fs://"+parent_dir)

	if err != nil {
		t.Fatalf("Failed to create parent reader, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	var q_flags query.QueryFlags
	err = q_flags.Set("properties.wof:placetype=region")

	if err != nil {
		t.Fatalf("Failed to set query flag, %v", err)
	}

	qs := &query.QuerySet{
		Queries: q_flags,
		Mode:    query.QUERYSET_MODE_ALL,
	}

	mem_wr := newMemoryWriter()

	opts := &PropagateOptions{
		ParentReader:         parent_r,
		ParentID:             100,
		IteratorURI:          "repo://",
		Sources:              []string{repo_dir},
		Exporter:             ex,
		Writer:               mem_wr,
		Controlled:           true,
		Descendants:          true,
		DescendantControlled: true,
		QuerySet:             qs,
	}

	err = PropagateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("PropagateWithOptions failed, %v", err)
	}

	expected := []string{"wof:hierarchy", "wof:parent_id"}

	updated_region, ok := mem_wr.records["200/200.geojson"]

	if !ok {
		t.Fatalf("Expected region 200 to be written")
	}

	r_controlled, has_r := controlledProperties(updated_region)

	if !has_r || !slices.Equal(r_controlled, expected) {
		t.Fatalf("Expected region wof:controlled %v, got %v (exists=%v)", expected, r_controlled, has_r)
	}

	updated_locality, ok := mem_wr.records["300/300.geojson"]

	if !ok {
		t.Fatalf("Expected locality 300 to be written")
	}

	l_controlled, has_l := controlledProperties(updated_locality)

	if !has_l || !slices.Equal(l_controlled, expected) {
		t.Fatalf("Expected locality wof:controlled %v, got %v (exists=%v)", expected, l_controlled, has_l)
	}
}

func TestPropagateMultiRepoWriters(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	// Repo A holds the parent.
	repo_a_dir := filepath.Join(tmp, "repo-a")
	parent_body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:name": "Parent Country",
			"wof:placetype": "country",
			"wof:country": "CA",
			"wof:repo": "repo-a",
			"wof:parent_id": -1,
			"wof:hierarchy": [{"country_id": 100}]
		},
		"geometry": {"type": "Point", "coordinates": [-73.5, 45.5]}
	}`
	writeFixture(t, filepath.Join(repo_a_dir, "data", "100", "100.geojson"), parent_body)

	// Repo B holds the Wave 0 target (region 200).
	repo_b_dir := filepath.Join(tmp, "repo-b")
	region_body := `{
		"id": 200,
		"type": "Feature",
		"properties": {
			"wof:id": 200,
			"wof:name": "Region in B",
			"wof:placetype": "region",
			"wof:country": "XX",
			"wof:repo": "repo-b",
			"wof:parent_id": 999,
			"src:geom": "unknown",
			"wof:hierarchy": [{"country_id": 999, "region_id": 200}],
			"wof:belongsto": [999]
		},
		"geometry": {"type": "Point", "coordinates": [-73.6, 45.6]}
	}`
	writeFixture(t, filepath.Join(repo_b_dir, "data", "200", "200.geojson"), region_body)

	// Repo C lives at a separate path and holds a descendant (locality 300) parented by region 200.
	repo_c_dir := filepath.Join(tmp, "other-place", "custom-c")
	locality_body := `{
		"id": 300,
		"type": "Feature",
		"properties": {
			"wof:id": 300,
			"wof:name": "Locality in C",
			"wof:placetype": "locality",
			"wof:country": "XX",
			"wof:repo": "repo-c",
			"wof:parent_id": 200,
			"src:geom": "unknown",
			"wof:hierarchy": [{"country_id": 999, "region_id": 200, "locality_id": 300}],
			"wof:belongsto": [999, 200]
		},
		"geometry": {"type": "Point", "coordinates": [-73.7, 45.7]}
	}`
	writeFixture(t, filepath.Join(repo_c_dir, "data", "300", "300.geojson"), locality_body)

	parent_r, err := go_reader.NewReader(ctx, "repo://"+repo_a_dir)

	if err != nil {
		t.Fatalf("Failed to create parent reader, %v", err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatalf("Failed to create exporter, %v", err)
	}

	writers := cli_writer.NewWriterSet("", "", false)
	raw_writers := []string{
		"repo-c=repo://" + repo_c_dir,
		"repo://" + tmp + "/{repo}",
	}

	wr, wr_fn, err := buildWriter(ctx, writers, raw_writers)

	if err != nil {
		t.Fatalf("buildWriter failed, %v", err)
	}

	var q_flags query.QueryFlags
	err = q_flags.Set("properties.wof:repo=repo-b")

	if err != nil {
		t.Fatalf("Failed to set query flag, %v", err)
	}

	qs := &query.QuerySet{
		Queries: q_flags,
		Mode:    query.QUERYSET_MODE_ALL,
	}

	opts := &PropagateOptions{
		ParentReader: parent_r,
		ParentID:     100,
		IteratorURI:  "repo://",
		Sources:      []string{repo_b_dir, repo_c_dir},
		Exporter:     ex,
		Writer:       wr,
		WriterFunc:   wr_fn,
		Descendants:  true,
		QuerySet:     qs,
	}

	err = PropagateWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("PropagateWithOptions failed, %v", err)
	}

	err = writers.Close(ctx)

	if err != nil {
		t.Fatalf("writers.Close failed, %v", err)
	}

	updated_b, err := os.ReadFile(filepath.Join(repo_b_dir, "data", "200", "200.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated repo B record, %v", err)
	}

	if properties.Country(updated_b) != "CA" {
		t.Fatalf("Expected repo B record country CA, got %s", properties.Country(updated_b))
	}

	b_pid, err := properties.ParentId(updated_b)

	if err != nil || b_pid != 100 {
		t.Fatalf("Expected repo B record parent_id 100, got %d (err=%v)", b_pid, err)
	}

	updated_c, err := os.ReadFile(filepath.Join(repo_c_dir, "data", "300", "300.geojson"))

	if err != nil {
		t.Fatalf("Failed to read updated repo C record, %v", err)
	}

	if properties.Country(updated_c) != "CA" {
		t.Fatalf("Expected repo C record country CA, got %s", properties.Country(updated_c))
	}

	c_pid, err := properties.ParentId(updated_c)

	if err != nil || c_pid != 200 {
		t.Fatalf("Expected repo C record parent_id to remain 200, got %d (err=%v)", c_pid, err)
	}

	c_hiers := properties.Hierarchies(updated_c)

	if len(c_hiers) != 1 || c_hiers[0]["country_id"] != 100 || c_hiers[0]["region_id"] != 200 || c_hiers[0]["locality_id"] != 300 {
		t.Fatalf("Unexpected repo C hierarchies: %v", c_hiers)
	}
}
