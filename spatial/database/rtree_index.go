package database

// Implement the whosonfirst/go-whosonfirst/v5/spatial.SpatialIndex interface.

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/dhconnelly/rtreego"
	"github.com/paulmach/orb"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/geometry"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// Disconnect does nothing and returns nil.
func (r *RTreeSpatialDatabase) Disconnect(ctx context.Context) error {
	return nil
}

// IndexFeature caches the SPR and geometry of a Who's On First feature and adds the bounding box of each polygon ring
// (or of the geometry, for other types) to the R-tree. Alternate geometries are skipped, returning nil, unless
// "index_alt_files" is enabled, in which case an alt label is required. Bounding box errors are returned only in strict mode;
// otherwise they are logged, the remaining bounding boxes are skipped and nil is returned.
func (r *RTreeSpatialDatabase) IndexFeature(ctx context.Context, body []byte) error {

	is_alt := alt.IsAlt(body)
	alt_label, _ := properties.AltLabel(body)

	if is_alt && !r.index_alt_files {
		return nil
	}

	if is_alt && alt_label == "" {
		return fmt.Errorf("Invalid alt label")
	}

	// Held for the whole feature so that RemoveFeature never sees it partially indexed
	r.mu.Lock()
	defer r.mu.Unlock()

	err := r.setCache(ctx, body)

	if err != nil {
		return fmt.Errorf("Failed to cache feature, %w", err)
	}

	feature_id, err := properties.Id(body)

	if err != nil {
		return fmt.Errorf("Failed to derive ID, %w", err)
	}

	str_id := strconv.FormatInt(feature_id, 10)

	// START OF put me in go-whosonfirst-feature/geometry

	geojson_geom, err := geometry.Geometry(body)

	if err != nil {
		return fmt.Errorf("Failed to derive geometry, %w", err)
	}

	orb_geom := geojson_geom.Geometry()

	bounds := make([]orb.Bound, 0)

	switch orb_geom.GeoJSONType() {

	case "MultiPolygon":

		for _, poly := range orb_geom.(orb.MultiPolygon) {

			for _, ring := range poly {
				bounds = append(bounds, ring.Bound())
			}
		}

	case "Polygon":

		for _, ring := range orb_geom.(orb.Polygon) {
			bounds = append(bounds, ring.Bound())
		}
	default:
		bounds = append(bounds, orb_geom.Bound())
	}

	// END OF put me in go-whosonfirst-feature/geometry

	for i, bbox := range bounds {

		sp_id, err := spatial.SpatialIdWithFeature(body, i)

		if err != nil {
			return fmt.Errorf("Failed to derive spatial ID, %v", err)
		}

		min := bbox.Min
		max := bbox.Max

		min_x := min[0]
		min_y := min[1]

		max_x := max[0]
		max_y := max[1]

		llat := max_y - min_y
		llon := max_x - min_x

		pt := rtreego.Point{min_x, min_y}
		rect, err := rtreego.NewRect(pt, []float64{llon, llat})

		if err != nil {

			if r.strict {
				return fmt.Errorf("Failed to derive rtree bounds, %w", err)
			}

			slog.Error("Failed to index feature", "id", sp_id, "error", err)
			return nil
		}

		sp := &RTreeSpatialIndex{
			Rect:      &rect,
			Id:        sp_id,
			FeatureId: str_id,
			IsAlt:     is_alt,
			AltLabel:  alt_label,
		}

		r.rtree.Insert(sp)
		r.entries[str_id] = append(r.entries[str_id], sp)
	}

	return nil
}

// RemoveFeature removes R-tree entries, and their cached data, for id. A feature ID ("101") removes every entry for that
// feature, including alternate geometries; a spatial ID ("101#alt-label" or "101#alt-label:0") removes only the matching
// entries. It returns an error if none were removed.
func (r *RTreeSpatialDatabase) RemoveFeature(ctx context.Context, id string) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	feature_id, _, _ := strings.Cut(id, "#")

	keep := make([]*RTreeSpatialIndex, 0)
	removed := make([]*RTreeSpatialIndex, 0)

	for _, sp := range r.entries[feature_id] {

		if id != feature_id && sp.Id != id && !strings.HasPrefix(sp.Id, id+":") {
			keep = append(keep, sp)
			continue
		}

		// Delete needs the original entry: it uses its bounds to find the leaf
		if !r.rtree.Delete(sp) {
			return fmt.Errorf("Failed to remove %s from rtree", sp.Id)
		}

		removed = append(removed, sp)
	}

	if len(removed) == 0 {
		return fmt.Errorf("Failed to remove %s from rtree", id)
	}

	// Cache items are shared by all the entries with the same alt label
	for _, sp := range removed {

		in_use := slices.ContainsFunc(keep, func(k *RTreeSpatialIndex) bool {
			return k.AltLabel == sp.AltLabel
		})

		if !in_use {
			r.gocache.Delete(fmt.Sprintf("%s:%s", sp.FeatureId, sp.AltLabel))
		}
	}

	if len(keep) == 0 {
		delete(r.entries, feature_id)
	} else {
		r.entries[feature_id] = keep
	}

	return nil
}

// setCache derives the SPR and geometry of the feature in body and caches them, without expiration.
func (r *RTreeSpatialDatabase) setCache(ctx context.Context, body []byte) error {

	var err error
	var s spr.StandardPlacesResult

	if alt.IsAlt(body) {
		s, err = spr.WhosOnFirstAltSPR(body)
	} else {
		s, err = spr.WhosOnFirstSPR(body)
	}

	if err != nil {
		return err
	}

	geom, err := geometry.Geometry(body)

	if err != nil {
		return fmt.Errorf("Failed to derive geometry for feature, %w", err)
	}

	alt_label, err := properties.AltLabel(body)

	if err != nil {
		return fmt.Errorf("Failed to derive alt label, %w", err)
	}

	feature_id, err := properties.Id(body)

	if err != nil {
		return fmt.Errorf("Failed to derive feature ID, %w", err)
	}

	cache_key := fmt.Sprintf("%d:%s", feature_id, alt_label)

	cache_item := &RTreeCache{
		Geometry: geom,
		SPR:      s,
	}

	r.gocache.Set(cache_key, cache_item, -1)
	return nil
}

// retrieveCache returns the cache item for the feature ID and alt label of sp, or an error if there is none.
func (r *RTreeSpatialDatabase) retrieveCache(ctx context.Context, sp *RTreeSpatialIndex) (*RTreeCache, error) {

	cache_key := fmt.Sprintf("%s:%s", sp.FeatureId, sp.AltLabel)

	cache_item, ok := r.gocache.Get(cache_key)

	if !ok {
		return nil, fmt.Errorf("Invalid cache ID '%s'", cache_key)
	}

	return cache_item.(*RTreeCache), nil
}
