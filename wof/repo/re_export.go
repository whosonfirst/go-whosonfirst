package repo

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// ReExportOptions configures ReExportWithOptions.
type ReExportOptions struct {
	// IteratorURI selects the iterator used to walk Sources.
	IteratorURI string
	// Sources are the iterator source URIs to walk.
	Sources []string
	// Exporter prepares each record.
	Exporter export.Exporter
	// Writer receives exported records. The caller is responsible for closing it.
	Writer go_writer.Writer
	// SkipAlt, if true, skips alternate geometry records.
	SkipAlt bool
	// OnlyIfChanged, if true, writes records only when exporting changes them.
	OnlyIfChanged bool
}

// runReExport parses 'args' using newReExportFlagSet, constructs the exporter and writer, and calls ReExportWithOptions.
func runReExport(ctx context.Context, args []string) error {

	fs := newReExportFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	sources := fs.Args()

	if re_export_verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	if len(sources) == 0 {
		return fmt.Errorf("At least one iterator source is required")
	}

	ex, err := export.NewExporter(ctx, re_export_exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", re_export_exporter_uri, err)
	}

	writers := cli_writer.NewWriterSet(re_export_access_token_uri, re_export_pr_owner, re_export_gh_fork)
	wr, err := writers.Writer(ctx, re_export_writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", re_export_writer_uri, err)
	}

	opts := &ReExportOptions{
		IteratorURI:   re_export_iterator_uri,
		Sources:       sources,
		Exporter:      ex,
		Writer:        wr,
		SkipAlt:       re_export_skip_alt,
		OnlyIfChanged: re_export_only_if_changed,
	}

	err = ReExportWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}

// ReExportWithOptions iterates over opts.Sources using opts.IteratorURI, re-exports each record with opts.Exporter,
// and writes it to opts.Writer.
func ReExportWithOptions(ctx context.Context, opts *ReExportOptions) error {

	if opts.Exporter == nil {
		return fmt.Errorf("Exporter is required")
	}

	if opts.Writer == nil {
		return fmt.Errorf("Writer is required")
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

		logger := slog.Default()
		logger = logger.With("path", rec.Path)

		is_alt, alt_err := uri.IsAltFile(rec.Path)

		if opts.SkipAlt && alt_err == nil && is_alt {
			rec.Body.Close()
			logger.Debug("Skipping alternate geometry record")
			continue
		}

		body, read_err := rec.ReadAllAndClose()

		if read_err != nil {
			return fmt.Errorf("Failed to read '%s', %w", rec.Path, read_err)
		}

		if opts.SkipAlt && alt_err != nil {

			label, label_err := properties.AltLabel(body)

			if label_err != nil {
				return fmt.Errorf("Failed to check alt label for '%s', %w", rec.Path, label_err)
			}

			if label != "" {
				logger.Debug("Skipping alternate geometry record")
				continue
			}
		}

		has_changes, exported_body, export_err := opts.Exporter.Export(ctx, body)

		if export_err != nil {
			return fmt.Errorf("Failed to export '%s', %w", rec.Path, export_err)
		}

		if opts.OnlyIfChanged && !has_changes {
			logger.Debug("No changes after export, skipping")
			continue
		}

		err = cli_writer.SetOriginal(ctx, opts.Writer, body)

		if err != nil {
			return fmt.Errorf("Failed to prepare writer for '%s', %w", rec.Path, err)
		}

		_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

		if err != nil {
			return fmt.Errorf("Failed to write '%s', %w", rec.Path, err)
		}

		logger.Info("Re-exported record")
	}

	return nil
}
