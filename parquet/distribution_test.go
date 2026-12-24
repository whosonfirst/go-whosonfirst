package parquet

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/aaronland/gocloud/blob/bucket"
	sfom_parquet "github.com/sfomuseum/go-parquet"
	"gocloud.dev/blob"
	_ "gocloud.dev/blob/fileblob"
)

func TestDistributionFromURI(t *testing.T) {

	ctx := context.Background()
	body := `{"type":"Feature","properties":{"wof:id":1,"wof:placetype":"region"},"geometry":{"type":"Point","coordinates":[0,0]}}`

	tests := []struct {
		query    string
		source   string
		expected []string
	}{
		// Named like a data repository, which shares the default prefix
		{"", "whosonfirst-data-admin-ca", []string{"whosonfirst-data-admin-ca.parquet", "whosonfirst-data-region.parquet"}},
		{"?placetypes-prefix=pt-", "source", []string{"pt-region.parquet", "source.parquet"}},
		{"?no-placetypes=true", "source", []string{"source.parquet"}},
	}

	for _, test := range tests {

		root := t.TempDir()
		b := openTestBucket(t, root)

		d, err := NewParquetDistribution(ctx, "parquet://"+test.query, b)

		if err != nil {
			t.Fatal(err)
		}

		wr, err := d.NewSourceWriter(ctx, test.source)

		if err != nil {
			t.Fatal(err)
		}

		_, err = wr.Write(ctx, "", strings.NewReader(body))

		if err != nil {
			t.Fatal(err)
		}

		err = wr.Close(ctx)

		if err != nil {
			t.Fatal(err)
		}

		completed, err := d.Commit(ctx)

		if err != nil {
			t.Fatal(err)
		}

		if len(completed) != len(test.expected) {
			t.Fatalf("Unexpected results for '%s': %v", test.query, completed)
		}

		for i, info := range completed {

			stat, err := os.Stat(filepath.Join(root, info.Name))

			if err != nil {
				t.Fatal(err)
			}

			if info.Name != test.expected[i] || info.Size != stat.Size() || info.Records != 1 || info.Created == 0 {
				t.Fatalf("Unexpected result for '%s': %+v", test.query, info)
			}
		}

		for range 2 {

			err = d.Close()

			if err != nil {
				t.Fatal(err)
			}
		}

		entries, err := os.ReadDir(root)

		if err != nil {
			t.Fatal(err)
		}

		names := make([]string, len(entries))

		for i, e := range entries {
			names[i] = e.Name()
		}

		if !slices.Equal(names, test.expected) {
			t.Fatalf("Unexpected files for '%s': %v", test.query, names)
		}
	}
}

func TestDistributionInvalidURI(t *testing.T) {

	ctx := context.Background()
	b := openTestBucket(t, t.TempDir())

	// Destinations belong to the bucket so they are not silently ignored
	for _, uri := range []string{"parquet:///path/to/folder", "parquet://folder"} {

		if _, err := NewParquetDistribution(ctx, uri, b); err == nil {
			t.Fatalf("Expected an error for %s", uri)
		}
	}
}

func openTestBucket(t *testing.T, root string) *blob.Bucket {

	b, err := bucket.OpenBucket(context.Background(), "file://"+filepath.ToSlash(root))

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {

		err := b.Close()

		if err != nil {
			t.Error(err)
		}
	})

	return b
}

func TestDistributionExistingFiles(t *testing.T) {

	ctx := context.Background()
	root := t.TempDir()
	path := filepath.Join(root, "whosonfirst-data-region.parquet")

	err := os.WriteFile(path, []byte("previous"), 0644)

	if err != nil {
		t.Fatal(err)
	}

	d, err := NewParquetDistribution(ctx, "parquet://", openTestBucket(t, root))

	if err != nil {
		t.Fatal(err)
	}

	defer d.Abort()

	wr, err := d.NewSourceWriter(ctx, "source")

	if err != nil {
		t.Fatal(err)
	}

	body := `{"type":"Feature","properties":{"wof:id":1,"wof:placetype":"region"},"geometry":{"type":"Point","coordinates":[0,0]}}`

	_, err = wr.Write(ctx, "", strings.NewReader(body))

	if err != nil {
		t.Fatal(err)
	}

	// The placetype file for "region" has already been started
	_, err = d.NewSourceWriter(ctx, "whosonfirst-data-region")

	if err == nil {
		t.Fatal("Expected an error for a source named like a placetype file")
	}

	d.Abort()

	entries, err := os.ReadDir(root)

	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("Unexpected files: %v", entries)
	}

	previous, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if string(previous) != "previous" {
		t.Fatal("Expected the existing file to be unchanged")
	}
}

func TestDistributionBudgets(t *testing.T) {

	ctx := context.Background()
	root := t.TempDir()

	b := openTestBucket(t, root)

	d, err := newParquetDistribution(ctx, &ParquetDistributionOptions{Bucket: b})

	if err != nil {
		t.Fatal(err)
	}

	defer d.Abort()

	// Small enough that both kinds of file are flushed repeatedly
	d.source_budget = 1
	d.placetype_budget = 1

	wr, err := d.NewSourceWriter(ctx, "source")

	if err != nil {
		t.Fatal(err)
	}

	body := `{"type":"Feature","properties":{"wof:id":1,"wof:placetype":"region"},"geometry":{"type":"Point","coordinates":[0,0]}}`

	for range 3 {

		_, err := wr.Write(ctx, "", strings.NewReader(body))

		if err != nil {
			t.Fatal(err)
		}
	}

	if d.buffered != 0 {
		t.Fatalf("Expected nothing to be buffered, got %d bytes", d.buffered)
	}

	err = wr.Close(ctx)

	if err != nil {
		t.Fatal(err)
	}

	_, err = d.Commit(ctx)

	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"source.parquet", "whosonfirst-data-region.parquet"} {

		count := 0

		for _, err := range sfom_parquet.Iterate[Record](ctx, filepath.Join(root, name)) {

			if err != nil {
				t.Fatal(err)
			}

			count++
		}

		if count != 3 {
			t.Fatalf("Expected 3 records in %s, got %d", name, count)
		}
	}
}
