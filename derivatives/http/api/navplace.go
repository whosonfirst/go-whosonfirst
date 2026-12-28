package api

// https://preview.iiif.io/api/navplace_extension/api/extension/navplace/

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/aaronland/go-http/v5/slog"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	derivatives_http "github.com/whosonfirst/go-whosonfirst/v5/derivatives/http"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/http"
)

// NavPlaceHandlerOptions defines configuration options for NavPlaceHandler.
type NavPlaceHandlerOptions struct {
	// Provider is used to retrieve Who's On First records.
	Provider derivatives.Provider
	// MaxFeatures is the maximum number of IDs that may be requested at once.
	MaxFeatures int
}

// NavPlaceHandler returns an http.Handler that serves one or more records, identified by a comma-separated list of
// IDs in the "id" query parameter or the request path, as a GeoJSON FeatureCollection for use by the IIIF navPlace extension.
// Requests for more than MaxFeatures IDs are rejected with a 400 response.
func NavPlaceHandler(opts *NavPlaceHandlerOptions) (http.Handler, error) {

	re_ids, err := regexp.Compile(`.*\/([\d,?]+)\/.*`)

	if err != nil {
		return nil, fmt.Errorf("Failed to compile ID regexp, %w", err)
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		q := req.URL.Query()
		base := q.Get("id")

		if base == "" {

			path := req.URL.Path

			if re_ids.MatchString(path) {
				m := re_ids.FindStringSubmatch(path)
				base = m[1]
			} else {
				logger.Warn("Failed to match IDs in path")
			}
		}

		ids := strings.Split(base, ",")

		uris := make([]*wof_http.URI, len(ids))

		for idx, str_id := range ids {

			req_uri, err, status := wof_http.ParseURIFromPath(ctx, str_id)

			if err != nil {
				logger.Error("Failed to parse URI from request", "id", str_id, "error", err)
				http.Error(rsp, err.Error(), status)
				return
			}

			uris[idx] = req_uri
		}

		count := len(uris)

		if count == 0 {
			http.Error(rsp, "No IDs to include", http.StatusBadRequest)
			return
		}

		if count > opts.MaxFeatures {
			logger.Error("Exceed maximum number of features")
			http.Error(rsp, "Maximum number of IDs exceeded", http.StatusBadRequest)
			return
		}

		// Retrieve every record before writing anything, so that a failure can still set the response status
		features := make([][]byte, count)

		for i, req_uri := range uris {

			r, err := derivatives_http.FeatureFromRequestURI(ctx, opts.Provider, req_uri)

			if err != nil {
				logger.Error("Failed to retrieve record", "id", req_uri.Id, "error", err)
				http.Error(rsp, "Failed to retrieve ID", http.StatusInternalServerError)
				return
			}

			features[i] = r
		}

		rsp.Header().Set("Content-Type", "application/geo+json")

		rsp.Write([]byte(`{"type":"FeatureCollection", "features":[`))
		rsp.Write(bytes.Join(features, []byte(`,`)))
		rsp.Write([]byte(`]}`))
	}

	h := http.HandlerFunc(fn)
	return h, nil
}
