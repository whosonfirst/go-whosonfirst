package http

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

// FacetsFromRequest derives faceting criteria from the "facet" query parameter in 'req'. An error is returned
// if the parameter is empty or, when 'params' is non-empty, its value is not listed in 'params'. At most one
// facet is returned.
func FacetsFromRequest(ctx context.Context, req *http.Request, params []string) ([]*spelunker.Facet, error) {

	// TBD...
	facets := make([]*spelunker.Facet, 0)

	v, err := sanitize.GetString(req, "facet")

	if err != nil {
		return nil, fmt.Errorf("Failed to derive ?facet= query parameter, %w", err)
	}

	if v == "" {
		return nil, fmt.Errorf("Empty facet parameter")
	}

	if len(params) > 0 && !slices.Contains(params, v) {
		return nil, fmt.Errorf("Invalid or unsupported facet parameter '%s'", v)
	}

	facets = append(facets, spelunker.NewFacet(v))
	return facets, nil
}
