package create

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/sfomuseum/go-flags/multi"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	feature_create "github.com/whosonfirst/go-whosonfirst/v5/feature/create"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_reader "github.com/whosonfirst/go-reader/v2"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// CreateOptions configures CreateWithOptions.
type CreateOptions struct {
	// Name is the wof:name property for the new record.
	Name string
	// Placetype is the wof:placetype property for the new record.
	Placetype string
	// Repo is the wof:repo property for the new record.
	Repo string
	// Country is an optional wof:country code for the new record.
	Country string
	// ParentID is the wof:parent_id property for the new record (defaults to -1 when 0).
	ParentID int64
	// ParentIDSet records whether -parent-id was explicitly passed on the command line.
	ParentIDSet bool
	// ParentReader, if non-nil and ParentID > 0, loads the parent record to inherit wof:hierarchy and wof:country.
	ParentReader go_reader.Reader
	// Resolver, if non-nil and ParentID is not explicitly set (<= 0), resolves wof:parent_id, wof:hierarchy and
	// wof:country from the stub record's geometry via point-in-polygon queries.
	Resolver *hierarchy.PointInPolygonHierarchyResolver
	// Strategy chooses the parent and hierarchies when Resolver is used. Defaults to strategy.DefaultStrategyURI.
	Strategy strategy.Strategy
	// InputFilters limits the point-in-polygon candidates when Resolver is used.
	InputFilters *filter.SPRInputs
	// NewID, if > 0, assigns an explicit wof:id instead of generating one during Export.
	NewID int64
	// Latitude is the latitude of the stub Point geometry.
	Latitude float64
	// Longitude is the longitude of the stub Point geometry.
	Longitude float64
	// SrcGeom is the src:geom property (defaults to "unknown").
	SrcGeom string
	// Exporter prepares the new record before writing.
	Exporter export.Exporter
	// Writer receives the new record. The caller is responsible for closing it.
	Writer go_writer.Writer
	// Input supplies interactive prompt responses (defaults to os.Stdin).
	Input io.Reader
	// Output receives interactive prompt text (defaults to os.Stderr).
	Output io.Writer
	// NonInteractive, if true, returns an error instead of prompting for missing required fields.
	NonInteractive bool
	// StringProperties are additional string properties to assign.
	StringProperties multi.KeyValueString
	// IntProperties are additional int64 properties to assign.
	IntProperties multi.KeyValueInt64
	// FloatProperties are additional float64 properties to assign.
	FloatProperties multi.KeyValueFloat64
}

// CreateCommand is the wof.Command that creates a new stub Who's On First record.
type CreateCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by CreateCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "create", NewCreateCommand)
}

// NewCreateCommand returns a new CreateCommand; 'cmd' is ignored.
func NewCreateCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &CreateCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and runs CreateWithOptions.
func (c *CreateCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	parent_id_set := false

	fs.Visit(func(f *flag.Flag) {
		if f.Name == "parent-id" {
			parent_id_set = true
		}
	})

	resolved_repo := repo

	if resolved_repo == "" && strings.HasPrefix(writer_uri, "repo://") {
		repo_path := strings.TrimPrefix(writer_uri, "repo://")
		resolved_repo = filepath.Base(repo_path)
	}

	ex, err := export.NewExporter(ctx, exporter_uri)

	if err != nil {
		return fmt.Errorf("Failed to create exporter for '%s', %w", exporter_uri, err)
	}

	var parent_r go_reader.Reader

	if parent_reader_uri != "" {

		r, r_err := cli_reader.NewExpandedReader(ctx, parent_reader_uri)

		if r_err != nil {
			return fmt.Errorf("Failed to create parent reader for '%s', %w", parent_reader_uri, r_err)
		}

		parent_r = r
	}

	var resolver *hierarchy.PointInPolygonHierarchyResolver
	var strat strategy.Strategy

	if spatial_database_uri != "" {

		spatial_db, db_err := database.NewSpatialDatabase(ctx, spatial_database_uri)

		if db_err != nil {
			return fmt.Errorf("Failed to create spatial database for '%s', %w", spatial_database_uri, db_err)
		}

		defer spatial_db.Disconnect(ctx)

		resolver_opts := &hierarchy.PointInPolygonHierarchyResolverOptions{
			Database: spatial_db,
		}

		r_inst, res_err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, resolver_opts)

		if res_err != nil {
			return fmt.Errorf("Failed to create hierarchy resolver, %w", res_err)
		}

		s_inst, strat_err := strategy.NewStrategy(ctx, strategy_uri)

		if strat_err != nil {
			return fmt.Errorf("Failed to create strategy for '%s', %w", strategy_uri, strat_err)
		}

		resolver = r_inst
		strat = s_inst
	}

	writers := cli_writer.NewWriterSet(access_token_uri, pr_owner, gh_fork)
	wr, err := writers.Writer(ctx, writer_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for '%s', %w", writer_uri, err)
	}

	opts := &CreateOptions{
		Name:             name,
		Placetype:        placetype,
		Repo:             resolved_repo,
		Country:          country,
		ParentID:         parent_id,
		ParentIDSet:      parent_id_set,
		ParentReader:     parent_r,
		Resolver:         resolver,
		Strategy:         strat,
		InputFilters:     &filter.SPRInputs{},
		NewID:            new_id,
		Latitude:         latitude,
		Longitude:        longitude,
		SrcGeom:          src_geom,
		Exporter:         ex,
		Writer:           wr,
		Input:            os.Stdin,
		Output:           os.Stderr,
		NonInteractive:   non_interactive,
		StringProperties: str_properties,
		IntProperties:    int_properties,
		FloatProperties:  float_properties,
	}

	_, err = CreateWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	return writers.Close(ctx)
}

