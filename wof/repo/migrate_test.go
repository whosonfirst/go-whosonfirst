package repo

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/aaronland/go-json-query"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

type failingWriter struct {
	go_writer.Writer
}

func (w failingWriter) Write(ctx context.Context, path string, r io.ReadSeeker) (int64, error) {

	return 0, fmt.Errorf("Simulated write failure")
}

func (w failingWriter) Close(ctx context.Context) error {

	return nil
}

func TestMigrateDryRunAndApply(t *testing.T) {

	ctx := t.Context()
	tmp := t.TempDir()
	src_repo := filepath.Join(tmp, "repo-a")
	dst_repo := filepath.Join(tmp, "repo-b")
	third_repo := filepath.Join(tmp, "repo-c")

	src_data := filepath.Join(src_repo, "data")
	dst_data := filepath.Join(dst_repo, "data")
	third_data := filepath.Join(third_repo, "data")

	dirs := []string{src_data, dst_data, third_data}

	for _, dir := range dirs {
		err := os.MkdirAll(dir, 0755)

		if err != nil {
			t.Fatal(err)
		}
	}

	feat_1 := `{"type":"Feature","id":1,"properties":{"wof:id":1,"wof:name":"One","wof:placetype":"venue","wof:repo":"repo-a","src:geom":"test"},"geometry":{"type":"Point","coordinates":[-122.4,37.7]}}`
	feat_2 := `{"type":"Feature","id":2,"properties":{"wof:id":2,"wof:name":"Two","wof:placetype":"building","wof:repo":"repo-a","src:geom":"test"},"geometry":{"type":"Point","coordinates":[-122.4,37.7]}}`

	err := os.WriteFile(filepath.Join(src_data, "1.geojson"), []byte(feat_1), 0600)

	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(src_data, "2.geojson"), []byte(feat_2), 0600)

	if err != nil {
		t.Fatal(err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatal(err)
	}

	var q_flags query.QueryFlags
	err = q_flags.Set("properties.wof:placetype=venue")

	if err != nil {
		t.Fatal(err)
	}

	qs := &query.QuerySet{
		Queries: q_flags,
		Mode:    query.QUERYSET_MODE_ALL,
	}

	dry_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  src_repo,
		TargetRepo:  dst_repo,
		Exporter:    ex,
		QuerySet:    qs,
		DryRun:      true,
	}

	dry_res, err := MigrateWithOptions(ctx, dry_opts)

	if err != nil {
		t.Fatal(err)
	}

	if dry_res.Seen != 2 || dry_res.Migrated != 1 || dry_res.Skipped != 1 {
		t.Fatalf("Unexpected dry-run result: %+v", dry_res)
	}

	_, err = os.Stat(filepath.Join(src_data, "1.geojson"))

	if err != nil {
		t.Fatalf("Dry-run removed source file: %v", err)
	}

	dst_uri := (&url.URL{Scheme: "repo", Path: filepath.ToSlash(dst_repo)}).String()
	wr, err := go_writer.NewWriter(ctx, dst_uri)

	if err != nil {
		t.Fatal(err)
	}

	apply_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  src_repo,
		TargetRepo:  dst_repo,
		Exporter:    ex,
		Writer:      wr,
		QuerySet:    qs,
		DryRun:      false,
	}

	res, err := MigrateWithOptions(ctx, apply_opts)

	if err != nil {
		t.Fatal(err)
	}

	err = wr.Close(ctx)

	if err != nil {
		t.Fatal(err)
	}

	if res.Seen != 2 || res.Migrated != 1 || res.Skipped != 1 {
		t.Fatalf("Unexpected migration result: %+v", res)
	}

	_, err = os.Stat(filepath.Join(src_data, "1.geojson"))

	if !os.IsNotExist(err) {
		t.Fatalf("Expected source record 1 to be removed, got %v", err)
	}

	_, err = os.Stat(filepath.Join(src_data, "2.geojson"))

	if err != nil {
		t.Fatalf("Expected skipped record 2 to remain in source: %v", err)
	}

	moved_body, err := os.ReadFile(filepath.Join(dst_data, "1", "1.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	repo_val := gjson.GetBytes(moved_body, "properties.wof:repo").String()

	if repo_val != "repo-b" {
		t.Fatalf("Expected wof:repo repo-b, got %q", repo_val)
	}

	prev := readStringSlice(moved_body, "properties.wof:repo_previous")
	want_prev := []string{"repo-a"}

	if !slices.Equal(prev, want_prev) {
		t.Fatalf("Expected wof:repo_previous %v, got %v", want_prev, prev)
	}

	// Migrate again to verify wof:repo_previous appends in order.
	third_uri := (&url.URL{Scheme: "repo", Path: filepath.ToSlash(third_repo)}).String()
	wr_third, err := go_writer.NewWriter(ctx, third_uri)

	if err != nil {
		t.Fatal(err)
	}

	second_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  dst_repo,
		TargetRepo:  third_repo,
		Exporter:    ex,
		Writer:      wr_third,
		DryRun:      false,
	}

	_, err = MigrateWithOptions(ctx, second_opts)

	if err != nil {
		t.Fatal(err)
	}

	err = wr_third.Close(ctx)

	if err != nil {
		t.Fatal(err)
	}

	final_body, err := os.ReadFile(filepath.Join(third_data, "1", "1.geojson"))

	if err != nil {
		t.Fatal(err)
	}

	prev = readStringSlice(final_body, "properties.wof:repo_previous")
	want_prev = []string{"repo-a", "repo-b"}

	if !slices.Equal(prev, want_prev) {
		t.Fatalf("Expected wof:repo_previous %v, got %v", want_prev, prev)
	}
}

