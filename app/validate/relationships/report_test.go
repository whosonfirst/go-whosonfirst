package relationships

import (
	"bytes"
	"encoding/csv"
	"encoding/json/v2"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestReportFormats(t *testing.T) {

	repo := t.TempDir()
	dir := filepath.Join(repo, "data")
	err := os.Mkdir(dir, 0755)

	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "1.geojson")
	body := []byte(`{"type":"Feature","id":1,"properties":{
		"wof:id":1,"wof:repo":"a, b","wof:parent_id":2,"mz:is_current":-1
	},"geometry":null}`)
	err = os.WriteFile(path, body, 0600)

	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()
	opts := DefaultRunOptions()
	opts.Sources = []string{repo}

	expected := map[string]any{
		"check":      "missing_parent",
		"severity":   "warning",
		"controlled": false,
		"id":         float64(1),
		"repo":       "a, b",
		"placetype":  "",
		"message":    "wof:parent_id 2 is not in the loaded repositories",
		"repairable": false,
		"source":     repo,
		"path":       "1.geojson",
	}

	formats := []string{"json", "csv", "text"}

	for _, format := range formats {
		var output, progress bytes.Buffer
		opts.Output = &output
		opts.Progress = &progress
		opts.Format = format

		err = RunWithOptions(ctx, opts)

		if err != nil {
			t.Fatal(err)
		}

		summary := progress.String()

		if !strings.Contains(summary, "Checked 1 records: 0 errors, 1 warnings") {
			t.Fatalf("%s summary: %s", format, summary)
		}

		switch format {
		case "json":
			var rows []map[string]any
			err = json.UnmarshalRead(&output, &rows)

			if err != nil {
				t.Fatal(err)
			}

			if len(rows) != 1 {
				t.Fatalf("Expected one complete finding, got %v", rows)
			}

			if !maps.Equal(rows[0], expected) {
				t.Fatalf("Unexpected JSON finding: %v", rows[0])
			}

		case "csv":
			reader := csv.NewReader(&output)
			table, err := reader.ReadAll()

			if err != nil {
				t.Fatal(err)
			}

			if len(table) != 2 {
				t.Fatalf("Expected header and one complete row, got %v", table)
			}

			header := strings.Join(table[0], ",")

			if header != "check,severity,controlled,id,repo,placetype,message,repairable,source,path" {
				t.Fatalf("Unexpected CSV header: %s", header)
			}

			for i, name := range table[0] {
				value := fmt.Sprint(expected[name])

				if table[1][i] != value {
					t.Errorf("CSV %s: got %q, want %q", name, table[1][i], value)
				}
			}

		case "text":
			line := output.String()
			source := repo

			if strings.ContainsAny(repo, " \t\r\n\"\\=") {
				source = strconv.Quote(repo)
			}

			expected_line := `check=missing_parent severity=warning controlled=false id=1 repo="a, b" placetype="" ` +
				`message="wof:parent_id 2 is not in the loaded repositories" repairable=false source=` +
				source + " path=1.geojson\n"

			if line != expected_line {
				t.Fatalf("Unexpected text report: %q", line)
			}
		}
	}
}
