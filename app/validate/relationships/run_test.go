package relationships

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreviewAndRevalidation(t *testing.T) {

	repo := t.TempDir()
	dir := filepath.Join(repo, "data")
	err := os.Mkdir(dir, 0755)

	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "1.geojson")
	body := []byte(`{"type":"Feature","id":1,"properties":{
		"wof:id":1,"edtf:deprecated":"2000-01-01","mz:is_current":1
	},"geometry":null}`)
	err = os.WriteFile(path, body, 0600)

	if err != nil {
		t.Fatal(err)
	}

	var output, progress bytes.Buffer
	opts := DefaultRunOptions()
	opts.Output = &output
	opts.Progress = &progress

	fs := FlagSetWithOptions("validate", opts)
	args := []string{"-fix", "-format", "json", repo}
	err = opts.ParseFlags(fs, args)

	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	err = RunWithOptions(ctx, opts)

	if err != ErrFindings {
		t.Fatalf("Expected an unresolved finding during preview, got %v", err)
	}

	report := output.String()
	preview := progress.String()

	if !strings.Contains(report, `"repairable":true`) {
		t.Fatalf("Missing repairable finding: %s", report)
	}

	if !strings.Contains(preview, "[DRY-RUN]") {
		t.Fatalf("Missing correction preview: %s", preview)
	}

	current, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(current, body) {
		t.Fatal("Preview changed the file")
	}

	output.Reset()
	progress.Reset()
	opts.DryRun = false
	err = RunWithOptions(ctx, opts)

	if err != nil {
		t.Fatal(err)
	}

	report = output.String()
	result := progress.String()

	if report != "[]\n" {
		t.Fatalf("Unexpected findings after revalidation: %s", report)
	}

	if !strings.Contains(result, "[FIXED]") {
		t.Fatalf("Missing applied correction: %s", result)
	}
}

func TestRejectNonLocalWrite(t *testing.T) {

	opts := DefaultRunOptions()
	opts.IteratorURI = "parquet://"
	opts.Sources = []string{"unused.parquet"}
	opts.Fix = true
	opts.DryRun = false

	ctx := t.Context()
	err := RunWithOptions(ctx, opts)

	if err == nil {
		t.Fatal("Expected a non-local write to be rejected")
	}

	message := err.Error()

	if !strings.Contains(message, "repo://") {
		t.Fatalf("Expected rejection before loading sources, got %v", err)
	}

	opts.IteratorURI = "repo://?exclude=properties.wof:placetype=building"
	err = RunWithOptions(ctx, opts)

	if err == nil {
		t.Fatal("Expected a filtered repo:// write to be rejected")
	}

	message = err.Error()

	if !strings.Contains(message, "unfiltered") {
		t.Fatalf("Expected unfiltered repo:// error, got %v", err)
	}
}
