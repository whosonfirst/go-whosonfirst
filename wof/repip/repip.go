package repip

import (
	"context"
	"fmt"
	"io"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/uris"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	whosonfirst_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// URIs is a list of URIs to perform point-in-polygon operations on.
	URIs []string
	// Stdout writes output to STDOUT rather than back to each URI.
	Stdout bool
	// Export indicates that updated records should be passed through Exporter before being written.
	Export bool
	// Exporter is used to export updated records. It is only used if Export is true.
	Exporter export.Exporter
	// Placetype, if not empty, is assigned to the wof:placetype property of each record before point-in-polygon operations.
	Placetype string
	// Resolver is a `PointInPolygonHierarchyResolver` instance which manages point-in-polygon operations and hierarchy decisions.
	Resolver *hierarchy.PointInPolygonHierarchyResolver
	// Strategy chooses the parent and hierarchies for each record. If nil, the default ("whosonfirst://") strategy is used.
	Strategy strategy.Strategy
	// InputFilters are filters used to limit the point-in-polygon candidates to consider.
	InputFilters *filter.SPRInputs
	// Reader, if not nil, is used to read records, in which case URIs are Who's On First IDs or URIs.
	Reader go_reader.Reader
	// Writer, if not nil, receives updated records, which are always exported, instead of Stdout or the URI. The
	// caller is responsible for closing it.
	Writer go_writer.Writer
}

// readRecord returns the content of the record 'uri', read with 'r' if it is not nil and otherwise from STDIN or a local file.
func readRecord(ctx context.Context, r go_reader.Reader, uri string) ([]byte, error) {

	if r == nil {

		body, err := reader.BytesFromURI(ctx, uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to read '%s', %w", uri, err)
		}

		return body, nil
	}

	rel_path, err := uris.RelPath(uri)

	if err != nil {
		return nil, err
	}

	fh, err := r.Read(ctx, rel_path)

	if err != nil {
		return nil, fmt.Errorf("Failed to open '%s' for reading, %w", rel_path, err)
	}

	defer fh.Close()

	body, err := io.ReadAll(fh)

	if err != nil {
		return nil, fmt.Errorf("Failed to read '%s', %w", rel_path, err)
	}

	return body, nil
}

// RePointInPolygonCommand is the wof.Command that performs point-in-polygon and wof:hierarchy updates on records.
type RePointInPolygonCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by RePointInPolygonCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "repip", NewRePointInPolygonCommand)
}

// NewRePointInPolygonCommand returns a new RePointInPolygonCommand; 'cmd' is ignored.
func NewRePointInPolygonCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &RePointInPolygonCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet, creates a spatial database and hierarchy resolver from the flags and calls
// RunWithOptions with the remaining arguments as URIs.
func (c *RePointInPolygonCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	uris := fs.Args()

	spatial_db, err := database.NewSpatialDatabase(ctx, spatial_database_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new spatial database, %w", err)
	}

	resolver_opts := &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: spatial_db,
	}

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, resolver_opts)

	if err != nil {
		return fmt.Errorf("Failed to create hierarchy resolver, %w", err)
	}

	// To do: update this from CLI flags

	input_filters := &filter.SPRInputs{}

	strat, err := strategy.NewStrategy(ctx, strategy_uri)

	if err != nil {
		return fmt.Errorf("Failed to create strategy for '%s', %w", strategy_uri, err)
	}

	opts := &RunOptions{
		URIs:         uris,
		Stdout:       stdout,
		Placetype:    placetype,
		Resolver:     resolver,
		Strategy:     strat,
		InputFilters: input_filters,
	}

	if exportify || writer_uri != "" {

		ex, err := export.NewExporter(ctx, "whosonfirst://")

		if err != nil {
			return fmt.Errorf("Failed to create new exporter, %w", err)
		}

		opts.Export = true
		opts.Exporter = ex
	}

	if reader_uri != "" {

		if writer_uri == "" {
			return fmt.Errorf("-writer-uri is required if -reader-uri is not-empty")
		}

		r, err := reader.NewExpandedReader(ctx, reader_uri)

		if err != nil {
			return err
		}

		opts.Reader = r
	}

	writers := writer.NewWriterSet(access_token_uri, pr_owner, gh_fork)

	if writer_uri != "" {

		wr, err := writers.Writer(ctx, writer_uri)

		if err != nil {
			return err
		}

		opts.Writer = wr
	}

	err = RunWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	return writers.Close(ctx)
}

// RunWithOptions performs point-in-polygon operations on each record in 'opts.URIs' and, if the record changed,
// writes it (optionally exported) back to its URI or to STDOUT if 'opts.Stdout' is true.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	strat := opts.Strategy

	if strat == nil {

		s, err := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

		if err != nil {
			return fmt.Errorf("Failed to create default strategy, %w", err)
		}

		strat = s
	}

	for _, uri := range opts.URIs {

		body, err := readRecord(ctx, opts.Reader, uri)

		if err != nil {
			return err
		}

		original_body := body
		placetype_changed := opts.Placetype != "" && gjson.GetBytes(body, "properties.wof:placetype").String() != opts.Placetype

		if opts.Placetype != "" {

			body, err = sjson.SetBytes(body, "properties.wof:placetype", opts.Placetype)

			if err != nil {
				return fmt.Errorf("Failed to assign wof:placetype property for '%s', %w", uri, err)
			}
		}

		has_changed, new_body, err := opts.Resolver.ResolveAndUpdate(ctx, opts.InputFilters, strat, body)

		if err != nil {
			return fmt.Errorf("Failed to perform point in polygon operation, %w", err)
		}

		// The resolver compares against the overridden body so it doesn't see the placetype change
		if !has_changed && placetype_changed {
			has_changed = true
			new_body = body
		}

		if has_changed {

			wr_uri := uri

			if opts.Stdout {
				wr_uri = writer.STDOUT
			}

			if opts.Export && opts.Exporter != nil {

				_, new_body, err = export.ExportEdited(ctx, opts.Exporter, original_body, new_body)

				if err != nil {
					return fmt.Errorf("Failed to export new record for '%s' ('%s'), %w", wr_uri, uri, err)
				}
			}

			if opts.Writer != nil {

				err = writer.SetOriginal(ctx, opts.Writer, original_body)

				if err != nil {
					return fmt.Errorf("Failed to prepare writer for '%s', %w", uri, err)
				}

				_, err = whosonfirst_writer.WriteBytes(ctx, opts.Writer, new_body)

			} else {
				err = writer.Write(ctx, wr_uri, new_body)
			}

			if err != nil {
				return fmt.Errorf("Failed to write body for '%s' ('%s'), %w", wr_uri, uri, err)
			}
		}
	}

	return nil
}
