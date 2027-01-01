package app

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

	http_slog "github.com/aaronland/go-http/v5/slog"
	"github.com/goccy/go-graphviz"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
)

type indexTemplateVars struct {
	RecordPage bool
	External   bool
	Title      string
	Roots      []*Record
	Conflicts  []int64
}

type recordTemplateVars struct {
	RecordPage      bool
	External        bool
	Offset          int64
	Previous        int64
	Next            int64
	TrailingSlash   bool
	Children        []*Record
	ChildCount      int64
	Conflicts       []*graph.Record
	ID              int64
	Title           string
	Depth           int
	DepthMinus      int
	DepthPlus       int
	IncludeChildren bool
	ChildrenToggle  string
	ChildrenLabel   string
	SVG             template.HTML
	GeoJSON         string
}

func (app *App) handleReload(rsp http.ResponseWriter, req *http.Request) {

	if !app.reloading.CompareAndSwap(false, true) {
		http.Error(rsp, "Graph reload already in progress.", http.StatusConflict)
		return
	}
	defer app.reloading.Store(false)

	data, err := loadRecords(req.Context(), app.options)
	if err != nil {
		logger := http_slog.LoggerWithRequest(req, nil)
		logger.Error("Failed to reload graph", "error", err)
		http.Error(rsp, "Reload failed. The previous graph is still available. See the server log.", http.StatusInternalServerError)
		return
	}
	app.current.Store(data)
	target := "index"
	query := req.URL.Query()
	id, err := strconv.ParseInt(query.Get("id"), 10, 64)

	if err == nil && id >= 0 {
		query.Del("id")
		encoded := query.Encode()

		if encoded != "" {
			target = fmt.Sprintf("id/%d?%s", id, encoded)
		} else {
			target = fmt.Sprintf("id/%d", id)
		}
	}
	// Keep Location relative: http.Redirect would resolve it against the
	// stripped request path and lose the host application's mount point.
	rsp.Header().Set("Location", target)
	rsp.WriteHeader(http.StatusSeeOther)
}

func (app *App) handleIndex(rsp http.ResponseWriter, req *http.Request) {

	if req.Method == http.MethodHead {
		rsp.WriteHeader(http.StatusOK)
		return
	}

	query_id := strings.TrimSpace(req.URL.Query().Get("id"))
	if app.options.StartID > 0 && req.URL.Path == "/" && !req.URL.Query().Has("id") {
		query_id = strconv.FormatInt(app.options.StartID, 10)
	}

	if query_id != "" {
		id, err := strconv.ParseInt(query_id, 10, 64)

		if err != nil || id < 0 {
			http.Error(rsp, "Expected a nonnegative Who's On First ID.", http.StatusBadRequest)
			return
		}
		rsp.Header().Set("Location", fmt.Sprintf("id/%d", id))
		rsp.WriteHeader(http.StatusFound)
		return
	}

	roots := make([]*Record, 0)

	data := app.current.Load()
	for _, rec := range data.records {
		is_root := rec.ParentID == nil || *rec.ParentID < 0 || data.records[*rec.ParentID] == nil
		if app.options.IsRoot != nil {
			is_root = app.options.IsRoot(rec)
		}
		if is_root {
			roots = append(roots, rec)
		}
	}

	sort.Slice(roots, func(i, j int) bool {
		if roots[i].displayPlacetype() != roots[j].displayPlacetype() {
			return roots[i].displayPlacetype() < roots[j].displayPlacetype()
		}

		return roots[i].Name < roots[j].Name
	})

	vars := indexTemplateVars{
		External:  app.options.Database != nil,
		Title:     app.options.Title,
		Roots:     roots,
		Conflicts: slices.Sorted(maps.Keys(data.conflicts)),
	}

	rsp.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := app.templates.ExecuteTemplate(rsp, "index.html", vars)

	if err != nil {
		logger := http_slog.LoggerWithRequest(req, nil)
		logger.Error("Failed to render index template", "error", err)
	}
}

