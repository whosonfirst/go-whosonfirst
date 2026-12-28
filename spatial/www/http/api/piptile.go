package api

/*

$> curl -s -X POST http://localhost:8080/api/point-in-polygon-with-tile \
	-d '{ "is_current": [ 1 ], "tile": { "zoom": 14, "x": 2622, "y": 6341 } }' \
	| jq -r '.features[]["properties"]["mz:is_current"]' \
	| wc -l

180

*/

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"

	spatial_app "github.com/whosonfirst/go-whosonfirst/v5/spatial/application"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/maptile"
	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
)

// PointInPolygonTileHandlerOptions defines options for PointInPolygonTileHandler.
type PointInPolygonTileHandlerOptions struct {
	// MaxRequestBodyBytes is the maximum size of a request body. If 0 DefaultMaxRequestBodyBytes is used; if negative there is no limit.
	MaxRequestBodyBytes int64
}

// PointInPolygonTileHandler returns an http.Handler that accepts a POSTed JSON-encoded MapTileSpatialQuery and
// returns a GeoJSON FeatureCollection of the candidate point-in-polygon features for the tile. Other methods return 405,
// requests made while the application is indexing return 503, oversized bodies return 413 and invalid queries return 400.
func PointInPolygonTileHandler(app *spatial_app.SpatialApplication, opts *PointInPolygonTileHandlerOptions) (http.Handler, error) {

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

		var tile_query *query.MapTileSpatialQuery

		err := json.UnmarshalRead(limitRequestBody(rsp, req, opts.MaxRequestBodyBytes), &tile_query)

		if err != nil {
			logger.Error("Failed to decode map tile spatial query", "error", err)
			status := StatusCodeForQueryError(err)
			http.Error(rsp, http.StatusText(status), status)
			return
		}

		// A request body of "null" decodes without error and leaves tile_query nil
		if tile_query == nil || tile_query.Tile == nil {
			logger.Debug("Tile query is missing tile.")
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		map_t, err := tile_query.MapTile()

		if err != nil {
			logger.Error("Failed to derive map tile from query", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		spatial_q := tile_query.SpatialQuery()

		fc, err := maptile.PointInPolygonCandidateFeaturesFromTile(ctx, app.SpatialDatabase, spatial_q, map_t)

		if err != nil {
			logger.Error("Failed to derive candidate features from map tile", "error", err)
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		rsp.Header().Set("Content-type", GEOJSON)

		err = json.MarshalWrite(rsp, fc, json.Deterministic(true))

		if err != nil {
			logger.Error("Failed to marshal FeatureCollection results", "error", err)
			http.Error(rsp, err.Error(), http.StatusInternalServerError)
			return
		}

		return
	}

	piptile_handler := http.HandlerFunc(fn)
	return piptile_handler, nil
}
