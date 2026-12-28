package producer

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/parquet-go/parquet-go"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/sql"
)

// brokenProducer isn't fed from the shared iteration and always fails.
type brokenProducer struct {
	Producer
	err error
}

func (p *brokenProducer) PopulateWithIterator(ctx context.Context, iterator_uri string, iterator_sources ...string) error {
	return p.err
}

func (p *brokenProducer) Close(ctx context.Context) error {
	return p.err
}

func TestMultiProducerFailures(t *testing.T) {

	ctx := fakeIDContext(0)
	source := writeRecords(t, "repo-a", 101, 102)
	path := filepath.Join(t.TempDir(), "fa.parquet")

	parquet_p, err := NewProducer(ctx, "parquet://"+path)

	if err != nil {
		t.Fatal(err)
	}

	// Fails on the first record
	failing_p, err := NewProducer(ctx, "sql://sqlite?dsn=:memory:&path-repo=properties.missing")

	if err != nil {
		t.Fatal(err)
	}

	broken_err := errors.New("broken")

	p := &MultiProducer{
		producers: []Producer{failing_p, &brokenProducer{err: broken_err}, parquet_p},
	}

	err = p.PopulateWithIterator(ctx, "directory://", source)

	if !errors.Is(err, broken_err) {
		t.Fatalf("Expected the errors from every producer, got %v", err)
	}

	err = p.Close(ctx)

	if !errors.Is(err, broken_err) {
		t.Fatalf("Expected a Close error, got %v", err)
	}

	// The producer which didn't fail has all of the records
	rows, err := parquet.ReadFile[ParquetRecord](path)

	if err != nil {
		t.Fatal(err)
	}

	expected := []ParquetRecord{{101, "repo-a"}, {102, "repo-a"}}

	if !slices.Equal(rows, expected) {
		t.Fatalf("Unexpected rows: %v", rows)
	}
}

func TestSQLBatch(t *testing.T) {

	ctx := context.Background()

	db, _, err := sql.CreateDB(ctx, "sql://sqlite?dsn="+filepath.Join(t.TempDir(), "fa.db"))

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	batch := sql.NewBatch(db, 2)

	count := func() int {

		var n int

		err := db.QueryRow("SELECT COUNT(*) FROM catalog").Scan(&n)

		if err != nil {
			t.Fatal(err)
		}

		return n
	}

	// Rows are committed in pairs
	for i, expected := range []int{0, 2, 2} {

		exec, err := batch.Executor(ctx)

		if err != nil {
			t.Fatal(err)
		}

		err = sql.AddToCatalog(ctx, exec, int64(i), 1)

		if err != nil {
			t.Fatal(err)
		}

		err = batch.Wrote()

		if err != nil {
			t.Fatal(err)
		}

		if n := count(); n != expected {
			t.Fatalf("Expected %d committed rows after write %d, got %d", expected, i+1, n)
		}
	}

	err = batch.Commit()

	if err != nil {
		t.Fatal(err)
	}

	if n := count(); n != 3 {
		t.Fatalf("Expected 3 rows, got %d", n)
	}
}
