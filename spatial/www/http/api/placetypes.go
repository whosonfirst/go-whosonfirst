package api

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"

	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
)

// NewPlacetypesHandler returns an http.Handler that writes the list of known placetypes as JSON. It returns an
// error if the list of placetypes can not be loaded.
func NewPlacetypesHandler() (http.Handler, error) {

	pt_list, err := placetypes.Placetypes()

	if err != nil {
		return nil, err
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		logger := slog.Default()

		rsp.Header().Set("Content-Type", "application/json")

		err := json.MarshalWrite(rsp, pt_list, json.Deterministic(true))

		if err != nil {
			logger.Error("Failed to marshal placetypes", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	h := http.HandlerFunc(fn)
	return h, nil
}
