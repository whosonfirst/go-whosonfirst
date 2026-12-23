package sqlite

// Implement the spatial/database.SpatialDatabase indexing and query methods.

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"iter"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
	database_sql "github.com/sfomuseum/go-database/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/database/sql/prune"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/sqlite/wkttoorb"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	sqlite_spr "github.com/whosonfirst/go-whosonfirst/v5/spr/sqlite"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// Disconnect will close the underlying database connection, first removing the database file if it is temporary.
func (r *SQLiteSpatialDatabase) Disconnect(ctx context.Context) error {

	if r.is_tmp {

		err := os.Remove(r.tmp_path)

		if err != nil {
			slog.Error("Failed to remove tmp db", "pth", r.tmp_path, "error", err)
		}
	}

	return r.db.Close()
}

// IndexFeature will index a Who's On First GeoJSON Feature record, defined in 'body', in the spatial database.
func (r *SQLiteSpatialDatabase) IndexFeature(ctx context.Context, body []byte) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	tables := []database_sql.Table{
		r.rtree_table,
		r.spr_table,
	}

	if r.geojson_table != nil {
		tables = append(tables, r.geojson_table)
	}

	id, err := properties.Id(body)
	if err != nil {
		return fmt.Errorf("Failed to derive feature ID, %w", err)
	}

	cache_key := strconv.FormatInt(id, 10)
	if alt.IsAlt(body) {
		alt_label, err := properties.AltLabel(body)
		if err != nil {
			return fmt.Errorf("Failed to derive alt label, %w", err)
		}
		if alt_label != "" {
			cache_key = fmt.Sprintf("%d-alt-%s", id, alt_label)
		}
	}

	err = database_sql.IndexRecord(ctx, r.db, body, tables...)

	if err != nil {
		return fmt.Errorf("Failed to index record, %w", err)
	}

	r.gocache.Delete(cache_key)
	return nil
}

