package geo_test

import (
	"math"
	"os"
	"testing"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geojson"
	"github.com/paulmach/orb/planar"
	tidwall_geo "github.com/tidwall/geojson/geo"
	"github.com/whosonfirst/go-whosonfirst/v5/geo"
	spatial_geo "github.com/whosonfirst/go-whosonfirst/v5/spatial/geo"
)

func TestFindInnerPoint(t *testing.T) {

	t.Run("geo", func(t *testing.T) {
		testLabelPlacement(t, geo.FindInnerPoint)
	})

	t.Run("spatial/geo", func(t *testing.T) {
		testLabelPlacement(t, spatial_geo.FindInnerPoint)
	})
}

func testLabelPlacement(t *testing.T, find func(orb.Geometry) (orb.Point, bool)) {

	// The locality and county list the mainland and Farallon polygons in opposite orders.
	// Allow small shifts from Mapshaper's label point, not a move offshore.
	tests := []struct {
		name       string
		path       string
		max_metres float64
	}{
		{"San Francisco locality", "../spr/fixtures/85922583.geojson", 1500},
		{"San Francisco county", "../spr/fixtures/102087579.geojson", 1500},
		{"Montreal", "../spr/fixtures/101736545.geojson", 6500},
		{"South Side", "../spatial/fixtures/boroughs/958036681.geojson", 1500},
		{"French Quarter", "../spatial/fixtures/microhoods/1108832043.geojson", 50},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			body, err := os.ReadFile(test.path)

			if err != nil {
				t.Fatal(err)
			}

			f, err := geojson.UnmarshalFeature(body)

			if err != nil {
				t.Fatal(err)
			}

			lat, ok_lat := f.Properties["mps:latitude"].(float64)
			lon, ok_lon := f.Properties["mps:longitude"].(float64)

			if !ok_lat || !ok_lon {
				t.Fatal("Missing Mapshaper label point")
			}

			pt, ok := find(f.Geometry)

			if !ok {
				t.Fatal("Failed to find a label point")
			}

			var inside bool

			switch g := f.Geometry.(type) {
			case orb.Polygon:
				inside = planar.PolygonContains(g, pt)
			case orb.MultiPolygon:
				inside = planar.MultiPolygonContains(g, pt)
			}

			if !inside {
				t.Fatalf("Label point %v is outside the feature", pt)
			}

			metres := tidwall_geo.DistanceTo(lat, lon, pt.Y(), pt.X())

			if metres > test.max_metres {
				t.Fatalf("Label point %v is %.0f m from Mapshaper [%f %f], expected at most %.0f m", pt, metres, lon, lat, test.max_metres)
			}
		})
	}

	t.Run("slightly flared rectangle", func(t *testing.T) {

		poly := orb.Polygon{
			{{0, -1}, {20, -1.1}, {20, 1.1}, {0, 1}, {0, -1}},
		}

		pt, ok := find(poly)
		centroid, _ := planar.CentroidArea(poly[0])

		if !ok || planar.Distance(pt, centroid) > 0.001 {
			t.Fatalf("Expected the well-cleared centroid %v, got %v (ok=%t)", centroid, pt, ok)
		}
	})

	t.Run("flared rectangle", func(t *testing.T) {

		poly := orb.Polygon{
			{{0, -1}, {20, -3}, {20, 3}, {0, 1}, {0, -1}},
		}

		pt, ok := find(poly)

		if !ok || !planar.PolygonContains(poly, pt) {
			t.Fatalf("Expected an interior label, got %v (ok=%t)", pt, ok)
		}

		// The largest circle touches the right edge and both sloping sides.
		// Along y=0, clearance from either slope is (1 + 0.1*x) / sqrt(1.01).
		radius := 3 / (math.Sqrt(1.01) + 0.1)
		min_clearance := 0.9 * radius
		nearest_x := (min_clearance*math.Sqrt(1.01) - 1) / 0.1
		clearance := planar.DistanceFrom(poly, pt)

		if clearance < min_clearance-0.02 || pt.X() > nearest_x+0.2 {
			t.Fatalf("Expected a label near x=%.2f with clearance %.2f, got %v with clearance %.2f", nearest_x, min_clearance, pt, clearance)
		}
	})

	t.Run("concave polygon", func(t *testing.T) {

		poly := orb.Polygon{
			{{0, 0}, {10, 0}, {10, 2}, {2, 2}, {2, 10}, {0, 10}, {0, 0}},
		}

		pt, ok := find(poly)

		// The elbow has more room than either arm, whose clearance is at most 1.
		if !ok || !planar.PolygonContains(poly, pt) || planar.DistanceFrom(poly, pt) < 1.15 {
			t.Fatalf("Expected a label in the elbow, got %v (ok=%t)", pt, ok)
		}
	})

	t.Run("collapsed polygon", func(t *testing.T) {

		poly := orb.Polygon{
			{{0, 0}, {1, 1}, {2, 2}, {0, 0}},
		}

		pt, ok := find(poly)

		if ok {
			t.Fatalf("Expected no label for a polygon without an interior, got %v", pt)
		}
	})

	t.Run("central lake", func(t *testing.T) {

		poly := orb.Polygon{
			{{0, 0}, {10, 0}, {10, 10}, {0, 10}, {0, 0}},
			{{2, 2}, {2, 8}, {6, 8}, {6, 2}, {2, 2}},
		}

		pt, ok := find(poly)

		if !ok || !planar.PolygonContains(poly, pt) {
			t.Fatalf("Expected a label on land, got %v (ok=%t)", pt, ok)
		}

		// The eastern shore has twice as much room for the label as the western shore.
		if pt.X() < 7 || pt.X() > 9 || pt.Y() < 3 || pt.Y() > 7 {
			t.Fatalf("Expected a label near the middle of the wider shore, got %v", pt)
		}
	})

	t.Run("more than 180 degrees wide", func(t *testing.T) {

		poly := orb.Polygon{
			{{-100, 0}, {0, 0}, {100, 0}, {100, 2}, {0, 2}, {-100, 2}, {-100, 0}},
			{{90, 0.5}, {90, 1.5}, {95, 1.5}, {95, 0.5}, {90, 0.5}},
		}

		pt, ok := find(poly)

		if !ok || !planar.PolygonContains(poly, pt) {
			t.Fatalf("Expected an interior label, got %v (ok=%t)", pt, ok)
		}
	})

	t.Run("island across the antimeridian", func(t *testing.T) {

		islands := orb.MultiPolygon{
			{{{179, 0}, {-177, 0}, {-177, 4}, {179, 4}, {179, 0}}},
			{{{160, 0}, {161, 0}, {161, 1}, {160, 1}, {160, 0}}},
		}

		original := islands.Clone()
		pt, ok := find(islands)

		if !islands.Equal(original) {
			t.Fatal("Label placement modified the input geometry")
		}

		if !ok || pt.X() < -179.5 || pt.X() > -178.5 || pt.Y() < 1.5 || pt.Y() > 2.5 {
			t.Fatalf("Expected a label near [-179 2] on the larger island, got %v (ok=%t)", pt, ok)
		}
	})
}
