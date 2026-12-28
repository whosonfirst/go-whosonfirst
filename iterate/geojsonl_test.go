package iterate

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// writeGeoJSONL writes 'lines', with no trailing newline, to a temporary file and returns its path.
func writeGeoJSONL(t *testing.T, lines ...string) string {

	path := filepath.Join(t.TempDir(), "test.geojsonl")
	err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)

	if err != nil {
		t.Fatal(err)
	}

	return path
}

func geoJSONLFeature(placetype string, size int) string {

	f := fmt.Sprintf(`{"type":"Feature","properties":{"wof:placetype":"%s","pad":""}}`, placetype)

	if size > len(f) {
		f = strings.Replace(f, `"pad":"`, `"pad":"`+strings.Repeat("x", size-len(f)), 1)
	}

	return f
}

func TestGeoJSONLIteratorBodies(t *testing.T) {

	ctx := context.Background()

	// 4096 is the size of the line reader's buffer
	lines := []string{
		geoJSONLFeature("region", 10000),
		geoJSONLFeature("locality", 9000),
		geoJSONLFeature("region", 0),
		geoJSONLFeature("locality", 0),
		geoJSONLFeature("locality", 8192),
	}

	path := writeGeoJSONL(t, lines...)

	it, err := NewIterator(ctx, "geojsonl://?include=properties.wof:placetype=locality")

	if err != nil {
		t.Fatal(err)
	}

	var records []*Record

	for rec, err := range it.Iterate(ctx, path) {

		if err != nil {
			t.Fatal(err)
		}

		records = append(records, rec)
	}

	// Bodies are read after iteration to make sure they don't share a buffer
	var bodies []string

	for _, rec := range records {

		body, err := rec.ReadAllAndClose()

		if err != nil {
			t.Fatal(err)
		}

		bodies = append(bodies, string(body))
	}

	expected := []string{lines[1], lines[3], lines[4]}

	if !slices.Equal(bodies, expected) {
		t.Fatalf("Unexpected bodies (%d records)", len(bodies))
	}
}

func TestGeoJSONLIteratorErrors(t *testing.T) {

	ctx := context.Background()
	path := writeGeoJSONL(t, geoJSONLFeature("locality", 0))
	missing := filepath.Join(t.TempDir(), "missing.geojsonl")

	it, err := NewIterator(ctx, "geojsonl://")

	if err != nil {
		t.Fatal(err)
	}

	errs := 0
	records := 0

	// Reading a directory fails every time
	for rec, err := range it.Iterate(ctx, missing, t.TempDir(), path) {

		if err != nil {

			errs += 1

			if errs > 2 {
				break
			}

			continue
		}

		rec.Body.Close()
		records += 1
	}

	if errs != 2 || records != 1 {
		t.Fatalf("Unexpected results: %d errors, %d records", errs, records)
	}
}

func TestGeoJSONLIteratorCancel(t *testing.T) {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	f := geoJSONLFeature("locality", 0)
	path := writeGeoJSONL(t, f, f, f)

	it, err := NewIterator(ctx, "geojsonl://")

	if err != nil {
		t.Fatal(err)
	}

	records := 0
	var last_err error

	for rec, err := range it.Iterate(ctx, path, path) {

		if err != nil {
			last_err = err
			continue
		}

		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatal(err)
		}

		records += 1
		cancel()
	}

	if records != 1 || !errors.Is(last_err, context.Canceled) {
		t.Fatalf("Unexpected results: %d records, %v", records, last_err)
	}
}

func TestGeoJSONLSIterator(t *testing.T) {

	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.Debug("Verbose logging enabled")

	ctx := context.Background()

	abs_path, err := filepath.Abs("fixtures/collection.geojsonl")

	if err != nil {
		t.Fatalf("Failed to derive absolute path for fixtures, %v", err)
	}

	it, err := NewIterator(ctx, "geojsonl://")

	if err != nil {
		t.Fatalf("Failed to create new geojsonl source, %v", err)
	}

	for rec, err := range it.Iterate(ctx, abs_path) {

		if err != nil {
			t.Fatalf("Failed to walk '%s', %v", abs_path, err)
			break
		}

		defer rec.Body.Close()
		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatalf("Failed to read body for %s, %v", rec.Path, err)
		}

		_, err = rec.Body.Seek(0, 0)

		if err != nil {
			t.Fatalf("Failed to rewind body for %s, %v", rec.Path, err)
		}

		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatalf("Failed second read body for %s, %v", rec.Path, err)
		}
	}

	seen := it.Seen()
	expected := int64(2)

	if seen != expected {
		t.Fatalf("Unexpected record count. Got %d but expected %d", seen, expected)
	}

	if err != nil {
		t.Fatalf("Failed to close iterator")
	}
}
