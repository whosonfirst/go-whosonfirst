package git

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/plumbing/transport/client"
	"github.com/go-git/go-git/v5/plumbing/transport/server"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

func TestGitIteratorBreak(t *testing.T) {

	ctx := context.Background()

	// Serve file paths in-process rather than by running the git binary
	file_client := client.Protocols["file"]
	client.InstallProtocol("file", server.NewClient(server.DefaultLoader))
	defer client.InstallProtocol("file", file_client)

	root := t.TempDir()
	repo, err := gogit.PlainInit(root, false)

	if err != nil {
		t.Fatal(err)
	}

	wt, err := repo.Worktree()

	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"1.geojson", "2.geojson"} {

		err := os.WriteFile(filepath.Join(root, name), []byte(`{}`), 0644)

		if err != nil {
			t.Fatal(err)
		}

		_, err = wt.Add(name)

		if err != nil {
			t.Fatal(err)
		}
	}

	_, err = wt.Commit("test", &gogit.CommitOptions{Author: &object.Signature{Name: "test", Email: "test@example.com"}})

	if err != nil {
		t.Fatal(err)
	}

	it, err := iterate.NewIterator(ctx, "git://?depth=0")

	if err != nil {
		t.Fatalf("Failed to create iterator, %v", err)
	}

	count := 0
	repo_path := filepath.Join(root, ".git")

	for rec, err := range it.Iterate(ctx, repo_path, repo_path) {

		if err != nil {
			t.Fatal(err)
		}

		rec.Body.Close()
		count += 1
		break
	}

	if count != 1 {
		t.Fatalf("Unexpected count: %d", count)
	}
}

func TestGitIterator(t *testing.T) {

	ctx := context.Background()

	it, err := iterate.NewIterator(ctx, "git://"+t.TempDir())

	if err != nil {
		t.Fatalf("Failed to create iterator, %v", err)
	}

	iter_uri := "https://github.com/sfomuseum-data/sfomuseum-data-maps.git"

	for rec, err := range it.Iterate(ctx, iter_uri) {

		if err != nil {
			t.Fatalf("Failed to walk '%s', %v", iter_uri, err)
			break
		}

		defer rec.Body.Close()
		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatalf("Failed to read body for %s, %v", rec.Path, err)
		}

		_, err = rec.Body.Seek(0, 0)

		if err != nil {
			t.Fatalf("Failed to rewind body for %s, %v", rec.Path, err)
		}

		_, err = io.ReadAll(rec.Body)

		if err != nil {
			t.Fatalf("Failed second read body for %s, %v", rec.Path, err)
		}
	}

	seen := it.Seen()
	expected := int64(46)

	if seen != expected {
		t.Fatalf("Unexpected record count. Got %d but expected %d", seen, expected)
	}

	err = it.Close()

	if err != nil {
		t.Fatalf("Failed to close iterator, %v", err)
	}
}
