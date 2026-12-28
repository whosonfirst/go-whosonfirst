package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"path/filepath"
	"testing"

	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/producer/sql"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/resolver"
)

// archive returns a finding aid archive, with the files in the order that the CSV producer writes them.
func archive(t *testing.T, catalog string, sources string) *bytes.Reader {

	t.Helper()

	var buf bytes.Buffer

	gzip_w := gzip.NewWriter(&buf)
	tar_w := tar.NewWriter(gzip_w)

	for _, f := range [][2]string{{"catalog.csv", catalog}, {"sources.csv", sources}} {

		err := tar_w.WriteHeader(&tar.Header{Name: f[0], Size: int64(len(f[1])), Mode: 0644})

		if err != nil {
			t.Fatal(err)
		}

		_, err = tar_w.Write([]byte(f[1]))

		if err != nil {
			t.Fatal(err)
		}
	}

	tar_w.Close()
	gzip_w.Close()

	return bytes.NewReader(buf.Bytes())
}

func TestProcessArchiveKeepsRepoIDs(t *testing.T) {

	ctx := context.Background()
	dsn := filepath.Join(t.TempDir(), "fa.db")

	db, _, err := sql.CreateDB(ctx, "sql://sqlite?dsn="+dsn)

	if err != nil {
		t.Fatal(err)
	}

	defer db.Close()

	// The second archive gives repo-a a new ID and no longer contains record 2
	archives := []*bytes.Reader{
		archive(t, "id,repo_id\n1,100\n2,100\n", "id,name\n100,repo-a\n"),
		archive(t, "id,repo_id\n1,200\n3,300\n", "id,name\n200,repo-a\n300,repo-b\n"),
	}

	for _, a := range archives {

		err := processArchiveWithReader(ctx, a, db)

		if err != nil {
			t.Fatal(err)
		}
	}

	// A failed load changes nothing
	err = processArchiveWithReader(ctx, archive(t, "id,repo_id\n4,999\n", "id,name\n400,repo-c\n"), db)

	if err == nil {
		t.Fatal("Expected an error for an unknown repo ID")
	}

	var count int

	err = db.QueryRow("SELECT COUNT(*) FROM sources").Scan(&count)

	if err != nil || count != 2 {
		t.Fatalf("Expected 2 sources, got %d (%v)", count, err)
	}

	r, err := resolver.NewResolver(ctx, "sqlite://?dsn="+dsn)

	if err != nil {
		t.Fatal(err)
	}

	defer r.Close()

	for id, expected := range map[int64]string{1: "repo-a", 2: "repo-a", 3: "repo-b"} {

		repo, err := r.GetRepo(ctx, id)

		if err != nil || repo != expected {
			t.Errorf("Unexpected result for %d: %s, %v", id, repo, err)
		}
	}
}
