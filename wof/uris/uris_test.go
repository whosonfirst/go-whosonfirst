package uris

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestExpandURIsRepo(t *testing.T) {

	root := t.TempDir()

	expected := []string{
		filepath.Join(root, "data", "1", "1.geojson"),
		filepath.Join(root, "data", "2", "2.geojson"),
	}

	for _, path := range expected {

		parent := filepath.Dir(path)

		err := os.MkdirAll(parent, 0755)

		if err != nil {
			t.Fatal(err)
		}

		err = os.WriteFile(path, []byte(`{}`), 0644)

		if err != nil {
			t.Fatal(err)
		}
	}

	paths := make([]string, 0)

	cb := func(ctx context.Context, path string) error {
		paths = append(paths, path)
		return nil
	}

	err := ExpandURIsWithCallback(context.Background(), cb, "repo://"+root)

	if err != nil {
		t.Fatalf("Failed to expand URIs, %v", err)
	}

	slices.Sort(paths)

	if !slices.Equal(paths, expected) {
		t.Fatalf("Unexpected paths: %v", paths)
	}
}

func TestMatchWhosOnFirstId(t *testing.T) {

	tests := []string{
		"1",
		"1-alt-nixta",
	}

	for _, str := range tests {

		if !re_wofid.MatchString(str) {
			t.Fatalf("Failed to match '%s'", str)
		}
	}

}