// RemoveFeature will remove the database record with ID 'id' from the database.
func (r *SQLiteSpatialDatabase) RemoveFeature(ctx context.Context, str_id string) error {

	id, err := strconv.ParseInt(str_id, 10, 64)

	if err != nil {
		return fmt.Errorf("Failed to parse string ID '%s', %w", str_id, err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	tables := []database_sql.Table{
		r.rtree_table,
		r.spr_table,
	}

	if r.geojson_table != nil {
		tables = append(tables, r.geojson_table)
	}

	if err := prune.PruneTablesWithID(ctx, r.db, id, tables...); err != nil {
		return fmt.Errorf("Failed to remove feature %d, %w", id, err)
	}

	// Removal also deletes alternate variants whose labels are not known here.
	r.gocache.Flush()
	return nil
}

// PointInPolygon will perform a point in polygon query against the database for records that contain 'coord' and
// that are inclusive of any filters defined by 'filters'.
func (db *SQLiteSpatialDatabase) PointInPolygon(ctx context.Context, coord *orb.Point, filters ...spatial.Filter) (spr.StandardPlacesResults, error) {

	t1 := time.Now()

	defer func() {
		slog.Debug("Time to PIP", "time", time.Since(t1))
	}()

	results := make([]spr.StandardPlacesResult, 0)

	for r, err := range db.PointInPolygonWithIterator(ctx, coord, filters...) {

		if err != nil {
			return nil, err
		}

		results = append(results, r)
	}

	spr_results := &SQLiteResults{
		Places: results,
	}

	return spr_results, nil
}

// PointInPolygonWithIterator yields the records containing coord which pass all filters. Errors are yielded as the second value.
func (db *SQLiteSpatialDatabase) PointInPolygonWithIterator(ctx context.Context, coord *orb.Point, filters ...spatial.Filter) iter.Seq2[spr.StandardPlacesResult, error] {

	return func(yield func(spr.StandardPlacesResult, error) bool) {

		t1 := time.Now()

		defer func() {
			slog.Debug("Time to PIP", "time", time.Since(t1))
		}()

		rows, err := db.getIntersectsByCoord(ctx, coord, filters...)

		if err != nil {
			yield(nil, err)
			return
		}

		seen := new(sync.Map)
		wg := new(sync.WaitGroup)

		mu := new(sync.Mutex)

		working := new(atomic.Bool)
		working.Store(true)

		for _, sp := range rows {

			wg.Go(func() {

				if !working.Load() {
					return
				}

				// Rows are per-polygon so de-duplicate on the feature (and alt label)
				key := sp.FeatureId + ":" + sp.AltLabel

				_, exists := seen.Load(key)

				if exists {
					return
				}

				r, err := db.inflatePointInPolygonSpatialIndex(ctx, sp, coord, filters...)

				if err == nil && r == nil {
					return
				}

				mu.Lock()
				defer mu.Unlock()
				if !working.Load() {
					return
				}
				if err == nil {
					if _, loaded := seen.LoadOrStore(key, true); loaded {
						return
					}
				}
				if !yield(r, err) {
					working.Store(false)
				}
			})
		}

		wg.Wait()
	}
}

// Intersects returns the records intersecting geom which pass all filters. Any error yielded by IntersectsWithIterator is returned.
func (db *SQLiteSpatialDatabase) Intersects(ctx context.Context, geom orb.Geometry, filters ...spatial.Filter) (spr.StandardPlacesResults, error) {

	t1 := time.Now()

	defer func() {
		slog.Debug("Time to intersects", "time", time.Since(t1))
	}()

	results := make([]spr.StandardPlacesResult, 0)

	for r, err := range db.IntersectsWithIterator(ctx, geom, filters...) {

		if err != nil {
			return nil, err
		}

		results = append(results, r)
	}

	spr_results := &SQLiteResults{
		Places: results,
	}

	return spr_results, nil
}

// IntersectsWithIterator yields the records intersecting geom which pass all filters. Errors are yielded as the second value.
func (db *SQLiteSpatialDatabase) IntersectsWithIterator(ctx context.Context, geom orb.Geometry, filters ...spatial.Filter) iter.Seq2[spr.StandardPlacesResult, error] {

	return func(yield func(spr.StandardPlacesResult, error) bool) {

		bound := geom.Bound()

		rows, err := db.getIntersectsByRect(ctx, &bound, filters...)

		if err != nil {
			yield(nil, err)
			return
		}

		seen := new(sync.Map)
		wg := new(sync.WaitGroup)
		mu := new(sync.Mutex)

		working := new(atomic.Bool)
		working.Store(true)

		for _, sp := range rows {

			wg.Go(func() {

				if !working.Load() {
					return
				}

				key := sp.FeatureId + ":" + sp.AltLabel

				if _, exists := seen.Load(key); exists {
					return
				}

				r, err := db.inflateIntersectsSpatialIndex(ctx, sp, geom, filters...)

				if err != nil {
					mu.Lock()
					if working.Load() && !yield(nil, err) {
						working.Store(false)
					}
					mu.Unlock()
					return
				}

				if r == nil {
					return
				}

				if _, loaded := seen.LoadOrStore(key, true); loaded {
					return
				}

				mu.Lock()
				if working.Load() && !yield(r, nil) {
					working.Store(false)
				}
				mu.Unlock()
			})
		}

		wg.Wait()
	}
}

// getIntersectsByCoord will return the list of `RTreeSpatialIndex` instances whose bounding boxes are near 'coord'.
// This method derives a very small bounding box from 'coord' and then invokes the `getIntersectsByRect` method.
// 'filters' are not applied here.
func (db *SQLiteSpatialDatabase) getIntersectsByCoord(ctx context.Context, coord *orb.Point, filters ...spatial.Filter) ([]*RTreeSpatialIndex, error) {

	// how small can this be?

	padding := 0.00001

	b := coord.Bound()
	rect := b.Pad(padding)

	return db.getIntersectsByRect(ctx, &rect, filters...)
}

// getIntersectsByRect will return the list of `RTreeSpatialIndex` instances whose bounding boxes intersect 'rect'.
// 'filters' are not applied here.
func (db *SQLiteSpatialDatabase) getIntersectsByRect(ctx context.Context, rect *orb.Bound, filters ...spatial.Filter) ([]*RTreeSpatialIndex, error) {

	logger := slog.Default()
	logger = logger.With("query", "intersects by rect")
	logger = logger.With("center", rect.Center())

	q := fmt.Sprintf("SELECT id, wof_id, is_alt, alt_label, geometry, min_x, min_y, max_x, max_y FROM %s WHERE min_x <= ? AND max_x >= ? AND min_y <= ? AND max_y >= ?", db.rtree_table.Name())

	rows, err := db.db.QueryContext(ctx, q, rect.Right(), rect.Left(), rect.Top(), rect.Bottom())

	if err != nil {
		return nil, fmt.Errorf("SQL query failed, %w", err)
	}

	defer rows.Close()

	intersects := make([]*RTreeSpatialIndex, 0)

	for rows.Next() {

		var id string
		var feature_id string
		var is_alt int32
		var alt_label string
		var geometry string
		var minx float64
		var miny float64
		var maxx float64
		var maxy float64

		err := rows.Scan(&id, &feature_id, &is_alt, &alt_label, &geometry, &minx, &miny, &maxx, &maxy)

		if err != nil {
			return nil, err
		}

		min := orb.Point{minx, miny}
		max := orb.Point{maxx, maxy}

		rect := orb.Bound{
			Min: min,
			Max: max,
		}

		i := &RTreeSpatialIndex{
			Id:        fmt.Sprintf("%s#%s", feature_id, id),
			FeatureId: feature_id,
			bounds:    rect,
			geometry:  geometry,
		}

		if is_alt == 1 {
			i.IsAlt = true
			i.AltLabel = alt_label
		}

		intersects = append(intersects, i)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	logger.Debug("Intersects by rect candidates", "r", rect, "count", len(intersects))
	return intersects, nil
}

// retrieveSPR retrieves a `spr.StandardPlacesResult` instance from the local database cache identified by 'uri_str'.
func (r *SQLiteSpatialDatabase) retrieveSPR(ctx context.Context, uri_str string) (spr.StandardPlacesResult, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	c, ok := r.gocache.Get(uri_str)

	if ok {
		return c.(*sqlite_spr.SQLiteStandardPlacesResult), nil
	}

	id, uri_args, err := uri.ParseURI(uri_str)

	if err != nil {
		return nil, err
	}

	alt_label := ""

	if uri_args.IsAlternate {

		source, err := uri_args.AltGeom.String()

		if err != nil {
			return nil, err
		}

		alt_label = source
	}

	s, err := sqlite_spr.RetrieveSPR(ctx, r.db, r.spr_table, id, alt_label)

	if err != nil {
		return nil, err
	}

	r.gocache.Set(uri_str, s, -1)
	return s, nil
}

// inflateIntersectsSpatialIndex returns the SPR for sp if its polygon intersects geom and it passes all filters,
// otherwise nil. A failed intersection test is logged and also returns nil.
func (db *SQLiteSpatialDatabase) inflateIntersectsSpatialIndex(ctx context.Context, sp *RTreeSpatialIndex, geom orb.Geometry, filters ...spatial.Filter) (spr.StandardPlacesResult, error) {

	// sp_id := fmt.Sprintf("%s:%s", sp.Id, sp.AltLabel)
	feature_id := fmt.Sprintf("%s:%s", sp.FeatureId, sp.AltLabel)

	logger := slog.Default()
	logger = logger.With("feature id", feature_id)
	logger = logger.With("geometry", geom.GeoJSONType())

	logger.Debug("Inflate spatial index")

	// START OF maybe move all this code in to whosonfirst/go-whosonfirst-sqlite-features/tables/rtree.go

	var poly orb.Polygon
	var err error

	// This is to account for version of the whosonfirst/go-whosonfirst-sqlite-features
	// package < 0.10.0 that stored geometries as JSON-encoded strings. Subsequent versions
	// use WKT encoding.

	// This is the bottleneck. It appears to be this:
	// https://github.com/paulmach/orb/issues/132
	// maybe... https://github.com/Succo/wktToOrb/ ?

	if strings.HasPrefix(sp.geometry, "[[[") {
		// Investigate https://github.com/paulmach/orb/tree/master/geojson#performance
		err = json.Unmarshal([]byte(sp.geometry), &poly)
	} else {

		// poly, err = wkt.UnmarshalPolygon(sp.geometry)

		o, err := wkttoorb.Scan(sp.geometry)

		if err != nil {
			return nil, err
		}

		poly = o.(orb.Polygon)
	}

	if err != nil {
		logger.Error("Failed to derive polygon", "error", err)
		return nil, err
	}

	// END OF maybe move all this code in to whosonfirst/go-whosonfirst-sqlite-features/tables/rtree.go

	intersects := false

	ok, err := geo.Intersects(poly, geom)

	if err != nil {
		logger.Error("Failed to determine intersection", "error", err)
		return nil, nil
	}

	intersects = ok

	if !intersects {
		return nil, nil
	}

	s, err := db.retrieveSPR(ctx, sp.Path())

	if err != nil {
		logger.Error("Failed to retrieve feature cache", "key", sp.Path(), "error", err)
		return nil, err
	}

	matches := true

	for _, f := range filters {

		err = filter.FilterSPR(f, s)

		if err != nil {
			slog.Debug("Feature failed SPR filter", "feature_id", feature_id, "error", err)
			matches = false
			break
		}
	}

	if !matches {
		return nil, nil
	}

	logger.Debug("Return inflated SPR", "id", s.Id())
	return s, nil
}

// inflatePointInPolygonSpatialIndex returns the SPR for sp if its polygon contains c and it passes all filters,
// otherwise nil.
func (db *SQLiteSpatialDatabase) inflatePointInPolygonSpatialIndex(ctx context.Context, sp *RTreeSpatialIndex, c *orb.Point, filters ...spatial.Filter) (spr.StandardPlacesResult, error) {

	// sp_id := fmt.Sprintf("%s:%s", sp.Id, sp.AltLabel)
	feature_id := fmt.Sprintf("%s:%s", sp.FeatureId, sp.AltLabel)

	logger := slog.Default()
	logger = logger.With("feature id", feature_id)
	logger = logger.With("latitude", c.Y())
	logger = logger.With("longitude", c.X())

	logger.Debug("Inflate spatial index")

	// START OF maybe move all this code in to whosonfirst/go-whosonfirst-sqlite-features/tables/rtree.go

	var poly orb.Polygon
	var err error

	// This is to account for version of the whosonfirst/go-whosonfirst-sqlite-features
	// package < 0.10.0 that stored geometries as JSON-encoded strings. Subsequent versions
	// use WKT encoding.

	// This is the bottleneck. It appears to be this:
	// https://github.com/paulmach/orb/issues/132
	// maybe... https://github.com/Succo/wktToOrb/ ?

	if strings.HasPrefix(sp.geometry, "[[[") {
		// Investigate https://github.com/paulmach/orb/tree/master/geojson#performance
		err = json.Unmarshal([]byte(sp.geometry), &poly)
	} else {

		// poly, err = wkt.UnmarshalPolygon(sp.geometry)

		o, err := wkttoorb.Scan(sp.geometry)

		if err != nil {
			return nil, err
		}

		poly = o.(orb.Polygon)
	}

	if err != nil {
		logger.Error("Failed to derive polygon", "error", err)
		return nil, err
	}

	// END OF maybe move all this code in to whosonfirst/go-whosonfirst-sqlite-features/tables/rtree.go

	if !planar.PolygonContains(poly, *c) {
		logger.Debug("Coordinate not contained by feature polygon")
		return nil, nil
	}

	s, err := db.retrieveSPR(ctx, sp.Path())

	if err != nil {
		logger.Error("Failed to retrieve feature cache", "key", sp.Path(), "error", err)
		return nil, err
	}

	matches := true

	for _, f := range filters {

		err = filter.FilterSPR(f, s)

		if err != nil {
			slog.Debug("Feature failed SPR filter", "feature_id", feature_id, "error", err)
			matches = false
			break
		}
	}

	if !matches {
		return nil, nil
	}

	return s, nil
}
