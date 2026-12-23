package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/whosonfirst/go-whosonfirst/v5/derivatives/http/api"
)

// geoJSONHandlerFunc returns the handler for GeoJSON requests, running the API setup first if necessary.
func geoJSONHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.GeoJSONHandlerOptions{
		Provider: prv,
	}

	h, err := api.GeoJSONHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}

// geoJSONLDHandlerFunc returns the handler for GeoJSON-LD requests, running the API setup first if necessary.
func geoJSONLDHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.GeoJSONLDHandlerOptions{
		Provider: prv,
	}

	h, err := api.GeoJSONLDHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}

// sprHandlerFunc returns the handler for standard places response (SPR) requests, running the API setup first if necessary.
func sprHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.SPRHandlerOptions{
		Provider: prv,
	}

	h, err := api.SPRHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}

// selectHandlerFunc returns the handler for select requests, which extract "properties." paths from a record,
// running the API setup first if necessary.
func selectHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	// Make this a config/flag
	select_pattern := `properties(?:.[a-zA-Z0-9-_]+){1,}`

	pat, err := regexp.Compile(select_pattern)

	if err != nil {
		slog.Error("Failed to compile select pattern", "pattern", select_pattern, "error", err)
		return nil, fmt.Errorf("Failed to compile select pattern (%s), %w", select_pattern, err)
	}

	opts := &api.SelectHandlerOptions{
		Pattern:  pat,
		Provider: prv,
	}

	h, err := api.SelectHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}

// navPlaceHandlerFunc returns the handler for IIIF navPlace requests, running the API setup first if necessary.
func navPlaceHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.NavPlaceHandlerOptions{
		Provider:    prv,
		MaxFeatures: run_options.NavPlaceMaxFeatures,
	}

	h, err := api.NavPlaceHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}

// svgHandlerFunc returns the handler for SVG requests, running the API setup first if necessary.
func svgHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	sz := api.DefaultSVGSizes()

	opts := &api.SVGHandlerOptions{
		Provider: prv,
		Sizes:    sz,
	}

	h, err := api.SVGHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}

// wktHandlerFunc returns the handler for WKT requests, running the API setup first if necessary.
func wktHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.WKTHandlerOptions{
		Provider: prv,
	}

	h, err := api.WKTHandler(opts)

	if err != nil {
		return nil, err
	}

	if cors_wrapper != nil {
		h = cors_wrapper.Handler(h)
	}

	return h, nil
}
