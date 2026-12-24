package reader

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/parquet-go/parquet-go"
	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer"
)

// countingReader is a go-reader which has every document.
type countingReader struct {
	reader.Reader
}

func (r *countingReader) Exists(ctx context.Context, uri string) (bool, error) {
	return true, nil
}

func TestReaderCache(t *testing.T) {

	ctx := context.Background()
	created := 0

	err := reader.RegisterReader(ctx, "counting", func(ctx context.Context, uri string) (reader.Reader, error) {
		created++
		return &countingReader{}, nil
	})

	if err != nil {
		t.Fatal(err)
	}

	for query, expected := range map[string]int{"": 1, "&reader-cache=false": 3} {

		created = 0

		r, err := reader.NewReader(ctx, "findingaid://sqlite?dsn=fixtures/sfomuseum-data-maps.db&template=counting://{repo}"+query)

		if err != nil {
			t.Fatal(err)
		}

		for range 3 {

			_, err := r.Exists(ctx, "1746160269")

			if err != nil {
				t.Fatal(err)
			}
		}

		if created != expected {
			t.Errorf("Expected %d readers for '%s', got %d", expected, query, created)
		}
	}
}

func TestSQLiteFindingAid(t *testing.T) {

	ctx := context.Background()

	cwd, err := os.Getwd()

	if err != nil {
		t.Fatalf("Failed to determine current working directory")
	}

	template := fmt.Sprintf("fs://%s/fixtures/{repo}/data", cwd)

	reader_uri := fmt.Sprintf("findingaid://sqlite?dsn=fixtures/sfomuseum-data-maps.db&template=%s", template)

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		t.Fatalf("Failed to create new reader, %v", err)
	}

	uri := "1746160269"

	fh, err := r.Read(ctx, uri)

	if err != nil {
		t.Fatalf("Failed to read %s, %v", uri, err)
	}

	fh.Close()

	exists, err := r.Exists(ctx, uri)

	if err != nil {
		t.Fatalf("Failed to determine if %s exists, %v", uri, err)
	}

	if !exists {
		t.Fatalf("Expected %s to exists", uri)
	}
}

func TestDeriveResolverURI(t *testing.T) {

	tests := map[string]string{
		"findingaid://sqlite?dsn=fa.db":                        "sqlite:?dsn=fa.db",
		"findingaid://awsdynamodb/findingaid?partition_key=id": "awsdynamodb://findingaid?partition_key=id",
		"findingaid://mem/collection/id":                       "mem://collection/id",
		"findingaid://https/example.com/a/b":                   "https://example.com/a/b",
		"findingaid://parquet/tmp/fa.parquet":                  "parquet:///tmp/fa.parquet",
	}

	for uri, expected := range tests {

		u, err := url.Parse(uri)

		if err != nil {
			t.Fatal(err)
		}

		if v := deriveResolverURI(u); v != expected {
			t.Errorf("Unexpected resolver URI for %s: %s", uri, v)
		}
	}
}

func TestParquetFindingAid(t *testing.T) {

	ctx := context.Background()

	dir := t.TempDir()
	path := filepath.Join(dir, "findingaid.parquet")

	err := parquet.WriteFile(path, []producer.ParquetRecord{{Id: 1746160269, Repo: "sfomuseum-data-maps"}})

	if err != nil {
		t.Fatal(err)
	}

	s := httptest.NewServer(http.FileServer(http.Dir(dir)))
	defer s.Close()

	cwd, err := os.Getwd()

	if err != nil {
		t.Fatal(err)
	}

	template := fmt.Sprintf("fs://%s/fixtures/{repo}/data", cwd)
	remote := url.QueryEscape(s.URL + "/findingaid.parquet")

	multi := func(resolver_uri string) string {
		q := url.Values{}
		q.Set("resolver", resolver_uri+"template="+template)
		return "findingaid://multi?" + q.Encode()
	}

	reader_uris := []string{
		"findingaid://parquet" + path + "?template=" + template,
		"findingaid://parquet?uri=" + remote + "&template=" + template,
		multi("parquet://" + path + "?"),
		multi("parquet://?uri=" + remote + "&"),
	}

	for _, reader_uri := range reader_uris {

		r, err := reader.NewReader(ctx, reader_uri)

		if err != nil {
			t.Fatalf("Failed to create reader for %s, %v", reader_uri, err)
		}

		fh, err := r.Read(ctx, "1746160269")

		if err != nil {
			t.Fatalf("Failed to read with %s, %v", reader_uri, err)
		}

		fh.Close()
	}
}

func TestHTTPFindingAid(t *testing.T) {

	ctx := context.Background()

	reader_uri := "findingaid://https/static.sfomuseum.org/findingaid?template=https://raw.githubusercontent.com/sfomuseum-data/{repo}/main/data/"

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		t.Fatalf("Failed to create new reader, %v", err)
	}

	uri := "102527513"

	fh, err := r.Read(ctx, uri)

	if err != nil {
		t.Fatalf("Failed to read %s, %v", uri, err)
	}

	fh.Close()

	exists, err := r.Exists(ctx, uri)

	if err != nil {
		t.Fatalf("Failed to determine if %s exists, %v", uri, err)
	}

	if !exists {
		t.Fatalf("Expected %s to exists", uri)
	}
}

func TestMultiFindingAid(t *testing.T) {

	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.Debug("Verbose logging enabled")

	ctx := context.Background()

	reader_q := url.Values{}
	reader_q.Add("resolver", "https://static.sfomuseum.org/findingaid?template=https://raw.githubusercontent.com/sfomuseum-data/{repo}/main/data/")
	reader_q.Add("resolver", "https://data.whosonfirst.org/findingaid?template=https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/")

	reader_u := url.URL{}
	reader_u.Scheme = "findingaid"
	reader_u.Host = "multi"
	reader_u.RawQuery = reader_q.Encode()

	reader_uri := reader_u.String()
	slog.Debug("Create reader", "uri", reader_uri)

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		t.Fatalf("Failed to create new reader, %v", err)
	}

	tests := []string{
		"85865975",
		"1159396133",
	}

	for _, uri := range tests {

		fh, err := r.Read(ctx, uri)

		if err != nil {
			t.Fatalf("Failed to read %s, %v", uri, err)
		}

		fh.Close()

		exists, err := r.Exists(ctx, uri)

		if err != nil {
			t.Fatalf("Failed to determine if %s exists, %v", uri, err)
		}

		if !exists {
			t.Fatalf("Expected %s to exists", uri)
		}
	}
}
