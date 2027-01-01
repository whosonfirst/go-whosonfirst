package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph"
	"github.com/whosonfirst/go-whosonfirst/v5/x/graph/memory"
	"github.com/whosonfirst/go-whosonfirst/v5/parquet"
)

func TestDatabaseViewer(t *testing.T) {

	g := graph.New()

	for id := 1; id <= childPageSize+1; id++ {
		body := fmt.Appendf(nil, `{"properties":{"wof:id":%d,"wof:parent_id":0,"wof:name":"Child %d"}}`, id, id)
		_, err := g.Add("test", "", body)

		if err != nil {
			t.Fatal(err)
		}
	}

	_, err := g.Add("test", "", []byte(`{"properties":{"wof:id":0,"wof:name":"Earth","wof:superseded_by":[999]}}`))

	if err != nil {
		t.Fatal(err)
	}

	db := memory.NewDatabase(g)
	_, err = NewApp(t.Context(), Options{Database: db, Sources: []string{"test"}})

	if err == nil {
		t.Fatal("Accepted database and sources together")
	}

	viewer, err := NewApp(t.Context(), Options{Database: db})

	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()

	request := func(method, path string, status int) string {
		t.Helper()
		rsp := httptest.NewRecorder()
		viewer.ServeHTTP(rsp, httptest.NewRequest(method, path, nil))

		if rsp.Code != status {
			t.Fatalf("%s: got %d, expected %d", path, rsp.Code, status)
		}

		return rsp.Body.String()
	}

	index := request("GET", "/", 200)

	if strings.Contains(index, "Reload graph") || strings.Contains(index, "Top-Level Records") {
		t.Fatal("A borrowed database should not be enumerated or reloaded")
	}

	request("POST", "/reload", 404)
	request("GET", "/id/0/geojson", 404)
	request("GET", "/id/0?children=true&offset=-1", 400)
	first := request("GET", "/id/0?children=true", 200)
	last := request("GET", "/id/0?children=true&offset=100", 200)

	if strings.Count(first, `<li><a href="id/`) != childPageSize || !strings.Contains(first, "offset=100") || strings.Contains(first, "Child 101") {
		t.Fatal("Expected only the first child page")
	}

	if !strings.Contains(last, "Child 101") || !strings.Contains(last, "Previous") || !strings.Contains(last, "Earth") || !strings.Contains(last, "999") {
		t.Fatal("Missing final page, center or unresolved neighbor")
	}

	if len(viewer.current.Load().records) != 0 {
		t.Fatal("Retained the request's neighborhood")
	}
}

func TestLargeFeatureSidebar(t *testing.T) {

	repo := t.TempDir()
	writeFeature(t, repo, 1, -1)
	coords := strings.Repeat("[-73,45],", 30000) + "[-72,46]"
	body := `{"type":"Feature","properties":{"wof:id":1,"example:note":"Keep this property"},"geometry":{"type":"LineString","coordinates":[` + coords + `]}}`
	err := os.WriteFile(filepath.Join(repo, "data", "1.geojson"), []byte(body), 0600)

	if err != nil {
		t.Fatal(err)
	}

	viewer, err := NewApp(t.Context(), Options{Sources: []string{repo}})

	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()

	page := httptest.NewRecorder()
	viewer.ServeHTTP(page, httptest.NewRequest("GET", "/id/1", nil))
	content := page.Body.String()

	if page.Code != 200 || len(content) >= len(coords) || !strings.Contains(content, `href="id/1/geojson"`) ||
		strings.Contains(content, "Keep this property") {
		t.Fatal("Expected deferred properties and geometry")
	}

	feature := httptest.NewRecorder()
	viewer.ServeHTTP(feature, httptest.NewRequest("GET", "/id/1/geojson", nil))
	if feature.Code != 200 || feature.Body.String() != body {
		t.Fatal("Expected original feature data")
	}

	for _, route := range []string{"/raw/1", "/id/1/geometry", "/id/1/properties"} {
		rsp := httptest.NewRecorder()
		viewer.ServeHTTP(rsp, httptest.NewRequest("GET", route, nil))
		if rsp.Code != 404 {
			t.Errorf("Unexpected endpoint %s: %d", route, rsp.Code)
		}
	}
}

