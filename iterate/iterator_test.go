package iterate

import (
	"context"
	"errors"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/whosonfirst/go-ioutil"
)

type stopIterator struct {
	NullIterator
	stopped chan struct{}
}

func (it *stopIterator) Iterate(ctx context.Context, uris ...string) iter.Seq2[*Record, error] {
	return func(yield func(*Record, error) bool) {
		defer close(it.stopped)
		for range 2 {
			body, err := ioutil.NewReadSeekCloser(strings.NewReader("{}"))
			if err != nil {
				yield(nil, err)
				return
			}
			if !yield(NewRecord("101.geojson", body), nil) {
				return
			}
		}
	}
}

func TestConcurrentIteratorRejectsNonPositiveParameters(t *testing.T) {

	for _, uri := range []string{"file://?_stats_interval=0", "file://?_retry=true&_max_retries=0"} {

		if _, err := NewConcurrentIterator(t.Context(), uri, &stopIterator{}); err == nil {
			t.Errorf("Expected %s to fail", uri)
		}
	}
}

func TestConcurrentIteratorStopsProducer(t *testing.T) {
	ctx := t.Context()
	source := &stopIterator{stopped: make(chan struct{})}
	it, err := NewConcurrentIterator(ctx, "file://", source)
	if err != nil {
		t.Fatal(err)
	}
	for rec, err := range it.Iterate(ctx, "source") {
		if err != nil {
			t.Fatal(err)
		}
		rec.Body.Close()
		break
	}
	select {
	case <-source.stopped:
	default:
		t.Fatal("Producer still blocked after consumer stopped")
	}
}

func TestConcurrentIteratorReportsCancellation(t *testing.T) {

	// Which of the ready channels is selected after cancellation is random so try repeatedly
	for range 20 {

		ctx, cancel := context.WithCancel(t.Context())

		source := &stopIterator{stopped: make(chan struct{})}
		it, err := NewConcurrentIterator(ctx, "file://", source)

		if err != nil {
			t.Fatal(err)
		}

		var last_err error

		for rec, err := range it.Iterate(ctx, "source") {

			last_err = err

			if err == nil {
				rec.Body.Close()
				cancel()
				// Give the worker time to report that it is done
				<-source.stopped
				time.Sleep(10 * time.Millisecond)
			}
		}

		cancel()

		if !errors.Is(last_err, context.Canceled) {
			t.Fatalf("Truncated iteration did not report cancellation, %v", last_err)
		}
	}
}

// Iterators must not call yield again once it has returned false.
func TestIteratorsStopOnBreak(t *testing.T) {

	root := t.TempDir()
	body := []byte(`{"type":"Feature","properties":{}}`)

	for _, name := range []string{"1.geojson", "2.geojson"} {

		err := os.WriteFile(filepath.Join(root, name), body, 0644)

		if err != nil {
			t.Fatal(err)
		}
	}

	filelist := filepath.Join(t.TempDir(), "list.txt")
	paths := filepath.Join(root, "1.geojson") + "\n" + filepath.Join(root, "2.geojson") + "\n"

	err := os.WriteFile(filelist, []byte(paths), 0644)

	if err != nil {
		t.Fatal(err)
	}

	// The concurrent wrapper is bypassed so that the underlying iterators are tested directly
	tests := map[string]struct {
		iterator Iterator
		uris     []string
	}{
		"fs":        {&FSIterator{fs: os.DirFS(root), iterating: new(atomic.Bool)}, []string{".", "."}},
		"directory": {&DirectoryIterator{iterating: new(atomic.Bool)}, []string{root, root}},
		"filelist":  {&FileListIterator{iterating: new(atomic.Bool)}, []string{filelist, filelist}},
	}

	for name, test := range tests {

		t.Run(name, func(t *testing.T) {

			count := 0

			for rec, err := range test.iterator.Iterate(t.Context(), test.uris...) {

				if err != nil {
					t.Fatal(err)
				}

				rec.Body.Close()
				count += 1
				break
			}

			if count != 1 {
				t.Fatalf("Unexpected count: %d", count)
			}
		})
	}
}

func TestNewIterator(t *testing.T) {

	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.Debug("Verbose logging enabled")

	ctx := context.Background()

	for _, s := range IteratorSchemes() {

		it, err := NewIterator(ctx, s)

		if err != nil {
			t.Fatalf("Failed to create new iterator for '%s', %v", s, err)
		}

		if it.Seen() != 0 {
			t.Fatalf("Unexpected seen count for '%s', %d", s, it.Seen())
		}

		if it.IsIterating() {
			t.Fatalf("Why is '%s' iterating?", s)
		}

		err = it.Close()

		if err != nil {
			t.Fatalf("Failed to close iterator %s, %v", s, err)
		}
	}
}
