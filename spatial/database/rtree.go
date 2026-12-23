package database

import (
	"context"
	"net/url"
	"strconv"
	"sync"
	"time"

	"github.com/dhconnelly/rtreego"
	gocache "github.com/patrickmn/go-cache"
	"github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

func init() {
	MustRegisterSpatialDatabase(context.Background(), "rtree", NewRTreeSpatialDatabase)
}

// RTreeCache is the cached representation of an indexed feature: its geometry and SPR.
type RTreeCache struct {
	// Geometry is the GeoJSON geometry of the feature.
	Geometry *geojson.Geometry `json:"geometry"`
	// SPR is the standard places result for the feature.
	SPR spr.StandardPlacesResult `json:"properties"`
}

// PLEASE DISCUSS WHY patrickm/go-cache AND NOT whosonfirst/go-cache HERE

// RTreeSpatialDatabase is an in-memory SpatialDatabase backed by an R-tree of bounding boxes and a cache of feature geometries and SPRs.
type RTreeSpatialDatabase struct {
	// SpatialDatabase is embedded to satisfy the interface; it is never set.
	SpatialDatabase
	// index_alt_files signals that alternate geometries should be indexed.
	index_alt_files bool
	// rtree is the R-tree of bounding boxes for indexed features.
	rtree *rtreego.Rtree
	// gocache caches RTreeCache items keyed by "{feature ID}:{alt label}".
	gocache *gocache.Cache
	// mu guards rtree and entries.
	mu *sync.RWMutex
	// strict signals that bounding box errors should be returned, rather than logged, when indexing.
	strict bool
	// entries lists the R-tree entries for each feature ID, for removal. Guarded by mu.
	entries map[string][]*RTreeSpatialIndex
}

// RTreeSpatialIndex is an entry in the R-tree: the bounding box of a single (part of a) feature geometry.
type RTreeSpatialIndex struct {
	// Rect is the bounding box of the entry.
	Rect *rtreego.Rect
	// Id is the spatial ID of the entry, in the form "{feature ID}#{alt label}:{offset}".
	Id string
	// FeatureId is the Who's On First ID of the feature.
	FeatureId string
	// IsAlt is true if the geometry is an alternate geometry.
	IsAlt bool
	// AltLabel is the alternate geometry label, if any.
	AltLabel string
}

// Bounds returns the bounding box of the index entry (implementing rtreego.Spatial).
func (i *RTreeSpatialIndex) Bounds() rtreego.Rect {
	return *i.Rect
}

// RTreeResults is a StandardPlacesResults backed by a slice of results.
type RTreeResults struct {
	// StandardPlacesResults is embedded to satisfy the interface; it is never set.
	spr.StandardPlacesResults `json:"-"`
	// Places is the list of results.
	Places []spr.StandardPlacesResult `json:"places"`
}

// Results returns the list of places.
func (r *RTreeResults) Results() []spr.StandardPlacesResult {
	return r.Places
}

// NewRTreeSpatialDatabase returns a new in-memory RTreeSpatialDatabase. The URI may contain the optional query parameters
// "strict" (default true; "false" logs rather than returns bounding box errors when indexing), "default_expiration" and
// "cleanup_interval" (integer seconds for the cache), and "index_alt_files" (boolean, default false). Invalid integer or
// boolean values return an error. Indexed features are cached without expiration, regardless of "default_expiration".
func NewRTreeSpatialDatabase(ctx context.Context, uri string) (SpatialDatabase, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	q := u.Query()

	strict := true

	if q.Get("strict") == "false" {
		strict = false
	}

	expires := 0 * time.Second
	cleanup := 0 * time.Second

	str_exp := q.Get("default_expiration")
	str_cleanup := q.Get("cleanup_interval")

	if str_exp != "" {

		int_expires, err := strconv.Atoi(str_exp)

		if err != nil {
			return nil, err
		}

		expires = time.Duration(int_expires) * time.Second
	}

	if str_cleanup != "" {

		int_cleanup, err := strconv.Atoi(str_cleanup)

		if err != nil {
			return nil, err
		}

		cleanup = time.Duration(int_cleanup) * time.Second
	}

	index_alt_files := false

	str_index_alt := q.Get("index_alt_files")

	if str_index_alt != "" {

		index_alt, err := strconv.ParseBool(str_index_alt)

		if err != nil {
			return nil, err
		}

		index_alt_files = index_alt
	}

	gc := gocache.New(expires, cleanup)

	rtree := rtreego.NewTree(2, 25, 50)

	mu := new(sync.RWMutex)

	db := &RTreeSpatialDatabase{
		rtree:           rtree,
		index_alt_files: index_alt_files,
		gocache:         gc,
		strict:          strict,
		mu:              mu,
		entries:         make(map[string][]*RTreeSpatialIndex),
	}

	return db, nil
}
