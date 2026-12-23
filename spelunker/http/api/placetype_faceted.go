package api

import (
	"encoding/json/v2"
	"net/http"

	// TBD...
	// "github.com/aaronland/go-http/v5/auth"

	"github.com/aaronland/go-http/v5/slog"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	sp_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
)

// PlacetypeFacetedHandlerOptions defines options for invoking the `PlacetypeFacetedHandler` method.
type PlacetypeFacetedHandlerOptions struct {
	// Spelunker is an instance implementing the `spelunker.Spelunker` interface.
	Spelunker spelunker.Spelunker
	// TBD...
	// Authenticator auth.Authenticator
}

// PlacetypeFacetedHandler returns an `http.Handler` for returning faceted results for records with a given placetype.
// The "facet" query parameter is required.
func PlacetypeFacetedHandler(opts *PlacetypeFacetedHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		req_pt := req.PathValue("placetype")

		logger = logger.With("request placetype", req_pt)

		pt, err := placetypes.GetPlacetypeByName(req_pt)

		if err != nil {
			logger.Error("Invalid placetype", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		filter_params := sp_http.DefaultFilterParams()

		filters, err := sp_http.FiltersFromRequest(ctx, req, filter_params)

		if err != nil {
			logger.Error("Failed to derive filters from request", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		facets, err := sp_http.FacetsFromRequest(ctx, req, filter_params)

		if err != nil {
			logger.Error("Failed to derive facets from requrst", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		if len(facets) == 0 {
			logger.Error("No facets from requrst")
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		facets_rsp, err := opts.Spelunker.HasPlacetypeFaceted(ctx, pt, filters, facets)

		if err != nil {
			logger.Error("Failed to get facets for placetype", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		rsp.Header().Set("Content-Type", "application/json")

		err = json.MarshalWrite(rsp, facets_rsp)

		if err != nil {
			logger.Error("Failed to encode facets response", "error", err)
			http.Error(rsp, "womp womp", http.StatusInternalServerError)
			return
		}

	}

	h := http.HandlerFunc(fn)
	return h, nil
}
