package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
)

// SpatialQueryFromRequest decodes the JSON body of "req" in to a query.SpatialQuery. It returns an error if the
// body can not be decoded or the query has no geometry.
func SpatialQueryFromRequest(req *http.Request) (*query.SpatialQuery, error) {

	var q *query.SpatialQuery

	dec := json.NewDecoder(req.Body)
	err := dec.Decode(&q)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode query, %w", err)
	}

	if q.Geometry == nil {
		return nil, fmt.Errorf("Query is missing geometry")
	}

	return q, nil
}
