package index

import (
	"flag"

	"github.com/sfomuseum/go-flags/flagset"
)

// RunOptions defines options for the "index" application: which tables to create and populate and how.
type RunOptions struct {
	MaxProcesses      int
	Verbose           bool
	SpatialTables     bool
	SpelunkerTables   bool
	AllTables         bool
	RTreeTable        bool
	GeoJSONTable      bool
	PropertiesTable   bool
	SPRTable          bool
	SpelunkerTable    bool
	ConcordancesTable bool
	AncestorsTable    bool
	SearchTable       bool
	NamesTable        bool
	SupersedesTable   bool
	GeometriesTable   bool
	IndexAlt          []string
	StrictAltFiles    bool
	DatabaseURI       string
	IteratorURI       string
	IteratorSources   []string
	Optimize          bool
	IndexRelations    bool
	RelationsURI      string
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
		AllTables:         all,
		RTreeTable:        rtree,
		GeoJSONTable:      geojson,
		PropertiesTable:   properties,
		SPRTable:          spr,
		SpelunkerTable:    spelunker,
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
