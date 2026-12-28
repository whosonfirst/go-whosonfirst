package edit

import (
	"os"
	"strings"
	"sync"
	"testing"
)

func TestCopyToRoot(t *testing.T) {

	root, err := os.OpenRoot(t.TempDir())

	if err != nil {
		t.Fatalf("Failed to open root, %v", err)
	}

	defer root.Close()

	uri_map := new(sync.Map)

	for _, body := range []string{"a long original body", "short"} {

		err := copyToRoot(root, uri_map, "1.geojson", "a/1.geojson", strings.NewReader(body))

		if err != nil {
			t.Fatalf("Failed to copy, %v", err)
		}
	}

	body, err := root.ReadFile("1.geojson")

	if err != nil || string(body) != "short" {
		t.Fatalf("Expected truncated copy, got '%s', %v", body, err)
	}

	err = copyToRoot(root, uri_map, "1.geojson", "b/1.geojson", strings.NewReader("other"))

	if err == nil {
		t.Fatalf("Expected colliding filename to fail")
	}
}
