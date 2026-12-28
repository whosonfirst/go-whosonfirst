package supersede

import (
	"cmp"
	"context"
	"fmt"
	_ "log/slog"
	"slices"
	"time"

	"github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	"github.com/whosonfirst/go-writer/v3"
)

// DeprecateCommand is the wof.Command that deprecates records, optionally marking them as superseded by another record.
type DeprecateCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by DeprecateCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "deprecate", NewDeprecateCommand)
}

// NewDeprecateCommand returns a new DeprecateCommand; 'cmd' is ignored.
func NewDeprecateCommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &DeprecateCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and, for each record named by the remaining arguments, sets edtf:deprecated to
// today's date and mz:is_current to 0. If -superseded-by-id is not -1 it also adds that ID to the record's wof:superseded_by and updates the superseding record's wof:supersedes.
func (c *DeprecateCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	fs_uris := fs.Args()

	if reader_uri != "" && writer_uri == "" {
		return fmt.Errorf("-writer-uri is required if -reader-uri is not-empty")
	}

	// Writers are shared by URI so that "wof-pr://" opens one pull request containing every record
	writers := cli_writer.NewWriterSet(access_token_uri, pr_owner, gh_fork)

	var target_r reader.Reader
	var target_wr writer.Writer
	var superseded_r reader.Reader
	var superseded_wr writer.Writer

	if reader_uri != "" {

		r, err := cli_reader.NewExpandedReader(ctx, reader_uri)

		if err != nil {
			return err
		}

		target_r = r
	}

	if writer_uri != "" {

		wr, err := writers.Writer(ctx, writer_uri)

		if err != nil {
			return err
		}

		target_wr = wr
	}

	if superseded_by_id != -1 {

		r_uri := cmp.Or(superseded_by_reader_uri, reader_uri)
		wr_uri := cmp.Or(superseded_by_writer_uri, writer_uri)

		if r_uri == "" || wr_uri == "" {
			return fmt.Errorf("-superseded-by-reader-uri and -superseded-by-writer-uri are required if -superseded-by-id is not -1")
		}

		r, err := cli_reader.NewExpandedReader(ctx, r_uri)

		if err != nil {
			return fmt.Errorf("Failed to create new superseded by reader, %w", err)
		}

		wr, err := writers.Writer(ctx, wr_uri)

		if err != nil {
			return fmt.Errorf("Failed to create new superseded by writer, %w", err)
		}

		superseded_r = r
		superseded_wr = wr
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		return fmt.Errorf("Failed to create exporter, %w", err)
	}

	// superseding_body is loaded once and then updated in memory. The reader may not see what is written, which would
	// otherwise lose the wof:supersedes values added for earlier records.
	var superseding_body []byte

	cb := func(ctx context.Context, cb_uri string, body []byte) error {

		if target_wr != nil {

			err := cli_writer.SetOriginal(ctx, target_wr, body)

			if err != nil {
				return fmt.Errorf("Failed to prepare writer for %s, %w", cb_uri, err)
			}
		}

		id, err := properties.Id(body)

		if err != nil {
			return fmt.Errorf("Failed to derive ID for %s, %w", cb_uri, err)
		}

		now := time.Now()

		updates := map[string]any{
			"properties.edtf:deprecated": now.Format("2006-01-02"),
			"properties.mz:is_current":   0,
		}

		if superseded_by_id != -1 {

			superseded_by := properties.SupersededBy(body)

			if !slices.Contains(superseded_by, superseded_by_id) {
				superseded_by = append(superseded_by, superseded_by_id)
				updates["properties.wof:superseded_by"] = superseded_by
			}
		}

		has_changes, new_body, err := export.AssignPropertiesIfChanged(ctx, body, updates)

		if err != nil {
			return fmt.Errorf("Failed to assign new properties to new record derived from %s, %w", cb_uri, err)
		}

		if has_changes {

			_, new_body, err = export.ExportEdited(ctx, ex, body, new_body)

			if err != nil {
				return fmt.Errorf("Failed to export %s, %w", cb_uri, err)
			}
		}

		// Prepare the superseding record before writing anything so that a failure
		// does not leave only one of the two records updated.

		var new_superseding_body []byte

		if superseded_by_id != -1 {

			if superseding_body == nil {

				b, err := wof_reader.LoadBytes(ctx, superseded_r, superseded_by_id)

				if err != nil {
					return fmt.Errorf("Failed to load data for superseded by ID %d, %w", superseded_by_id, err)
				}

				err = cli_writer.SetOriginal(ctx, superseded_wr, b)

				if err != nil {
					return fmt.Errorf("Failed to prepare superseding writer for %s, %w", cb_uri, err)
				}

				superseding_body = b
			}

			supersedes := properties.Supersedes(superseding_body)

			if !slices.Contains(supersedes, id) {
				supersedes = append(supersedes, id)
			}

			updates := map[string]any{
				"properties.wof:supersedes": supersedes,
			}

			superseding_changes, superseding_new, err := export.AssignPropertiesIfChanged(ctx, superseding_body, updates)

			if err != nil {
				return fmt.Errorf("Failed to assign new properties to new record derived from %s, %w", cb_uri, err)
			}

			if superseding_changes {

				_, new_superseding_body, err = export.ExportEdited(ctx, ex, superseding_body, superseding_new)

				if err != nil {
					return fmt.Errorf("Failed to export superseding record for %s, %w", cb_uri, err)
				}
			}
		}

		if has_changes {

			var err error

			if target_wr != nil {
				_, err = wof_writer.WriteBytes(ctx, target_wr, new_body)
			} else {
				err = cli_writer.Write(ctx, cb_uri, new_body)
			}

			if err != nil {
				return fmt.Errorf("Failed to deprecate record derived from %s, %w", cb_uri, err)
			}
		}

		if new_superseding_body != nil {

			_, err := wof_writer.WriteBytes(ctx, superseded_wr, new_superseding_body)

			if err != nil {
				return fmt.Errorf("Failed to update superseding for %s, %w", cb_uri, err)
			}

			superseding_body = new_superseding_body
		}

		return nil
	}

	err = uris.ExpandRecordsWithCallback(ctx, target_r, cb, fs_uris...)

	if err != nil {
		return err
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}
