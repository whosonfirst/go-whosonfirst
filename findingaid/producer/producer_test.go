package producer

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/parquet-go/parquet-go"
	sfom_parquet "github.com/sfomuseum/go-parquet"
	"github.com/whosonfirst/go-whosonfirst/v5/id"
	_ "modernc.org/sqlite"
)

// fakeProvider stands in for the (remote) default ID provider.
type fakeProvider struct {
	last atomic.Int64
}

func (p *fakeProvider) NewId(ctx context.Context) (int64, error) {
	return p.last.Add(1), nil
}

func (p *fakeProvider) Close() error {
	return nil
}

func fakeIDContext(first int64) context.Context {
	pr := new(fakeProvider)
	pr.last.Store(first)
	return id.ContextWithProvider(context.Background(), pr)
}

// writeRecords creates a directory containing a record for each ID, plus an alternate geometry
// file for the first one which sorts (and so is iterated) before it.
func writeRecords(t *testing.T, repo string, ids ...int64) string {

	t.Helper()
	root := t.TempDir()

	names := []string{fmt.Sprintf("%d-alt-test.geojson", ids[0])}

	for _, i := range ids {
		names = append(names, fmt.Sprintf("%d.geojson", i))
	}

	for _, name := range names {

		record_id := strings.FieldsFunc(name, func(r rune) bool { return r == '-' || r == '.' })[0]
		body := fmt.Sprintf(`{"type":"Feature","properties":{"wof:id":%s,"wof:repo":"%s"}}`, record_id, repo)

		if strings.Contains(name, "-alt-") {
			body = strings.Replace(body, `"wof:id"`, `"src:alt_label":"test","wof:id"`, 1)
		}

		err := os.WriteFile(filepath.Join(root, name), []byte(body), 0644)

		if err != nil {
			t.Fatal(err)
		}
	}

	return root
}

func populate(t *testing.T, ctx context.Context, producer_uri string, source string) {

	t.Helper()

	p, err := NewProducer(ctx, producer_uri)

	if err != nil {
		t.Fatalf("Failed to create producer, %v", err)
	}

	err = p.PopulateWithIterator(ctx, "directory://", source)

	if err != nil {
		t.Fatalf("Failed to populate, %v", err)
	}

	err = p.Close(ctx)

	if err != nil {
		t.Fatalf("Failed to close producer, %v", err)
	}
}

func query(t *testing.T, path string, q string) int64 {

	t.Helper()

	db, err := sql.Open("sqlite", path)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	var v int64

	err = db.QueryRow(q).Scan(&v)

	if err != nil {
		t.Fatalf("Failed to query '%s', %v", q, err)
	}

	return v
}

func TestSQLProducer(t *testing.T) {

	source := writeRecords(t, "test-sql", 101, 102)

	db_one := filepath.Join(t.TempDir(), "one.db")
	db_two := filepath.Join(t.TempDir(), "two.db")

	for _, path := range []string{db_one, db_two} {

		populate(t, fakeIDContext(1000), "sql://sqlite?dsn="+url.QueryEscape(path), source)

		// The alternate geometry file must not stop iteration
		if count := query(t, path, "SELECT COUNT(*) FROM catalog"); count != 2 {
			t.Fatalf("Unexpected catalog count for %s: %d", path, count)
		}

		if count := query(t, path, "SELECT COUNT(*) FROM sources WHERE name = 'test-sql'"); count != 1 {
			t.Fatalf("Missing sources row in %s", path)
		}
	}

	// Simulate a database written by an earlier run, with its own ID for the repo
	db, err := sql.Open("sqlite", db_one)

	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("UPDATE sources SET id = 5; UPDATE catalog SET repo_id = 5")
	db.Close()

	if err != nil {
		t.Fatal(err)
	}

	populate(t, fakeIDContext(2000), "sql://sqlite?dsn="+url.QueryEscape(db_one), writeRecords(t, "test-sql", 103))

	if repo_id := query(t, db_one, "SELECT id FROM sources WHERE name = 'test-sql'"); repo_id != 5 {
		t.Fatalf("Existing repo ID was replaced with %d", repo_id)
	}

	if count := query(t, db_one, "SELECT COUNT(*) FROM catalog WHERE repo_id = 5"); count != 3 {
		t.Fatalf("Unexpected number of rows for repo: %d", count)
	}
}

