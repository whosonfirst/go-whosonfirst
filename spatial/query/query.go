package query

import (
	"context"
	"fmt"

	"github.com/paulmach/orb/geojson"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/database"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/spr/sort"
)

// SpatialQuery defines a geometry and the filtering, property and sorting options used to query a spatial database.
type SpatialQuery struct {
	// Geometry is the GeoJSON geometry to query with.
	Geometry *geojson.Geometry `json:"geometry"`
	// Placetypes are the placetype names to match.
	Placetypes []string `json:"placetypes,omitempty"`
	// Geometries selects the geometries to match: "all", "alt" (or "alternate") or "default".
	Geometries string `json:"geometries,omitempty"`
	// AlternateGeometries are the alternate geometry labels to match.
	AlternateGeometries []string `json:"alternate_geometries,omitempty"`
	// IsCurrent are the accepted "is current" existential flag values.
	IsCurrent []int64 `json:"is_current,omitempty"`
	// IsCeased are the accepted "is ceased" existential flag values.
	IsCeased []int64 `json:"is_ceased,omitempty"`
	// IsDeprecated are the accepted "is deprecated" existential flag values.
	IsDeprecated []int64 `json:"is_deprecated,omitempty"`
	// IsSuperseded are the accepted "is superseded" existential flag values.
	IsSuperseded []int64 `json:"is_superseded,omitempty"`
	// IsSuperseding are the accepted "is superseding" existential flag values.
	IsSuperseding []int64 `json:"is_superseding,omitempty"`
	// InceptionDate is an EDTF date string to match inception dates against.
	InceptionDate string `json:"inception_date,omitempty"`
	// CessationDate is an EDTF date string to match cessation dates against.
	CessationDate string `json:"cessation_date,omitempty"`
	// Properties are the keys of additional properties to append to results. ExecuteQuery does not apply them.
	Properties []string `json:"properties,omitempty"`
	// Sort is a list of sorter URIs, the first being the principal sorter.
	Sort []string `json:"sort,omitempty"`
}

// ExecuteQuery runs "fn" against "db" using the geometry and filters in "req" and then sorts the results using the
// sorter URIs in req.Sort, the first being the principal sorter and the rest follow-on sorters.
func ExecuteQuery(ctx context.Context, db database.SpatialDatabase, fn SpatialFunction, req *SpatialQuery) (spr.StandardPlacesResults, error) {

	f, err := NewSPRFilterFromSpatialQuery(req)

	if err != nil {
		return nil, fmt.Errorf("Failed to create point in polygon filter from request, %w", err)
	}

	var principal_sorter sort.Sorter
	var follow_on_sorters []sort.Sorter

	for idx, uri := range req.Sort {

		s, err := sort.NewSorter(ctx, uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create sorter for '%s', %w", uri, err)
		}

		if idx == 0 {
			principal_sorter = s
		} else {
			follow_on_sorters = append(follow_on_sorters, s)
		}
	}

	geojson_geom := req.Geometry
	orb_geom := geojson_geom.Geometry()

	rsp, err := fn.Execute(ctx, db, orb_geom, f)

	if err != nil {
		return nil, fmt.Errorf("Failed to perform point in polygon query, %w", err)
	}

	if principal_sorter != nil {

		sorted, err := principal_sorter.Sort(ctx, rsp, follow_on_sorters...)

		if err != nil {
			return nil, fmt.Errorf("Failed to sort results, %w", err)
		}

		rsp = sorted
	}

	return rsp, nil
}
