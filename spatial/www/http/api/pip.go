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

// timingsPIPHandler is the timings label for the whole request.
const timingsPIPHandler string = "PIP handler"

// timingsPIPQuery is the timings label for executing the query.
const timingsPIPQuery string = "PIP handler query"

// timingsPIPFeatureCollection is the timings label for writing a GeoJSON FeatureCollection.
const timingsPIPFeatureCollection string = "PIP handler feature collection"

// timingsPIPProperties is the timings label for appending properties to results.
const timingsPIPProperties string = "PIP handler properties"

// PointInPolygonHandlerOptions defines options for PointInPolygonHandler.
type PointInPolygonHandlerOptions struct {
	// EnableGeoJSON allows GeoJSON FeatureCollection responses when requested with an Accept header of GEOJSON.
	EnableGeoJSON bool
	// LogTimings logs the application's timings at the end of each request.
	LogTimings bool
	// MaxRequestBodyBytes is the maximum size of a request body. If 0 DefaultMaxRequestBodyBytes is used; if negative there is no limit.
	MaxRequestBodyBytes int64
}

// PointInPolygonHandler returns an http.Handler that performs a point-in-polygon query using the JSON-encoded
// SpatialQuery POSTed to it. Other methods return 405 and requests made while the application is indexing return 503.
func PointInPolygonHandler(app *spatial_app.SpatialApplication, opts *PointInPolygonHandlerOptions) (http.Handler, error) {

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

		app.Monitor.Signal(ctx, timings.SinceStart, timingsPIPHandler)

		defer func() {

			app.Monitor.Signal(ctx, timings.SinceStop, timingsPIPHandler)

			if opts.LogTimings {

				for _, t := range app.Timings {
					logger.Debug("Timings", "timing", t)
				}
			}
		}()

		pip_fn, err := query.NewSpatialFunction(ctx, "pip://")

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusBadRequest)
			return
		}

		pip_query, err := SpatialQueryFromRequestWithLimit(rsp, req, opts.MaxRequestBodyBytes)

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

		app.Monitor.Signal(ctx, timings.SinceStart, timingsPIPQuery)

		pip_rsp, err := query.ExecuteQuery(ctx, app.SpatialDatabase, pip_fn, pip_query)

		app.Monitor.Signal(ctx, timings.SinceStop, timingsPIPQuery)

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

			app.Monitor.Signal(ctx, timings.SinceStart, timingsPIPFeatureCollection)

			err := geojson.AsFeatureCollection(ctx, pip_rsp, opts)

			app.Monitor.Signal(ctx, timings.SinceStop, timingsPIPFeatureCollection)

			if err != nil {
				http.Error(rsp, err.Error(), http.StatusInternalServerError)
				return
			}

			return
		}

		if len(pip_query.Properties) > 0 {

			props_opts := &spatial.PropertiesResponseOptions{
				Reader:       app.PropertiesReader,
				Keys:         pip_query.Properties,
				SourcePrefix: "properties",
			}

			app.Monitor.Signal(ctx, timings.SinceStart, timingsPIPProperties)

			props_rsp, err := spatial.PropertiesResponseResultsWithStandardPlacesResults(ctx, props_opts, pip_rsp)

			app.Monitor.Signal(ctx, timings.SinceStop, timingsPIPProperties)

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

		err = json.MarshalWrite(rsp, pip_rsp, json.Deterministic(true))

		if err != nil {
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		return
	}

	pip_handler := http.HandlerFunc(fn)
	return pip_handler, nil
}
