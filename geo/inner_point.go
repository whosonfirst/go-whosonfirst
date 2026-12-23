package geo

import (
	"container/heap"
	"math"
	"sort"

	"github.com/paulmach/orb"
	"github.com/paulmach/orb/planar"
)

// FindInnerPoint places a label on the largest polygon using Mapshaper's
// centroid2 policy. It favors the shell centroid while retaining at least
// 90% of the best planar boundary clearance found. If the centroid is outside,
// it uses the point of greatest clearance. Polygons without an interior, and nil
// geometries, return false. Other geometries use the center of their bounding
// box, returning false if that box is empty.
func FindInnerPoint(geom orb.Geometry) (orb.Point, bool) {

	var polygons orb.MultiPolygon

	switch g := geom.(type) {
	case nil:
		return orb.Point{}, false
	case orb.Polygon:
		polygons = orb.MultiPolygon{g}
	case orb.MultiPolygon:
		polygons = g
	default:
		bound := geom.Bound()
		return bound.Center(), !bound.IsEmpty()
	}

	var largest orb.Polygon
	var area float64

	for _, poly := range polygons {

		if len(poly) == 0 || len(poly[0]) < 3 {
			continue
		}

		// Unwrap each island independently so a distant island cannot split the mainland.
		cloned := poly.Clone()
		var shell orb.Bound

		for i, ring := range cloned {

			unwrapRing(ring)

			if i == 0 {
				shell = ring.Bound()
			} else if len(ring) > 0 {

				// Move holes in to the same "world" as the shell
				var shift float64

				if ring[0].X() < shell.Min.X() {
					shift = 360
				} else if ring[0].X() > shell.Max.X() {
					shift = -360
				}

				for j := range ring {
					ring[j][0] += shift
				}
			}

			if len(ring) > 0 && ring[0] != ring[len(ring)-1] {
				cloned[i] = append(ring, ring[0])
			}
		}

		candidate_area := planar.Area(cloned)

		if candidate_area > area {
			largest = cloned
			area = candidate_area
		}
	}

	if largest == nil {
		return orb.Point{}, false
	}

	pt, ok := labelPoint(largest, area)

	if pt.X() > 180 {
		pt[0] -= 360
	} else if pt.X() < -180 {
		pt[0] += 360
	}

	return pt, ok
}

// unwrapRing makes the longitudes of a ring crossing the antimeridian continuous. Each edge
// is considered on its own so that rings more than 180 degrees wide are preserved. Edges
// spanning a full 360 degrees (for example along the South Pole) are left as-is.
func unwrapRing(ring orb.Ring) {

	if len(ring) == 0 {
		return
	}

	var offset float64
	prev := ring[0].X()

	for j, pt := range ring {

		diff := pt.X() - prev

		if diff > 180 && diff < 360 {
			offset -= 360
		} else if diff < -180 && diff > -360 {
			offset += 360
		}

		prev = pt.X()
		ring[j][0] += offset
	}
}

// labelPoint returns the label point for poly, whose planar area is area. It returns
// false if no point with a positive, finite clearance from the boundary is found.
func labelPoint(poly orb.Polygon, area float64) (orb.Point, bool) {

	bound := poly.Bound()
	extent := math.Max(bound.Max.X()-bound.Min.X(), bound.Max.Y()-bound.Min.Y())
	perimeter := planar.Length(poly)
	precision := math.Max(0.01*2*area/perimeter, 0.0001*extent)

	centroid, _ := planar.CentroidArea(poly[0])
	clearance := signedClearance(poly, centroid)
	seed := centroid

	if clearance <= 0 {
		// Keep a scanline candidate in reserve for thin shapes the grid may miss.
		seed = scanlinePoint(poly, bound.Center())
	}

	pole := searchLabel(poly, bound.Center(), extent, precision, seed, centroid, 0)
	radius := signedClearance(poly, pole)

	if radius <= 0 || math.IsNaN(radius) || math.IsInf(radius, 0) {
		return orb.Point{}, false
	}

	min_clearance := 0.9 * radius

	if clearance <= 0 {
		return pole, true
	}

	if clearance >= min_clearance {
		return centroid, true
	}

	pt := searchLabel(poly, bound.Center(), extent, precision, pole, centroid, min_clearance)
	return pt, true
}

