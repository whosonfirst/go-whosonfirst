// Package app serves an interactive viewer for Who's On First relationship graphs.
package app

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/goccy/go-graphviz"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

//go:embed templates/*.html
var templates_fs embed.FS

//go:embed static
var static_fs embed.FS

const defaultMaxChildNodes = 10

// Options configures a viewer. Callbacks must treat records as read-only and
// may be called concurrently by multiple requests.
type Options struct {
	Database          graph.Database      // Borrowed, mutually exclusive with iterator inputs.
	FeatureReader     graph.FeatureReader // Defaults to Database if it supports feature reads.
	GeoJSONURI        string              // Host URL template containing {id}. Empty serves GeoJSON locally.
	Title             string
	IteratorURI       string // Defaults to repo://.
	Sources           []string
	StartID           int64              // A positive ID opens a record instead of the index.
	MaxChildNodes     int                // Zero selects the default of ten.
	PlacetypeProperty string             // Optional property name, without the properties prefix.
	IsRoot            func(*Record) bool // Selects index entries instead of local roots.
	StopAtParent      func(*Record) bool // Stops supplementary ancestor expansion at this record.
}

// App is an HTTP handler. Call Close after the server stops serving requests.
type App struct {
	current   atomic.Pointer[snapshot]
	reloading atomic.Bool
	options   Options
	mux       *http.ServeMux
	templates *template.Template
	gv        *graphviz.Graphviz
	gv_mu     sync.Mutex
}

// NewApp loads the initial graph without starting a browser or HTTP server.
func NewApp(ctx context.Context, opts Options) (*App, error) {

	if opts.Database != nil && (len(opts.Sources) != 0 || opts.IteratorURI != "") {
		return nil, fmt.Errorf("Specify a graph database or iterator sources, not both")
	}
	if opts.Database == nil && len(opts.Sources) == 0 {
		return nil, fmt.Errorf("Expected at least one graph source")
	}
	opts.Sources = slices.Clone(opts.Sources)
	if opts.GeoJSONURI != "" && !strings.Contains(opts.GeoJSONURI, "{id}") {
		return nil, fmt.Errorf("Expected {id} in GeoJSON URL %q", opts.GeoJSONURI)
	}
	if opts.IteratorURI == "" {
		opts.IteratorURI = "repo://"
	}
	if opts.Title == "" {
		opts.Title = "Who's On First graph"
	}
	if opts.MaxChildNodes < 0 {
		return nil, fmt.Errorf("Invalid maximum child count %d", opts.MaxChildNodes)
	}
	if opts.MaxChildNodes == 0 {
		opts.MaxChildNodes = defaultMaxChildNodes
	}

	data, err := loadRecords(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("Failed to load records, %w", err)
	}
	templates, err := template.ParseFS(templates_fs, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("Failed to parse HTML templates, %w", err)
	}
	gv, err := graphviz.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("Failed to initialize Graphviz, %w", err)
	}

	app := &App{options: opts, templates: templates, gv: gv}
	app.current.Store(data)
	app.mux = app.routes()
	return app, nil
}

func (app *App) ServeHTTP(rsp http.ResponseWriter, req *http.Request) {

	app.mux.ServeHTTP(rsp, req)
}

// Close releases the viewer's Graphviz resources.
func (app *App) Close() error {

	return app.gv.Close()
}

func (app *App) routes() *http.ServeMux {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", app.handleIndex)
	mux.HandleFunc("GET /index", app.handleIndex)
	mux.HandleFunc("GET /id/{id}", app.handleRecord)
	mux.HandleFunc("GET /id/{id}/{$}", app.handleRecord)
	if app.options.GeoJSONURI == "" {
		mux.HandleFunc("GET /id/{id}/geojson", app.handleGeoJSON)
	}
	if app.options.Database == nil {
		protection := http.NewCrossOriginProtection()
		reload_handler := http.HandlerFunc(app.handleReload)
		mux.Handle("POST /reload", protection.Handler(reload_handler))
	}
	mux.Handle("/static/", http.FileServer(http.FS(static_fs)))
	return mux
}
