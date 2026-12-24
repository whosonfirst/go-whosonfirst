package findingaid

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// run runs the command with 'args' and returns what it wrote to STDOUT.
func run(t *testing.T, args ...string) string {

	t.Helper()

	r, w, err := os.Pipe()

	if err != nil {
		t.Fatalf("Failed to create pipe, %v", err)
	}

	stdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = stdout }()

	err = (&FindingAidCommand{}).Run(context.Background(), args)
	w.Close()

	if err != nil {
		t.Fatalf("Failed to run %v, %v", args, err)
	}

	out, err := io.ReadAll(r)

	if err != nil {
		t.Fatalf("Failed to read output, %v", err)
	}

	return string(out)
}

func TestReadDefaults(t *testing.T) {

	path, err := deriveReadPath(defaultReaderURI, "101736545")

	if err != nil || path != "101/736/545/101736545.geojson" {
		t.Fatalf("Unexpected default read path, %q, %v", path, err)
	}

	u, err := deriveReaderURI(defaultReaderURI, "fs:///data/{repo}")

	if err != nil || !strings.HasPrefix(u, "findingaid://reader?") {
		t.Fatalf("Unexpected reader URI with a data template, %q, %v", u, err)
	}

	_, err = deriveReaderURI("fs:///data", "fs:///data/{repo}")

	if err == nil {
		t.Fatalf("Expected an error for a data template without a finding aid")
	}
}

func TestFindingAidCommand(t *testing.T) {

	root := t.TempDir()
	repo := filepath.Join(root, "whosonfirst-data-test")
	path := filepath.Join(repo, "data", "101", "736", "545", "101736545.geojson")
	body := `{"type":"Feature","properties":{"wof:id":101736545,"wof:repo":"whosonfirst-data-test"},"geometry":{"type":"Point","coordinates":[0,0]}}`

	err := os.MkdirAll(filepath.Dir(path), 0755)

	if err != nil {
		t.Fatalf("Failed to create data directory, %v", err)
	}

	err = os.WriteFile(path, []byte(body), 0644)

	if err != nil {
		t.Fatalf("Failed to write record, %v", err)
	}

	run(t, "populate", "-atomic", "-producer-uri", "parquet://"+filepath.Join(root, "{source}.parquet"), repo)

	fa := filepath.Join(root, "whosonfirst-data-test.parquet")
	out := run(t, "resolve", "-resolver-uri", "parquet://"+fa, "-id", "101736545")

	if out != "101736545\twhosonfirst-data-test\n" {
		t.Fatalf("Unexpected resolve output, %q", out)
	}

	template := "fs://" + root + "/{repo}/data"
	out = run(t, "read", "-reader-uri", "findingaid://parquet"+fa, "-data-template", template, "101736545")

	if out != body {
		t.Fatalf("Unexpected read output, %q", out)
	}
}
