package repo

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tidwall/gjson"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

func TestFixTypesWithOptions(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	src_bad_dir := filepath.Join(tmp, "src-bad")
	src_good_dir := filepath.Join(tmp, "src-good")
	dst_dir := filepath.Join(tmp, "dst")

	err := os.MkdirAll(filepath.Join(src_bad_dir, "100"), 0755)

	if err != nil {
		t.Fatalf("Failed to create src-bad dir, %v", err)
	}

	err = os.MkdirAll(filepath.Join(src_good_dir, "200"), 0755)

	if err != nil {
		t.Fatalf("Failed to create src-good dir, %v", err)
	}

	err = os.MkdirAll(dst_dir, 0755)

	if err != nil {
		t.Fatalf("Failed to create dst dir, %v", err)
	}

	bad_body := `{
		"id": "100",
		"type": "Feature",
		"properties": {
			"wof:id": "100",
			"wof:parent_id": "85669283",
			"wof:name": "Bad Types",
			"wof:placetype": "venue"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	good_body := `{
		"id": 200,
		"type": "Feature",
		"properties": {
			"wof:id": 200,
			"wof:parent_id": 85669283,
			"wof:name": "Good Types",
			"wof:placetype": "venue"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	err = os.WriteFile(filepath.Join(src_bad_dir, "100", "100.geojson"), []byte(bad_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write bad fixture, %v", err)
	}

	err = os.WriteFile(filepath.Join(src_good_dir, "200", "200.geojson"), []byte(good_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write good fixture, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "fs://"+dst_dir)

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &FixTypesOptions{
		IteratorURI: "directory://",
		Sources:     []string{src_bad_dir, src_good_dir},
		Writer:      wr,
	}

	res, err := FixTypesWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("FixTypesWithOptions failed, %v", err)
	}

	if res.Seen != 2 || res.Fixed != 1 || res.Errors != 0 {
		t.Fatalf("Unexpected result: %+v", res)
	}

	expected_sources := []string{src_bad_dir}

	if !slices.Equal(res.FixedSources, expected_sources) {
		t.Fatalf("Expected FixedSources %v, got %v", expected_sources, res.FixedSources)
	}

	fixed, err := os.ReadFile(filepath.Join(dst_dir, "100", "100.geojson"))

	if err != nil {
		t.Fatalf("Failed to read fixed record, %v", err)
	}

	id_rsp := gjson.GetBytes(fixed, "id")

	if id_rsp.Type != gjson.Number || id_rsp.Int() != 100 {
		t.Fatalf("Expected numeric id 100, got %s (%s)", id_rsp.Raw, id_rsp.Type)
	}

	wof_id_rsp := gjson.GetBytes(fixed, "properties.wof:id")

	if wof_id_rsp.Type != gjson.Number || wof_id_rsp.Int() != 100 {
		t.Fatalf("Expected numeric wof:id 100, got %s (%s)", wof_id_rsp.Raw, wof_id_rsp.Type)
	}

	pid_rsp := gjson.GetBytes(fixed, "properties.wof:parent_id")

	if pid_rsp.Type != gjson.Number || pid_rsp.Int() != 85669283 {
		t.Fatalf("Expected numeric wof:parent_id 85669283, got %s (%s)", pid_rsp.Raw, pid_rsp.Type)
	}

	// Clean record should not be written.
	_, stat_err := os.Stat(filepath.Join(dst_dir, "200", "200.geojson"))

	if stat_err == nil {
		t.Fatalf("Expected clean record 200 to be skipped")
	}
}

func TestFixTypesStrictAndFloat(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	src_dir := filepath.Join(tmp, "src")
	err := os.MkdirAll(filepath.Join(src_dir, "100"), 0755)

	if err != nil {
		t.Fatalf("Failed to create src dir, %v", err)
	}

	body := `{
		"id": 100,
		"type": "Feature",
		"properties": {
			"wof:id": 100,
			"wof:parent_id": "not-a-number",
			"geom:latitude": "37.7"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	err = os.WriteFile(filepath.Join(src_dir, "100", "100.geojson"), []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write fixture, %v", err)
	}

	wr, err := go_writer.NewWriter(ctx, "null://")

	if err != nil {
		t.Fatalf("Failed to create writer, %v", err)
	}

	opts := &FixTypesOptions{
		IteratorURI: "directory://",
		Sources:     []string{src_dir},
		Writer:      wr,
		Strict:      true,
		Rules: []TypeRule{
			{Path: "properties.wof:parent_id", Fixer: FixInt64},
			{Path: "properties.geom:latitude", Fixer: FixFloat64},
		},
	}

	_, err = FixTypesWithOptions(ctx, opts)

	if err == nil {
		t.Fatal("Expected error in strict mode for unparseable parent_id")
	}
}

func TestAppendIntPathsFixIDs(t *testing.T) {

	got := appendIntPaths([]string{"properties.wof:id", "properties.sfo:level"}, true)
	expected := []string{
		"properties.wof:id",
		"properties.sfo:level",
		"id",
		"properties.wof:parent_id",
	}

	if !slices.Equal(got, expected) {
		t.Fatalf("Expected %v, got %v", expected, got)
	}
}

func TestFixTypesSourceTemplate(t *testing.T) {

	ctx := context.Background()
	tmp := t.TempDir()

	repo_a := filepath.Join(tmp, "repo-a")
	repo_b := filepath.Join(tmp, "repo-b")

	err := os.MkdirAll(filepath.Join(repo_a, "data", "100"), 0755)

	if err != nil {
		t.Fatalf("Failed to create repo-a data dir, %v", err)
	}

	err = os.MkdirAll(filepath.Join(repo_b, "data", "200"), 0755)

	if err != nil {
		t.Fatalf("Failed to create repo-b data dir, %v", err)
	}

	bad_body := `{
		"id": "100",
		"type": "Feature",
		"properties": {
			"wof:id": "100",
			"wof:parent_id": "85669283",
			"wof:name": "Bad In A"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	good_body := `{
		"id": 200,
		"type": "Feature",
		"properties": {
			"wof:id": 200,
			"wof:parent_id": 85669283,
			"wof:name": "Good In B"
		},
		"geometry": {"type": "Point", "coordinates": [0.0, 0.0]}
	}`

	repo_a_file := filepath.Join(repo_a, "data", "100", "100.geojson")
	err = os.WriteFile(repo_a_file, []byte(bad_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write repo-a fixture, %v", err)
	}

	repo_b_file := filepath.Join(repo_b, "data", "200", "200.geojson")
	err = os.WriteFile(repo_b_file, []byte(good_body), 0644)

	if err != nil {
		t.Fatalf("Failed to write repo-b fixture, %v", err)
	}

	writers := cli_writer.NewWriterSet("", "", false)
	wr, wr_fn, err := buildFixTypesWriter(ctx, writers, "repo://{source}")

	if err != nil {
		t.Fatalf("buildFixTypesWriter failed, %v", err)
	}

	opts := &FixTypesOptions{
		IteratorURI: "repo://",
		Sources:     []string{repo_a, repo_b},
		Writer:      wr,
		WriterFunc:  wr_fn,
	}

	res, err := FixTypesWithOptions(ctx, opts)

	if err != nil {
		t.Fatalf("FixTypesWithOptions failed, %v", err)
	}

	err = writers.Close(ctx)

	if err != nil {
		t.Fatalf("writers.Close failed, %v", err)
	}

	if res.Seen != 2 || res.Fixed != 1 || !slices.Equal(res.FixedSources, []string{repo_a}) {
		t.Fatalf("Unexpected result: %+v", res)
	}

	updated_a, err := os.ReadFile(repo_a_file)

	if err != nil {
		t.Fatalf("Failed to read updated repo-a record, %v", err)
	}

	if gjson.GetBytes(updated_a, "properties.wof:parent_id").Type != gjson.Number {
		t.Fatalf("Expected numeric wof:parent_id in repo-a")
	}

	updated_b, err := os.ReadFile(repo_b_file)

	if err != nil {
		t.Fatalf("Failed to read repo-b record, %v", err)
	}

	if string(updated_b) != good_body {
		t.Fatalf("Expected repo-b record to remain untouched")
	}
}
