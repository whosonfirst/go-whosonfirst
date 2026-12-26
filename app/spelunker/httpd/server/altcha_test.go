package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aaronland/go-http/v5/altcha"
	"github.com/aaronland/go-http/v5/route"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
)

func TestGateHandlers(t *testing.T) {

	ctx := context.Background()

	gate_uri := "altcha://?audience=test&secret=abcdefghijklmnopqrstuvwxyz012345&session-secret=012345abcdefghijklmnopqrstuvwxyz"

	gate, err := altcha.NewGate(ctx, gate_uri)

	if err != nil {
		t.Fatalf("Failed to create gate, %v", err)
	}

	uris := wof_http.DefaultURIs()

	expected := map[string]int{
		uris.Id:                              http.StatusUnauthorized,
		uris.Descendants:                     http.StatusUnauthorized,
		uris.Search:                          http.StatusUnauthorized,
		uris.SearchFaceted:                   http.StatusUnauthorized,
		uris.RecentAlt[0]:                    http.StatusUnauthorized,
		"/concordances/{concordance}":        http.StatusUnauthorized,
		"/concordances/{concordance}/facets": http.StatusUnauthorized,
		uris.Index:                           http.StatusOK,
		uris.Static:                          http.StatusOK,
		uris.GeoJSON:                         http.StatusOK,
	}

	ok_func := func(ctx context.Context) (http.Handler, error) {

		fn := func(rsp http.ResponseWriter, req *http.Request) {
			rsp.WriteHeader(http.StatusOK)
		}

		return http.HandlerFunc(fn), nil
	}

	handlers := make(map[string]route.RouteHandlerFunc)

	for path := range expected {
		handlers[path] = ok_func
	}

	gateHandlers(gate, uris, handlers)

	for path, status := range expected {

		h, err := handlers[path](ctx)

		if err != nil {
			t.Fatalf("Failed to create handler for %s, %v", path, err)
		}

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rsp := httptest.NewRecorder()

		h.ServeHTTP(rsp, req)

		if rsp.Code != status {
			t.Errorf("Unexpected status for %s, expected %d but got %d", path, status, rsp.Code)
		}
	}
}
