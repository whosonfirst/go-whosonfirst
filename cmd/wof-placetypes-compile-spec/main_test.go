package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCompileSpecMultipleFiles(t *testing.T) {

	dir := t.TempDir()

	files := map[string]string{
		"planet.json":  `{"wof:id":1,"wof:name":"planet","wof:role":"common","wof:parent":[]}`,
		"country.json": `{"wof:id":2,"wof:name":"country","wof:role":"common","wof:parent":["planet"],"wof:concordances":{"example:type":"nation"}}`,
	}

	for name, body := range files {

		err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644)

		if err != nil {
			t.Fatalf("Failed to write %s, %v", name, err)
		}
	}

	spec, err := compileSpec(context.Background(), "directory://", dir)

	if err != nil {
		t.Fatalf("Failed to compile spec, %v", err)
	}

	if len(spec) != 2 {
		t.Fatalf("Unexpected spec, %v", spec)
	}

	country := spec["2"]

	if country == nil || country.Concordances["example:type"] != "nation" {
		t.Fatal("Expected the compiler to preserve the country concordance")
	}
}
