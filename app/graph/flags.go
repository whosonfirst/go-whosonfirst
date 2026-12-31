package graph

import (
	"flag"
	"fmt"

	"github.com/sfomuseum/go-flags/flagset"
)

// FlagSetWithOptions binds the shared flags to opts using its current values as defaults.
func FlagSetWithOptions(name string, opts *RunOptions) *flag.FlagSet {

	fs := flagset.NewFlagSet(name)
	fs.Init(name, flag.ContinueOnError)
	app := &opts.Application

	fs.StringVar(&app.IteratorURI, "iterator-uri", app.IteratorURI, "A WOF iterator URI (default repo://).")
	fs.StringVar(&opts.DatabaseURI, "database-uri", opts.DatabaseURI, "An existing graph database, e.g. sql://sqlite?dsn=graph.db.")
	fs.StringVar(&opts.BrowserURI, "browser-uri", opts.BrowserURI, "Browser URI for the local viewer.")
	fs.StringVar(&opts.Host, "host", opts.Host, "Hostname for the local web server.")
	fs.IntVar(&opts.Port, "port", opts.Port, "Port for the local web server (0 chooses an available port).")
	fs.Int64Var(&app.StartID, "id", app.StartID, "Positive Who's On First ID to open instead of the index.")
	fs.IntVar(&app.MaxChildNodes, "max-child-nodes", app.MaxChildNodes, "Maximum children drawn as nodes before switching to a list (0 uses 10).")
	fs.StringVar(&app.PlacetypeProperty, "placetype-property", app.PlacetypeProperty, "Preferred placetype property (falls back to wof:placetype).")

	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Explore Who's On First parent and supersession relationships in a browser.")
		fmt.Fprintf(fs.Output(), "Usage: %s [options] (source [source...] | -database-uri URI)\n", name)
		fs.PrintDefaults()
	}

	return fs
}

// ParseFlags parses args with a flag set bound to opts and collects iterator sources.
func (opts *RunOptions) ParseFlags(fs *flag.FlagSet, args []string) error {

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	opts.Application.Sources = fs.Args()
	err = opts.validate()

	if err != nil {
		fs.Usage()
	}

	return err
}
