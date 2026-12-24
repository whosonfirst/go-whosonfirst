package producer

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/parquet-go/parquet-go"
)

func TestParquetRowGroups(t *testing.T) {

	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "fa.parquet")

	p, err := NewProducer(ctx, "parquet://"+path)

	if err != nil {
		t.Fatal(err)
	}

	parquet_p := p.(*ParquetProducer)
	parquet_p.row_group_size = 2

	for id := int64(5); id > 0; id-- {

		err := parquet_p.consume(ctx, record{id: id, repo: "repo"})

		if err != nil {
			t.Fatal(err)
		}
	}

	err = p.Close(ctx)

	if err != nil {
		t.Fatal(err)
	}

	r, err := os.Open(path)

	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()

	info, err := r.Stat()

	if err != nil {
		t.Fatal(err)
	}

	pf, err := parquet.OpenFile(r, info.Size())

	if err != nil {
		t.Fatal(err)
	}

	sizes := make([]int64, 0)

	for _, rg := range pf.RowGroups() {
		sizes = append(sizes, rg.NumRows())
	}

	if !slices.Equal(sizes, []int64{2, 2, 1}) {
		t.Fatalf("Unexpected row group sizes: %v", sizes)
	}
}
