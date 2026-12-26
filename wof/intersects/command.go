package intersects

import (
	"context"
	"encoding/json/v2"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/paulmach/orb/encoding/wkt"
	"github.com/paulmach/orb/geojson"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-reader/v2"
	iter_flags "github.com/whosonfirst/go-whosonfirst/v5/iterate/flags"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	app "github.com/whosonfirst/go-whosonfirst/v5/spatial/application"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// options are the values of the "wof intersects" command-line flags.
type options struct {
	spatial_database_uri     string
	properties_reader_uri    string
	enable_custom_placetypes bool
	custom_placetypes        string
	geom_source              string
	geom_type                string
	geom_value               string
	geometries               string
	inception                string
	cessation                string
	props                    multi.MultiString
	placetypes               multi.MultiString
	alt_geoms                multi.MultiString
	is_current               multi.MultiInt64
	is_ceased                multi.MultiInt64
	is_deprecated            multi.MultiInt64
	is_superseded            multi.MultiInt64
	is_superseding           multi.MultiInt64
	sort_uris                multi.MultiString
	iterator_uris            iter_flags.MultiIteratorURIFlag
	mode                     string
	verbose                  bool
}

// IntersectsCommand is the wof.Command that performs spatial intersects queries.
type IntersectsCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "intersects", NewIntersectsCommand)
}

// NewIntersectsCommand returns a new IntersectsCommand; 'cmd' is ignored.
func NewIntersectsCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &IntersectsCommand{}
	return c, nil
}

// newFlagSet returns the flag set for the command, which assigns its values to 'opts'.
func newFlagSet(opts *options) *flag.FlagSet {

	fs := flagset.NewFlagSet("intersects")

	desc_databases := fmt.Sprintf("A valid whosonfirst/go-whosonfirst/v5/spatial/data.SpatialDatabase URI. options are: %s", database.Schemes())
	fs.StringVar(&opts.spatial_database_uri, "spatial-database-uri", "rtree://", desc_databases)

	desc_readers := fmt.Sprintf("A valid whosonfirst/go-reader.Reader URI. Available options are: %s", reader.ReaderSchemes())
	fs.StringVar(&opts.properties_reader_uri, "properties-reader-uri", "", fmt.Sprintf("%s. If the value is {spatial-database-uri} then the value of the '-spatial-database-uri' implements the reader.Reader interface and will be used.", desc_readers))

	fs.BoolVar(&opts.enable_custom_placetypes, "enable-custom-placetypes", false, "Enable wof:placetype values that are not explicitly defined in the whosonfirst/go-whosonfirst/v5/placetypes repository.")
	fs.StringVar(&opts.custom_placetypes, "custom-placetypes", "", "A JSON-encoded string containing custom placetypes defined using the syntax described in the whosonfirst/go-whosonfirst/v5/placetypes repository.")
	fs.BoolVar(&opts.verbose, "verbose", false, "Enable verbose (debug) logging.")

	// query flags

	fs.StringVar(&opts.geom_source, "geometry-source", "flag", "Where to 'read' a geometry (to intersect) from. Valid options are: file, flag, stdin")
	fs.StringVar(&opts.geom_type, "geometry-type", "", "The type of encoding used to perform an intersects operation. Valid options are: geojson, wkt, bbox")
	fs.StringVar(&opts.geom_value, "geometry-value", "", "The value of geometry used to perform an intersects operation. This will vary depending on the value of the -geometry-source flag. For example if -geometry-source=flag then -geometry-value= will be that geometry passed as a string. If -geometry-source=file then -geometry-value= will be the path to a file on disk. If -geometry-source=stdin then -geometry-value will be left empty.")

	fs.StringVar(&opts.geometries, "geometries", "all", "Valid options are: all, alt, default.")

	fs.StringVar(&opts.inception, "inception", "", "A valid EDTF date string.")
	fs.StringVar(&opts.cessation, "cessation", "", "A valid EDTF date string.")

	fs.Var(&opts.props, "property", "One or more Who's On First properties to append to each result.")
	fs.Var(&opts.placetypes, "placetype", "One or more place types to filter results by.")
	fs.Var(&opts.alt_geoms, "alternate-geometry", "One or more alternate geometry labels (wof:alt_label) values to filter results by.")

	fs.Var(&opts.is_current, "is-current", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&opts.is_ceased, "is-ceased", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&opts.is_deprecated, "is-deprecated", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&opts.is_superseded, "is-superseded", "One or more existential flags (-1, 0, 1) to filter results by.")
	fs.Var(&opts.is_superseding, "is-superseding", "One or more existential flags (-1, 0, 1) to filter results by.")

	fs.Var(&opts.sort_uris, "sort-uri", "Zero or more whosonfirst/go-whosonfirst-spr/sort URIs.")

	// Indexing flags

	desc_iter := fmt.Sprintf("Zero or more URIs denoting data sources to use for indexing the spatial database at startup. %s", iter_flags.IteratorURIFlagDescription())
	fs.Var(&opts.iterator_uris, "iterator-uri", desc_iter)

	// Runtime flags

	fs.StringVar(&opts.mode, "mode", "cli", "Valid options are: cli, lambda.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Perform an intersects operation (as in intersecting geometries) for an input geometry and on a set of Who's on First records stored in a spatial database.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s intersects [options]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Valid options are:\n\n")
		fs.PrintDefaults()
	}

	return fs
}

