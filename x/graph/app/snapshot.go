package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph/memory"
)

// Record adds display metadata to one indexed document.
type Record struct {
	*graph.Record
	FilePath           string
	PreferredPlacetype string
}

type snapshot struct {
	db           graph.Database
	reader       graph.FeatureReader
	bodies       map[int64][]byte
	property     string
	stopAtParent func(*Record) bool
	index        *graph.Graph
	records      map[int64]*Record
	conflicts    map[int64]bool
}

func loadRecords(ctx context.Context, opts Options) (*snapshot, error) {

	data := &snapshot{records: make(map[int64]*Record), conflicts: make(map[int64]bool)}
	data.stopAtParent = opts.StopAtParent
	data.reader = opts.FeatureReader

	if opts.Database != nil {
		data.db = opts.Database
		data.property = opts.PlacetypeProperty

		if data.reader == nil {
			data.reader, _ = data.db.(graph.FeatureReader)
		}

		return data, nil
	}

	parsed_uri, err := url.Parse(opts.IteratorURI)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse iterator URI %q, %w", opts.IteratorURI, err)
	}

	is_repo := parsed_uri.Scheme == "repo"
	data.bodies = make(map[int64][]byte)

	index, err := graph.Load(ctx, opts.IteratorURI, opts.Sources, func(doc *graph.Record, body []byte) error {
		pt := ""
		if opts.PlacetypeProperty != "" {
			pt = gjson.GetBytes(body, "properties."+opts.PlacetypeProperty).String()
		}
		if data.conflicts[doc.ID] {
			return nil
		}
		first := data.records[doc.ID]
		if first != nil {
			if first.PreferredPlacetype != pt || !first.SameDeclarations(*doc) {
				data.conflicts[doc.ID] = true
				delete(data.records, doc.ID)
				delete(data.bodies, doc.ID)
			}
			return nil
		}
		rec := &Record{Record: doc, PreferredPlacetype: pt}
		if is_repo && filepath.IsLocal(doc.Path) {
			rec.FilePath = filepath.Join(doc.Source, "data", doc.Path)
		} else if data.reader == nil && opts.GeoJSONURI == "" {
			// Iterator paths may be synthetic or ephemeral. Retain the exact
			// principal document selected for this snapshot, not a second lookup.
			// Note: for large non-repo:// sources (e.g. Parquet) this keeps every
			// principal GeoJSON body in memory until the viewer closes.
			data.bodies[doc.ID] = body
		}
		data.records[doc.ID] = rec
		return nil
	})
	if err != nil {
		return nil, err
	}
	data.index = index
	data.db = memory.NewDatabaseWithConflicts(index, data.conflicts)
	return data, nil
}

// Database-backed requests keep a private neighborhood, never a shared cache.
func (data *snapshot) forRequest() *snapshot {

	if data.index != nil {
		return data
	}

	view := *data
	view.records = make(map[int64]*Record)
	view.conflicts = make(map[int64]bool)
	return &view
}

func (data *snapshot) readGeoJSON(ctx context.Context, id int64) ([]byte, error) {

	if data.conflicts[id] {
		return nil, graph.ErrConflict
	}
	if data.reader != nil {
		return data.reader.GetFeature(ctx, id)
	}
	rec := data.records[id]

	if rec != nil && rec.FilePath != "" {
		return os.ReadFile(rec.FilePath)
	}

	return data.bodies[id], nil
}

func (rec *Record) displayPlacetype() string {

	if rec.PreferredPlacetype != "" {
		return rec.PreferredPlacetype
	}
	return rec.Placetype
}

func (data *snapshot) lookup(ctx context.Context, id int64, doc *graph.Record) (*Record, error) {

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	if data.index != nil || data.records[id] != nil || data.conflicts[id] {
		return data.records[id], nil
	}

	if doc == nil {
		var err error
		doc, err = data.db.GetRecord(ctx, id)

		if errors.Is(err, graph.ErrNotFound) {
			return nil, nil
		}
		if errors.Is(err, graph.ErrConflict) {
			data.conflicts[id] = true
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("Failed to read graph record %d, %w", id, err)
		}
	}

	rec := &Record{Record: doc}

	if data.property != "" && data.reader != nil {
		body, err := data.reader.GetFeature(ctx, id)

		if err != nil {
			return nil, fmt.Errorf("Failed to read display property for %d, %w", id, err)
		}

		rec.PreferredPlacetype = gjson.GetBytes(body, "properties."+data.property).String()
	}

	data.records[id] = rec
	return rec, nil
}