func TestMigrateRejectsSameRepoAndPreservesSourceOnWriteError(t *testing.T) {

	ctx := t.Context()
	tmp := t.TempDir()
	src_repo := filepath.Join(tmp, "repo-a")
	dst_repo := filepath.Join(tmp, "repo-b")
	src_data := filepath.Join(src_repo, "data")
	err := os.MkdirAll(src_data, 0755)

	if err != nil {
		t.Fatal(err)
	}

	feat := `{"type":"Feature","id":1,"properties":{"wof:id":1,"wof:repo":"repo-a","src:geom":"test"},"geometry":{"type":"Point","coordinates":[0,0]}}`
	src_file := filepath.Join(src_data, "1.geojson")
	err = os.WriteFile(src_file, []byte(feat), 0600)

	if err != nil {
		t.Fatal(err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatal(err)
	}

	same_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  src_repo,
		TargetRepo:  src_repo,
		Exporter:    ex,
		DryRun:      true,
	}

	_, err = MigrateWithOptions(ctx, same_opts)

	if err == nil {
		t.Fatal("Expected same-repo migration to be rejected")
	}

	bad_iter_opts := &MigrateOptions{
		IteratorURI: "fs://",
		SourceRepo:  src_repo,
		TargetRepo:  dst_repo,
		Exporter:    ex,
		DryRun:      true,
	}

	_, err = MigrateWithOptions(ctx, bad_iter_opts)

	if err == nil {
		t.Fatal("Expected non-repo:// iterator URI to be rejected")
	}

	fail_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  src_repo,
		TargetRepo:  dst_repo,
		Exporter:    ex,
		Writer:      failingWriter{},
		DryRun:      false,
	}

	_, err = MigrateWithOptions(ctx, fail_opts)

	if err == nil {
		t.Fatal("Expected write failure to be returned")
	}

	_, err = os.Stat(src_file)

	if err != nil {
		t.Fatalf("Expected source file to remain after write failure: %v", err)
	}
}

func TestMigrateValidatesDirectoriesAndDeprecatedFlag(t *testing.T) {

	ctx := t.Context()
	tmp := t.TempDir()
	src_repo := filepath.Join(tmp, "repo-a")
	dst_repo := filepath.Join(tmp, "repo-b")
	src_data := filepath.Join(src_repo, "data")
	err := os.MkdirAll(src_data, 0755)

	if err != nil {
		t.Fatal(err)
	}

	err = os.MkdirAll(dst_repo, 0755)

	if err != nil {
		t.Fatal(err)
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		t.Fatal(err)
	}

	missing_target := filepath.Join(tmp, "does-not-exist")
	missing_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  src_repo,
		TargetRepo:  missing_target,
		Exporter:    ex,
		DryRun:      true,
	}

	_, err = MigrateWithOptions(ctx, missing_opts)

	if err == nil {
		t.Fatal("Expected missing target directory to be rejected")
	}

	not_a_dir := filepath.Join(tmp, "file.txt")
	err = os.WriteFile(not_a_dir, []byte("x"), 0600)

	if err != nil {
		t.Fatal(err)
	}

	file_opts := &MigrateOptions{
		IteratorURI: "repo://",
		SourceRepo:  not_a_dir,
		TargetRepo:  dst_repo,
		Exporter:    ex,
		DryRun:      true,
	}

	_, err = MigrateWithOptions(ctx, file_opts)

	if err == nil {
		t.Fatal("Expected non-directory source path to be rejected")
	}

	active_feat := `{"type":"Feature","id":1,"properties":{"wof:id":1,"wof:name":"Active","wof:placetype":"venue","wof:repo":"repo-a","src:geom":"test"},"geometry":{"type":"Point","coordinates":[0,0]}}`
	deprecated_feat := `{"type":"Feature","id":2,"properties":{"wof:id":2,"wof:name":"Deprecated","wof:placetype":"venue","wof:repo":"repo-a","edtf:deprecated":"2020-01-01","src:geom":"test"},"geometry":{"type":"Point","coordinates":[0,0]}}`

	err = os.WriteFile(filepath.Join(src_data, "1.geojson"), []byte(active_feat), 0600)

	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(src_data, "2.geojson"), []byte(deprecated_feat), 0600)

	if err != nil {
		t.Fatal(err)
	}

	var q_flags query.QueryFlags
	err = q_flags.Set("properties.edtf:deprecated=.*")

	if err != nil {
		t.Fatal(err)
	}

	err = runMigrate(ctx, []string{"-deprecated", "-target", dst_repo, src_repo})

	if err != nil {
		t.Fatalf("Expected -deprecated dry-run to succeed, got %v", err)
	}

	has_deprecated := false

	for _, q := range migrate_queries {
		if q.Path == "properties.edtf:deprecated" && q.Match.String() == ".*" {
			has_deprecated = true
			break
		}
	}

	if !has_deprecated {
		t.Fatalf("Expected -deprecated to add properties.edtf:deprecated=.* query, got %v", migrate_queries)
	}
}

func readStringSlice(body []byte, path string) []string {

	rsp := gjson.GetBytes(body, path)
	items := rsp.Array()
	out := make([]string, 0, len(items))

	for _, item := range items {
		out = append(out, item.String())
	}

	return out
}
