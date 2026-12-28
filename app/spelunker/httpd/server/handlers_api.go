package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"

	derivatives_api "github.com/whosonfirst/go-whosonfirst/v5/derivatives/http/api"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker/http/api"
)

// findingAidHandlerFunc returns the finding aid handler, running the API setup first if necessary.
func findingAidHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.FindingAidHandlerOptions{
		Spelunker: sp,
	}

	h, err := api.FindingAidHandler(opts)

	if err != nil {
		return nil, err
	}

	return cors_wrapper.Handler(h), nil
}

// geoJSONHandlerFunc returns the GeoJSON handler, running the API setup first if necessary.
func geoJSONHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &derivatives_api.GeoJSONHandlerOptions{
		Provider: pr,
	}

	h, err := derivatives_api.GeoJSONHandler(opts)

	if err != nil {
		return nil, err
	}

	return cors_wrapper.Handler(h), nil
}

// geoJSONLDHandlerFunc returns the GeoJSON-LD handler, running the API setup first if necessary.
func geoJSONLDHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &derivatives_api.GeoJSONLDHandlerOptions{
		Provider: pr,
	}

	h, err := derivatives_api.GeoJSONLDHandler(opts)

	if err != nil {
		return nil, err
	}

	return cors_wrapper.Handler(h), nil
}

// sprHandlerFunc returns the standard places response (SPR) handler, running the API setup first if necessary.
func sprHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &derivatives_api.SPRHandlerOptions{
		Provider: pr,
	}

	h, err := derivatives_api.SPRHandler(opts)

	if err != nil {
		return nil, err
	}

	return cors_wrapper.Handler(h), nil
}

// selectHandlerFunc returns the select handler, which extracts "properties." paths from a record,
// running the API setup first if necessary.
func selectHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	// Make this a config/flag
	select_pattern := derivatives_api.DefaultSelectPattern

	pat, err := regexp.Compile(select_pattern)

	if err != nil {
		slog.Error("Failed to compile select pattern", "pattern", select_pattern, "error", err)
		return nil, fmt.Errorf("Failed to compile select pattern (%s), %w", select_pattern, err)
	}

	opts := &derivatives_api.SelectHandlerOptions{
		Pattern:  pat,
		Provider: pr,
	}

	h, err := derivatives_api.SelectHandler(opts)

	if err != nil {
		return nil, err
	}

	return cors_wrapper.Handler(h), nil
}

// navPlaceHandlerFunc returns the IIIF navPlace handler, allowing up to 10 features per request,
// running the API setup first if necessary.
func navPlaceHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &derivatives_api.NavPlaceHandlerOptions{
		Provider:    pr,
		MaxFeatures: 10,
	}

	h, err := derivatives_api.NavPlaceHandler(opts)

	if err != nil {
		return nil, err
	}

	return cors_wrapper.Handler(h), nil
}

// svgHandlerFunc returns the SVG handler, running the API setup first if necessary.
func svgHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	sz := derivatives_api.DefaultSVGSizes()

	opts := &derivatives_api.SVGHandlerOptions{
		Provider: pr,
		Sizes:    sz,
	}

	return derivatives_api.SVGHandler(opts)
}

// wktHandlerFunc returns the WKT handler, running the API setup first if necessary.
func wktHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &derivatives_api.WKTHandlerOptions{
		Provider: pr,
	}

	return derivatives_api.WKTHandler(opts)
}

// descendantsFacetedHandlerFunc returns the handler for descendant facets, running the API setup first if necessary.
func descendantsFacetedHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.DescendantsFacetedHandlerOptions{
		Spelunker: sp,
		// Authenticator: authenticator,
	}

	return api.DescendantsFacetedHandler(opts)
}

// placetypeFacetedHandlerFunc returns the handler for placetype facets, running the API setup first if necessary.
func placetypeFacetedHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.PlacetypeFacetedHandlerOptions{
		Spelunker: sp,
		// Authenticator: authenticator,
	}

	return api.PlacetypeFacetedHandler(opts)
}

// recentFacetedHandlerFunc returns the handler for recently updated record facets, running the API setup first if necessary.
func recentFacetedHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.RecentFacetedHandlerOptions{
		Spelunker: sp,
		// Authenticator: authenticator,
	}

	return api.RecentFacetedHandler(opts)
}

// hasConcordanceFacetedHandlerFunc returns the handler for concordance facets, running the API setup first if necessary.
func hasConcordanceFacetedHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.HasConcordanceFacetedHandlerOptions{
		Spelunker: sp,
		// Authenticator: authenticator,
	}

	return api.HasConcordanceFacetedHandler(opts)
}

// searchFacetedHandlerFunc returns the handler for search result facets, running the API setup first if necessary.
func searchFacetedHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.SearchFacetedHandlerOptions{
		Spelunker: sp,
		// Authenticator: authenticator,
	}

	return api.SearchFacetedHandler(opts)
}

// nullIslandFacetedHandlerFunc returns the handler for "null island" record facets, running the API setup first if necessary.
func nullIslandFacetedHandlerFunc(ctx context.Context) (http.Handler, error) {

	setupAPIOnce.Do(setupAPI)

	if setupAPIError != nil {
		slog.Error("Failed to set up common configuration", "error", setupAPIError)
		return nil, fmt.Errorf("Failed to set up common configuration, %w", setupAPIError)
	}

	opts := &api.NullIslandFacetedHandlerOptions{
		Spelunker: sp,
		// Authenticator: authenticator,
	}

	return api.NullIslandFacetedHandler(opts)
}
