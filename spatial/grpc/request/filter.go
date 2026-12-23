package request

import (
	wof_spatial "github.com/whosonfirst/go-whosonfirst/v5/spatial"
	wof_filter "github.com/whosonfirst/go-whosonfirst/v5/spatial/filter"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/grpc/spatial"
)

// SPRFilterFromPointInPolygonRequest creates a spatial.Filter from the placetype, existential flag, geometry and date
// properties of the request. It returns an error if any of them cannot be parsed in to a flag.
func SPRFilterFromPointInPolygonRequest(req *spatial.PointInPolygonRequest) (wof_spatial.Filter, error) {

	is_current := protobufExistentalFlagsToExistentialIntFlags(req.IsCurrent)
	is_ceased := protobufExistentalFlagsToExistentialIntFlags(req.IsCeased)
	is_deprecated := protobufExistentalFlagsToExistentialIntFlags(req.IsDeprecated)
	is_superseded := protobufExistentalFlagsToExistentialIntFlags(req.IsSuperseded)
	is_superseding := protobufExistentalFlagsToExistentialIntFlags(req.IsSuperseding)

	var geometries []string

	// An unset string field must not become a (non-empty) list containing ""
	if req.Geometries != "" {
		geometries = []string{req.Geometries}
	}

	inputs := &wof_filter.SPRInputs{
		Placetypes:          req.Placetypes,
		IsCurrent:           is_current,
		IsCeased:            is_ceased,
		IsDeprecated:        is_deprecated,
		IsSuperseded:        is_superseded,
		IsSuperseding:       is_superseding,
		Geometries:          geometries,
		AlternateGeometries: req.AlternateGeometries,
		InceptionDate:       req.InceptionDate,
		CessationDate:       req.CessationDate,
	}

	return wof_filter.NewSPRFilterFromInputs(inputs)
}
