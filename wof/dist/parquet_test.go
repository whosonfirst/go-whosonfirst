package dist

import (
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	pq "github.com/parquet-go/parquet-go"
	sfom_parquet "github.com/sfomuseum/go-parquet"
	"github.com/whosonfirst/go-whosonfirst/v5/distribution"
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

func TestDistParquetIndicesFromBucket(t *testing.T) {

	ctx := context.Background()
	cmd := &DistCommand{}

	first := writeSource(t, "first", feature(`"wof:id":1,"wof:placetype":"region"`), feature(`"wof:id":2,"wof:placetype":"region"`))
	second := writeSource(t, "second", feature(`"wof:id":3,"wof:placetype":"county"`))

	output := t.TempDir()

	// A Parquet file which doesn't contain records, and one in a subfolder
	type other struct {
		Name string `parquet:"name"`
	}

	err := pq.WriteFile(filepath.Join(output, "other.parquet"), []other{{"x"}})

	if err != nil {
		t.Fatal(err)
	}

	err = os.Mkdir(filepath.Join(output, "sub"), 0755)

	if err != nil {
		t.Fatal(err)
	}

	err = pq.WriteFile(filepath.Join(output, "sub", "nested.parquet"), []parquet.Record{{Id: 4}})

	if err != nil {
		t.Fatal(err)
	}

	for _, source := range []string{first, second} {

		err := cmd.Run(ctx, []string{"parquet", "-iterator-uri", "geojsonl://", "-bucket-uri", output, "-indices-from-bucket", source})

		if err != nil {
			t.Fatalf("Failed to create distribution, %v", err)
		}
	}

	body, err := os.ReadFile(filepath.Join(output, "index.json"))

	if err != nil {
		t.Fatal(err)
	}

	var list distribution.InfoList

	err = json.Unmarshal(body, &list)

	if err != nil {
		t.Fatal(err)
	}

	records := make(map[string]int64)

	for _, info := range list {
		records[info.Name] = info.Records
	}

	expected := map[string]int64{
		"first.parquet":                   2,
		"second.parquet":                  1,
		"whosonfirst-data-county.parquet": 1,
		"whosonfirst-data-region.parquet": 2,
	}

	if !maps.Equal(records, expected) {
		t.Fatalf("Unexpected index %v, expected %v", records, expected)
	}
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

	output := t.TempDir()

	err := cmd.Run(ctx, []string{"parquet", "-iterator-uri", "geojsonl://", "-bucket-uri", output, "-query", "properties.wof:id=^(1|2|4|12|14)$", first, second})

	if err != nil {
		t.Fatalf("Failed to create distribution, %v", err)
	}

	expected := map[string][]int64{
		"first.geojsonl.parquet":            {1, 2},
		"second.geojsonl.parquet":           {1, 4, 4, 12, 12, 14},
		"whosonfirst-data-county.parquet":   {12, 12},
		"whosonfirst-data-region.parquet":   {1, 1, 4, 4},
		"whosonfirst-data-terminal.parquet": {2},
	}

	entries, err := os.ReadDir(output)

	if err != nil {
		t.Fatal(err)
	}

	// The two index files are also created
	if len(entries) != len(expected)+2 {
		t.Fatalf("Unexpected files: %v", entries)
	}

	index_json, err := os.ReadFile(filepath.Join(output, "index.json"))

	if err != nil {
		t.Fatal(err)
	}

	var list distribution.InfoList

	err = json.Unmarshal(index_json, &list)

	if err != nil {
		t.Fatal(err)
	}

	listed := make([]string, len(list))

	for i, info := range list {
		listed[i] = info.Name
	}

	if !slices.Equal(listed, slices.Sorted(maps.Keys(expected))) {
		t.Fatalf("Unexpected files in index.json: %v", listed)
	}

	index_html, err := os.ReadFile(filepath.Join(output, "index.html"))

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(string(index_html), `href="index.json"`) || !strings.Contains(string(index_html), "first.geojsonl.parquet") || !strings.Contains(string(index_html), "<td>properties</td><td>JSON</td>") {
		t.Fatalf("Unexpected index.html: %s", index_html)
	}

	for name, ids := range expected {

		got := readIds(t, filepath.Join(output, name))

		if !slices.Equal(got, ids) {
			t.Fatalf("Unexpected records in %s: %v", name, got)
		}
	}

	// Alternate geometries take the placetype of their record, but only in the placetype files
	for rec, err := range sfom_parquet.Iterate[parquet.Record](ctx, filepath.Join(output, "whosonfirst-data-county.parquet")) {

		if err != nil {
			t.Fatal(err)
		}

		if rec.Placetype != "county" {
			t.Fatalf("Unexpected placetype: %s", rec.Placetype)
		}
	}

	// Rebuilding from a Parquet file should not add a second extension
	t.Chdir(t.TempDir())

	err = cmd.Run(ctx, []string{"parquet", "-iterator-uri", "parquet://", "-bucket-uri", "cwd://", filepath.Join(output, "first.geojsonl.parquet")})

	if err != nil {
		t.Fatalf("Failed to rebuild distribution, %v", err)
	}

	got := readIds(t, "first.geojsonl.parquet")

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

	err := cmd.Run(ctx, []string{"parquet", "-iterator-uri", "geojsonl://", "-bucket-uri", "file://" + filepath.ToSlash(output), good, bad})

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
