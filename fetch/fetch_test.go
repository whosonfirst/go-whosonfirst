package fetch

import (
	"context"
	"fmt"

	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	_ "github.com/whosonfirst/go-whosonfirst/v5/findingaid/reader"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-writer/v3"
)

// newLocalFetcher returns a Fetcher reading from and writing to temporary directories. The source
// contains a record, belonging to 2 and 3, for each of 'ids'.
func newLocalFetcher(t *testing.T, strict bool, ids ...int64) *Fetcher {

	t.Helper()
	ctx := context.Background()

	source := t.TempDir()

	for _, id := range ids {

		rel_path, err := uri.Id2RelPath(id)

		if err != nil {
			t.Fatal(err)
		}

		path := filepath.Join(source, rel_path)

		err = os.MkdirAll(filepath.Dir(path), 0755)

		if err != nil {
			t.Fatal(err)
		}

		body := fmt.Sprintf(`{"type":"Feature","properties":{"wof:id":%d,"wof:belongsto":[2,3]}}`, id)

		err = os.WriteFile(path, []byte(body), 0644)

		if err != nil {
			t.Fatal(err)
		}
	}

	r, err := reader.NewReader(ctx, "fs://"+source)

	if err != nil {
		t.Fatal(err)
	}

	wr, err := writer.NewWriter(ctx, "fs://"+t.TempDir())

	if err != nil {
		t.Fatal(err)
	}

	opts, err := DefaultOptions()

	if err != nil {
		t.Fatal(err)
	}

	opts.MaxClients = 1
	opts.Strict = strict

	f, err := NewFetcher(ctx, r, wr, opts)

	if err != nil {
		t.Fatal(err)
	}

	return f
}

func TestFetchAncestorsSingleClient(t *testing.T) {

	f := newLocalFetcher(t, true, 1, 2, 3)

	done_ch := make(chan error, 1)
	var processed []int64

	go func() {
		var err error
		processed, err = f.FetchIDs(context.Background(), []int64{1}, "all")
		done_ch <- err
	}()

	select {
	case err := <-done_ch:

		if err != nil {
			t.Fatalf("Failed to fetch IDs, %v", err)
		}

		if len(processed) != 3 {
			t.Fatalf("Unexpected records processed: %v", processed)
		}

	case <-time.After(10 * time.Second):
		t.Fatal("FetchIDs deadlocked")
	}
}

func TestFetchMissingAncestor(t *testing.T) {

	for _, strict := range []bool{true, false} {

		f := newLocalFetcher(t, strict, 1, 2)
		f.throttle = make(chan bool, 3) // MaxClients=1 is covered above

		for range 3 {
			f.throttle <- true
		}

		_, err := f.FetchIDs(context.Background(), []int64{1}, "all")

		if strict && err == nil {
			t.Fatal("Expected an error in strict mode")
		}

		if !strict && err != nil {
			t.Fatalf("Unexpected error in non-strict mode, %v", err)
		}
	}
}

// A record which is being (unsuccessfully) fetched by another caller must not look like a success.
func TestFetchDuplicatesShareResult(t *testing.T) {

	f := newLocalFetcher(t, true)

	var wg sync.WaitGroup
	errs := make([]error, 20)

	for i := range errs {
		wg.Go(func() {
			_, errs[i] = f.FetchIDs(context.Background(), []int64{9, 9})
		})
	}

	wg.Wait()

	for _, err := range errs {
		if err == nil {
			t.Fatal("Expected an error for a missing record")
		}
	}
}

func TestFetch(t *testing.T) {

	slog.SetLogLoggerLevel(slog.LevelDebug)

	ctx := context.Background()

	tmpdir, err := os.MkdirTemp("", "fetch")

	if err != nil {
		t.Fatal(err)
	}

	// fmt.Println("TMPDIR", tmpdir)

	defer os.RemoveAll(tmpdir)

	r, err := reader.NewReader(ctx, WHOSONFIRST_DATA_READER_URI)

	if err != nil {
		t.Fatal(err)
	}

	wr_uri := fmt.Sprintf("fs://%s", tmpdir)
	wr, err := writer.NewWriter(ctx, wr_uri)

	if err != nil {
		t.Fatal(err)
	}

	fetcher_opts, err := DefaultOptions()

	if err != nil {
		t.Fatal(err)
	}

	fetcher, err := NewFetcher(ctx, r, wr, fetcher_opts)

	if err != nil {
		t.Fatal(err)
	}

	ids := []int64{1360695651}
	belongs_to := []string{"all"}

	_, err = fetcher.FetchIDs(ctx, ids, belongs_to...)

	if err != nil {
		t.Fatal(err)
	}

	to_verify := []int64{
		1360695651,
		101756499,
		85633111,
		1377694369,
		102191581,
		102063913,
		85682553,
	}

	for _, id := range to_verify {

		rel_path, err := uri.Id2RelPath(id)

		if err != nil {
			t.Fatal(err)
		}

		abs_path := filepath.Join(tmpdir, rel_path)

		_, err = os.Stat(abs_path)

		if err != nil {
			t.Fatal(err)
		}
	}
}
