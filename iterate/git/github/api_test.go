package github

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
)

var tests_access_token = flag.String("tests-access-token", "", "A valid GitHub API access token.")

// newFakeIterator returns a concurrent iterator talking to a local server with a "data" directory of files.
func newFakeIterator(t *testing.T) *GitHubAPIIterator {

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if strings.HasSuffix(r.URL.Path, "/data") {
			fmt.Fprint(w, `[{"path":"data/1.geojson"},{"path":"data/2.geojson"},{"path":"data/3.geojson"}]`)
			return
		}

		fmt.Fprintf(w, `{"path":%q,"content":"{}"}`, strings.SplitN(r.URL.Path, "/contents/", 2)[1])
	}))

	t.Cleanup(srv.Close)

	base_url := srv.URL + "/"

	cl, err := github.NewClient(github.WithURLs(&base_url, &base_url))

	if err != nil {
		t.Fatal(err)
	}

	return &GitHubAPIIterator{
		client:     cl,
		concurrent: true,
		iterating:  new(atomic.Bool),
	}
}

func TestConcurrentContentsBreak(t *testing.T) {

	it := newFakeIterator(t)

	for _, err := range it.Iterate(context.Background(), "data") {

		if err != nil {
			t.Fatal(err)
		}

		break
	}

	stacks := make([]byte, 1<<20)
	stacks = stacks[:runtime.Stack(stacks, true)]

	if bytes.Contains(stacks, []byte("walkDirectoryContentsConcurrently.func")) {
		t.Fatal("Workers are still running after break")
	}
}

func TestConcurrentContentsCancel(t *testing.T) {

	it := newFakeIterator(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var last_err error

	for _, err := range it.Iterate(ctx, "data") {
		last_err = err
		cancel()
	}

	if !errors.Is(last_err, context.Canceled) {
		t.Fatalf("Truncated iteration did not report cancellation, %v", last_err)
	}
}

func TestGitIterator(t *testing.T) {

	if *tests_access_token == "" {
		t.Skip()
	}

	slog.SetLogLoggerLevel(slog.LevelDebug)
	slog.Debug("Verbose logging enabled")

	ctx := context.Background()

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	it_q := url.Values{}
	it_q.Set("access_token", *tests_access_token)
	it_q.Set("concurrent", "true")

	it_url := url.URL{}
	it_url.Scheme = "githubapi"
	it_url.Host = "sfomuseum-data"
	it_url.Path = "/sfomuseum-data-maps"
	it_url.RawQuery = it_q.Encode()

	it, err := iterate.NewIterator(ctx, it_url.String())

	if err != nil {
		t.Fatalf("Failed to create iterator, %v", err)
	}

	it_path := "data"

	for rec, err := range it.Iterate(ctx, it_path) {

		if err != nil {
			t.Fatalf("Failed to walk %s, %v", it_path, err)
			break
		}

		slog.Debug("Process record", "path", rec.Path)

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
	expected := int64(43)

	if seen != expected {
		t.Fatalf("Unexpected record count. Got %d but expected %d", seen, expected)
	}

	err = it.Close()

	if err != nil {
		t.Fatalf("Failed to close iterator, %v", err)
	}
}