// signedClearance returns the planar distance from pt to the boundary of poly,
// negated if pt is not contained by poly.
func signedClearance(poly orb.Polygon, pt orb.Point) float64 {

	distance := planar.DistanceFrom(poly, pt)

	if !planar.PolygonContains(poly, pt) {
		return -distance
	}

	return distance
}

// searchLabel performs a best-first quadtree search of the square of side extent
// centered on center, starting with seed as the best candidate, and returns the best
// point found. A zero min_clearance maximizes clearance. A positive min_clearance
// (the second pass) instead minimizes distance to centroid, subject to that clearance
// threshold. Cells that cannot improve on the best score by more than precision are
// pruned, and the number of probes is capped.
func searchLabel(poly orb.Polygon, center orb.Point, extent, precision float64, seed, centroid orb.Point, min_clearance float64) orb.Point {

	const probe_limit = 100000

	var queue labelQueue
	best := seed
	best_score := signedClearance(poly, seed)

	if min_clearance > 0 {
		best_score = -planar.Distance(seed, centroid)
	}

	probe := func(pt orb.Point, half float64) {

		clearance := signedClearance(poly, pt)
		radius := math.Sqrt2 * half

		// Neither clearance nor distance to the centroid can change by more
		// than the distance from the cell center to its farthest corner.
		if clearance+radius < min_clearance {
			return
		}

		score := clearance
		if min_clearance > 0 {
			score = -planar.Distance(pt, centroid)
		}

		if clearance >= min_clearance && score > best_score {
			best = pt
			best_score = score
		}

		upper := score + radius
		if upper > best_score+precision {
			heap.Push(&queue, labelCell{pt, half, upper})
		}
	}

	probe(center, extent/2)

	for probes := 1; queue.Len() > 0 && probes+4 <= probe_limit; probes += 4 {

		cell := heap.Pop(&queue).(labelCell)

		if cell.upper <= best_score+precision {
			break
		}

		h := cell.half / 2
		x := cell.center.X()
		y := cell.center.Y()

		probe(orb.Point{x - h, y - h}, h)
		probe(orb.Point{x + h, y - h}, h)
		probe(orb.Point{x - h, y + h}, h)
		probe(orb.Point{x + h, y + h}, h)
	}

	return best
}

// labelCell is a square search cell examined by searchLabel.
type labelCell struct {
	// center is the center point of the cell.
	center orb.Point
	// half is half the length of the cell's sides.
	half float64
	// upper is the upper bound on the score of any point in the cell.
	upper float64
}

// labelQueue is a max-priority queue of cells, ordered by upper bound, implementing heap.Interface.
type labelQueue []labelCell

// Len returns the number of cells in the queue.
func (q labelQueue) Len() int {
	return len(q)
}

// Less reports whether the cell at i has a greater upper bound than the cell at j.
func (q labelQueue) Less(i, j int) bool {
	return q[i].upper > q[j].upper
}

// Swap swaps the cells at i and j.
func (q labelQueue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
}

// Push appends value, which must be a labelCell, to the queue. Use heap.Push to preserve ordering.
func (q *labelQueue) Push(value any) {
	*q = append(*q, value.(labelCell))
}

// Pop removes and returns the last cell in the queue. Use heap.Pop to remove the highest priority cell.
func (q *labelQueue) Pop() any {
	last := len(*q) - 1
	cell := (*q)[last]
	*q = (*q)[:last]
	return cell
}

// scanlinePoint returns the midpoint of the widest interior span of poly along the
// horizontal line through center. If there is no such span, center is returned unchanged.
func scanlinePoint(poly orb.Polygon, center orb.Point) orb.Point {

	var intersections []float64
	y := center.Y()

	for _, ring := range poly {
		for i := 1; i < len(ring); i++ {
			a := ring[i-1]
			b := ring[i]

			if (a.Y() > y) == (b.Y() > y) {
				continue
			}

			t := (y - a.Y()) / (b.Y() - a.Y())
			intersections = append(intersections, a.X()+t*(b.X()-a.X()))
		}
	}

	sort.Float64s(intersections)
	var width float64

	for i := 1; i < len(intersections); i += 2 {
		left := intersections[i-1]
		right := intersections[i]

		if right-left > width {
			width = right - left
			center[0] = left + width/2
		}
	}

	return center
}