func TestStdoutProducerAlternate(t *testing.T) {

	source := writeRecords(t, "test-stdout", 201, 202)

	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))

	if err != nil {
		t.Fatal(err)
	}

	stdout := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = stdout }()

	populate(t, fakeIDContext(3000), "stdout://", source)

	body, err := os.ReadFile(out.Name())

	if err != nil {
		t.Fatal(err)
	}

	expected := "201 test-stdout\n202 test-stdout\n"

	if string(body) != expected {
		t.Fatalf("Unexpected output: %q", body)
	}
}

func TestCSVProducerSources(t *testing.T) {

	ctx := fakeIDContext(4000)
	source := writeRecords(t, "test-csv", 301)

	for _, name := range []string{"one.tar.gz", "two.tar.gz"} {

		archive := filepath.Join(t.TempDir(), name)
		populate(t, ctx, "csv://?archive="+url.QueryEscape(archive), source)

		f, err := os.Open(archive)

		if err != nil {
			t.Fatal(err)
		}

		defer f.Close()

		gr, err := gzip.NewReader(f)

		if err != nil {
			t.Fatal(err)
		}

		tr := tar.NewReader(gr)
		found := false

		for {
			hdr, err := tr.Next()

			if err == io.EOF {
				break
			}

			if err != nil {
				t.Fatal(err)
			}

			body, err := io.ReadAll(tr)

			if err != nil {
				t.Fatal(err)
			}

			if hdr.Name == "sources.csv" && strings.Contains(string(body), "test-csv") {
				found = true
			}
		}

		if !found {
			t.Fatalf("%s has no sources row", name)
		}
	}
}

func TestParquetProducerSortedDuplicates(t *testing.T) {

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.parquet")

	var logs bytes.Buffer
	logger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(logger)

	p, err := NewProducer(ctx, "parquet://"+path)

	if err != nil {
		t.Fatal(err)
	}

	// 502 is identical in the first two sources and 501 conflicts with the third
	sources := []string{
		writeRecords(t, "test-a", 502, 501),
		writeRecords(t, "test-a", 502),
		writeRecords(t, "test-b", 501),
	}

	err = p.PopulateWithIterator(ctx, "directory://", sources...)

	if err != nil {
		t.Fatal(err)
	}

	err = p.Close(ctx)

	if err != nil {
		t.Fatal(err)
	}

	rows, err := parquet.ReadFile[ParquetRecord](path)

	if err != nil {
		t.Fatal(err)
	}

	expected := []ParquetRecord{{501, "test-a"}, {501, "test-b"}, {502, "test-a"}}

	if !slices.Equal(rows, expected) {
		t.Fatalf("Unexpected rows: %v", rows)
	}

	if !strings.Contains(logs.String(), `id=501 repos="[test-a test-b]"`) || strings.Contains(logs.String(), "id=502") {
		t.Fatalf("Unexpected warnings: %s", logs.String())
	}
}

func TestParquetProducerFailure(t *testing.T) {

	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "test.parquet")

	err := os.WriteFile(path, []byte("previous"), 0644)

	if err != nil {
		t.Fatal(err)
	}

	source := writeRecords(t, "test-failure", 601)

	err = os.WriteFile(filepath.Join(source, "602.geojson"), []byte(`{}`), 0644)

	if err != nil {
		t.Fatal(err)
	}

	p, err := NewProducer(ctx, "parquet://"+path)

	if err != nil {
		t.Fatal(err)
	}

	if p.PopulateWithIterator(ctx, "directory://", source) == nil {
		t.Fatal("Expected populating to fail")
	}

	if p.Close(ctx) == nil {
		t.Fatal("Expected closing to fail")
	}

	body, err := os.ReadFile(path)

	if err != nil || string(body) != "previous" {
		t.Fatalf("Existing file was changed: %q, %v", body, err)
	}

	entries, err := os.ReadDir(root)

	if err != nil || len(entries) != 1 {
		t.Fatalf("Unexpected files left behind: %v, %v", entries, err)
	}
}

func TestParquetProducerOverwrite(t *testing.T) {

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "test.parquet")

	err := os.WriteFile(path, []byte(strings.Repeat("x", 64*1024)), 0644)

	if err != nil {
		t.Fatal(err)
	}

	populate(t, ctx, "parquet://"+path, writeRecords(t, "test-parquet", 401))

	rec, err := sfom_parquet.FindRecordById[*ParquetRecord, int64](path, 401)

	if err != nil {
		t.Fatalf("Failed to read overwritten file, %v", err)
	}

	if rec.Repo != "test-parquet" {
		t.Fatalf("Unexpected repo: %s", rec.Repo)
	}
}
