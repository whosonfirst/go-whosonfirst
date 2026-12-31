package index

import (
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the "index" application: which tables to create and populate and how.
type RunOptions struct {
	// MaxProcesses is used to set GOMAXPROCS and as the number of indexer workers.
	MaxProcesses int
	// Verbose enables debug logging.
	Verbose bool
	// SpatialTables selects the tables needed for spatial queries.
	SpatialTables bool
	// SpelunkerTables selects the tables needed by the Spelunker.
	SpelunkerTables bool
	// GraphTables selects the experimental graph tables.
	GraphTables bool
	// AllTables selects all tables, except those that must be requested explicitly.
	AllTables bool
	// RTreeTable selects the rtree table.
	RTreeTable bool
	// GeoJSONTable selects the geojson table.
	GeoJSONTable bool
	// PropertiesTable selects the properties table.
	PropertiesTable bool
	// SPRTable selects the spr table.
	SPRTable bool
	// ConcordancesTable selects the concordances table.
	ConcordancesTable bool
	// AncestorsTable selects the ancestors table.
	AncestorsTable bool
	// SearchTable selects the search table.
	SearchTable bool
	// NamesTable selects the names table.
	NamesTable bool
	// SupersedesTable selects the supersedes table.
	SupersedesTable bool
	// GeometriesTable selects the geometries table.
	GeometriesTable bool
	// IndexAlt lists the tables in which alt geometry files are indexed.
	IndexAlt []string
	// StrictAltFiles enables strict handling of alt geometry files.
	StrictAltFiles bool
	// DatabaseURI is the URI of the database to index records in.
	DatabaseURI string
	// IteratorURI is the iterate.Iterator URI used to read records.
	IteratorURI string
	// IteratorSources are the sources passed to the iterator.
	IteratorSources []string
	// Optimize runs "PRAGMA optimize" on SQLite databases after indexing.
	Optimize bool
	// IndexRelations also indexes the records related to each indexed feature.
	IndexRelations bool
	// RelationsURI is the reader URI used to load related records when IndexRelations is true.
	RelationsURI string
}

// RunOptionsFromFlagSet parses fs and returns a RunOptions derived from its values,
// using the remaining arguments as iterator sources.
func RunOptionsFromFlagSet(fs *flag.FlagSet) (*RunOptions, error) {

	flagset.Parse(fs)
	args := fs.Args()

	return RunOptionsFromParsedFlags(args...)
}

// RunOptionsFromParsedFlags returns a RunOptions derived from the already-parsed package level flag values,
// using args as iterator sources.
func RunOptionsFromParsedFlags(args ...string) (*RunOptions, error) {

	opts := &RunOptions{
		Verbose:           verbose,
		MaxProcesses:      procs,
		SpatialTables:     spatial_tables,
		SpelunkerTables:   spelunker_tables,
		GraphTables:       graph_tables,
		AllTables:         all,
		RTreeTable:        rtree,
		GeoJSONTable:      geojson,
		PropertiesTable:   properties,
		SPRTable:          spr,
		ConcordancesTable: concordances,
		AncestorsTable:    ancestors,
		SearchTable:       search,
		NamesTable:        names,
		SupersedesTable:   supersedes,
		GeometriesTable:   geometries,
		IndexAlt:          index_alt,
		StrictAltFiles:    strict_alt_files,
		DatabaseURI:       db_uri,
		IteratorURI:       iterator_uri,
		IteratorSources:   args,
		Optimize:          optimize,
		IndexRelations:    index_relations,
		RelationsURI:      relations_uri,
	}

	return opts, nil
}
