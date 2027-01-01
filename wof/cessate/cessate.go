package cessate

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/sfomuseum/go-edtf"
	"github.com/sfomuseum/go-edtf/parser"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// CessateOptions configures CessateWithOptions.
type CessateOptions struct {
	// Reader loads each target record by ID.
	Reader go_reader.Reader
	// Writer receives updated (and, when SupersedeWithCopy is true, copied) records.
	Writer go_writer.Writer
	// Exporter prepares modified and copied records before they are written.
	Exporter export.Exporter
	// IDs are the Who's On First IDs to cessate.
	IDs []int64
	// Date is the EDTF cessation date to assign.
	Date *edtf.EDTFDate
	// SupersededBy lists IDs to merge into properties.wof:superseded_by.
	SupersededBy []int64
	// SupersedeWithCopy, if true, creates a new copy of each record that supersedes the original.
	SupersedeWithCopy bool
}

// CessateCommand is the wof.Command that cessates one or more Who's On First records.
type CessateCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by CessateCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "cessate", NewCessateCommand)
}

// NewCessateCommand returns a new CessateCommand; 'cmd' is ignored.
func NewCessateCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &CessateCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and runs CessateWithOptions.
func (c *CessateCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	target_ids := make([]int64, 0, len(ids)+len(fs.Args()))
	target_ids = append(target_ids, ids...)

	for _, raw_id := range fs.Args() {

		parsed_id, parse_err := strconv.ParseInt(raw_id, 10, 64)

		if parse_err != nil {
			return fmt.Errorf("Failed to parse ID '%s', %w", raw_id, parse_err)
		}

		target_ids = append(target_ids, parsed_id)
	}

	if len(target_ids) == 0 {
		return fmt.Errorf("At least one -id or positional ID is required")
	}

	if supersede_with_copy && len(superseded_by) > 0 {
		return fmt.Errorf("Both -supersede-with-copy and -superseded-by have been set; only one is allowed")
	}

	if reader_uri == "" {

		cwd, cwd_err := os.Getwd()

		if cwd_err != nil {
			return fmt.Errorf("Failed to determine current working directory, %w", cwd_err)
		}

		reader_uri = fmt.Sprintf("fs://%s/data", cwd)
	}

	if writer_uri == "" {
		writer_uri = reader_uri
	}

	if date == "" {
		now := time.Now()
		date = now.Format("2006-01-02")
	}

	edtf_dt, err := parser.ParseString(date)

	if err != nil {
		return fmt.Errorf("Failed to parse EDTF date '%s', %w", date, err)
	}

	ex, err := export.NewExporter(ctx, exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", exporter_uri, err)
	}

	r, err := cli_reader.NewExpandedReader(ctx, reader_uri)

	if err != nil {
		return fmt.Errorf("Failed to create reader for '%s', %w", reader_uri, err)
	}

	writers := cli_writer.NewWriterSet(access_token_uri, pr_owner, gh_fork)
	wr, err := writers.Writer(ctx, writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", writer_uri, err)
	}

	opts := &CessateOptions{
		Reader:            r,
		Writer:            wr,
		Exporter:          ex,
		IDs:               target_ids,
		Date:              edtf_dt,
		SupersededBy:      superseded_by,
		SupersedeWithCopy: supersede_with_copy,
	}

	err = CessateWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	return writers.Close(ctx)
}

// CessateWithOptions sets edtf:cessation and mz:is_current=0 on each record in opts.IDs, optionally linking
// superseded-by IDs or creating a superseding copy of each record.
func CessateWithOptions(ctx context.Context, opts *CessateOptions) error {

	if opts.SupersedeWithCopy && len(opts.SupersededBy) > 0 {
		return fmt.Errorf("Both SupersedeWithCopy and SupersededBy are set; only one is allowed")
	}

	for _, id := range opts.IDs {

		err := cessateID(ctx, opts, id)

		if err != nil {
			return fmt.Errorf("Failed to cessate record %d, %w", id, err)
		}
	}

	return nil
}

func cessateID(ctx context.Context, opts *CessateOptions, id int64) error {

	body, err := wof_reader.LoadBytes(ctx, opts.Reader, id)

	if err != nil {
		return err
	}

	to_update := map[string]any{
		properties.PATH_EDTF_CESSATION: opts.Date.EDTF,
		properties.PATH_MZ_ISCURRENT:   0,
	}

	superseded_by_ids := opts.SupersededBy

	if opts.SupersedeWithCopy {

		copy_body := slices.Clone(body)

		copy_body, err = sjson.DeleteBytes(copy_body, properties.PATH_WOF_ID)

		if err != nil {
			return fmt.Errorf("Failed to delete wof:id from copy, %w", err)
		}

		copy_updates := map[string]any{
			properties.PATH_EDTF_INCEPTION: opts.Date.EDTF,
			properties.PATH_EDTF_CESSATION: "..",
			properties.PATH_MZ_ISCURRENT:   0,
			properties.PATH_WOF_SUPERSEDES: []int64{id},
		}

		copy_body, err = export.AssignProperties(ctx, copy_body, copy_updates)

		if err != nil {
			return fmt.Errorf("Failed to assign properties to copy, %w", err)
		}

		_, copy_body, err = opts.Exporter.Export(ctx, copy_body)

		if err != nil {
			return fmt.Errorf("Failed to export copy, %w", err)
		}

		new_id_rsp := gjson.GetBytes(copy_body, properties.PATH_WOF_ID)
		new_id := new_id_rsp.Int()

		if new_id == 0 {
			return fmt.Errorf("Failed to derive new ID from copy")
		}

		_, err = wof_writer.WriteBytes(ctx, opts.Writer, copy_body)

		if err != nil {
			return fmt.Errorf("Failed to write copy, %w", err)
		}

		superseded_by_ids = []int64{new_id}
	}

	if len(superseded_by_ids) > 0 {

		seen := make(map[int64]bool)

		for _, sid := range superseded_by_ids {
			seen[sid] = true
		}

		existing_rsp := gjson.GetBytes(body, properties.PATH_WOF_SUPERSEDED_BY)

		for _, r := range existing_rsp.Array() {
			seen[r.Int()] = true
		}

		merged := make([]int64, 0, len(seen))

		for sid := range seen {

			switch sid {
			case 0, -1:
				continue
			default:
				merged = append(merged, sid)
			}
		}

		slices.Sort(merged)
		to_update[properties.PATH_WOF_SUPERSEDED_BY] = merged
	}

	new_body, err := export.AssignProperties(ctx, body, to_update)

	if err != nil {
		return err
	}

	_, exported_body, err := export.ExportEdited(ctx, opts.Exporter, body, new_body)

	if err != nil {
		return fmt.Errorf("Failed to export cessated record, %w", err)
	}

	err = cli_writer.SetOriginal(ctx, opts.Writer, body)

	if err != nil {
		return fmt.Errorf("Failed to prepare writer, %w", err)
	}

	_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

	if err != nil {
		return fmt.Errorf("Failed to write cessated record, %w", err)
	}

	return nil
}
