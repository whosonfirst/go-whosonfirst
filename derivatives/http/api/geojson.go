package api

import (
	"net/http"

	"github.com/aaronland/go-http/v5/slog"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	derivatives_http "github.com/whosonfirst/go-whosonfirst/v5/derivatives/http"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/http"
)

// GeoJSONHandlerOptions defines configuration options for GeoJSONHandler.
type GeoJSONHandlerOptions struct {
	// Provider is used to retrieve Who's On First records.
	Provider derivatives.Provider
}

// GeoJSONHandler returns an http.Handler that serves the requested Who's On First record as
// JSON (GeoJSON). Unparseable URIs yield the status reported by the parser; IDs below zero and records that can not be retrieved yield 404.
func GeoJSONHandler(opts *GeoJSONHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		req_uri, err, status := wof_http.ParseURIFromRequest(req)

		if err != nil {
			logger.Error("Failed to parse URI from request", "error", err)
			http.Error(rsp, derivatives.ErrNotFound.Error(), status)
			return
		}

		wof_id := req_uri.Id

		if wof_id <= -1 {
			http.Error(rsp, "Not found", http.StatusNotFound)
			return
		}

		logger = logger.With("wof id", wof_id)

		r, err := derivatives_http.FeatureFromRequestURI(ctx, opts.Provider, req_uri)

		if err != nil {
			logger.Error("Failed to get by ID", "error", err)
			http.Error(rsp, derivatives.ErrNotFound.Error(), http.StatusNotFound)
			return
		}

		rsp.Header().Set("Content-Type", "application/json")
		rsp.Write(r)
	}

	h := http.HandlerFunc(fn)
	return h, nil
}
