package property

import (
	"context"
	"fmt"
	"log/slog"

	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/reader"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// RenameOptions configures RenameWithOptions.
type RenameOptions struct {
	// IteratorURI selects the iterator used to walk Sources.
	IteratorURI string
	// Sources are the iterator source URIs.
	Sources []string
	// Exporter prepares modified records before they are written.
	Exporter export.Exporter
	// Writer receives modified records. The caller is responsible for closing it.
	Writer go_writer.Writer
	// OldProperty is the gjson path to rename from.
	OldProperty string
	// NewProperty is the gjson path to rename to.
	NewProperty string
}

// runRename parses 'args' using newRenameFlagSet and runs RenameWithOptions.
func runRename(ctx context.Context, args []string) error {

	fs := newRenameFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if rename_old_property == "" {
		return fmt.Errorf("-old-property is required")
	}

	if rename_new_property == "" {
		return fmt.Errorf("-new-property is required")
	}

	ex, err := export.NewExporter(ctx, rename_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", rename_exporter_uri, err)
	}

	writers := cli_writer.NewWriterSet(rename_access_token_uri, rename_pr_owner, rename_gh_fork)
	wr, err := writers.Writer(ctx, rename_writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", rename_writer_uri, err)
	}

	iter_uri := cli_reader.IteratorURI(rename_iterator_uri, rename_reader_uri)

	opts := &RenameOptions{
		IteratorURI: iter_uri,
		Sources:     fs.Args(),
		Exporter:    ex,
		Writer:      wr,
		OldProperty: rename_old_property,
		NewProperty: rename_new_property,
	}

	err = RenameWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	return writers.Close(ctx)
}

// RenameWithOptions renames opts.OldProperty to opts.NewProperty on each record yielded by opts.IteratorURI over
// opts.Sources that contains opts.OldProperty.
func RenameWithOptions(ctx context.Context, opts *RenameOptions) error {

	if opts.OldProperty == "" {
		return fmt.Errorf("OldProperty is required")
	}

	if opts.NewProperty == "" {
		return fmt.Errorf("NewProperty is required")
	}

	if opts.OldProperty == opts.NewProperty {
		return nil
	}

	iter, err := iterate.NewIterator(ctx, opts.IteratorURI)

	if err != nil {
		return fmt.Errorf("Failed to create iterator for '%s', %w", opts.IteratorURI, err)
	}

	defer iter.Close()

	for rec, iter_err := range iter.Iterate(ctx, opts.Sources...) {

		if iter_err != nil {
			return fmt.Errorf("Iterator returned an error, %w", iter_err)
		}

		body, read_err := rec.ReadAllAndClose()

		if read_err != nil {
			return fmt.Errorf("Failed to read '%s', %w", rec.Path, read_err)
		}

		old_rsp := gjson.GetBytes(body, opts.OldProperty)

		if !old_rsp.Exists() {
			continue
		}

		new_body, err := sjson.SetBytes(body, opts.NewProperty, old_rsp.Value())

		if err != nil {
			return fmt.Errorf("Failed to set '%s' for '%s', %w", opts.NewProperty, rec.Path, err)
		}

		new_body, err = sjson.DeleteBytes(new_body, opts.OldProperty)

		if err != nil {
			return fmt.Errorf("Failed to delete '%s' for '%s', %w", opts.OldProperty, rec.Path, err)
		}

		_, exported_body, err := export.ExportEdited(ctx, opts.Exporter, body, new_body)

		if err != nil {
			return fmt.Errorf("Failed to export '%s', %w", rec.Path, err)
		}

		err = cli_writer.SetOriginal(ctx, opts.Writer, body)

		if err != nil {
			return fmt.Errorf("Failed to prepare writer for '%s', %w", rec.Path, err)
		}

		_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

		if err != nil {
			return fmt.Errorf("Failed to write '%s', %w", rec.Path, err)
		}

		slog.Info("Renamed property", "path", rec.Path, "old", opts.OldProperty, "new", opts.NewProperty)
	}

	return nil
}
