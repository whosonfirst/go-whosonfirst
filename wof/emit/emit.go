package emit

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"sync"

	_ "github.com/whosonfirst/go-writer-jsonl/v3"

	"github.com/aaronland/go-json-query"
	sfom_parquet "github.com/sfomuseum/go-parquet"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	"github.com/whosonfirst/go-writer/v3"
)

type fileLineWriter struct {
	file *os.File
	mu   sync.Mutex
	// keep_open prevents Close from closing file (for example os.Stdout).
	keep_open bool
}

func (w *fileLineWriter) Write(ctx context.Context, path string, r io.ReadSeeker) (int64, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	n, err := w.file.Write(body)
	if err != nil {
		return int64(n), err
	}

	if len(body) == 0 || body[len(body)-1] != '\n' {
		nl, err := w.file.Write([]byte("\n"))
		return int64(n + nl), err
	}

	return int64(n), nil
}

func (w *fileLineWriter) WriterURI(ctx context.Context, path string) string {
	return w.file.Name()
}

func (w *fileLineWriter) Flush(ctx context.Context) error {
	return nil
}

func (w *fileLineWriter) Close(ctx context.Context) error {
	if w.keep_open {
		return nil
	}
	return w.file.Close()
}

func (w *fileLineWriter) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}

type featureCollectionWriter struct {
	out      io.Writer
	close_fn func() error
	mu       sync.Mutex
	started  bool
	closed   bool
	count    int
}

func (w *featureCollectionWriter) Write(ctx context.Context, path string, r io.ReadSeeker) (int64, error) {
	body, err := io.ReadAll(r)
	if err != nil {
		return 0, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	var total int64

	if !w.started {
		n, err := w.out.Write([]byte(`{"type":"FeatureCollection","features":[`))
		total += int64(n)
		if err != nil {
			return total, err
		}
		w.started = true
	}

	if w.count > 0 {
		n, err := w.out.Write([]byte(","))
		total += int64(n)
		if err != nil {
			return total, err
		}
	}

	n, err := w.out.Write(body)
	total += int64(n)
	if err != nil {
		return total, err
	}

	w.count++
	return total, nil
}

func (w *featureCollectionWriter) WriterURI(ctx context.Context, path string) string {
	return path
}

func (w *featureCollectionWriter) Flush(ctx context.Context) error {
	return nil
}

func (w *featureCollectionWriter) Close(ctx context.Context) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.closed {
		return nil
	}

	w.closed = true

	var write_err error

	if !w.started {
		_, write_err = w.out.Write([]byte(`{"type":"FeatureCollection","features":[]}` + "\n"))
		w.started = true
	} else {
		_, write_err = w.out.Write([]byte("]}\n"))
	}

	var close_err error
	if w.close_fn != nil {
		close_err = w.close_fn()
	}

	if write_err != nil {
		return write_err
	}

	return close_err
}

func (w *featureCollectionWriter) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}

// EmitCommand is the wof.Command that emits Who's On First records.
type EmitCommand struct {
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "emit", NewEmitCommand)
}

// NewEmitCommand returns a new EmitCommand; 'cmd' is ignored.
func NewEmitCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &EmitCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and iterates the remaining arguments, optionally filtering and formatting records, writing them to the configured writer.
func (c *EmitCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	target := out_path

	if target == "" {
		target = "-"
	}

	var wr writer.Writer
	var pw *sfom_parquet.ParquetWriter[*parquet.Record]

	is_geojson := format == "" || format == "geojson" || format == "spr-geojson"

	if format == "parquet" {

		pw, err = parquet.NewWriter(ctx, target)

		if err != nil {
			return fmt.Errorf("Failed to create parquet writer, %w", err)
		}

		wr, err = writer.NewWriter(ctx, "null://")

		if err != nil {
			pw.Close()
			return err
		}

	} else if is_geojson && as_featurecollection {

		if target == "-" {
			wr = &featureCollectionWriter{
				out: os.Stdout,
			}
		} else {
			f, err := os.Create(target)
			if err != nil {
				return fmt.Errorf("Failed to create output file '%s', %w", target, err)
			}
			wr = &featureCollectionWriter{
				out:      f,
				close_fn: f.Close,
			}
		}

	} else if target == "-" && format == "csv" {

		// The jsonl writer rejects anything which isn't JSON
		wr = &fileLineWriter{file: os.Stdout, keep_open: true}

	} else if target == "-" {

		wr, err = writer.NewWriter(ctx, "jsonl://?writer=stdout://")

		if err != nil {
			return err
		}

	} else {

		f, err := os.Create(target)

		if err != nil {
			return fmt.Errorf("Failed to create output file '%s', %w", target, err)
		}

		wr = &fileLineWriter{file: f}
	}

	defer wr.Close(ctx)

	iter_uris := fs.Args()

	if iterator_uri == "-" {

		uris_expanded := make([]string, 0)

		uris_cb := func(ctx context.Context, uri string) error {
			uris_expanded = append(uris_expanded, uri)
			return nil
		}

		err := uris.ExpandURIsWithCallback(ctx, uris_cb, iter_uris...)

		if err != nil {
			return fmt.Errorf("Failed to expand URIs, %w", err)
		}

		iter_uris = uris_expanded
		iterator_uri = "file://"
	}

	iterwr_opts := &iterwriterCallbackOptions{
		Forgiving:       forgiving,
		IncludeAltGeoms: include_alt_geoms,
		Format:          format,
		ParquetWriter:   pw,
	}

	if format == "csv" {

		append_properties_map := make(map[string]string)

		for _, kv := range csv_append_properties {
			append_properties_map[kv.Key()] = kv.Value().(string)
		}

		iterwr_opts.CSVAppendProperties = append_properties_map
	}

	if len(queries) > 0 {

		qs := &query.QuerySet{
			Queries: queries,
			Mode:    query_mode,
		}

		iterwr_opts.QuerySet = qs
	}

	iterwr_cb := iterwriterCallbackFunc(iterwr_opts)

	opts := &iterwriter_app.RunOptions{
		Writer:        wr,
		IteratorURI:   iterator_uri,
		IteratorPaths: iter_uris,
		CallbackFunc:  iterwr_cb,
		MonitorURI:    "counter://PT60S",
		MonitorWriter: os.Stderr,
	}

	err = iterwriter_app.RunWithOptions(ctx, opts)

	if pw != nil {
		close_err := pw.Close()
		if err == nil && close_err != nil {
			return fmt.Errorf("Failed to close parquet writer, %w", close_err)
		}
	}

	return err
}
