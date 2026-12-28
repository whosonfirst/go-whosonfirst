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

	"github.com/aaronland/gocloud/blob/bucket"
	_ "github.com/aaronland/gocloud/blob/s3"
	_ "gocloud.dev/blob/fileblob"
	_ "modernc.org/sqlite"

	"github.com/sfomuseum/go-flags/flagset"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/distribution"
	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

// runParquet writes one Parquet file for each source, and one for each placetype, to the -bucket-uri bucket,
// followed by index.json and index.html files describing them.
func runParquet(ctx context.Context, args []string) error {

	source_opts := &iterwriter_app.SourceOptions{}
	var bucket_uri string
	var indices_from_bucket bool

	fs := flagset.NewFlagSet("dist parquet")
	source_opts.AppendFlags(fs)
	fs.StringVar(&bucket_uri, "bucket-uri", "", "Where files are created: a bucket URI (file://, s3://, s3blob://), the path of a local folder or cwd:// for the current directory (required).")
	fs.BoolVar(&indices_from_bucket, "indices-from-bucket", false, "Derive indices (HTML/JSON) from all Parquet files in target bucket, not just those newly created.")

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

	if bucket_uri == "" {
		return fmt.Errorf("Missing -bucket-uri flag")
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

	b, err := bucket.OpenBucket(ctx, bucket_uri)

	if err != nil {
		return fmt.Errorf("Failed to open storage bucket, %w", err)
	}

	// Runs after d.Abort, below, has finished with the bucket
	defer func() {

		err := b.Close()

		if err != nil {
			slog.Warn("Failed to close storage bucket", "error", err)
		}
	}()

	q := url.Values{}

	if source_opts.IncludeAltGeoms {

		dsn, remove, err := createDatabase()

		if err != nil {
			return err
		}

		// Runs after d.Abort, below, has closed the database
		defer remove()

		q.Set("database-engine", "sqlite")
		q.Set("database-dsn", dsn)
	}

	d, err := distribution.NewDistribution(ctx, "parquet://?"+q.Encode(), b)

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
			Forgiving:     source_opts.Forgiving,
			Verbose:       source_opts.Verbose,
		}

		err = iterwriter_app.RunWithOptions(ctx, opts)

		if err != nil {
			return fmt.Errorf("Failed to write records for %s, %w", source, err)
		}
	}

	list, err := d.Commit(ctx)

	if err != nil {
		return err
	}

	if indices_from_bucket {

		list, err = listFromBucket(ctx, b, list)

		if err != nil {
			return fmt.Errorf("Failed to derive indices from bucket, %w", err)
		}
	}

	return writeIndices(ctx, b, list, parquet.Record{})
}

// createDatabase creates an empty SQLite database in the system's temporary folder, returning its DSN along with
// a function to remove it.
func createDatabase() (string, func(), error) {

	f, err := os.CreateTemp("", "alternates-*.db.tmp")

	if err != nil {
		return "", nil, fmt.Errorf("Failed to create temporary database, %w", err)
	}

	err = f.Close()

	if err != nil {
		os.Remove(f.Name())
		return "", nil, fmt.Errorf("Failed to close %s, %w", f.Name(), err)
	}

	// A file URI needs an absolute path and TMPDIR may be relative
	path, err := filepath.Abs(f.Name())

	if err != nil {
		os.Remove(f.Name())
		return "", nil, fmt.Errorf("Failed to derive absolute path for %s, %w", f.Name(), err)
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
