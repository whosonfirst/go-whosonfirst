package iterwriter

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

const fixtures = "../../iterate/fixtures/data"

func TestIterWriterParquet(t *testing.T) {

	ctx := context.Background()

	cmd, err := NewIterWriterCommand(ctx, "iter-writer")

	if err != nil {
		t.Fatalf("Failed to create command, %v", err)
	}

	record := filepath.Join(fixtures, "151/183/838/5/1511838385.geojson")

	tests := []struct {
		query string
		found bool
	}{
		{"properties.wof:id=^1511838385$", true},
		{"properties.wof:id=^0$", false},
	}

	for _, test := range tests {

		path := filepath.Join(t.TempDir(), "out.parquet")

		err := cmd.Run(ctx, []string{"-iterator-uri", "file://", "-writer-uri", "parquet://" + path, "-query", test.query, record})

		if err != nil {
			t.Fatalf("Failed to write records for %s, %v", test.query, err)
		}

		_, err = parquet.FindRecord(path, 1511838385)

		found := err == nil

		if found != test.found {
			t.Fatalf("Unexpected result for %s, found: %t, error: %v", test.query, found, err)
		}
	}
}

func TestIterWriterGeoJSONL(t *testing.T) {

	ctx := context.Background()
	cmd := &IterWriterCommand{}
	root := t.TempDir()

	// A filename which would parse as record 123 if the "#{N}" suffix were ignored
	source := filepath.Join(root, "123.geojsonl")

	records := `{"type":"Feature","properties":{"wof:id":0},"geometry":{"type":"Point","coordinates":[0,0]}}
{"type":"Feature","properties":{"wof:id":456,"src:alt_label":"example-display"},"geometry":{"type":"Point","coordinates":[0,0]}}
`

	err := os.WriteFile(source, []byte(records), 0644)

	if err != nil {
		t.Fatal(err)
	}

	target := t.TempDir()

	err = cmd.Run(ctx, []string{"-iterator-uri", "geojsonl://", "-writer-uri", "fs://" + target, source})

	if err != nil {
		t.Fatalf("Failed to write records, %v", err)
	}

	for _, rel_path := range []string{"0/0.geojson", "456/456-alt-example-display.geojson"} {

		_, err := os.Stat(filepath.Join(target, rel_path))

		if err != nil {
			t.Fatalf("Missing %s, %v", rel_path, err)
		}
	}
}

func TestIterWriterRepoPlaceholder(t *testing.T) {

	ctx := context.Background()
	cmd := &IterWriterCommand{}
	root := t.TempDir()

	target := "parquet://" + filepath.Join(root, "{repo}.parquet")

	first := filepath.Join(fixtures, "151")
	second := filepath.Join(fixtures, "171")

	err := cmd.Run(ctx, []string{"-iterator-uri", "directory://", "-writer-uri", target, first, second})

	if err != nil {
		t.Fatalf("Failed to write records, %v", err)
	}

	matches, err := filepath.Glob(filepath.Join(root, "*.parquet"))

	if err != nil {
		t.Fatal(err)
	}

	if len(matches) != 2 || filepath.Base(matches[0]) != "151.parquet" || filepath.Base(matches[1]) != "171.parquet" {
		t.Fatalf("Unexpected files: %v", matches)
	}
}

func TestIterWriterInvalidArguments(t *testing.T) {

	ctx := context.Background()
	cmd := &IterWriterCommand{}

	tests := []struct {
		args     []string
		expected string
	}{
		{[]string{}, "-writer-uri"},
		{[]string{"-writer-uri", "null://"}, "Missing path arguments"},
		{[]string{"-iterator-uri", "git://", "-writer-uri", "null://", "-git-repo", "example", "path"}, "can not be combined"},
		{[]string{"-iterator-uri", "directory://", "-writer-uri", "parquet://{repo}", "a/data", "b/data"}, "More than one source"},
	}

	for _, test := range tests {

		err := cmd.Run(ctx, test.args)

		if err == nil || !strings.Contains(err.Error(), test.expected) {
			t.Fatalf("Expected error containing '%s' for %v, got %v", test.expected, test.args, err)
		}
	}
}
