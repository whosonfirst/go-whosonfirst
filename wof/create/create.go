package create

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/paulmach/orb/encoding/wkb"
	"github.com/paulmach/orb/encoding/wkt"
	"github.com/paulmach/orb/geojson"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
	feature_create "github.com/whosonfirst/go-whosonfirst/v5/feature/create"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_id "github.com/whosonfirst/go-whosonfirst/v5/id"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	wof_reader "github.com/whosonfirst/go-whosonfirst/v5/reader"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	cli_reader "github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
	cli_writer "github.com/whosonfirst/go-whosonfirst/v5/wof/writer"
	wof_writer "github.com/whosonfirst/go-whosonfirst/v5/writer"
	go_writer "github.com/whosonfirst/go-writer/v3"
)

// Preliminary notes (subject to change) on supporting a future web-based
// creation flow similar to "wof edit":
//
//  1. Split input collection from record building: move geometry decoding
//     (geojson, wkb, wkt), hierarchy helpers (sortedHierarchyKeys,
//     parentFromHierarchy, addControlledProperty), and pure build/resolve
//     logic into feature/create so CLI and HTTP handlers share the same path:
//     collect inputs -> build & resolve -> export & validate -> write.
//  2. Return candidate hierarchies as structured data (ground-up with ID,
//     role, and optional resolved wof:name) rather than pre-formatted text so
//     the CLI can render nested text and a web UI can render form controls.
//  3. Share one pre-write export and validation path with
//     wof/edit/http/api/save.go so CLI and web enforce identical rules.
//  4. Reuse wof/edit's form, Leaflet/Geoman map, WASM validation, and save
//     API by handing it the generated stub instead of building a second UI.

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
	// Geometry is an optional local file path or "-" (STDIN) supplying an explicit geometry,
	// overriding Latitude and Longitude.
	Geometry string
	// GeometryFormat selects the decoder for Geometry: "geojson" (default), "wkb", or "wkt".
	GeometryFormat string
	// ExplicitGeometry records whether geometry was explicitly provided via -geometry, -latitude, or -longitude.
	ExplicitGeometry bool
	// SrcGeom is the src:geom property (defaults to "unknown").
	SrcGeom string
	// SrcGeomSet records whether -src-geom was explicitly passed on the command line.
	SrcGeomSet bool
	// Inception is the edtf:inception property (defaults to "" for unknown).
	Inception string
	// InceptionSet records whether -inception was explicitly passed on the command line.
	InceptionSet bool
	// Cessation is the edtf:cessation property (defaults to ".." for ongoing).
	Cessation string
	// CessationSet records whether -cessation was explicitly passed on the command line.
	CessationSet bool
	// IsCurrent is the mz:is_current property (defaults to 1 for current).
	IsCurrent int64
	// IsCurrentSet records whether -is-current was explicitly passed on the command line.
	IsCurrentSet bool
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
	inception_set := false
	cessation_set := false
	is_current_set := false
	src_geom_set := false
	geom_set := false
	lat_set := false
	lon_set := false

	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "parent-id":
			parent_id_set = true
		case "inception":
			inception_set = true
		case "cessation":
			cessation_set = true
		case "is-current":
			is_current_set = true
		case "src-geom":
			src_geom_set = true
		case "geometry":
			geom_set = true
		case "latitude":
			lat_set = true
		case "longitude":
			lon_set = true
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
		Geometry:         geometry_path,
		GeometryFormat:   geometry_format,
		ExplicitGeometry: geom_set || lat_set || lon_set,
		SrcGeom:          src_geom,
		SrcGeomSet:       src_geom_set,
		Inception:        inception,
		InceptionSet:     inception_set,
		Cessation:        cessation,
		CessationSet:     cessation_set,
		IsCurrent:        is_current,
		IsCurrentSet:     is_current_set,
		Exporter:         ex,
		Writer:           wr,
		Input:            os.Stdin,
		Output:           os.Stderr,
		NonInteractive:   non_interactive,
		StringProperties: str_properties,
		IntProperties:    int_properties,
		FloatProperties:  float_properties,
	}

	created_id, err := CreateWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	err = writers.Close(ctx)

	if err != nil {
		return err
	}

	rel_path, err := uri.Id2RelPath(created_id, uri.NewDefaultURIArgs())

	if err != nil {
		return fmt.Errorf("Failed to derive relative path for %d, %w", created_id, err)
	}

	// Write status to stderr so -writer-uri stdout:// stays valid GeoJSON.
	_, err = fmt.Fprintf(os.Stderr, "Created %d (%s)\n", created_id, rel_path)
	return err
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

	rec_inception := strings.TrimSpace(opts.Inception)

	if !opts.InceptionSet && !opts.NonInteractive {

		val, err := promptStringWithDefault(reader, output, "edtf:inception", rec_inception)

		if err != nil {
			return 0, err
		}

		rec_inception = val
	}

	rec_cessation := strings.TrimSpace(opts.Cessation)

	if !opts.CessationSet && rec_cessation == "" {
		rec_cessation = ".."
	}

	if !opts.CessationSet && !opts.NonInteractive {

		val, err := promptStringWithDefault(reader, output, "edtf:cessation", rec_cessation)

		if err != nil {
			return 0, err
		}

		rec_cessation = val
	}

	rec_is_current := opts.IsCurrent

	if !opts.IsCurrentSet && rec_is_current == 0 {
		rec_is_current = 1
	}

	if !opts.IsCurrentSet && !opts.NonInteractive {

		val, err := promptInt64WithDefault(reader, output, "mz:is_current", rec_is_current)

		if err != nil {
			return 0, err
		}

		rec_is_current = val
	}

	extra_props := make(map[string]any)
	extra_props["properties.edtf:inception"] = rec_inception
	extra_props["properties.edtf:cessation"] = rec_cessation
	extra_props["properties.mz:is_current"] = rec_is_current

	for _, p := range opts.StringProperties {
		extra_props[p.Key()] = p.Value()
	}

	for _, p := range opts.IntProperties {
		extra_props[p.Key()] = p.Value()
	}

	for _, p := range opts.FloatProperties {
		extra_props[p.Key()] = p.Value()
	}

	stub_id := opts.NewID
	resolve_spatial := opts.Resolver != nil && !opts.ParentIDSet && rec_parent_id <= 0

	if resolve_spatial && stub_id <= 0 {

		generated_id, id_err := wof_id.NewId(ctx)

		if id_err != nil {
			return 0, fmt.Errorf("Failed to generate wof:id for spatial resolution, %w", id_err)
		}

		stub_id = generated_id
	}

	rec_src_geom := strings.TrimSpace(opts.SrcGeom)

	if rec_src_geom == "" {
		rec_src_geom = "unknown"
	}

	explicit_geom := opts.ExplicitGeometry || opts.Geometry != ""

	if explicit_geom && !opts.SrcGeomSet && !opts.NonInteractive && opts.Geometry != "-" {

		val, err := promptStringWithDefault(reader, output, "src:geom", rec_src_geom)

		if err != nil {
			return 0, err
		}

		rec_src_geom = val
	}

	stub_opts := &feature_create.StubOptions{
		Name:         rec_name,
		Placetype:    rec_placetype,
		Repo:         rec_repo,
		Country:      opts.Country,
		ParentID:     rec_parent_id,
		ParentReader: opts.ParentReader,
		ID:           stub_id,
		Latitude:     opts.Latitude,
		Longitude:    opts.Longitude,
		SrcGeom:      rec_src_geom,
		Properties:   extra_props,
	}

	body, err := feature_create.CreateStub(ctx, stub_opts)

	if err != nil {
		return 0, fmt.Errorf("Failed to create stub record, %w", err)
	}

	if opts.Geometry != "" {

		geom_raw, read_err := readGeometryInput(opts.Geometry, input)

		if read_err != nil {
			return 0, read_err
		}

		geom_json, decode_err := decodeGeometryJSON(geom_raw, opts.GeometryFormat)

		if decode_err != nil {
			return 0, decode_err
		}

		updated_body, set_err := sjson.SetRawBytes(body, "geometry", geom_json)

		if set_err != nil {
			return 0, fmt.Errorf("Failed to assign geometry, %w", set_err)
		}

		body = updated_body
	}

	if resolve_spatial {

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

		res, pip_err := opts.Resolver.ResolveHierarchy(ctx, inputs, strat, body)

		if pip_err != nil {
			return 0, fmt.Errorf("Failed to resolve parent and hierarchy from spatial database, %w", pip_err)
		}

		if res != nil && len(res.Hierarchies) > 1 && !opts.NonInteractive {
			choice, choice_err := promptHierarchyChoice(ctx, reader, output, opts.Resolver, res.Hierarchies, rec_placetype, stub_id)

			if choice_err != nil {
				return 0, choice_err
			}

			if choice > 0 {
				selected := res.Hierarchies[choice-1]
				res.Hierarchies = []map[string]int64{selected}

				var fallback_parent int64

				if res.ParentId != nil {
					fallback_parent = *res.ParentId
				}

				derived_parent := parentFromHierarchy(opts.Resolver.PlacetypesDefinition, selected, rec_placetype, stub_id, fallback_parent)
				res.ParentId = &derived_parent

				mark_controlled, ctrl_err := promptBoolWithDefault(reader, output, "Add wof:hierarchy to wof:controlled?", false)

				if ctrl_err != nil {
					return 0, ctrl_err
				}

				if mark_controlled {
					body, err = addControlledProperty(ctx, body, "wof:hierarchy")

					if err != nil {
						return 0, fmt.Errorf("Failed to update wof:controlled, %w", err)
					}
				}
			}
		}

		if res != nil {
			to_assign := res.Assignments()

			if to_assign != nil {
				_, resolved_body, assign_err := export.AssignPropertiesIfChanged(ctx, body, to_assign)

				if assign_err != nil {
					return 0, fmt.Errorf("Failed to assign resolved hierarchy properties, %w", assign_err)
				}

				body = resolved_body
			}
		}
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

func promptStringWithDefault(r *bufio.Reader, w io.Writer, label string, fallback string) (string, error) {

	_, err := fmt.Fprintf(w, "%s [%s]: ", label, fallback)

	if err != nil {
		return "", err
	}

	line, read_err := r.ReadString('\n')

	if read_err != nil && read_err != io.EOF {
		return "", read_err
	}

	val := strings.TrimSpace(line)

	if val == "" {
		return fallback, nil
	}

	return val, nil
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

func sortedHierarchyKeys(def placetypes.Definition, h map[string]int64) []string {

	keys := make([]string, 0, len(h))

	for k := range h {
		keys = append(keys, k)
	}

	var spec *placetypes.WOFPlacetypeSpecification

	if def != nil {
		spec = def.Specification()
	}

	// Sort from the ground up (most specific placetype first).
	slices.SortFunc(keys, func(a, b string) int {
		if spec != nil {
			pa_name := strings.TrimSuffix(a, "_id")
			pb_name := strings.TrimSuffix(b, "_id")

			pa, a_err := spec.GetPlacetypeByName(pa_name)
			pb, b_err := spec.GetPlacetypeByName(pb_name)

			if a_err == nil && b_err == nil {
				if spec.IsAncestor(pa, pb) {
					return -1
				}

				if spec.IsAncestor(pb, pa) {
					return 1
				}
			}
		}

		return strings.Compare(a, b)
	})

	return keys
}

func formatHierarchy(ctx context.Context, resolver *hierarchy.PointInPolygonHierarchyResolver, h map[string]int64) string {

	var def placetypes.Definition

	if resolver != nil {
		def = resolver.PlacetypesDefinition
	}

	keys := sortedHierarchyKeys(def, h)
	lines := make([]string, 0, len(keys))

	for i, key := range keys {
		id := h[key]
		indent := strings.Repeat("  ", i+2)
		line := fmt.Sprintf("%s%s=%d", indent, key, id)

		if id > 0 && resolver != nil && resolver.Database != nil {
			rec_body, err := wof_reader.LoadBytes(ctx, resolver.Database, id)

			if err == nil {
				rec_name, name_err := properties.Name(rec_body)

				if name_err == nil && rec_name != "" {
					line = fmt.Sprintf("%s%s=%d (%s)", indent, key, id, rec_name)
				}
			}
		}

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func parentFromHierarchy(def placetypes.Definition, h map[string]int64, self_placetype string, self_id int64, fallback int64) int64 {

	if fallback > 0 {
		for _, id := range h {
			if id == fallback {
				return fallback
			}
		}
	}

	self_key := self_placetype + "_id"
	keys := sortedHierarchyKeys(def, h)

	for _, key := range keys {
		if key == self_key {
			continue
		}

		id := h[key]

		if id > 0 && id != self_id {
			return id
		}
	}

	return fallback
}

func promptHierarchyChoice(ctx context.Context, r *bufio.Reader, w io.Writer, resolver *hierarchy.PointInPolygonHierarchyResolver, hierarchies []map[string]int64, self_placetype string, self_id int64) (int, error) {

	_, err := fmt.Fprintln(w, "Multiple hierarchies found:")

	if err != nil {
		return 0, err
	}

	_, err = fmt.Fprintln(w, "  0: Keep all (default)")

	if err != nil {
		return 0, err
	}

	for idx, h := range hierarchies {
		label := formatHierarchy(ctx, resolver, h)
		_, err = fmt.Fprintf(w, "  %d:\n%s\n", idx+1, label)

		if err != nil {
			return 0, err
		}
	}

	max_choice := len(hierarchies)

	for {
		_, err = fmt.Fprint(w, "Select hierarchy [0]: ")

		if err != nil {
			return 0, err
		}

		line, read_err := r.ReadString('\n')

		if read_err != nil && read_err != io.EOF {
			return 0, read_err
		}

		val := strings.TrimSpace(line)

		if val == "" {
			return 0, nil
		}

		choice, parse_err := strconv.Atoi(val)

		if parse_err == nil && choice >= 0 && choice <= max_choice {
			return choice, nil
		}

		if read_err == io.EOF {
			return 0, fmt.Errorf("Invalid hierarchy selection '%s'", val)
		}

		fmt.Fprintf(w, "Selection must be between 0 and %d.\n", max_choice)
	}
}

func promptBoolWithDefault(r *bufio.Reader, w io.Writer, label string, fallback bool) (bool, error) {

	hint := "y/N"

	if fallback {
		hint = "Y/n"
	}

	for {
		_, err := fmt.Fprintf(w, "%s [%s]: ", label, hint)

		if err != nil {
			return false, err
		}

		line, read_err := r.ReadString('\n')

		if read_err != nil && read_err != io.EOF {
			return false, read_err
		}

		val := strings.ToLower(strings.TrimSpace(line))

		switch val {
		case "":
			return fallback, nil
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}

		if read_err == io.EOF {
			return false, fmt.Errorf("Invalid yes/no response '%s'", val)
		}

		fmt.Fprintln(w, "Please answer y or n.")
	}
}

func addControlledProperty(ctx context.Context, body []byte, prop string) ([]byte, error) {

	rsp := gjson.GetBytes(body, "properties.wof:controlled")
	items := rsp.Array()
	controlled := make([]string, 0, len(items)+1)

	for _, item := range items {
		val := item.String()

		if val != "" {
			controlled = append(controlled, val)
		}
	}

	if !slices.Contains(controlled, prop) {
		controlled = append(controlled, prop)
	}

	updates := map[string]any{
		"properties.wof:controlled": controlled,
	}

	_, updated, err := export.AssignPropertiesIfChanged(ctx, body, updates)
	return updated, err
}

func readGeometryInput(source string, stdin io.Reader) ([]byte, error) {

	if source == "-" {
		raw, err := io.ReadAll(stdin)

		if err != nil {
			return nil, fmt.Errorf("Failed to read geometry from STDIN, %w", err)
		}

		return raw, nil
	}

	raw, err := os.ReadFile(source)

	if err != nil {
		return nil, fmt.Errorf("Failed to read geometry file '%s', %w", source, err)
	}

	return raw, nil
}

func decodeGeometryJSON(raw []byte, format string) ([]byte, error) {

	norm_format := strings.ToLower(strings.TrimSpace(format))

	if norm_format == "" {
		norm_format = "geojson"
	}

	var geom *geojson.Geometry

	switch norm_format {
	case "geojson":
		decoded, err := geojson.UnmarshalGeometry(raw)

		if err != nil {
			return nil, fmt.Errorf("Failed to decode GeoJSON geometry, %w", err)
		}

		geom = decoded
	case "wkb":
		decoded, err := wkb.Unmarshal(raw)

		if err != nil {
			return nil, fmt.Errorf("Failed to decode WKB geometry, %w", err)
		}

		geom = geojson.NewGeometry(decoded)
	case "wkt":
		text := strings.TrimSpace(string(raw))
		decoded, err := wkt.Unmarshal(text)

		if err != nil {
			return nil, fmt.Errorf("Failed to decode WKT geometry, %w", err)
		}

		geom = geojson.NewGeometry(decoded)
	default:
		return nil, fmt.Errorf("Unsupported geometry format '%s' (valid values: geojson, wkb, wkt)", format)
	}

	encoded, err := geom.MarshalJSON()

	if err != nil {
		return nil, fmt.Errorf("Failed to encode geometry as GeoJSON, %w", err)
	}

	return encoded, nil
}