// CreateWithOptions prompts for any missing required fields (unless opts.NonInteractive is true), builds a stub
// GeoJSON Feature, exports it with opts.Exporter, writes it to opts.Writer, and returns the resulting wof:id.
func CreateWithOptions(ctx context.Context, opts *CreateOptions) (int64, error) {

	if opts.Exporter == nil {
		return 0, fmt.Errorf("Exporter is required")
	}

	if opts.Writer == nil {
		return 0, fmt.Errorf("Writer is required")
	}

	input := opts.Input

	if input == nil {
		input = os.Stdin
	}

	output := opts.Output

	if output == nil {
		output = os.Stderr
	}

	reader := bufio.NewReader(input)

	rec_name := strings.TrimSpace(opts.Name)

	if rec_name == "" {

		if opts.NonInteractive {
			return 0, fmt.Errorf("Missing required -name property")
		}

		val, err := promptRequiredString(reader, output, "wof:name")

		if err != nil {
			return 0, err
		}

		rec_name = val
	}

	rec_placetype := strings.TrimSpace(opts.Placetype)

	if rec_placetype == "" {

		if opts.NonInteractive {
			return 0, fmt.Errorf("Missing required -placetype property")
		}

		val, err := promptRequiredString(reader, output, "wof:placetype")

		if err != nil {
			return 0, err
		}

		rec_placetype = val
	}

	rec_repo := strings.TrimSpace(opts.Repo)

	if rec_repo == "" {

		if opts.NonInteractive {
			return 0, fmt.Errorf("Missing required -repo property")
		}

		val, err := promptRequiredString(reader, output, "wof:repo")

		if err != nil {
			return 0, err
		}

		rec_repo = val
	}

	rec_parent_id := opts.ParentID

	if rec_parent_id == 0 {
		rec_parent_id = -1
	}

	if !opts.ParentIDSet && !opts.NonInteractive && opts.Resolver == nil {

		val, err := promptInt64WithDefault(reader, output, "wof:parent_id", rec_parent_id)

		if err != nil {
			return 0, err
		}

		rec_parent_id = val
	}

	extra_props := make(map[string]any)

	for _, p := range opts.StringProperties {
		extra_props[p.Key()] = p.Value()
	}

	for _, p := range opts.IntProperties {
		extra_props[p.Key()] = p.Value()
	}

	for _, p := range opts.FloatProperties {
		extra_props[p.Key()] = p.Value()
	}

	stub_opts := &feature_create.StubOptions{
		Name:         rec_name,
		Placetype:    rec_placetype,
		Repo:         rec_repo,
		Country:      opts.Country,
		ParentID:     rec_parent_id,
		ParentReader: opts.ParentReader,
		ID:           opts.NewID,
		Latitude:     opts.Latitude,
		Longitude:    opts.Longitude,
		SrcGeom:      opts.SrcGeom,
		Properties:   extra_props,
	}

	body, err := feature_create.CreateStub(ctx, stub_opts)

	if err != nil {
		return 0, fmt.Errorf("Failed to create stub record, %w", err)
	}

	if opts.Resolver != nil && !opts.ParentIDSet && rec_parent_id <= 0 {

		strat := opts.Strategy

		if strat == nil {

			default_strat, strat_err := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

			if strat_err != nil {
				return 0, fmt.Errorf("Failed to create default strategy, %w", strat_err)
			}

			strat = default_strat
		}

		inputs := opts.InputFilters

		if inputs == nil {
			inputs = &filter.SPRInputs{}
		}

		_, resolved_body, pip_err := opts.Resolver.ResolveAndUpdate(ctx, inputs, strat, body)

		if pip_err != nil {
			return 0, fmt.Errorf("Failed to resolve parent and hierarchy from spatial database, %w", pip_err)
		}

		body = resolved_body
	}

	_, exported_body, err := opts.Exporter.Export(ctx, body)

	if err != nil {
		return 0, fmt.Errorf("Failed to export new record, %w", err)
	}

	id_rsp := gjson.GetBytes(exported_body, properties.PATH_WOF_ID)

	if !id_rsp.Exists() {
		return 0, fmt.Errorf("Failed to derive wof:id for new record")
	}

	created_id := id_rsp.Int()

	_, err = wof_writer.WriteBytes(ctx, opts.Writer, exported_body)

	if err != nil {
		return 0, fmt.Errorf("Failed to write new record %d, %w", created_id, err)
	}

	return created_id, nil
}

func promptRequiredString(r *bufio.Reader, w io.Writer, label string) (string, error) {

	for {

		_, err := fmt.Fprintf(w, "%s: ", label)

		if err != nil {
			return "", err
		}

		line, read_err := r.ReadString('\n')

		if read_err != nil && read_err != io.EOF {
			return "", read_err
		}

		val := strings.TrimSpace(line)

		if val != "" {
			return val, nil
		}

		if read_err == io.EOF {
			return "", fmt.Errorf("Missing required %s value", label)
		}

		fmt.Fprintf(w, "%s is required.\n", label)
	}
}

func promptInt64WithDefault(r *bufio.Reader, w io.Writer, label string, fallback int64) (int64, error) {

	for {

		_, err := fmt.Fprintf(w, "%s [%d]: ", label, fallback)

		if err != nil {
			return 0, err
		}

		line, read_err := r.ReadString('\n')

		if read_err != nil && read_err != io.EOF {
			return 0, read_err
		}

		val := strings.TrimSpace(line)

		if val == "" {
			return fallback, nil
		}

		parsed, parse_err := strconv.ParseInt(val, 10, 64)

		if parse_err == nil {
			return parsed, nil
		}

		if read_err == io.EOF {
			return 0, fmt.Errorf("Invalid %s value '%s'", label, val)
		}

		fmt.Fprintf(w, "%s must be an integer.\n", label)
	}
}