func TestHostedGeoJSON(t *testing.T) {

	repo := t.TempDir()
	writeFeature(t, repo, 1, -1)
	viewer, err := NewApp(t.Context(), Options{Sources: []string{repo}, GeoJSONURI: "/places/{id}/geojson"})

	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()

	page := httptest.NewRecorder()
	viewer.ServeHTTP(page, httptest.NewRequest("GET", "/id/1/", nil))
	content := page.Body.String()
	if !strings.Contains(content, `href="/places/1/geojson"`) {
		t.Fatal("Expected configured host URL")
	}

	rsp := httptest.NewRecorder()
	viewer.ServeHTTP(rsp, httptest.NewRequest("GET", "/id/1/geojson", nil))
	if rsp.Code != 404 {
		t.Errorf("Unexpected local GeoJSON endpoint: %d", rsp.Code)
	}
}

func TestParquetGeoJSON(t *testing.T) {

	path := filepath.Join(t.TempDir(), "places.parquet")
	wr, err := parquet.NewWriter(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	const feature = `{"type":"Feature","properties":{"wof:id":42,"wof:name":"Example","wof:placetype":"venue","wof:repo":"example","src:geom":"test"},"geometry":{"type":"Point","coordinates":[-73,45]}}`
	_, err = parquet.WriteFromReader(wr, strings.NewReader(feature))
	close_err := wr.Close()
	if err != nil || close_err != nil {
		t.Fatalf("Failed to write fixture: %v, close: %v", err, close_err)
	}

	viewer, err := NewApp(t.Context(), Options{IteratorURI: "parquet://", Sources: []string{path}})
	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()

	for _, route := range []string{"/id/42/geojson", "/id/42"} {
		rsp := httptest.NewRecorder()
		viewer.ServeHTTP(rsp, httptest.NewRequest("GET", route, nil))
		body := rsp.Body.String()
		if route == "/id/42" {
			if rsp.Code != 200 || !strings.Contains(body, `href="id/42/geojson"`) || strings.Contains(body, "src:geom") {
				t.Fatal("Expected deferred Parquet feature")
			}
			continue
		}
		if rsp.Code != http.StatusOK || gjson.Get(body, "properties.wof:id").Int() != 42 ||
			gjson.Get(body, "geometry.type").String() != "Point" || gjson.Get(body, "geometry.coordinates.0").Float() != -73 {
			t.Fatalf("%s: expected feature 42 with point geometry, got %.200s", route, body)
		}
	}
}

func writeFeature(t *testing.T, source string, id, parent int) {

	t.Helper()
	dir := filepath.Join(source, "data")
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"type":"Feature","id":%d,"properties":{"wof:id":%d,"wof:name":"Feature %d","wof:parent_id":%d},"geometry":null}`, id, id, id, parent)
	err = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.geojson", id)), []byte(body), 0600)
	if err != nil {
		t.Fatal(err)
	}
}

func TestViewer(t *testing.T) {

	repo := t.TempDir()
	writeFeature(t, repo, 0, -1)
	for i := 1; i <= defaultMaxChildNodes; i++ {
		writeFeature(t, repo, i, 0)
	}
	app, err := NewApp(t.Context(), Options{Sources: []string{repo}})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	request := func(method, path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != status {
			t.Fatalf("%s %s: got %d: %.300s", method, path, w.Code, w.Body.String())
		}
		return w
	}
	index := request("GET", "/", 200).Body.String()
	if !strings.Contains(index, `name="id"`) || !strings.Contains(index, `action="reload"`) || !strings.Contains(index, `href="id/0"`) {
		t.Fatal("Missing index navigation")
	}
	if request("GET", "/index?id=0", 302).Header().Get("Location") != "id/0" {
		t.Fatal("Startup ID overrode navigation")
	}
	const path = "/id/0?children=true&depth=1"
	const reload = "/reload?id=0&depth=1&children=true"
	page := request("GET", path, 200).Body.String()
	if !strings.Contains(page, `action="reload?id=0&amp;depth=1&amp;children=true"`) || !strings.Contains(page, "Feature 10") || strings.Contains(page, `class="children"`) {
		t.Fatal("Expected child nodes and a reload form preserving the view")
	}
	writeFeature(t, repo, defaultMaxChildNodes+1, 0)
	request("GET", "/reload", http.StatusMethodNotAllowed)
	redirect := request("POST", reload, http.StatusSeeOther)
	if redirect.Header().Get("Location") != strings.TrimPrefix(path, "/") {
		t.Fatalf("Lost view: %s", redirect.Header().Get("Location"))
	}
	page = request("GET", path, 200).Body.String()
	nodes := strings.Index(page, `id="graph-pane"`)
	children := strings.Index(page, `class="children"`)
	sidebar := strings.Index(page, `class="sidebar"`)
	if nodes < 0 || children <= nodes || sidebar <= children {
		t.Fatal("Expected the child list between the graph and sidebar")
	}
	if strings.Count(page, `<li><a href="id/`) != defaultMaxChildNodes+1 || strings.Contains(page, `xlink:href="id/10"`) {
		t.Fatal("Expected linked children instead of child nodes")
	}
	if strings.Contains(request("GET", "/id/0", 200).Body.String(), `class="children"`) {
		t.Fatal("Child list visible without requesting children")
	}
	previous := app.current.Load()
	err = os.WriteFile(filepath.Join(repo, "data", "99.geojson"), []byte("{"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	request("POST", reload, 500)
	if app.current.Load() != previous {
		t.Fatal("Failed reload replaced the working graph")
	}
}

func TestDuplicateChildren(t *testing.T) {

	a, b := t.TempDir(), t.TempDir()
	writeFeature(t, a, 1, 0)
	writeFeature(t, b, 1, 0)
	writeFeature(t, a, 2, 0)
	writeFeature(t, b, 2, 1)
	data, err := loadRecords(t.Context(), Options{IteratorURI: "repo://", Sources: []string{a, b}})
	if err != nil {
		t.Fatal(err)
	}

	children, err := data.db.GetChildren(t.Context(), 0, graph.Page{Limit: 10})

	if err != nil {
		t.Fatal(err)
	}

	count, err := data.db.CountChildren(t.Context(), 1)

	if err != nil || len(children) != 1 || children[0].ID != 1 || count != 0 || !data.conflicts[2] || data.records[2] != nil {
		t.Fatal("Duplicate documents created ambiguous or repeated child edges")
	}

	visible, err := data.visibleIDs(t.Context(), 1, 1, nil)

	if err != nil || !visible[0] {
		t.Fatal("Lost parent ID zero")
	}
}

func TestMountedViewer(t *testing.T) {

	repo := t.TempDir()
	writeFeature(t, repo, 1, -1)
	writeFeature(t, repo, 2, 1)
	writeFeature(t, repo, 3, 2)
	writeFeature(t, repo, 4, 2)
	path := filepath.Join(repo, "data", "2.geojson")
	err := os.WriteFile(path, []byte(`{"properties":{"wof:id":2,"wof:parent_id":1,"wof:placetype":"venue","example:kind":"station"}}`), 0600)
	if err != nil {
		t.Fatal(err)
	}
	opts := Options{
		Sources: []string{repo}, StartID: 3, MaxChildNodes: 1,
		PlacetypeProperty: "example:kind",
		IsRoot:            func(rec *Record) bool { return rec.PreferredPlacetype == "station" },
		StopAtParent:      func(rec *Record) bool { return rec.ID == 2 },
	}
	viewer, err := NewApp(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()
	mux := http.NewServeMux()
	mux.Handle("/graph/", http.StripPrefix("/graph", viewer))
	request := func(method, path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		rsp := httptest.NewRecorder()
		mux.ServeHTTP(rsp, httptest.NewRequest(method, "/graph/"+path, nil))
		if rsp.Code != status {
			t.Fatalf("%s: got %d, expected %d", path, rsp.Code, status)
		}
		return rsp
	}
	if request("GET", "", 302).Header().Get("Location") != "id/3" {
		t.Fatal("Startup redirect escaped the mount")
	}
	index := request("GET", "index", 200).Body.String()
	if !strings.Contains(index, "(station)") || strings.Contains(index, "Feature 1") {
		t.Fatal("Custom index selection failed")
	}
	page := request("GET", "id/3?depth=1", 200).Body.String()
	for _, fragment := range []string{`<base href="../">`, `href="id/2"`, `href="id/3/geojson"`, `src="static/leaflet/leaflet.js"`, "station (venue)"} {
		if !strings.Contains(page, fragment) {
			t.Errorf("Missing %s", fragment)
		}
	}
	if strings.Contains(page, "Feature 1") {
		t.Error("Supplementary traversal crossed the configured boundary")
	}
	if !strings.Contains(request("GET", "id/2?children=true", 200).Body.String(), `class="children"`) {
		t.Error("Custom child limit was ignored")
	}
	request("GET", "static/viewer.css", 200)
	if gjson.Get(request("GET", "id/3/geojson", 200).Body.String(), "geometry").Raw != "null" {
		t.Fatal("Expected a null geometry")
	}
	if request("POST", "reload", 303).Header().Get("Location") != "index" {
		t.Fatal("Reload redirect escaped the mount")
	}
}

func TestReloadSecurityAndRedirect(t *testing.T) {

	repo := t.TempDir()
	writeFeature(t, repo, 1, -1)
	ctx := t.Context()
	viewer, err := NewApp(ctx, Options{Sources: []string{repo}})

	if err != nil {
		t.Fatal(err)
	}
	defer viewer.Close()

	cross_req := httptest.NewRequest("POST", "http://localhost/reload", nil)
	cross_req.Header.Set("Origin", "https://evil.example")
	cross_rsp := httptest.NewRecorder()
	viewer.ServeHTTP(cross_rsp, cross_req)

	if cross_rsp.Code != http.StatusForbidden {
		t.Fatalf("Expected cross-origin reload to be forbidden, got %d", cross_rsp.Code)
	}

	id_req := httptest.NewRequest("POST", "http://localhost/reload?id=1", nil)
	id_rsp := httptest.NewRecorder()
	viewer.ServeHTTP(id_rsp, id_req)

	if id_rsp.Code != http.StatusSeeOther {
		t.Fatalf("Expected reload redirect, got %d", id_rsp.Code)
	}

	location := id_rsp.Header().Get("Location")

	if location != "id/1" {
		t.Fatalf("Expected clean redirect to id/1, got %q", location)
	}
}

func TestParameterizedRepoUsesDisk(t *testing.T) {

	repo := t.TempDir()
	writeFeature(t, repo, 1, -1)
	ctx := t.Context()
	opts := Options{
		IteratorURI: "repo://?exclude=properties.wof:placetype=building",
		Sources:     []string{repo},
	}
	data, err := loadRecords(ctx, opts)

	if err != nil {
		t.Fatal(err)
	}

	if len(data.bodies) != 0 {
		t.Fatalf("Expected parameterized repo:// to read from disk, buffered %d bodies", len(data.bodies))
	}

	rec := data.records[1]

	if rec == nil || rec.FilePath == "" {
		t.Fatalf("Expected record 1 to retain its local FilePath, got %+v", rec)
	}
}

func TestDotQuote(t *testing.T) {

	got := dotQuote("a\\b\"c\nd\x00eé")
	want := `"a\\b\"c\nd eé"`

	if got != want {
		t.Fatalf("dotQuote: got %s, want %s", got, want)
	}
}
