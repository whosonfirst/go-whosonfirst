package api

import (
	"net/http"
	"regexp"

	"encoding/json/v2"
	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	derivatives_http "github.com/whosonfirst/go-whosonfirst/v5/derivatives/http"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/http"
)

// SelectHandlerOptions defines configuration options for SelectHandler.
type SelectHandlerOptions struct {
	// Pattern is a regular expression that the "select" query parameter must match.
	Pattern *regexp.Regexp
	// Provider is used to retrieve Who's On First records.
	Provider derivatives.Provider
}

// DefaultSelectPattern matches a single dot-separated GJSON path in to "properties". It does not allow
// modifiers, multipaths, wildcards or queries, which can produce a response much larger than the record.
const DefaultSelectPattern = `^properties(?:\.(?:#|[\p{L}\p{N}_:-]+))+$`

// SelectHandler returns an http.Handler that evaluates the "select" query parameter as a gjson path against the
// requested record and serves the JSON-encoded result. A missing "select" parameter, or one that does not match
// Pattern, yields a 400 response; a path with no match in the record yields an empty body.
func SelectHandler(opts *SelectHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		query, err := sanitize.GetString(req, "select")

		if err != nil {
			http.Error(rsp, "Invalid parameters", http.StatusBadRequest)
			return
		}

		if query == "" {
			http.Error(rsp, "Missing select", http.StatusBadRequest)
			return
		}

		if !opts.Pattern.MatchString(query) {
			http.Error(rsp, "Invalid select", http.StatusBadRequest)
			return
		}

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

		query_rsp := gjson.GetBytes(r, query)

		var rsp_body []byte

		if query_rsp.Exists() {

			enc, err := json.Marshal(query_rsp.Value(), json.Deterministic(true))

			if err != nil {
				logger.Error("Failed to marshal response", "error", err)
				http.Error(rsp, err.Error(), http.StatusInternalServerError)
				return
			}

			rsp_body = enc
		}

		rsp.Header().Set("Content-Type", "application/json")
		rsp.Write(rsp_body)
	}

	h := http.HandlerFunc(fn)
	return h, nil
}
