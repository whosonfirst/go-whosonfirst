package query

import (
	"net/url"
	"strconv"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
)

// NewSPRFilterFromSpatialQuery creates a spatial.Filter from the filter properties of "req".
func NewSPRFilterFromSpatialQuery(req *SpatialQuery) (spatial.Filter, error) {

	q := url.Values{}

	if len(req.Geometries) > 0 {
		// If zero-length this will assign an empty string to a list
		// resulting in a non-zero-length list...
		q.Set("geometries", req.Geometries)
	}

	q.Set("inception_date", req.InceptionDate)
	q.Set("cessation_date", req.CessationDate)

	for _, v := range req.AlternateGeometries {
		q.Add("alternate_geometry", v)
	}

	for _, v := range req.Placetypes {
		q.Add("placetype", v)
	}

	for _, v := range req.IsCurrent {
		q.Add("is_current", strconv.FormatInt(v, 10))
	}

	for _, v := range req.IsCeased {
		q.Add("is_ceased", strconv.FormatInt(v, 10))
	}

	for _, v := range req.IsDeprecated {
		q.Add("is_deprecated", strconv.FormatInt(v, 10))
	}

	for _, v := range req.IsSuperseded {
		q.Add("is_superseded", strconv.FormatInt(v, 10))
	}

	for _, v := range req.IsSuperseding {
		q.Add("is_superseding", strconv.FormatInt(v, 10))
	}

	return filter.NewSPRFilterFromQuery(q)
}
