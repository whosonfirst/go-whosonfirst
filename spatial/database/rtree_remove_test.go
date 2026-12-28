package database

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/paulmach/orb"
)

// squareFeature returns a feature whose MultiPolygon geometry is "parts" copies of a square centered on 0,0.
func squareFeature(id int, parts int) []byte {

	poly := `[[[-1,-1],[1,-1],[1,1],[-1,1],[-1,-1]]]`
	coords := poly

	for i := 1; i < parts; i++ {
		coords += "," + poly
	}

	return fmt.Appendf(nil, `{"type":"Feature","properties":{"wof:id":%d,"wof:name":"test","wof:placetype":"venue","wof:parent_id":-1,"wof:repo":"test","wof:country":"XY"},"geometry":{"type":"MultiPolygon","coordinates":[%s]}}`, id, coords)
}

func newSquareDatabase(t *testing.T, uri string, features ...[]byte) SpatialDatabase {

	t.Helper()
	ctx := context.Background()

	db, err := NewSpatialDatabase(ctx, uri)

	if err != nil {
		t.Fatalf("Failed to create database, %v", err)
	}

	for _, body := range features {

		err := db.IndexFeature(ctx, body)

		if err != nil {
			t.Fatalf("Failed to index feature, %v", err)
		}
	}

	return db
}

func matchingIds(t *testing.T, db SpatialDatabase) []string {

	t.Helper()

	rsp, err := db.PointInPolygon(context.Background(), &orb.Point{0, 0})

	if err != nil {
		t.Fatalf("Failed to perform point in polygon query, %v", err)
	}

	ids := make([]string, 0)

	for _, r := range rsp.Results() {
		ids = append(ids, r.Id())
	}

	slices.Sort(ids)
	return ids
}

func TestRTreeIteratorsBreak(t *testing.T) {

	ctx := context.Background()

	db := newSquareDatabase(t, "rtree://", squareFeature(1, 1), squareFeature(2, 1), squareFeature(3, 1))
	before := runtime.NumGoroutine()

	count := 0

	for range db.PointInPolygonWithIterator(ctx, &orb.Point{0, 0}) {
		count++
		break
	}

	for range db.IntersectsWithIterator(ctx, orb.Bound{Min: orb.Point{-0.5, -0.5}, Max: orb.Point{0.5, 0.5}}.ToPolygon()) {
		count++
		break
	}

	if count != 2 {
		t.Fatalf("Expected one result from each iterator, got %d in total", count)
	}

	for i := 0; runtime.NumGoroutine() > before; i++ {

		if i > 100 {
			t.Fatalf("Leaked %d goroutines", runtime.NumGoroutine()-before)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

func TestRTreeRemoveFeatureByID(t *testing.T) {

	ctx := context.Background()

	db := newSquareDatabase(t, "rtree://", squareFeature(101, 3), squareFeature(1017, 1))

	err := db.RemoveFeature(ctx, "101")

	if err != nil {
		t.Fatalf("Failed to remove feature, %v", err)
	}

	ids := matchingIds(t, db)

	if !slices.Equal(ids, []string{"1017"}) {
		t.Fatalf("Unexpected results after removal, %v", ids)
	}

	rtree_db := db.(*RTreeSpatialDatabase)

	if size := rtree_db.rtree.Size(); size != 1 {
		t.Fatalf("Expected 1 R-tree entry, got %d", size)
	}

	if count := rtree_db.gocache.ItemCount(); count != 1 {
		t.Fatalf("Expected 1 cache item, got %d", count)
	}

	if db.RemoveFeature(ctx, "101") == nil {
		t.Fatalf("Expected an error removing a feature twice")
	}
}

func TestRTreeRemoveFeatureBySpatialID(t *testing.T) {

	ctx := context.Background()

	db := newSquareDatabase(t, "rtree://", squareFeature(101, 2))
	rtree_db := db.(*RTreeSpatialDatabase)

	// Removing one ring must keep the cache item used by the other
	err := db.RemoveFeature(ctx, "101#:0")

	if err != nil {
		t.Fatalf("Failed to remove ring, %v", err)
	}

	if ids := matchingIds(t, db); rtree_db.rtree.Size() != 1 || !slices.Equal(ids, []string{"101"}) {
		t.Fatalf("Unexpected results, %v", ids)
	}

	err = db.RemoveFeature(ctx, "101#")

	if err != nil {
		t.Fatalf("Failed to remove default geometry, %v", err)
	}

	if rtree_db.rtree.Size() != 0 || rtree_db.gocache.ItemCount() != 0 {
		t.Fatalf("Expected an empty database")
	}
}

// Enough entries for a multi-level tree, removed while being queried (run with -race).
func TestRTreeRemoveFeatureMany(t *testing.T) {

	ctx := context.Background()
	count := 500

	db := newSquareDatabase(t, "rtree://")

	for i := 1; i <= count; i++ {

		err := db.IndexFeature(ctx, squareFeature(i, 2))

		if err != nil {
			t.Fatalf("Failed to index feature, %v", err)
		}
	}

	done_ch := make(chan bool)

	go func() {

		defer close(done_ch)

		for range 20 {
			db.PointInPolygon(ctx, &orb.Point{0, 0})
		}
	}()

	for i := 1; i <= count; i++ {

		err := db.RemoveFeature(ctx, fmt.Sprintf("%d", i))

		if err != nil {
			t.Fatalf("Failed to remove feature %d, %v", i, err)
		}
	}

	<-done_ch

	if size := db.(*RTreeSpatialDatabase).rtree.Size(); size != 0 {
		t.Fatalf("Expected an empty R-tree, got %d entries", size)
	}
}
