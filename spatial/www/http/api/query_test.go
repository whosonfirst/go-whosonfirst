package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	spatial_app "github.com/whosonfirst/go-whosonfirst/v5/spatial/application"
)

const testQuery = `{"geometry":{"type":"Point","coordinates":[-122.4,37.6]}}`

func TestPointInPolygonTileHandlerBodyLimit(t *testing.T) {

	handler, err := PointInPolygonTileHandler(&spatial_app.SpatialApplication{}, &PointInPolygonTileHandlerOptions{MaxRequestBodyBytes: 10})

	if err != nil {
		t.Fatalf("Failed to create handler, %v", err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("POST", "/", strings.NewReader(testQuery)))

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("Expected status %d, got %d", http.StatusRequestEntityTooLarge, rec.Code)
	}
}

func TestSpatialQueryFromRequestWithLimit(t *testing.T) {

	tests := []struct {
		name    string
		body    string
		limit   int64
		wantErr bool
		status  int
	}{
		{"within limit", testQuery, int64(len(testQuery)), false, 0},
		{"over limit", testQuery, 10, true, http.StatusRequestEntityTooLarge},
		{"default limit", testQuery, 0, false, 0},
		{"unlimited", testQuery, -1, false, 0},
		{"null body", "null", 0, true, http.StatusBadRequest},
		{"no geometry", "{}", 0, true, http.StatusBadRequest},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			req := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			q, err := SpatialQueryFromRequestWithLimit(httptest.NewRecorder(), req, tc.limit)

			if tc.wantErr {

				if err == nil {
					t.Fatalf("Expected error")
				}

				if status := StatusCodeForQueryError(err); status != tc.status {
					t.Fatalf("Expected status %d, got %d (%v)", tc.status, status, err)
				}

				return
			}

			if err != nil {
				t.Fatalf("Unexpected error, %v", err)
			}

			if q == nil || q.Geometry == nil {
				t.Fatalf("Missing geometry")
			}
		})
	}
}
