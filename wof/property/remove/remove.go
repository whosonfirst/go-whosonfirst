package remove

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/reader"

	"github.com/tidwall/gjson"
	export "github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
)

// RemovePropertyCommand is the wof.Command that removes properties from records.
type RemovePropertyCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by RemovePropertyCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "remove-property", NewRemovePropertyCommand)
}

// NewRemovePropertyCommand returns a new RemovePropertyCommand; 'cmd' is ignored.
func NewRemovePropertyCommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &RemovePropertyCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and removes the configured properties from each non-alternate record yielded
// by the iterator, writing the exported record only if it changed. A path containing a single ".#." removes the
// trailing path from every element of the array before it.
func (c *RemovePropertyCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	fs_uris := fs.Args()

	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	ex, err := export.NewExporter(ctx, exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %v", exporter_uri, err)
	}

	writers := cli_writer.NewWriterSet(access_token_uri, pr_owner, gh_fork)
	wr, err := writers.Writer(ctx, writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %v", writer_uri, err)
	}

	iter, err := iterate.NewIterator(ctx, cli_reader.IteratorURI(iterator_uri, reader_uri))

	if err != nil {
		return fmt.Errorf("Failed to create new iterator, %w", err)
	}

	for rec, err := range iter.Iterate(ctx, fs_uris...) {

		if err != nil {
			return fmt.Errorf("Iterator returned an error, %w", err)
		}

		logger := slog.Default()
		logger = logger.With("path", rec.Path)

		defer rec.Body.Close()

		_, uri_args, err := uri.ParseURI(rec.Path)

		if err != nil {
			return fmt.Errorf("Failed to parse URI, %w", err)
		}

		if uri_args.IsAlternate {
			logger.Debug("Alternate files are not supported yet, skipping")
			continue
		}

		body, err := io.ReadAll(rec.Body)

		if err != nil {
			logger.Error("Failed to read body", "error", err)
			return err
		}

		to_remove := make([]string, 0)

		for _, path := range properties {

			if !strings.Contains(path, ".#.") {
				to_remove = append(to_remove, path)
				continue
			}

			parts := strings.Split(path, ".#.")

			if len(parts) != 2 {
				logger.Error("Support for complex parts only supports a single '.#.' condition")
				return fmt.Errorf("Support for complex parts only supports a single '.#.' condition")
			}

			rsp := gjson.GetBytes(body, parts[0])
			count := len(rsp.Array())

			for i := range count {
				path = fmt.Sprintf("%s.%d.%s", parts[0], i, parts[1])
				to_remove = append(to_remove, path)
			}
		}

		if len(to_remove) == 0 {
			continue
		}

		has_changes, new_body, err := export.RemovePropertiesIfChanged(ctx, body, to_remove)

		if err != nil {
			logger.Error("Failed to remove feature properties", "error", err)
			return err
		}

		if !has_changes {
			continue
		}

		_, new_body, err = export.ExportEdited(ctx, ex, body, new_body)

		if err != nil {
			logger.Error("Failed to export updated record", "error", err)
			return err
		}

		err = cli_writer.SetOriginal(ctx, wr, body)

		if err != nil {
			return fmt.Errorf("Failed to prepare writer for %s, %w", rec.Path, err)
		}

		_, err = wof_writer.WriteBytes(ctx, wr, new_body)

		if err != nil {
			logger.Error("Failed to write updates", "error", err)
			return err
		}

		logger.Info("Updated record")
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}
