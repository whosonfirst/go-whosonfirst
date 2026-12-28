package api

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/whosonfirst/go-whosonfirst/v5/spatial/query"
)

// DefaultMaxRequestBodyBytes is the default maximum size (10 MiB) of a request body read by SpatialQueryFromRequestWithLimit.
const DefaultMaxRequestBodyBytes int64 = 10 << 20

// SpatialQueryFromRequest decodes the JSON body of "req" in to a query.SpatialQuery using DefaultMaxRequestBodyBytes
// as the body size limit. See SpatialQueryFromRequestWithLimit.
func SpatialQueryFromRequest(req *http.Request) (*query.SpatialQuery, error) {
	return SpatialQueryFromRequestWithLimit(nil, req, DefaultMaxRequestBodyBytes)
}

// SpatialQueryFromRequestWithLimit decodes the JSON body of "req" in to a query.SpatialQuery. At most "max_bytes"
// bytes of the body are read; a value of 0 uses DefaultMaxRequestBodyBytes and a negative value disables the limit.
// "rsp" may be nil. It returns an error wrapping *http.MaxBytesError if the limit is exceeded, or if the body can not
// be decoded, is JSON null or the query has no geometry.
func SpatialQueryFromRequestWithLimit(rsp http.ResponseWriter, req *http.Request, max_bytes int64) (*query.SpatialQuery, error) {

	var q *query.SpatialQuery

	err := json.UnmarshalRead(limitRequestBody(rsp, req, max_bytes), &q)

	if err != nil {
		return nil, fmt.Errorf("Failed to decode query, %w", err)
	}

	if q == nil || q.Geometry == nil {
		return nil, fmt.Errorf("Query is missing geometry")
	}

	return q, nil
}

// limitRequestBody returns the body of "req" limited to "max_bytes" bytes. A value of 0 uses
// DefaultMaxRequestBodyBytes and a negative value disables the limit.
func limitRequestBody(rsp http.ResponseWriter, req *http.Request, max_bytes int64) io.ReadCloser {

	if max_bytes == 0 {
		max_bytes = DefaultMaxRequestBodyBytes
	}

	if max_bytes < 0 {
		return req.Body
	}

	return http.MaxBytesReader(rsp, req.Body, max_bytes)
}

// StatusCodeForQueryError returns http.StatusRequestEntityTooLarge if "err" was caused by a request body exceeding
// the size limit and http.StatusBadRequest otherwise.
func StatusCodeForQueryError(err error) int {

	var max_err *http.MaxBytesError

	if errors.As(err, &max_err) {
		return http.StatusRequestEntityTooLarge
	}

	return http.StatusBadRequest
}
