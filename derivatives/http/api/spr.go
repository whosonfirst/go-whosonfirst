package api

import (
	"encoding/json/v2"
	"net/http"

	"github.com/aaronland/go-http/v5/slog"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	derivatives_http "github.com/whosonfirst/go-whosonfirst/v5/derivatives/http"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/http"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// SPRHandlerOptions defines configuration options for SPRHandler.
type SPRHandlerOptions struct {
	// Provider is used to retrieve Who's On First records.
	Provider derivatives.Provider
}

// SPRHandler returns an http.Handler that serves the standard places response (SPR) of the requested record as JSON.
func SPRHandler(opts *SPRHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		req_uri, err, status := wof_http.ParseURIFromRequest(req)

		if err != nil {
			logger.Error("Failed to parse URI from request", "error", err)
			http.Error(rsp, derivatives.ErrNotFound.Error(), status)
			return
		}

		if req_uri.Id <= -1 {
			http.Error(rsp, "Not found", http.StatusNotFound)
			return
		}

		logger = logger.With("id", req_uri.Id)

		r, err := derivatives_http.FeatureFromRequestURI(ctx, opts.Provider, req_uri)

		if err != nil {
			logger.Error("Failed to get by ID", "error", err)
			http.Error(rsp, derivatives.ErrNotFound.Error(), http.StatusNotFound)
			return
		}

		s, err := spr.WhosOnFirstSPR(r)

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		rsp.Header().Set("Content-Type", "application/json")

		err = json.MarshalWrite(rsp, s, json.Deterministic(true))

		if err != nil {
			logger.Error("Failed to marshal response", "error", err)
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		return
	}

	h := http.HandlerFunc(fn)
	return h, nil
}
