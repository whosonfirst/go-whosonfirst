package index

import (
	"os"
	"path/filepath"
	"testing"

	graph_sql "github.com/whosonfirst/go-whosonfirst/v5/x/graph/sql"
)

func TestGraphIndex(t *testing.T) {

	dir := t.TempDir()
	repo := filepath.Join(dir, "repo")
	data := filepath.Join(repo, "data")
	err := os.MkdirAll(data, 0755)

	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(data, "1.geojson")
	body := []byte(`{"type":"Feature","properties":{"wof:id":1,"wof:parent_id":0,"wof:name":"Site","wof:placetype":"venue","wof:repo":"test","src:geom":"test"},"geometry":{"type":"Point","coordinates":[1,2]}}`)
	err = os.WriteFile(path, body, 0600)

	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(path+"~", []byte("{"), 0600)

	if err != nil {
		t.Fatal(err)
	}

	opts := &RunOptions{
		GraphTables:     true,
		DatabaseURI:     "sql://sqlite?dsn=" + filepath.Join(dir, "graph.db"),
		IteratorURI:     "repo://",
		IteratorSources: []string{repo},
		MaxProcesses:    1,
	}
	err = RunWithOptions(t.Context(), opts)

	if err != nil {
		t.Fatal(err)
	}

	db, err := graph_sql.NewDatabase(t.Context(), opts.DatabaseURI)

	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	got, err := db.GetFeature(t.Context(), 1)

	if err != nil || string(got) != string(body) {
		t.Fatalf("Expected principal feature, got %s, %v", got, err)
	}
}
