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
	"github.com/whosonfirst/go-whosonfirst/v5/id"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	"github.com/whosonfirst/go-writer/v3"
)

// SupersedeCommand is the wof.Command that supersedes records, either with an existing record or with a clone created for the purpose.
type SupersedeCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by SupersedeCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "supersede", NewSupersedeCommand)
}

// NewSupersedeCommand returns a new SupersedeCommand; 'cmd' is ignored.
func NewSupersedeCommand(ctx context.Context, cmd string) (wof.Command, error) {

	c := &SupersedeCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and supersedes each record named by the remaining arguments. If the superseding ID
// is -1 a new record with a new ID is created from the old one; otherwise the existing superseding record is updated.
// The old record is marked as no longer current and given a cessation date and its wof:superseded_by value.
func (c *SupersedeCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()
	fs.Parse(args)

	fs_uris := fs.Args()

	var superseding_reader reader.Reader
	var parent_reader reader.Reader
	var target_reader reader.Reader
	var target_writer writer.Writer

	// Without somewhere to write the superseding record the old record would point to a record
	// which either doesn't exist or doesn't link back to it.

	wr_uri := cmp.Or(superseding_writer_uri, writer_uri)

	if wr_uri == "" {
		return fmt.Errorf("-superseding-writer-uri is required")
	}

	if reader_uri != "" && writer_uri == "" {
		return fmt.Errorf("-writer-uri is required if -reader-uri is not-empty")
	}

	// Writers are shared by URI so that "wof-pr://" opens one pull request containing every record
	writers := cli_writer.NewWriterSet(access_token_uri, pr_owner, gh_fork)

	superseding_writer, err := writers.Writer(ctx, wr_uri)

	if err != nil {
		return fmt.Errorf("Failed to create superseding writer, %w", err)
	}

	if writer_uri != "" {

		target_writer, err = writers.Writer(ctx, writer_uri)

		if err != nil {
			return fmt.Errorf("Failed to create writer, %w", err)
		}
	}

	if reader_uri != "" {

		target_reader, err = cli_reader.NewExpandedReader(ctx, reader_uri)

		if err != nil {
			return err
		}
	}

	if superseding_id != -1 {

		r_uri := cmp.Or(superseding_reader_uri, reader_uri)

		if r_uri == "" {
			return fmt.Errorf("-superseding-reader-uri is required if -superseding-id is not -1")
		}

		r, err := cli_reader.NewExpandedReader(ctx, r_uri)

		if err != nil {
			return fmt.Errorf("Failed to create superseding reader, %w", err)
		}

		superseding_reader = r
	}

	ex, err := export.NewExporter(ctx, "whosonfirst://")

	if err != nil {
		return fmt.Errorf("Failed to create exporter, %w", err)
	}

	if parent_id != -1 {

		r, err := cli_reader.NewExpandedReader(ctx, cmp.Or(parent_reader_uri, reader_uri, "null://"))

		if err != nil {
			return fmt.Errorf("Failed to create parent reader, %w", err)
		}

		parent_reader = r
	}

	// superseding_body is loaded once and then updated in memory. The reader may not see what is written, which would
	// otherwise lose the wof:supersedes values added for earlier records.
	var superseding_body []byte

	cb := func(ctx context.Context, cb_uri string, body []byte) error {

		if target_writer != nil {

			err := cli_writer.SetOriginal(ctx, target_writer, body)

			if err != nil {
				return fmt.Errorf("Failed to prepare writer for %s, %w", cb_uri, err)
			}
		}

		old_id, err := properties.Id(body)

		if err != nil {
			return fmt.Errorf("Failed to derive ID for %s, %w", cb_uri, err)
		}

		cb_superseding_id := superseding_id

		now := time.Now()

		// Both records are prepared before either is written, so that a record which fails to export
		// doesn't leave the pair half linked. superseding_update is nil if nothing needs to be written.

		var superseding_update []byte

		// If -1 then clone record and use the new ID as the superseding_id

		if cb_superseding_id == -1 {

			new_id, err := id.NewId(ctx)

			if err != nil {
				return fmt.Errorf("Failed to derive new ID, %w", err)
			}

			updates := map[string]any{
				"id":                           new_id,
				"properties.wof:id":            new_id,
				"properties.edtf:inception":    now.Format("2006-01-02"),
				"properties.edtf:cessation":    "..",
				"properties.mz:is_current":     1,
				"properties.wof:supersedes":    []int64{old_id},
				"properties.wof:superseded_by": []int64{},
			}

			// Read properties from parent?

			if parent_id != -1 {

				parent_body, err := wof_reader.LoadBytes(ctx, parent_reader, parent_id)

				if err != nil {
					return fmt.Errorf("Failed to load record for parent ID, %w", err)
				}

				parent_hierarchies := properties.Hierarchies(parent_body)
				parent_country := properties.Country(parent_body)

				updates["properties.wof:parent_id"] = parent_id
				updates["properties.wof:hierarchy"] = parent_hierarchies
				updates["properties.wof:country"] = parent_country
			}

			// Else, re-PIP?

			_, new_body, err := export.AssignPropertiesIfChanged(ctx, body, updates)

			if err != nil {
				return fmt.Errorf("Failed to assign new properties to new record derived from %s, %w", cb_uri, err)
			}

			_, new_body, err = export.ExportEdited(ctx, ex, body, new_body)

			if err != nil {
				return fmt.Errorf("Failed to export new record derived from %s, %w", cb_uri, err)
			}

			superseding_update = new_body
			cb_superseding_id = new_id

		} else {

			if superseding_body == nil {

				b, err := wof_reader.LoadBytes(ctx, superseding_reader, cb_superseding_id)

				if err != nil {
					return fmt.Errorf("Failed to load record for superseding ID, %w", err)
				}

				err = cli_writer.SetOriginal(ctx, superseding_writer, b)

				if err != nil {
					return fmt.Errorf("Failed to prepare superseding writer for %s, %w", cb_uri, err)
				}

				superseding_body = b
			}

			supersedes := properties.Supersedes(superseding_body)

			if !slices.Contains(supersedes, old_id) {
				supersedes = append(supersedes, old_id)
			}

			updates := map[string]any{
				"properties.wof:supersedes": supersedes,
			}

			has_changes, new_body, err := export.AssignPropertiesIfChanged(ctx, superseding_body, updates)

			if err != nil {
				return fmt.Errorf("Failed to assign new properties to superseding ID for %s, %w", cb_uri, err)
			}

			if has_changes {

				_, new_body, err = export.ExportEdited(ctx, ex, superseding_body, new_body)

				if err != nil {
					return fmt.Errorf("Failed to export superseding ID for %s, %w", cb_uri, err)
				}

				superseding_update = new_body
			}
		}

		superseded_by := properties.SupersededBy(body)

		if !slices.Contains(superseded_by, cb_superseding_id) {
			superseded_by = append(superseded_by, cb_superseding_id)
		}

		updates := map[string]any{
			"properties.mz:is_current":     0,
			"properties.edtf:cessation":    now.Format("2006-01-02"),
			"properties.wof:superseded_by": superseded_by,
		}

		if is_deprecated {
			updates["properties.edtf:deprecated"] = now.Format("2006-01-02")
		}

		has_changes, new_body, err := export.AssignPropertiesIfChanged(ctx, body, updates)

		if err != nil {
			return fmt.Errorf("Failed to assign new properties to %s, %w", cb_uri, err)
		}

		if has_changes {

			_, new_body, err = export.ExportEdited(ctx, ex, body, new_body)

			if err != nil {
				return fmt.Errorf("Failed to export %s, %w", cb_uri, err)
			}
		}

		if superseding_update != nil {

			_, err := wof_writer.WriteBytes(ctx, superseding_writer, superseding_update)

			if err != nil {
				return fmt.Errorf("Failed to write superseding record (%d) for %s, %w", cb_superseding_id, cb_uri, err)
			}

			if superseding_id != -1 {
				superseding_body = superseding_update
			}
		}

		if has_changes {

			var err error

			if target_writer != nil {
				_, err = wof_writer.WriteBytes(ctx, target_writer, new_body)
			} else {
				err = cli_writer.Write(ctx, cb_uri, new_body)
			}

			if err != nil {
				return fmt.Errorf("Failed to write new properties to %s (superseding record %d has been written, retry with -superseding-id %d), %w", cb_uri, cb_superseding_id, cb_superseding_id, err)
			}
		}

		return nil
	}

	err = uris.ExpandRecordsWithCallback(ctx, target_reader, cb, fs_uris...)

	if err != nil {
		return err
	}

	// Writers are only closed on success so that a failure does not open a partial pull request
	return writers.Close(ctx)
}
