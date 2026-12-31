package clone

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_reader "github.com/whosonfirst/go-reader/v2"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// CloneOptions configures CloneWithOptions.
type CloneOptions struct {
	// Reader loads the source record by ID.
	Reader go_reader.Reader
	// Writer receives the new record and (when Supersedes or Superseded is true) the updated source record.
	Writer go_writer.Writer
	// Exporter prepares the new and updated records before they are written.
	Exporter export.Exporter
	// SourceID is the Who's On First ID of the record to clone.
	SourceID int64
	// NewID, if > 0, assigns an explicit wof:id to the cloned record instead of requesting one during Export.
	NewID int64
	// Supersedes, if true, marks the new record as superseding SourceID and sets mz:is_current=0 on SourceID.
	Supersedes bool
	// Superseded, if true, marks the new record as superseded by SourceID and sets mz:is_current=0 on the clone.
	Superseded bool
	// StringProperties are string properties to assign to the cloned record.
	StringProperties multi.KeyValueString
	// IntProperties are int64 properties to assign to the cloned record.
	IntProperties multi.KeyValueInt64
	// FloatProperties are float64 properties to assign to the cloned record.
	FloatProperties multi.KeyValueFloat64
}

// CloneCommand is the wof.Command that clones a Who's On First record.
type CloneCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by CloneCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "clone", NewCloneCommand)
}

// NewCloneCommand returns a new CloneCommand; 'cmd' is ignored.
func NewCloneCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &CloneCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and runs CloneWithOptions.
func (c *CloneCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if src_id <= 0 {
		return fmt.Errorf("-id must be a positive integer")
	}

	if supersedes && superseded {
		return fmt.Errorf("New record cannot both supersede and be superseded by the source record")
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

	opts := &CloneOptions{
		Reader:           r,
		Writer:           wr,
		Exporter:         ex,
		SourceID:         src_id,
		Supersedes:       supersedes,
		Superseded:       superseded,
		StringProperties: str_properties,
		IntProperties:    int_properties,
		FloatProperties:  float_properties,
	}

	new_id, err := CloneWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	slog.Info("Created new record", "id", new_id, "source_id", src_id)
	return writers.Close(ctx)
}

// CloneWithOptions clones opts.SourceID into a new record, applies any configured properties and supersession links,
// writes the new record (and updated source record if changed), and returns the new record's ID.
func CloneWithOptions(ctx context.Context, opts *CloneOptions) (int64, error) {

	if opts.Supersedes && opts.Superseded {
		return 0, fmt.Errorf("New record cannot both supersede and be superseded by the source record")
	}

	src_body, err := wof_reader.LoadBytes(ctx, opts.Reader, opts.SourceID)

	if err != nil {
		return 0, fmt.Errorf("Failed to load record %d, %w", opts.SourceID, err)
	}

	new_body := slices.Clone(src_body)

	new_body, err = sjson.DeleteBytes(new_body, properties.PATH_WOF_ID)

	if err != nil {
		return 0, fmt.Errorf("Failed to remove wof:id from new record, %w", err)
	}

	new_updates := make(map[string]any)

	if opts.NewID > 0 {
		new_updates[properties.PATH_WOF_ID] = opts.NewID
	}

	for _, p := range opts.StringProperties {
		new_updates[p.Key()] = p.Value()
	}

	for _, p := range opts.IntProperties {
		new_updates[p.Key()] = p.Value()
	}

	for _, p := range opts.FloatProperties {
		new_updates[p.Key()] = p.Value()
	}

	if opts.Supersedes {
		new_updates[properties.PATH_WOF_SUPERSEDES] = []int64{opts.SourceID}
	}

	if opts.Superseded {
		new_updates[properties.PATH_WOF_SUPERSEDED_BY] = []int64{opts.SourceID}
		new_updates[properties.PATH_MZ_ISCURRENT] = 0
	}

	new_body, err = export.AssignProperties(ctx, new_body, new_updates)

	if err != nil {
		return 0, fmt.Errorf("Failed to assign properties to new record, %w", err)
	}

	_, new_body, err = opts.Exporter.Export(ctx, new_body)

	if err != nil {
		return 0, fmt.Errorf("Failed to export new record, %w", err)
	}

	id_rsp := gjson.GetBytes(new_body, properties.PATH_WOF_ID)

	if !id_rsp.Exists() {
		return 0, fmt.Errorf("Failed to derive new wof:id for record cloned from %d", opts.SourceID)
	}

	new_id := id_rsp.Int()

	_, err = wof_writer.WriteBytes(ctx, opts.Writer, new_body)

	if err != nil {
		return 0, fmt.Errorf("Failed to write new record, %w", err)
	}

	src_updates := make(map[string]any)

	if opts.Supersedes {
		src_updates[properties.PATH_WOF_SUPERSEDED_BY] = []int64{new_id}
		src_updates[properties.PATH_MZ_ISCURRENT] = 0
	}

	if opts.Superseded {
		src_updates[properties.PATH_WOF_SUPERSEDES] = []int64{new_id}
	}

	has_changed, updated_src, err := export.AssignPropertiesIfChanged(ctx, src_body, src_updates)

	if err != nil {
		return 0, fmt.Errorf("Failed to update source record properties, %w", err)
	}

	if has_changed {

		_, exported_src, err := export.ExportEdited(ctx, opts.Exporter, src_body, updated_src)

		if err != nil {
			return 0, fmt.Errorf("Failed to export updated source record, %w", err)
		}

		err = cli_writer.SetOriginal(ctx, opts.Writer, src_body)

		if err != nil {
			return 0, fmt.Errorf("Failed to prepare writer for source record, %w", err)
		}

		_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_src)

		if err != nil {
			return 0, fmt.Errorf("Failed to write updated source record, %w", err)
		}
	}

	return new_id, nil
}
