package prune

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	_ "github.com/whosonfirst/go-whosonfirst/v5/database/sql"

	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/prune"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/tables"
)

// Run deletes all the records from the selected database tables using the default flag set, parsed from the command line.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// To do: Add RunWithOptions...

// RunWithFlagSet parses fs, opens the database identified by its database-uri flag and deletes all the records
// from the requested tables.
// It returns an error if the database can't be opened or pruning fails.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	flagset.Parse(fs)

	if verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	db, err := database_sql.OpenWithURI(ctx, database_uri)

	if err != nil {
		return fmt.Errorf("Failed to initialize database, %w", err)
	}

	defer func() {

		err := db.Close()

		if err != nil {
			slog.Error("Failed to close database connection", "error", err)
		}
	}()

	init_opts := &tables.InitTablesOptions{
		RTree:           rtree,
		GeoJSON:         geojson,
		Properties:      properties,
		SPR:             spr,
		Concordances:    concordances,
		Ancestors:       ancestors,
		Search:          search,
		Names:           names,
		Supersedes:      supersedes,
		Geometries:      geometries,
		SpatialTables:   spatial_tables,
		SpelunkerTables: spelunker_tables,
		GraphTables:     graph_tables,
		All:             all,
	}

	to_prune, err := tables.InitTables(ctx, db, init_opts)

	if err != nil {
		return fmt.Errorf("Failed to initialize database tables, %w", err)
	}

	err = prune.PruneTables(ctx, db, to_prune...)

	if err != nil {
		return fmt.Errorf("Failed to prune tables, %w", err)
	}

	return nil
}
