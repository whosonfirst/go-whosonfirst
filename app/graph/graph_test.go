package graph

import (
	"io"
	"slices"
	"testing"

	graph_app "github.com/whosonfirst/go-whosonfirst/v5/x/graph/app"
)

func TestViewerFlags(t *testing.T) {

	opts := DefaultRunOptions()
	opts.Application.PlacetypeProperty = "example:kind"
	opts.Application.IsRoot = func(rec *graph_app.Record) bool {
		return rec.PreferredPlacetype == "station"
	}

	fs := FlagSetWithOptions("viewer", opts)
	err := opts.ParseFlags(fs, []string{
		"-placetype-property", "example:type", "-max-child-nodes", "3",
		"-id", "42", "-port", "8090", "a", "b",
	})

	if err != nil {
		t.Fatal(err)
	}

	app := opts.Application

	if app.PlacetypeProperty != "example:type" || app.MaxChildNodes != 3 || app.StartID != 42 || opts.Port != 8090 {
		t.Fatalf("Lost flag overrides: %+v", opts)
	}
	if !slices.Equal(app.Sources, []string{"a", "b"}) || !app.IsRoot(&graph_app.Record{PreferredPlacetype: "station"}) {
		t.Fatal("Lost sources or caller policy")
	}

	other := DefaultRunOptions()
	fs = FlagSetWithOptions("viewer", other)
	err = other.ParseFlags(fs, []string{"-database-uri", "sql://sqlite?dsn=test.db"})

	if err != nil || other.DatabaseURI == "" || other.Application.IteratorURI != "" || other.Application.IsRoot != nil || other.Port != 0 {
		t.Fatalf("Unexpected database options: %+v, %v", other, err)
	}
}

func TestInvalidViewerFlags(t *testing.T) {

	for _, args := range [][]string{
		{},
		{"-database-uri", "sql://sqlite?dsn=test.db", "repo"},
		{"-iterator-uri", "repo://", "-database-uri", "sql://sqlite?dsn=test.db"},
		{"-max-child-nodes", "-1", "repo"},
	} {
		opts := DefaultRunOptions()
		fs := FlagSetWithOptions("viewer", opts)
		fs.SetOutput(io.Discard)
		err := opts.ParseFlags(fs, args)

		if err == nil {
			t.Fatalf("Accepted invalid arguments: %v", args)
		}
	}
}
