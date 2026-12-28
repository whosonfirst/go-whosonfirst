package query

import (
	"fmt"

	"github.com/paulmach/orb/maptile"
)

// https://github.com/paulmach/orb/blob/v0.11.1/maptile/tile.go#L30

// Tile defines the zoom level and X and Y coordinates of a map tile.
type Tile struct {
	// Zoom is the zoom level of the tile.
	Zoom uint32 `json:"zoom"`
	// X is the tile's column.
	X uint32 `json:"x"`
	// Y is the tile's row.
	Y uint32 `json:"y"`
}

// MapTileSpatialQuery is a spatial query whose geometry is defined by a map tile.
type MapTileSpatialQuery struct {
	// Tile is the map tile to query with.
	Tile *Tile `json:"tile,omitempty"`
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
	// Properties are the keys of additional properties to append to results.
	Properties []string `json:"properties,omitempty"`
	// Sort is a list of sorter URIs, the first being the principal sorter.
	Sort []string `json:"sort,omitempty"`
}

// maxTileZoom is the highest zoom level whose tile coordinates fit in a uint32.
const maxTileZoom uint32 = 31

// MapTile returns the maptile.Tile for the query. It returns an error if the tile is missing, its zoom level is greater
// than 31 or its X or Y value is out of range for its zoom level.
func (q *MapTileSpatialQuery) MapTile() (*maptile.Tile, error) {

	if q.Tile == nil {
		return nil, fmt.Errorf("Missing tile")
	}

	if q.Tile.Zoom > maxTileZoom {
		return nil, fmt.Errorf("Invalid tile zoom value")
	}

	count := uint32(1) << q.Tile.Zoom

	if q.Tile.X >= count {
		return nil, fmt.Errorf("Invalid tile x value")
	}

	if q.Tile.Y >= count {
		return nil, fmt.Errorf("Invalid tile y value")
	}

	z := maptile.Zoom(q.Tile.Zoom)
	t := maptile.New(q.Tile.X, q.Tile.Y, z)

	return &t, nil
}

// SpatialQuery returns a SpatialQuery with the filter, properties and sort values of the query. The Geometry of the
// new query is not set.
func (q *MapTileSpatialQuery) SpatialQuery() *SpatialQuery {

	sp_q := &SpatialQuery{
		Placetypes:          q.Placetypes,
		Geometries:          q.Geometries,
		AlternateGeometries: q.AlternateGeometries,
		IsCurrent:           q.IsCurrent,
		IsCeased:            q.IsCeased,
		IsDeprecated:        q.IsDeprecated,
		IsSuperseded:        q.IsSuperseded,
		IsSuperseding:       q.IsSuperseding,
		InceptionDate:       q.InceptionDate,
		CessationDate:       q.CessationDate,
		Properties:          q.Properties,
		Sort:                q.Sort,
	}

	return sp_q
}
