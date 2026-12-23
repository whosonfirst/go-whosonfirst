package parquet

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	sfom_parquet "github.com/sfomuseum/go-parquet"
)

func TestDistributionBudgets(t *testing.T) {

	ctx := context.Background()
	root := t.TempDir()

	d, err := NewDistribution(ctx, root, nil)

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

	err = d.Commit(ctx)

	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"source.parquet", "wof-region.parquet"} {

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
