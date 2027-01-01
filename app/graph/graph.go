package graph

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	show "github.com/sfomuseum/go-www-show/v2"
	graph_app "github.com/whosonfirst/go-whosonfirst/v5/x/graph/app"
	graph_sql "github.com/whosonfirst/go-whosonfirst/v5/x/graph/sql"
)

// RunWithOptions serves the viewer and closes only resources it creates.
func RunWithOptions(ctx context.Context, opts *RunOptions) (err error) {

	err = opts.validate()

	if err != nil {
		return err
	}

	browser, err := show.NewBrowser(ctx, opts.BrowserURI)

	if err != nil {
		return fmt.Errorf("Failed to create browser for %q, %w", opts.BrowserURI, err)
	}

	app := opts.Application

	if opts.DatabaseURI != "" {
		db, open_err := graph_sql.NewDatabase(ctx, opts.DatabaseURI)

		if open_err != nil {
			return open_err
		}
		defer func() {
			err = errors.Join(err, db.Close())
		}()

		app.Database = db
	}

	viewer, err := graph_app.NewApp(ctx, app)

	if err != nil {
		return fmt.Errorf("Failed to create graph viewer, %w", err)
	}
	defer func() {
		err = errors.Join(err, viewer.Close())
	}()

	mux := http.NewServeMux()
	mux.Handle("/", viewer)

	return show.RunWithOptions(ctx, &show.RunOptions{
		Host:    opts.Host,
		Port:    opts.Port,
		Mux:     mux,
		Browser: browser,
		// go-www-show v2.1.0 passes this value directly to time.NewTicker.
		EnsureServiceDelay: 100 * time.Millisecond,
	})
}
