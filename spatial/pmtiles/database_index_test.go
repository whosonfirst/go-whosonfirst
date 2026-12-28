//go:build pmtiles

package pmtiles

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/encoding/mvt"
	"github.com/paulmach/orb/geojson"
	"github.com/paulmach/orb/maptile"
	"github.com/protomaps/go-pmtiles/pmtiles"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
)

// writeTestArchive writes a PMTiles archive containing a single tile with two features covering it.
func writeTestArchive(t *testing.T, path string, tile maptile.Tile) {

	t.Helper()

	fc := geojson.NewFeatureCollection()

	// Large IDs, as in real data
	for _, id := range []int{1108830809, 1108830810} {

		f := geojson.NewFeature(tile.Bound().ToPolygon())
		f.ID = float64(id)
		f.Properties = geojson.Properties{
			"wof:id":        id,
			"wof:name":      "test",
			"wof:placetype": "venue",
			"wof:parent_id": -1,
			"wof:repo":      "test",
			"wof:country":   "XY",
		}

		fc.Append(f)
	}

	layers := mvt.NewLayers(map[string]*geojson.FeatureCollection{"whosonfirst": fc})
	layers.ProjectToTile(tile)

	data, err := mvt.MarshalGzipped(layers)

	if err != nil {
		t.Fatalf("Failed to marshal tile, %v", err)
	}

	entries := []pmtiles.EntryV3{
		{TileID: pmtiles.ZxyToID(uint8(tile.Z), tile.X, tile.Y), Length: uint32(len(data)), RunLength: 1},
	}

	root := pmtiles.SerializeEntries(entries, pmtiles.Gzip)

	metadata, err := pmtiles.SerializeMetadata(map[string]interface{}{}, pmtiles.Gzip)

	if err != nil {
		t.Fatalf("Failed to serialize metadata, %v", err)
	}

	header := pmtiles.HeaderV3{
		RootOffset:          pmtiles.HeaderV3LenBytes,
		RootLength:          uint64(len(root)),
		MetadataOffset:      uint64(pmtiles.HeaderV3LenBytes + len(root)),
		MetadataLength:      uint64(len(metadata)),
		TileDataOffset:      uint64(pmtiles.HeaderV3LenBytes + len(root) + len(metadata)),
		TileDataLength:      uint64(len(data)),
		InternalCompression: pmtiles.Gzip,
		TileCompression:     pmtiles.Gzip,
		TileType:            pmtiles.Mvt,
		MinZoom:             uint8(tile.Z),
		MaxZoom:             uint8(tile.Z),
	}

	body := pmtiles.SerializeHeader(header)
	body = append(body, root...)
	body = append(body, metadata...)
	body = append(body, data...)

	err = os.WriteFile(path, body, 0644)

	if err != nil {
		t.Fatalf("Failed to write archive, %v", err)
	}
}

func TestPruneSpatialDatabasesInUse(t *testing.T) {

	ctx := context.Background()

	spatial_db, err := database.NewSpatialDatabase(ctx, "rtree://")

	if err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	db := &PMTilesSpatialDatabase{
		spatial_databases_counter:        NewCounter(),
		spatial_databases_releaser:       map[string]time.Time{"tile": time.Now().Add(-time.Minute)},
		spatial_databases_releaser_mutex: new(sync.RWMutex),
		spatial_databases_cache:          map[string]database.SpatialDatabase{"tile": spatial_db},
		spatial_databases_cache_mutex:    new(sync.RWMutex),
	}

	db.spatial_databases_counter.Increment("tile", 1)
	db.pruneSpatialDatabases(ctx)

	if _, ok := db.spatial_databases_cache["tile"]; !ok {
		t.Fatalf("Database was pruned while in use")
	}

	db.spatial_databases_counter.Increment("tile", -1)
	db.spatial_databases_releaser["tile"] = time.Now().Add(-time.Minute)
	db.pruneSpatialDatabases(ctx)

	if _, ok := db.spatial_databases_cache["tile"]; ok {
		t.Fatalf("Unused database was not pruned")
	}
}

func TestIteratorsBreak(t *testing.T) {

	ctx := context.Background()

	coord := orb.Point{-122.4, 37.7}
	tile := maptile.At(coord, 12)

	root := t.TempDir()
	writeTestArchive(t, filepath.Join(root, "test.pmtiles"), tile)

	db_uri := fmt.Sprintf("pmtiles://?tiles=file://%s&database=test&layer=whosonfirst&zoom=12", root)

	db, err := database.NewSpatialDatabase(ctx, db_uri)

	if err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	defer db.Disconnect(ctx)

	count := 0

	for _, err := range db.PointInPolygonWithIterator(ctx, &coord) {

		if err != nil {
			t.Fatalf("Point in polygon failed, %v", err)
		}

		count++
		break
	}

	pm_db := db.(*PMTilesSpatialDatabase)
	db_name := pm_db.spatialDatabaseNameFromCoord(ctx, &coord)

	if refs := pm_db.spatial_databases_counter.Count(db_name); refs != 0 {
		t.Fatalf("Expected the tile database to be released, %d references remain", refs)
	}

	bound := orb.Bound{Min: coord, Max: orb.Point{coord.X() + 0.001, coord.Y() + 0.001}}

	for _, err := range db.IntersectsWithIterator(ctx, bound.ToPolygon()) {

		if err != nil {
			t.Fatalf("Intersects failed, %v", err)
		}

		count++
		break
	}

	if count != 2 {
		t.Fatalf("Expected one result from each iterator, got %d in total", count)
	}
}
