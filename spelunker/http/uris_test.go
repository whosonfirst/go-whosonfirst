package http

import (
	"context"
	go_http "net/http"
	"net/http/httptest"
	"testing"

	"github.com/aaronland/go-http/v5/route"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
)

func TestApplyPrefix(t *testing.T) {

	uris := &URIs{
		Id:    "/id/{id}",
		IdAlt: []string{"/alt/{id}", "/prefix/done/{id}", ""},
	}

	err := uris.applyPrefix("/prefix")

	if err != nil {
		t.Fatalf("Failed to apply prefix, %v", err)
	}

	if uris.Id != "/prefix/id/%7Bid%7D" && uris.Id != "/prefix/id/{id}" {
		t.Fatalf("Unexpected URI, %s", uris.Id)
	}

	if uris.IdAlt[1] != "/prefix/done/{id}" || uris.IdAlt[2] != "" {
		t.Fatalf("Unexpected alternate URIs, %v", uris.IdAlt)
	}
}

func TestURIForConcordanceTripleEscaping(t *testing.T) {

	uris := DefaultURIs()

	for _, value := range []string{"%zz", "a?b", "a#b", "a/b", "a b", "100%", "%20", "plain"} {

		var got string

		// The pattern registered by the Spelunker server
		handlers := map[string]route.RouteHandlerFunc{
			"/concordances/{concordance}": func(ctx context.Context) (go_http.Handler, error) {
				return go_http.HandlerFunc(func(rsp go_http.ResponseWriter, req *go_http.Request) {
					_, _, got = spelunker.ParseConcordanceTriple(req.PathValue("concordance"))
				}), nil
			},
		}

		h, err := route.RouteHandler(handlers)

		if err != nil {
			t.Fatalf("Failed to create route handler, %v", err)
		}

		uri := URIForConcordanceTriple(uris.ConcordanceTriple, "wd", "id", value, nil, nil)

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(go_http.MethodGet, uri, nil)
		h.ServeHTTP(rec, req)

		if rec.Code != go_http.StatusOK || got != value || req.URL.RawQuery != "" {
			t.Fatalf("Unexpected result for '%s' (%s): %d '%s'", value, uri, rec.Code, got)
		}
	}

	uri := URIForConcordanceTriple(uris.ConcordanceTriple, "*", "id", "*", nil, nil)

	if uri != "/concordances/*:id=*" {
		t.Fatalf("Unexpected wildcard URI, %s", uri)
	}
}
