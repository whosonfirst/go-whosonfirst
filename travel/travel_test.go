package travel

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/whosonfirst/go-reader/v2"
)

func TestTravelFeatureAfterError(t *testing.T) {

	ctx := context.Background()

	opts, err := DefaultTravelOptions()

	if err != nil {
		t.Fatalf("Failed to create default travel options, %v", err)
	}

	opts.Callback = func(ctx context.Context, body []byte, step int64) error {
		return nil
	}

	tr, err := NewTraveler(opts)

	if err != nil {
		t.Fatalf("Failed to create new traveler, %v", err)
	}

	err = tr.TravelFeature(ctx, []byte(`{"properties":{}}`))

	if err == nil {
		t.Fatal("Expected an error for a feature without an ID")
	}

	done_ch := make(chan error, 1)

	go func() {
		done_ch <- tr.TravelFeature(ctx, []byte(`{"properties":{"wof:id":1}}`))
	}()

	select {
	case err := <-done_ch:
		if err != nil {
			t.Fatalf("Failed to travel feature, %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("TravelFeature deadlocked")
	}
}

func TestDefaultTravelFunc(t *testing.T) {

	_, err := DefaultTravelFunc()

	if err != nil {
		t.Fatalf("Failed to create default travel func, %v", err)
	}
}

func TestDefaultTravelOptions(t *testing.T) {

	_, err := DefaultTravelOptions()

	if err != nil {
		t.Fatalf("Failed to create default travel options, %v", err)
	}
}

func TestTravelID(t *testing.T) {

	ctx := context.Background()

	sfo := int64(102527513)

	count := int32(0)
	expected := int32(1)

	tr_opts, err := DefaultTravelOptions()

	if err != nil {
		t.Fatalf("Failed to create default travel options, %v", err)
	}

	rel_path := "fixtures/data"
	abs_path, err := filepath.Abs(rel_path)

	if err != nil {
		t.Fatalf("Failed to derive absolute path for %s, %v", rel_path, err)
	}

	reader_uri := fmt.Sprintf("fs://%s", abs_path)

	r, err := reader.NewReader(ctx, reader_uri)

	if err != nil {
		t.Fatalf("Failed to create new reader, %v", err)
	}

	cb := func(ctx context.Context, body []byte, id int64) error {
		atomic.AddInt32(&count, 1)
		return nil
	}

	tr_opts.Reader = r
	tr_opts.Callback = cb

	tr, err := NewTraveler(tr_opts)

	if err != nil {
		t.Fatalf("Failed to create new traveler, %v", err)
	}

	err = tr.TravelID(ctx, sfo)

	if err != nil {
		t.Fatalf("Failed to travel %d, %v", sfo, err)
	}

	if count != expected {
		t.Fatalf("Unexpected count: %d", count)
	}
}

func TestTravelFeatureSingletonConcurrent(t *testing.T) {

	ctx := context.Background()

	opts, err := DefaultTravelOptions()

	if err != nil {
		t.Fatalf("Failed to create default travel options, %v", err)
	}

	count := int32(0)

	opts.Singleton = true
	opts.Callback = func(ctx context.Context, body []byte, step int64) error {
		atomic.AddInt32(&count, 1)
		return nil
	}

	tr, err := NewTraveler(opts)

	if err != nil {
		t.Fatalf("Failed to create new traveler, %v", err)
	}

	wg := new(sync.WaitGroup)

	for i := 0; i < 20; i++ {

		wg.Go(func() {

			err := tr.TravelFeature(ctx, []byte(`{"properties":{"wof:id":1}}`))

			if err != nil {
				t.Errorf("Failed to travel feature, %v", err)
			}
		})
	}

	wg.Wait()

	if count != 1 {
		t.Fatalf("Unexpected count: %d", count)
	}
}
