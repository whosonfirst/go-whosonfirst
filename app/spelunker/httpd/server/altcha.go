package server

import (
	"context"
	"net/http"

	"github.com/aaronland/go-http/v5/altcha"
	"github.com/aaronland/go-http/v5/route"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
)

// gateHandlers wraps the handlers in 'handlers' for record pages, search and listing pages, and their facets
// endpoints so that they require a session from 'gate'. All other handlers, including the machine-readable
// record APIs, are left as they are.
func gateHandlers(gate altcha.Gate, uris *wof_http.URIs, handlers map[string]route.RouteHandlerFunc) {

	gated_paths := []string{
		uris.Id,
		uris.Descendants,
		uris.Search,
		uris.Recent,
		uris.NullIsland,
		uris.Placetype,
		"/concordances/{concordance}",

		uris.DescendantsFaceted,
		uris.SearchFaceted,
		uris.RecentFaceted,
		uris.NullIslandFaceted,
		uris.PlacetypeFaceted,
		"/concordances/{concordance}/facets",
	}

	gated_paths = append(gated_paths, uris.IdAlt...)
	gated_paths = append(gated_paths, uris.DescendantsAlt...)
	gated_paths = append(gated_paths, uris.RecentAlt...)

	for _, path := range gated_paths {

		next, exists := handlers[path]

		if exists {
			handlers[path] = gatedHandlerFunc(gate, next)
		}
	}
}

// gatedHandlerFunc returns a route.RouteHandlerFunc whose handler requires a session from 'gate'. The handler
// derived from 'next' is still only initialized when it is first requested.
func gatedHandlerFunc(gate altcha.Gate, next route.RouteHandlerFunc) route.RouteHandlerFunc {

	return func(ctx context.Context) (http.Handler, error) {

		h, err := next(ctx)

		if err != nil {
			return nil, err
		}

		return altcha.EnsureSessionHandler(gate, h), nil
	}
}
