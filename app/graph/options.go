package graph

import (
	"fmt"

	graph_app "github.com/whosonfirst/go-whosonfirst/v5/x/graph/app"
)

// RunOptions combines viewer policies with options for the local server.
type RunOptions struct {
	Application graph_app.Options
	DatabaseURI string
	BrowserURI  string
	Host        string
	Port        int
}

// DefaultRunOptions returns independent defaults that callers may customize before parsing flags.
func DefaultRunOptions() *RunOptions {

	return &RunOptions{
		BrowserURI: "web://",
		Host:       "localhost",
	}
}

func (opts *RunOptions) validate() error {

	app := opts.Application

	if opts.DatabaseURI != "" && app.Database != nil {
		return fmt.Errorf("Specify a database or -database-uri, not both")
	}

	if opts.DatabaseURI != "" || app.Database != nil {
		if app.IteratorURI != "" || len(app.Sources) > 0 {
			return fmt.Errorf("Specify a graph database or iterator sources, not both")
		}
	} else if len(app.Sources) == 0 {
		return fmt.Errorf("Expected at least one source or -database-uri")
	}

	if opts.Port < 0 || opts.Port > 65535 {
		return fmt.Errorf("Invalid port %d", opts.Port)
	}
	if app.StartID < 0 || app.MaxChildNodes < 0 {
		return fmt.Errorf("Expected nonnegative -id and -max-child-nodes")
	}

	return nil
}
