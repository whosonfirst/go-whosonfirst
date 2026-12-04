package server

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/aaronland/go-http/v5/route"
	"github.com/aaronland/go-http/v5/server"
)

// Run starts the derivatives server using the default flag set, parsed from the command line.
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

// RunWithOptions registers the derivatives HTTP handlers (GeoJSON, GeoJSON-LD, navPlace, select, SPR, SVG, WKT)
// and listens for requests using the server URI in opts. It blocks until the server stops.
func RunWithOptions(ctx context.Context, opts *RunOptions) error {

	// Derive run_options here...

	if opts.Verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	// First create a local copy of RunOptions that can't be
	// modified after the fact. 'run_options' is defined in vars.go

	v, err := opts.Clone()

	if err != nil {
		return fmt.Errorf("Failed to create local run options, %w", err)
	}

	run_options = v

	// START OF defer loading handlers (and all their dependencies) until they are actually routed to
	// in case we are running in a "serverless" environment like AWS Lambda

	route_handlers := map[string]route.RouteHandlerFunc{

		// Common handler things
		// "/robots.txt": robotsTxtHandlerFunc,

		// API/machine-readable
		run_options.URIs.GeoJSON:   geoJSONHandlerFunc,
		run_options.URIs.GeoJSONLD: geoJSONLDHandlerFunc,
		run_options.URIs.NavPlace:  navPlaceHandlerFunc,
		run_options.URIs.Select:    selectHandlerFunc,
		run_options.URIs.SPR:       sprHandlerFunc,
		run_options.URIs.SVG:       svgHandlerFunc,
		run_options.URIs.WKT:       wktHandlerFunc,
	}

	assign_handlers := func(handler_map map[string]route.RouteHandlerFunc, paths []string, handler_func route.RouteHandlerFunc) {

		for _, p := range paths {
			handler_map[p] = handler_func
		}
	}

	// API/machine-readable
	assign_handlers(route_handlers, run_options.URIs.GeoJSONAlt, geoJSONHandlerFunc)
	assign_handlers(route_handlers, run_options.URIs.GeoJSONLDAlt, geoJSONLDHandlerFunc)
	assign_handlers(route_handlers, run_options.URIs.NavPlaceAlt, navPlaceHandlerFunc)
	assign_handlers(route_handlers, run_options.URIs.SelectAlt, selectHandlerFunc)
	assign_handlers(route_handlers, run_options.URIs.SPRAlt, sprHandlerFunc)
	assign_handlers(route_handlers, run_options.URIs.SVGAlt, svgHandlerFunc)
	assign_handlers(route_handlers, run_options.URIs.WKTAlt, wktHandlerFunc)

	route_handler_opts := &route.RouteHandlerOptions{
		Handlers: route_handlers,
	}

	route_handler, err := route.RouteHandlerWithOptions(route_handler_opts)

	if err != nil {
		return fmt.Errorf("Failed to configure route handler, %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", route_handler)

	// END OF defer loading handlers (and all their dependencies) until they are actually routed to

	s, err := server.NewServer(ctx, run_options.ServerURI)

	if err != nil {
		return fmt.Errorf("Failed to create new server, %w", err)
	}

	go func() {
		for uri, h := range route_handlers {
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
