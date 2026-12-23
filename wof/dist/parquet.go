package dist

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/sfomuseum/go-flags/flagset"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/distribution"
	_ "github.com/whosonfirst/go-whosonfirst/v5/parquet"
	_ "modernc.org/sqlite"
)

// runParquet writes one Parquet file for each source, and one for each placetype, to the -output folder.
func runParquet(ctx context.Context, args []string) error {

	source_opts := &iterwriter_app.SourceOptions{}
	var output string

	fs := flagset.NewFlagSet("dist parquet")
	source_opts.AppendFlags(fs)
	fs.StringVar(&output, "output", "", "The folder where Parquet files are created (required).")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Create a Parquet file for each source, and for each placetype, of Who's On First records.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s dist parquet [options] path(N) path(N)\n", os.Args[0])
		fs.PrintDefaults()
	}

	err := fs.Parse(args)

	if err == flag.ErrHelp {
		return nil
	}

	if err != nil {
		return err
	}

	if output == "" {
		return fmt.Errorf("Missing -output flag")
	}

	sources, err := source_opts.Sources(fs.Args())

	if err != nil {
		return err
	}

	// Check every name up front so that one source can't overwrite the output of another. Parquet sources
	// lose their extension since the output files have one added.
	trimmed := make([]string, len(sources))

	for i, source := range sources {
		trimmed[i] = strings.TrimSuffix(source, ".parquet")
	}

	names, err := iterwriter_app.SourceNames(trimmed)

	if err != nil {
		return err
	}

	err = os.MkdirAll(output, 0755)

	if err != nil {
		return fmt.Errorf("Failed to create %s, %w", output, err)
	}

	abs_output, err := filepath.Abs(output)

	if err != nil {
		return fmt.Errorf("Failed to derive absolute path for %s, %w", output, err)
	}

	dist_uri := &url.URL{
		Scheme: "parquet",
		Path:   filepath.ToSlash(abs_output),
	}

	if source_opts.IncludeAltGeoms {

		dsn, remove, err := createDatabase(abs_output)

		if err != nil {
			return err
		}

		// Runs after d.Abort, below, has closed the database
		defer remove()

		q := url.Values{}
		q.Set("database-engine", "sqlite")
		q.Set("database-dsn", dsn)

		dist_uri.RawQuery = q.Encode()
	}

	d, err := distribution.NewDistribution(ctx, dist_uri.String())

	if err != nil {
		return err
	}

	defer d.Abort()

	cb := source_opts.CallbackFunc()

	for i, source := range sources {

		wr, err := d.NewSourceWriter(ctx, names[i])

		if err != nil {
			return err
		}

		slog.Debug("Start writing records", "source", source)

		opts := &iterwriter_app.RunOptions{
			Writer:        wr,
			IteratorURI:   source_opts.IteratorURI,
			IteratorPaths: []string{source},
			CallbackFunc:  cb,
			Verbose:       source_opts.Verbose,
		}

		err = iterwriter_app.RunWithOptions(ctx, opts)

		if err != nil {
			return fmt.Errorf("Failed to write records for %s, %w", source, err)
		}
	}

	return d.Commit(ctx)
}

// createDatabase creates an empty temporary SQLite database in the folder 'root', an absolute path, returning
// its DSN along with a function to remove it.
func createDatabase(root string) (string, func(), error) {

	f, err := os.CreateTemp(root, "alternates-*.db.tmp")

	if err != nil {
		return "", nil, fmt.Errorf("Failed to create temporary database, %w", err)
	}

	path := f.Name()

	err = f.Close()

	if err != nil {
		os.Remove(path)
		return "", nil, fmt.Errorf("Failed to close %s, %w", path, err)
	}

	// The database is disposable so there is no need to protect it against crashes
	dsn := &url.URL{
		Scheme:   "file",
		Path:     filepath.ToSlash(path),
		RawQuery: "_pragma=journal_mode(MEMORY)&_pragma=synchronous(OFF)",
	}

	remove := func() {

		err := os.Remove(path)

		if err != nil {
			slog.Warn("Failed to remove temporary database", "path", path, "error", err)
		}
	}

	return dsn.String(), remove, nil
}
