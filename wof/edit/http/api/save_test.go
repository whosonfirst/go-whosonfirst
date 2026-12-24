package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/export"
)

const test_record = `{"type":"Feature","properties":{"wof:id":1,"wof:name":"Test","wof:placetype":"locality","wof:country":"CA","wof:repo":"test","wof:parent_id":-1,"src:geom":"test"},"geometry":{"type":"Point","coordinates":[1,2]}}`

func TestSaveHandler(t *testing.T) {

	ex, err := export.NewExporter(t.Context(), "whosonfirst://")

	if err != nil {
		t.Fatal(err)
	}

	_, original, err := ex.Export(t.Context(), []byte(test_record))

	if err != nil {
		t.Fatal(err)
	}

	renamed := strings.Replace(string(original), `"Test"`, `"Renamed"`, 1)

	tests := []struct {
		name    string
		method  string
		fname   string
		body    string
		target  string // the source URI the writer is asked to write
		status  int
		written bool
	}{
		{"changed", "POST", "1.geojson", renamed, "1.geojson", http.StatusOK, true},
		{"unchanged", "POST", "1.geojson", string(original), "1.geojson", http.StatusOK, false},
		{"wrong method", "GET", "1.geojson", renamed, "1.geojson", http.StatusMethodNotAllowed, false},
		{"unknown file", "POST", "2.geojson", renamed, "1.geojson", http.StatusNotFound, false},
		{"bad GeoJSON", "POST", "1.geojson", "nope", "1.geojson", http.StatusBadRequest, false},
		{"writer failure", "POST", "1.geojson", renamed, "blocker/1.geojson", http.StatusInternalServerError, false},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			data_dir := t.TempDir()
			target_dir := t.TempDir()

			// A file where a directory is needed makes the writer fail
			for path, body := range map[string][]byte{
				filepath.Join(data_dir, "1.geojson"): original,
				filepath.Join(target_dir, "blocker"): nil,
			} {
				if err := os.WriteFile(path, body, 0644); err != nil {
					t.Fatal(err)
				}
			}

			data_root, err := os.OpenRoot(data_dir)

			if err != nil {
				t.Fatal(err)
			}

			defer data_root.Close()

			uri_map := new(sync.Map)
			uri_map.Store("1.geojson", tt.target)

			handler := SaveHandler(data_root, uri_map, "fs://"+target_dir)

			req := httptest.NewRequest(tt.method, "/api/save/"+tt.fname, strings.NewReader(tt.body))
			rsp := httptest.NewRecorder()

			handler.ServeHTTP(rsp, req)

			if rsp.Code != tt.status {
				t.Fatalf("status = %d, want %d", rsp.Code, tt.status)
			}

			local, err := data_root.ReadFile("1.geojson")

			if err != nil {
				t.Fatal(err)
			}

			saved, err := os.ReadFile(filepath.Join(target_dir, "1.geojson"))

			if !tt.written {

				if !os.IsNotExist(err) {
					t.Errorf("record was written (err=%v)", err)
				}

				if string(local) != string(original) {
					t.Error("local copy was modified")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got := gjson.GetBytes(saved, "properties.wof:name").String(); got != "Renamed" {
				t.Errorf("written name = %q", got)
			}

			if string(local) != string(saved) || rsp.Body.String() != string(saved) {
				t.Error("local copy and response should match the written record")
			}
		})
	}
}