// Run indexes a spatial database from the -iterator-uri sources and, in "cli" mode, performs an intersects query
// for a GeoJSON Feature, WKT or (for any other geometry type) bounding box geometry read from a flag, STDIN or file and
// prints the JSON-encoded results. In "lambda" mode it starts an AWS Lambda handler instead. Flags may also be set
// with WHOSONFIRST-prefixed environment variables, which take precedence.
func (c *IntersectsCommand) Run(ctx context.Context, args []string) error {

	opts := &options{}
	fs := newFlagSet(opts)

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	err = flagset.SetFlagsFromEnvVars(fs, "WHOSONFIRST")

	if err != nil {
		return fmt.Errorf("Failed to set flags from environment variables, %w", err)
	}

	if opts.verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	if opts.mode != "cli" && opts.mode != "lambda" {
		return fmt.Errorf("Invalid or unsupported mode '%s'", opts.mode)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	spatial_opts := &app.SpatialApplicationOptions{
		SpatialDatabaseURI:     opts.spatial_database_uri,
		PropertiesReaderURI:    opts.properties_reader_uri,
		EnableCustomPlacetypes: opts.enable_custom_placetypes,
		CustomPlacetypes:       opts.custom_placetypes,
	}

	spatial_app, err := app.NewSpatialApplication(ctx, spatial_opts)

	if err != nil {
		return fmt.Errorf("Failed to create new spatial application, %w", err)
	}

	var sources map[string][]string

	if len(opts.iterator_uris) > 0 {
		sources = opts.iterator_uris.AsMap()
	}

	err = spatial_app.IndexDatabaseWithIterators(ctx, sources)

	if err != nil {
		slog.Error("Failed to index database", "error", err)
	}

	intersects_fn, err := query.NewSpatialFunction(ctx, "intersects://")

	if err != nil {
		return fmt.Errorf("Failed to create intersects function, %w", err)
	}

	if opts.mode == "lambda" {

		handler := func(ctx context.Context, intersects_q *query.SpatialQuery) (any, error) {
			return query.ExecuteQuery(ctx, spatial_app.SpatialDatabase, intersects_fn, intersects_q)
		}

		lambda.Start(handler)
		return nil
	}

	geom, err := readGeometry(opts)

	if err != nil {
		return err
	}

	intersects_q := &query.SpatialQuery{
		Geometry:            geom,
		Placetypes:          opts.placetypes,
		Geometries:          opts.geometries,
		AlternateGeometries: opts.alt_geoms,
		IsCurrent:           opts.is_current,
		IsCeased:            opts.is_ceased,
		IsDeprecated:        opts.is_deprecated,
		IsSuperseded:        opts.is_superseded,
		IsSuperseding:       opts.is_superseding,
		InceptionDate:       opts.inception,
		CessationDate:       opts.cessation,
		Properties:          opts.props,
		Sort:                opts.sort_uris,
	}

	intersects_rsp, err := query.ExecuteQuery(ctx, spatial_app.SpatialDatabase, intersects_fn, intersects_q)

	if err != nil {
		return fmt.Errorf("Failed to perform intersects query, %w", err)
	}

	var rsp any = intersects_rsp

	if len(opts.props) > 0 {

		props_opts := &spatial.PropertiesResponseOptions{
			Reader:       spatial_app.PropertiesReader,
			Keys:         opts.props,
			SourcePrefix: "properties",
		}

		props_rsp, err := spatial.PropertiesResponseResultsWithStandardPlacesResults(ctx, props_opts, intersects_rsp)

		if err != nil {
			return fmt.Errorf("Failed to generate properties response, %w", err)
		}

		rsp = props_rsp
	}

	enc, err := json.Marshal(rsp)

	if err != nil {
		return fmt.Errorf("Failed to marshal results, %w", err)
	}

	fmt.Println(string(enc))
	return nil
}

// readGeometry reads and decodes the query geometry described by the -geometry-* flags.
func readGeometry(opts *options) (*geojson.Geometry, error) {

	var raw []byte

	switch opts.geom_source {
	case "file":

		body, err := os.ReadFile(opts.geom_value)

		if err != nil {
			return nil, fmt.Errorf("Failed to read data from %s, %w", opts.geom_value, err)
		}

		raw = body

	case "stdin":

		body, err := io.ReadAll(os.Stdin)

		if err != nil {
			return nil, fmt.Errorf("Failed to read from STDIN, %w", err)
		}

		raw = body

	default:
		raw = []byte(opts.geom_value)
	}

	switch opts.geom_type {
	case "geojson":

		f, err := geojson.UnmarshalFeature(raw)

		if err != nil {
			return nil, fmt.Errorf("Failed to unmarshal GeoJSON, %w", err)
		}

		return geojson.NewGeometry(f.Geometry), nil

	case "wkt":

		orb_geom, err := wkt.Unmarshal(string(raw))

		if err != nil {
			return nil, fmt.Errorf("Failed to unmarshal WKT, %w", err)
		}

		return geojson.NewGeometry(orb_geom), nil

	default:

		is_latlon := false

		f, err := geo.BoundingBoxToFeature(string(raw), is_latlon)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse bounding box, %w", err)
		}

		return geojson.NewGeometry(f.Geometry), nil
	}
}
