package uri

import (
	"path/filepath"
	"strings"
	"testing"
)

// FuzzParseURI checks that arbitrary paths never panic and that anything which parses
// can be turned back in to a filename and relative path that parse to the same record
// and can't escape the directory they are joined to.
func FuzzParseURI(f *testing.F) {

	seeds := []string{
		"152/791/195/9/1527911959.geojson",
		"/1527911959/",
		"1527911959.geojson",
		"101736545-alt-quattroshapes.geojson",
		"1159159407-alt-mapzen-display-extra-bits.geojson",
		"1-alt-a-b-c-d-e",
		"9223372036854775807.geojson",
		"9223372036854775808.geojson",
		"../../../etc/passwd",
		"123-alt--.geojson",
		"",
	}

	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, path string) {

		id, args, err := ParseURI(path)

		if err != nil {
			return
		}

		if id < 0 {
			t.Fatalf("%q parsed to negative id %d", path, id)
		}

		fname, err := Id2Fname(id, args)

		if err != nil {
			t.Fatalf("%q parsed but Id2Fname failed: %v", path, err)
		}

		id2, args2, err := ParseURI(fname)

		if err != nil {
			t.Fatalf("%q -> %q does not re-parse: %v", path, fname, err)
		}

		if id2 != id || args2.IsAlternate != args.IsAlternate {
			t.Fatalf("%q -> %q round trip changed record: %d/%t vs %d/%t", path, fname, id, args.IsAlternate, id2, args2.IsAlternate)
		}

		rel, err := Id2RelPath(id, args)

		if err != nil {
			t.Fatalf("%q parsed but Id2RelPath failed: %v", path, err)
		}

		if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || strings.Contains(rel, string(filepath.Separator)+".."+string(filepath.Separator)) {
			t.Fatalf("%q produced relative path %q that escapes its root", path, rel)
		}

		id3, err := IdFromPath(rel)

		if err != nil || id3 != id {
			t.Fatalf("%q relative path %q does not map back to id %d (got %d, %v)", path, rel, id, id3, err)
		}
	})
}

// FuzzId2RelPath checks that any non-negative ID produces a relative path inside its root
// and that the ID can be recovered from it.
func FuzzId2RelPath(f *testing.F) {

	for _, id := range []int64{0, 1, 999, 1000, 1527911959, 9223372036854775807} {
		f.Add(id)
	}

	f.Fuzz(func(t *testing.T, id int64) {

		if id < 0 {
			t.Skip()
		}

		rel, err := Id2RelPath(id)

		if err != nil {
			t.Fatal(err)
		}

		if filepath.IsAbs(rel) || strings.Contains(rel, "..") {
			t.Fatalf("id %d produced unsafe path %q", id, rel)
		}

		got, err := IdFromPath(rel)

		if err != nil || got != id {
			t.Fatalf("id %d -> %q -> %d (%v)", id, rel, got, err)
		}
	})
}
