package server

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	_ "github.com/whosonfirst/go-whosonfirst/v5/app/spelunker"

	"github.com/aaronland/go-http/v5/altcha"
	"github.com/aaronland/go-http/v5/route"
	"github.com/aaronland/go-http/v5/server"
)

// Run starts the Spelunker web application using the default flag set, parsed from the command line.
func Run(ctx context.Context) error {
	fs := DefaultFlagSet()
	return RunWithFlagSet(ctx, fs)
}

// RunWithFlagSet derives a RunOptions from fs and calls RunWithOptions.
func RunWithFlagSet(ctx context.Context, fs *flag.FlagSet) error {

	opts, err := RunOptionsFromFlagSet(ctx, fs)

	if err != nil {
		return fmt.Errorf("Failed to derive run options from flagset, %w", err)
	}

	return RunWithOptions(ctx, opts)
}

// RunWithOptions registers the Spelunker web, API and static asset handlers and listens for requests using
// the server URI in opts. Handlers are initialized when first requested. It blocks until the server stops.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	// First create a local copy of RunOptions that can't be
	// modified after the fact. 'run_options' is defined in vars.go

	v, err := opts.Clone()

	if err != nil {
		return fmt.Errorf("Failed to create local run options, %w", err)
	}

	run_options = v

	if run_options.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose (debug) logging enabled")
	}

	// To do: Add/consult "is enabled" flags

	// START OF defer loading handlers (and all their dependencies) until they are actually routed to
	// in case we are running in a "serverless" environment like AWS Lambda

	path_urisjs, err := url.JoinPath(run_options.URIs.Static, "/javascript/whosonfirst.spelunker.uris.js")

	if err != nil {
		return fmt.Errorf("Failed to construct path for whosonfirst.spelunker.uris.js, %w", err)
	}

	altcha_uri := run_options.AltchaURI

	if altcha_uri == "" {
		altcha_uri = "null://"
	}

	altcha_uri, err = deriveAltchaURI(ctx, altcha_uri, run_options.AltchaSecretURI, run_options.AltchaSessionSecretURI)

	if err != nil {
		return fmt.Errorf("Failed to derive ALTCHA URI, %w", err)
	}

	gate, err := altcha.NewGate(ctx, altcha_uri)

	if err != nil {
		return fmt.Errorf("Failed to create ALTCHA gate, %w", err)
	}

	// Handlers wrapped in gated() require a session from the gate.
	gated := func(next route.RouteHandlerFunc) route.RouteHandlerFunc {
		return gatedHandlerFunc(gate, next)
	}

	mux_handlers := map[string]route.RouteHandlerFunc{

		// Common handler things
		"/robots.txt": robotsTxtHandlerFunc,

		// Map tile handler/config stuff is dealth with below

		// WWW/human-readable
		run_options.URIs.Placetypes:   gated(placetypesHandlerFunc),
		run_options.URIs.Placetype:    gated(hasPlacetypeHandlerFunc),
		run_options.URIs.Concordances: gated(concordancesHandlerFunc),
		// Single whole-segment wildcard handles Flickr-style ns, ns:pred, and ns:pred=value under net/http.ServeMux.
		"/concordances/{concordance}": gated(hasConcordanceHandlerFunc),
		run_options.URIs.Recent:       gated(recentHandlerFunc),
		run_options.URIs.NullIsland:   gated(nullIslandHandlerFunc),
		run_options.URIs.Descendants:  gated(descendantsHandlerFunc),
		run_options.URIs.Id:           gated(idHandlerFunc),
		run_options.URIs.Search:       gated(searchHandlerFunc),
		run_options.URIs.About:        gated(aboutHandlerFunc),
		run_options.URIs.Index:        gated(indexHandlerFunc),
		run_options.URIs.OpenSearch:   openSearchHandlerFunc,

		// Static assets
		run_options.URIs.Static: staticHandlerFunc,
		// Run-time static assets
		path_urisjs: urisJSHandlerFunc,

		// API/machine-readable
		"/concordances/{concordance}/facets": gated(hasConcordanceFacetedHandlerFunc),
		run_options.URIs.DescendantsFaceted:  gated(descendantsFacetedHandlerFunc),
		run_options.URIs.FindingAid:          findingAidHandlerFunc,
		run_options.URIs.GeoJSON:             geoJSONHandlerFunc,
		run_options.URIs.GeoJSONLD:           geoJSONLDHandlerFunc,
		run_options.URIs.NavPlace:            navPlaceHandlerFunc,
		run_options.URIs.NullIslandFaceted:   gated(nullIslandFacetedHandlerFunc),
		run_options.URIs.PlacetypeFaceted:    gated(placetypeFacetedHandlerFunc),
		run_options.URIs.RecentFaceted:       gated(recentFacetedHandlerFunc),
		run_options.URIs.SearchFaceted:       gated(searchFacetedHandlerFunc),
		run_options.URIs.Select:              selectHandlerFunc,
		run_options.URIs.SPR:                 sprHandlerFunc,
		run_options.URIs.SVG:                 svgHandlerFunc,
		run_options.URIs.WKT:                 wktHandlerFunc,
	}

	map_cfg_handler, map_tile_handler, map_tile_url, err := mapConfigHandlers(ctx)

	if err != nil {
		return fmt.Errorf("Failed to derive map config handlers, %w", err)
	}

	mux_handlers["/maps.json"] = func(ctx context.Context) (http.Handler, error) {
		return map_cfg_handler, nil
	}

	if map_tile_handler != nil {
		mux_handlers[map_tile_url] = func(ctx context.Context) (http.Handler, error) {
			return map_tile_handler, nil
		}
	}

	assign_handlers := func(handler_map map[string]route.RouteHandlerFunc, paths []string, handler_func route.RouteHandlerFunc) {

		for _, p := range paths {
			handler_map[p] = handler_func
		}
	}

	assign_handlers(mux_handlers, run_options.URIs.IdAlt, gated(idHandlerFunc))
	assign_handlers(mux_handlers, run_options.URIs.DescendantsAlt, gated(descendantsHandlerFunc))

	// API/machine-readable
	assign_handlers(mux_handlers, run_options.URIs.GeoJSONAlt, geoJSONHandlerFunc)
	assign_handlers(mux_handlers, run_options.URIs.GeoJSONLDAlt, geoJSONLDHandlerFunc)
	assign_handlers(mux_handlers, run_options.URIs.NavPlaceAlt, navPlaceHandlerFunc)
	assign_handlers(mux_handlers, run_options.URIs.SelectAlt, selectHandlerFunc)
	assign_handlers(mux_handlers, run_options.URIs.RecentAlt, gated(recentHandlerFunc))
	assign_handlers(mux_handlers, run_options.URIs.SPRAlt, sprHandlerFunc)
	assign_handlers(mux_handlers, run_options.URIs.SVGAlt, svgHandlerFunc)
	assign_handlers(mux_handlers, run_options.URIs.WKTAlt, wktHandlerFunc)

	route_handler_opts := &route.RouteHandlerOptions{
		Handlers: mux_handlers,
	}

	route_handler, err := route.RouteHandlerWithOptions(route_handler_opts)

	if err != nil {
		return fmt.Errorf("Failed to configure route handler, %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle(gate.Prefix(), gate.Handler())
	mux.Handle("/", route_handler)

	// END OF defer loading handlers (and all their dependencies) until they are actually routed to

	s, err := server.NewServer(ctx, run_options.ServerURI)

	if err != nil {
		return fmt.Errorf("Failed to create new server, %w", err)
	}

	go func() {
		for uri, h := range mux_handlers {
			slog.Debug("Enable handler", "uri", uri, "handler", fmt.Sprintf("%T", h))
		}
	}()

	slog.Info("Listening for requests", "address", s.Address())
	err = s.ListenAndServe(ctx, mux)

	if err != nil {
		return fmt.Errorf("Failed to start server, %w", err)
	}

	return nil
}
