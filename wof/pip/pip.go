package pip

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"os"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/hierarchy/strategy"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
)

// Result is the JSON object emitted by the "pip" command.
type Result struct {
	// ParentId is the resolved wof:parent_id value (-1 if unknown).
	ParentId int64 `json:"wof:parent_id"`
	// Hierarchy is the resolved wof:hierarchy list.
	Hierarchy []map[string]int64 `json:"wof:hierarchy"`
	// Country is the resolved wof:country value.
	Country string `json:"wof:country"`
}

// RunOptions defines options for RunWithOptions.
type RunOptions struct {
	// Latitude is the latitude of the point to query.
	Latitude float64
	// Longitude is the longitude of the point to query.
	Longitude float64
	// Placetype is the wof:placetype assumed for the query point when resolving its hierarchy.
	Placetype string
	// Resolver is the `PointInPolygonHierarchyResolver` used to perform the point-in-polygon query.
	Resolver *hierarchy.PointInPolygonHierarchyResolver
	// Strategy chooses the parent and hierarchies for the point. If nil, the default ("whosonfirst://") strategy is used.
	Strategy strategy.Strategy
	// InputFilters are filters used to limit the point-in-polygon candidates to consider.
	InputFilters *filter.SPRInputs
}

// PointInPolygonCommand is the wof.Command that performs point-in-polygon queries for a coordinate.
type PointInPolygonCommand struct {
	// Command is the embedded interface; it is never assigned and Run is implemented by PointInPolygonCommand.
	wof.Command
}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "pip", NewPointInPolygonCommand)
}

// NewPointInPolygonCommand returns a new PointInPolygonCommand; 'cmd' is ignored.
func NewPointInPolygonCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &PointInPolygonCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet, creates a spatial database and hierarchy resolver from the flags,
// resolves the coordinate's parent/hierarchy/country, and writes the JSON result to STDOUT.
func (c *PointInPolygonCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose (debug) logging enabled")
	}

	slog.Debug("Run wof pip", "latitude", latitude, "longitude", longitude, "placetype", placetype, "strategy", strategy_uri)

	spatial_db, err := database.NewSpatialDatabase(ctx, spatial_database_uri)

	if err != nil {
		return fmt.Errorf("Failed to create new spatial database, %w", err)
	}

	defer spatial_db.Disconnect(ctx)

	resolver_opts := &hierarchy.PointInPolygonHierarchyResolverOptions{
		Database: spatial_db,
	}

	resolver, err := hierarchy.NewPointInPolygonHierarchyResolver(ctx, resolver_opts)

	if err != nil {
		return fmt.Errorf("Failed to create hierarchy resolver, %w", err)
	}

	strat, err := strategy.NewStrategy(ctx, strategy_uri)

	if err != nil {
		return fmt.Errorf("Failed to create strategy for '%s', %w", strategy_uri, err)
	}

	input_filters := &filter.SPRInputs{
		IsCurrent:     is_current,
		IsCeased:      is_ceased,
		IsDeprecated:  is_deprecated,
		IsSuperseded:  is_superseded,
		IsSuperseding: is_superseding,
	}

	opts := &RunOptions{
		Latitude:     latitude,
		Longitude:    longitude,
		Placetype:    placetype,
		Resolver:     resolver,
		Strategy:     strat,
		InputFilters: input_filters,
	}

	res, err := RunWithOptions(ctx, opts)

	if err != nil {
		return err
	}

	err = json.MarshalWrite(os.Stdout, res, jsontext.WithIndent("  "))

	if err != nil {
		return fmt.Errorf("Failed to encode result, %w", err)
	}

	return nil
}

// RunWithOptions performs a point-in-polygon query for (opts.Latitude, opts.Longitude) and returns
// the resolved wof:parent_id, wof:hierarchy, and wof:country.
func RunWithOptions(ctx context.Context, opts *RunOptions) (*Result, error) {

	strat := opts.Strategy

	if strat == nil {

		s, err := strategy.NewStrategy(ctx, strategy.DefaultStrategyURI)

		if err != nil {
			return nil, fmt.Errorf("Failed to create default strategy, %w", err)
		}

		strat = s
	}

	pt := opts.Placetype

	if pt == "" {
		pt = "venue"
	}

	feature := map[string]any{
		"type": "Feature",
		"geometry": map[string]any{
			"type":        "Point",
			"coordinates": []float64{opts.Longitude, opts.Latitude},
		},
		"id": int64(-1),
		"properties": map[string]any{
			"wof:id":        int64(-1),
			"wof:placetype": pt,
		},
	}

	body, err := json.Marshal(feature)

	if err != nil {
		return nil, fmt.Errorf("Failed to marshal query feature, %w", err)
	}

	resolution, err := opts.Resolver.ResolveHierarchy(ctx, opts.InputFilters, strat, body)

	if err != nil {
		return nil, fmt.Errorf("Failed to resolve hierarchy, %w", err)
	}

	out := &Result{
		ParentId:  -1,
		Hierarchy: make([]map[string]int64, 0),
		Country:   "",
	}

	if resolution != nil {

		if resolution.ParentId != nil {
			out.ParentId = *resolution.ParentId
		}

		if len(resolution.Hierarchies) > 0 {
			out.Hierarchy = resolution.Hierarchies
		}

		if resolution.Country != nil {
			out.Country = *resolution.Country
		}
	}

	return out, nil
}
