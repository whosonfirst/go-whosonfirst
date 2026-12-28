package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/derivatives"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

type testProvider struct {
	derivatives.Provider
	body string
}

type testBody struct {
	*strings.Reader
}

func (testBody) Close() error {
	return nil
}

func (p *testProvider) GetFeature(ctx context.Context, id int64, args *uri.URIArgs) (io.ReadSeekCloser, error) {
	return testBody{strings.NewReader(p.body)}, nil
}

type missingProvider struct {
	derivatives.Provider
}

// GetFeature returns a record for ID 1 and fails for every other ID.
func (missingProvider) GetFeature(ctx context.Context, id int64, args *uri.URIArgs) (io.ReadSeekCloser, error) {

	if id != 1 {
		return nil, fmt.Errorf("Not found")
	}

	return testBody{strings.NewReader(`{}`)}, nil
}

func TestNavPlaceHandlerLateFailure(t *testing.T) {

	handler, err := NavPlaceHandler(&NavPlaceHandlerOptions{Provider: missingProvider{}, MaxFeatures: 5})

	if err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?id=1,2", nil))

	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "FeatureCollection") {
		t.Fatalf("Unexpected response, %d %s", rec.Code, rec.Body.String())
	}
}

func TestDefaultSelectPattern(t *testing.T) {

	pat := regexp.MustCompile(DefaultSelectPattern)

	tests := map[string]bool{
		"properties.wof:name":                      true,
		"properties.wof:hierarchy.#.country_id":    true,
		"properties.name:fra_x_preferred.0":        true,
		"properties":                               false,
		"geometry.properties.x":                    false,
		"[properties.wof:id,properties.wof:id]":    false,
		"properties.wof:id|@this":                  false,
		"properties.wof:id,geometry":               false,
		`properties.wof:hierarchy.#(country_id>0)`: false,
	}

	for path, expected := range tests {

		if pat.MatchString(path) != expected {
			t.Errorf("Expected match for '%s' to be %t", path, expected)
		}
	}
}

func TestHandlersWithBadInput(t *testing.T) {

	prv := &testProvider{
		body: `{"type":"Feature","properties":{"wof:id":1,"wof:placetype":"locality"},"geometry":null}`,
	}

	wkt_handler, err := WKTHandler(&WKTHandlerOptions{Provider: prv})

	if err != nil {
		t.Fatalf("Failed to create WKT handler, %v", err)
	}

	svg_handler, err := SVGHandler(&SVGHandlerOptions{Provider: prv, Sizes: DefaultSVGSizes()})

	if err != nil {
		t.Fatalf("Failed to create SVG handler, %v", err)
	}

	tests := []struct {
		handler http.Handler
		url     string
		status  int
	}{
		{wkt_handler, "/?id=1", http.StatusNotFound},
		{svg_handler, "/?id=1&size=%ff", http.StatusBadRequest},
		{svg_handler, "/?id=1", http.StatusInternalServerError},
	}

	for _, test := range tests {

		rec := httptest.NewRecorder()
		test.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, test.url, nil))

		if rec.Code != test.status {
			t.Fatalf("Unexpected status for %s, %d (%s)", test.url, rec.Code, rec.Body.String())
		}
	}
}
