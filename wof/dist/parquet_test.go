package dist

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sfom_parquet "github.com/sfomuseum/go-parquet"
	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

func readIds(t *testing.T, path string) []int64 {

	ids := make([]int64, 0)

	for rec, err := range sfom_parquet.Iterate[parquet.Record](context.Background(), path) {

		if err != nil {
			t.Fatalf("Failed to read %s, %v", path, err)
		}

		ids = append(ids, rec.Id)
	}

	slices.Sort(ids)
	return ids
}

func writeSource(t *testing.T, name string, features ...string) string {

	path := filepath.Join(t.TempDir(), name)

	err := os.WriteFile(path, []byte(strings.Join(features, "\n")+"\n"), 0644)

	if err != nil {
		t.Fatal(err)
	}

	return path
}

func feature(props string) string {
	return `{"type":"Feature","properties":{` + props + `},"geometry":{"type":"Point","coordinates":[0,0]}}`
}

func TestDistParquet(t *testing.T) {

	ctx := context.Background()
	cmd := &DistCommand{}

	first := writeSource(t, "first.geojsonl",
		feature(`"wof:id":1,"wof:placetype":"region"`),
		// A list, repeating the placetype
		feature(`"wof:id":2,"wof:placetype":"custom","wof:placetype_alt":["terminal","custom"]`),
		feature(`"wof:id":3,"wof:placetype":"county"`),
	)

	second := writeSource(t, "second.geojsonl",
		// A string
		feature(`"wof:id":4,"wof:placetype":"custom","wof:placetype_alt":"region"`),
		feature(`"wof:id":4,"src:alt_label":"example-display"`),
		// Alternate geometries before their record, for a record in an earlier source and with no record
		feature(`"wof:id":12,"src:alt_label":"example"`),
		feature(`"wof:id":12,"wof:placetype":"county"`),
		feature(`"wof:id":1,"src:alt_label":"example"`),
		feature(`"wof:id":14,"src:alt_label":"example"`),
	)

	output := filepath.Join(t.TempDir(), "out")

	err := cmd.Run(ctx, []string{"parquet", "-iterator-uri", "geojsonl://", "-output", output, "-query", "properties.wof:id=^(1|2|4|12|14)$", first, second})

	if err != nil {
		t.Fatalf("Failed to create distribution, %v", err)
	}

	expected := map[string][]int64{
		"first.geojsonl.parquet":  {1, 2},
		"second.geojsonl.parquet": {1, 4, 4, 12, 12, 14},
		"wof-county.parquet":      {12, 12},
		"wof-region.parquet":      {1, 1, 4, 4},
		"wof-terminal.parquet":    {2},
	}

	entries, err := os.ReadDir(output)

	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != len(expected) {
		t.Fatalf("Unexpected files: %v", entries)
	}

	for name, ids := range expected {

		got := readIds(t, filepath.Join(output, name))

		if !slices.Equal(got, ids) {
			t.Fatalf("Unexpected records in %s: %v", name, got)
		}
	}

	// Alternate geometries take the placetype of their record, but only in the placetype files
	for rec, err := range sfom_parquet.Iterate[parquet.Record](ctx, filepath.Join(output, "wof-county.parquet")) {

		if err != nil {
			t.Fatal(err)
		}

		if rec.Placetype != "county" {
			t.Fatalf("Unexpected placetype: %s", rec.Placetype)
		}
	}

	// Rebuilding from a Parquet file should not add a second extension
	rebuilt := filepath.Join(t.TempDir(), "rebuilt")

	err = cmd.Run(ctx, []string{"parquet", "-iterator-uri", "parquet://", "-output", rebuilt, filepath.Join(output, "first.geojsonl.parquet")})

	if err != nil {
		t.Fatalf("Failed to rebuild distribution, %v", err)
	}

	got := readIds(t, filepath.Join(rebuilt, "first.geojsonl.parquet"))

	if !slices.Equal(got, []int64{1, 2}) {
		t.Fatalf("Unexpected rebuilt records: %v", got)
	}
}

func TestDistParquetFailure(t *testing.T) {

	ctx := context.Background()
	cmd := &DistCommand{}

	good := writeSource(t, "good", feature(`"wof:id":1,"wof:placetype":"region"`))
	bad := writeSource(t, "bad",
		feature(`"wof:id":2,"wof:placetype":"region"`),
		feature(`"wof:id":3,"wof:placetype":"../escape"`),
	)

	output := t.TempDir()

	err := cmd.Run(ctx, []string{"parquet", "-iterator-uri", "geojsonl://", "-output", output, good, bad})

	if err == nil || !strings.Contains(err.Error(), "Invalid placetype") {
		t.Fatalf("Expected invalid placetype error, got %v", err)
	}

	entries, err := os.ReadDir(output)

	if err != nil {
		t.Fatal(err)
	}

	// Only the completed source file is left behind
	if len(entries) != 1 || entries[0].Name() != "good.parquet" {
		t.Fatalf("Unexpected files: %v", entries)
	}
}