func (app *App) handleRecord(rsp http.ResponseWriter, req *http.Request) {

	id_str := req.PathValue("id")

	id, err := strconv.ParseInt(id_str, 10, 64)

	if err != nil || id < 0 {
		http.Error(rsp, fmt.Sprintf("invalid ID %q", id_str), http.StatusBadRequest)
		return
	}

	logger := http_slog.LoggerWithRequest(req, nil).With("id", id)
	depth := 2
	depth_str := req.URL.Query().Get("depth")

	if depth_str != "" {
		parsed, err := strconv.Atoi(depth_str)

		if err == nil && parsed >= 0 && parsed <= 10 {
			depth = parsed
		}
	}

	include_children := req.URL.Query().Get("children") == "true"

	var offset int64

	if req.URL.Query().Has("offset") {
		offset, err = strconv.ParseInt(req.URL.Query().Get("offset"), 10, 64)

		if err != nil || offset < 0 || offset%childPageSize != 0 {
			http.Error(rsp, "Invalid child page offset.", http.StatusBadRequest)
			return
		}
	}

	ctx := req.Context()
	data := app.current.Load().forRequest()
	vars := recordTemplateVars{
		RecordPage:      true,
		External:        app.options.Database != nil,
		TrailingSlash:   strings.HasSuffix(req.URL.Path, "/"),
		ID:              id,
		Depth:           depth,
		DepthMinus:      max(0, depth-1),
		DepthPlus:       min(10, depth+1),
		IncludeChildren: include_children,
	}

	dot, err := data.neighborhood(ctx, &vars, app.options.MaxChildNodes, offset)

	if err != nil {
		logger.Error("Failed to query graph", "error", err)
		http.Error(rsp, "Failed to query graph.", http.StatusInternalServerError)
		return
	}

	graph, err := graphviz.ParseBytes(dot)

	if err != nil {
		logger.Error("Failed to parse DOT", "error", err)
		http.Error(rsp, "Failed to parse DOT.", http.StatusInternalServerError)
		return
	}

	defer graph.Close()

	var svg_buf bytes.Buffer

	app.gv_mu.Lock()
	err = app.gv.Render(ctx, graph, graphviz.SVG, &svg_buf)
	app.gv_mu.Unlock()

	if err != nil {
		logger.Error("Failed to render SVG", "error", err)
		http.Error(rsp, "Failed to render SVG.", http.StatusInternalServerError)
		return
	}

	rec := data.records[id]
	title := fmt.Sprintf("%d", id)

	if rec != nil && rec.Name != "" {
		title = fmt.Sprintf("%d — %s", id, rec.Name)
	}

	children_toggle := "true"
	children_label := "Show children"

	if include_children {
		children_toggle = "false"
		children_label = "Hide children"
	}

	if rec != nil {
		if app.options.GeoJSONURI != "" {
			vars.GeoJSON = strings.ReplaceAll(app.options.GeoJSONURI, "{id}", strconv.FormatInt(id, 10))
		} else if data.reader != nil || data.index != nil {
			vars.GeoJSON = fmt.Sprintf("id/%d/geojson", id)
		}
	}

	vars.Title = title
	vars.ChildrenToggle = children_toggle
	vars.ChildrenLabel = children_label
	vars.SVG = template.HTML(svg_buf.String())

	if data.conflicts[id] && data.index != nil {
		vars.Conflicts = data.index.Records(id)
	}

	rsp.Header().Set("Content-Type", "text/html; charset=utf-8")

	err = app.templates.ExecuteTemplate(rsp, "record.html", vars)

	if err != nil {
		logger.Error("Failed to render record template", "error", err)
	}
}

func (app *App) handleGeoJSON(rsp http.ResponseWriter, req *http.Request) {

	id_str := req.PathValue("id")

	id, err := strconv.ParseInt(id_str, 10, 64)

	if err != nil || id < 0 {
		http.Error(rsp, fmt.Sprintf("invalid ID %q", id_str), http.StatusBadRequest)
		return
	}

	data := app.current.Load()
	body, err := data.readGeoJSON(req.Context(), id)

	if errors.Is(err, graph.ErrConflict) {
		http.Error(rsp, "Multiple conflicting records for this ID.", http.StatusConflict)
		return
	}
	if errors.Is(err, graph.ErrNotFound) {
		http.NotFound(rsp, req)
		return
	}

	if err != nil {
		logger := http_slog.LoggerWithRequest(req, nil)
		logger.Error("Failed to read raw GeoJSON", "id", id, "error", err)
		http.Error(rsp, "Failed to read raw GeoJSON.", http.StatusInternalServerError)
		return
	}
	if body == nil {
		http.NotFound(rsp, req)
		return
	}

	rsp.Header().Set("Content-Type", "application/geo+json; charset=utf-8")
	_, err = rsp.Write(body)
	if err != nil {
		logger := http_slog.LoggerWithRequest(req, nil)
		logger.Error("Failed to write raw GeoJSON", "id", id, "error", err)
	}
}
