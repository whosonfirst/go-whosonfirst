package api

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/sfomuseum/go-timings"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial"
	spatial_app "github.com/whosonfirst/go-whosonfirst/v5/spatial/application"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
	"github.com/whosonfirst/go-whosonfirst/v5/spr/geojson"
)

// timingsIntersectsHandler is the timings label for the whole request.
const timingsIntersectsHandler string = "PIP handler"

// timingsIntersectsQuery is the timings label for executing the query.
const timingsIntersectsQuery string = "PIP handler query"

// timingsIntersectsFeatureCollection is the timings label for writing a GeoJSON FeatureCollection.
const timingsIntersectsFeatureCollection string = "PIP handler feature collection"

// timingsIntersectsProperties is the timings label for appending properties to results.
const timingsIntersectsProperties string = "PIP handler properties"

// IntersectsHandlerOptions defines options for IntersectsHandler.
type IntersectsHandlerOptions struct {
	// EnableGeoJSON allows GeoJSON FeatureCollection responses when requested with an Accept header of GEOJSON.
	EnableGeoJSON bool
	// LogTimings logs the application's timings at the end of each request.
	LogTimings bool
	// MaxRequestBodyBytes is the maximum size of a request body. If 0 DefaultMaxRequestBodyBytes is used; if negative there is no limit.
	MaxRequestBodyBytes int64
}

// IntersectsHandler returns an http.Handler that performs an intersects query using the JSON-encoded SpatialQuery
// POSTed to it. Other methods return 405 and requests made while the application is indexing return 503.
func IntersectsHandler(app *spatial_app.SpatialApplication, opts *IntersectsHandlerOptions) (http.Handler, error) {

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		logger := slog.Default()

		ctx := req.Context()

		if req.Method != "POST" {
			http.Error(rsp, "Unsupported method", http.StatusMethodNotAllowed)
			return
		}

		if app.IsIndexing() {
			http.Error(rsp, "Indexing records", http.StatusServiceUnavailable)
			return
		}

		app.Monitor.Signal(ctx, timings.SinceStart, timingsIntersectsHandler)

		defer func() {

			app.Monitor.Signal(ctx, timings.SinceStop, timingsIntersectsHandler)

			if opts.LogTimings {

				for _, t := range app.Timings {
					logger.Debug("Timings", "timing", t)
				}
			}
		}()

		intersects_fn, err := query.NewSpatialFunction(ctx, "intersects://")

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusBadRequest)
			return
		}

		intersects_query, err := SpatialQueryFromRequestWithLimit(rsp, req, opts.MaxRequestBodyBytes)

		if err != nil {
			http.Error(rsp, err.Error(), StatusCodeForQueryError(err))
			return
		}

		accept, err := sanitize.HeaderString(req, "Accept")

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusBadRequest)
			return
		}

		if accept == GEOJSON && !opts.EnableGeoJSON {
			http.Error(rsp, "GeoJSON output is not supported", http.StatusBadRequest)
			return
		}

		app.Monitor.Signal(ctx, timings.SinceStart, timingsIntersectsQuery)

		intersects_rsp, err := query.ExecuteQuery(ctx, app.SpatialDatabase, intersects_fn, intersects_query)

		app.Monitor.Signal(ctx, timings.SinceStop, timingsIntersectsQuery)

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		if opts.EnableGeoJSON && accept == GEOJSON {

			app.Monitor.Signal(ctx, "Start PIP handler feature collection")

			opts := &geojson.AsFeatureCollectionOptions{
				Reader: app.SpatialDatabase,
				Writer: rsp,
			}

			app.Monitor.Signal(ctx, timings.SinceStart, timingsIntersectsFeatureCollection)

			err := geojson.AsFeatureCollection(ctx, intersects_rsp, opts)

			app.Monitor.Signal(ctx, timings.SinceStop, timingsIntersectsFeatureCollection)

			if err != nil {
				http.Error(rsp, err.Error(), http.StatusInternalServerError)
				return
			}

			return
		}

		if len(intersects_query.Properties) > 0 {

			props_opts := &spatial.PropertiesResponseOptions{
				Reader:       app.PropertiesReader,
				Keys:         intersects_query.Properties,
				SourcePrefix: "properties",
			}

			app.Monitor.Signal(ctx, timings.SinceStart, timingsIntersectsProperties)

			props_rsp, err := spatial.PropertiesResponseResultsWithStandardPlacesResults(ctx, props_opts, intersects_rsp)

			app.Monitor.Signal(ctx, timings.SinceStop, timingsIntersectsProperties)

			if err != nil {
				http.Error(rsp, err.Error(), http.StatusInternalServerError)
				return
			}

			err = json.MarshalWrite(rsp, props_rsp, json.Deterministic(true))

			if err != nil {
				http.Error(rsp, err.Error(), http.StatusInternalServerError)
				return
			}

			return
		}

		err = json.MarshalWrite(rsp, intersects_rsp, json.Deterministic(true))

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		return
	}

	intersects_handler := http.HandlerFunc(fn)
	return intersects_handler, nil
}
