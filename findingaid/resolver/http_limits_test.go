package resolver

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPResolverMaxBodyBytes(t *testing.T) {

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, strings.Repeat("a", 100))
	}))
	defer srv.Close()

	ctx := context.Background()

	r, err := NewResolver(ctx, srv.URL+"/?max-body-bytes=10")

	if err != nil {
		t.Fatalf("Failed to create resolver, %v", err)
	}

	if _, err := r.GetRepo(ctx, 1); err == nil {
		t.Fatalf("Expected error when body exceeds limit")
	}

	r, err = NewResolver(ctx, srv.URL+"/?max-body-bytes=0")

	if err != nil {
		t.Fatalf("Failed to create resolver, %v", err)
	}

	repo, err := r.GetRepo(ctx, 1)

	if err != nil || len(repo) != 100 {
		t.Fatalf("Unexpected result with limit disabled: %d, %v", len(repo), err)
	}
}

func TestHTTPResolverResponseBody(t *testing.T) {

	var body string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer srv.Close()

	ctx := context.Background()

	r, err := NewResolver(ctx, srv.URL)

	if err != nil {
		t.Fatalf("Failed to create resolver, %v", err)
	}

	body = "whosonfirst-data-admin-xn\n"

	repo, err := r.GetRepo(ctx, 1)

	if err != nil || repo != "whosonfirst-data-admin-xn" {
		t.Fatalf("Unexpected result: '%s', %v", repo, err)
	}

	for _, body = range []string{"", "{\n \"id\": 1\n}", "<html></html>", "Not found"} {

		if _, err := r.GetRepo(ctx, 1); err == nil {
			t.Fatalf("Expected error for body '%s'", body)
		}
	}
}

func TestHTTPResolverTimeout(t *testing.T) {

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
	}))
	defer srv.Close()

	ctx := context.Background()

	r, err := NewResolver(ctx, srv.URL+"/?timeout=50ms")

	if err != nil {
		t.Fatalf("Failed to create resolver, %v", err)
	}

	if _, err := r.GetRepo(ctx, 1); err == nil {
		t.Fatalf("Expected timeout error")
	}
}

func TestHTTPResolverInvalidLimits(t *testing.T) {

	ctx := context.Background()

	for _, q := range []string{"timeout=nope", "timeout=-1s", "max-body-bytes=x", "max-body-bytes=-5"} {

		if _, err := NewHTTPResolver(ctx, "http://localhost/?"+q); err == nil {
			t.Fatalf("Expected error for %s", q)
		}
	}
}
