package iterate

import (
	"context"
	"iter"
	"log/slog"
	"strings"
	"testing"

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
