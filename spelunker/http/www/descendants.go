package www

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-pagination/countable"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/http"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	sp_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// descendantsHandlerVars are the variables passed to the "descendants" template.
type descendantsHandlerVars struct {
	// PageTitle is the title of the page. It is not currently assigned.
	PageTitle string
	// Id is the Who's On First ID whose descendants are listed.
	Id int64
	// URIs are the URIs for this Spelunker instance.
	URIs *sp_http.URIs
	// Places are the records on the current page of results.
	Places []spr.StandardPlacesResult
	// Pagination are the pagination details for 'Places'.
	Pagination pagination.Results
	// PaginationURL is the base URL for pagination links.
	PaginationURL string
	// FacetsURL is the URL of the faceting API endpoint.
	FacetsURL string
	// FacetsContextURL is the base URL for links that apply a facet as a filter.
	FacetsContextURL string
}

// DescendantsHandlerOptions  defines configuration options for the `DescendantsHandler` method.
type DescendantsHandlerOptions struct {
	// Spelunker is an instance implementing the `spelunker.Spelunker` interface.
	Spelunker spelunker.Spelunker
	// Authenticator is an instance implementing the `aaronland/go-http/v5/auth.Authenticator` interface. It is not currently used.
	Authenticator auth.Authenticator
	// Templates is an `html/template.Template` instance containing the named template "descendants".
	Templates *template.Template
	// URIs are the `sp_http.URIs` details for this Spelunker instance.
	URIs *sp_http.URIs
}

// DescendantsHandler returns an `http.Handler` instance to display webpage listing all the descendants of a given Who's On First ID.
func DescendantsHandler(opts *DescendantsHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("descendants")

	if t == nil {
		return nil, fmt.Errorf("Failed to locate 'descendants' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		uri, err, status := wof_http.ParseURIFromRequest(req)

		if err != nil {
			logger.Error("Failed to parse URI from request", "error", err)
			http.Error(rsp, spelunker.ErrNotFound.Error(), status)
			return
		}

		logger = logger.With("wofid", uri.Id)

		pg_opts, err := countable.NewCountableOptions()

		if err != nil {
			logger.Error("Failed to create pagination options", "error", err)
			http.Error(rsp, "womp womp", http.StatusInternalServerError)
			return
		}

		pg, pg_err := sp_http.ParsePageNumberFromRequest(req)

		if pg_err == nil {
			pg_opts.Pointer(pg)
		}

		filter_params := sp_http.DefaultFilterParams()

		filters, err := sp_http.FiltersFromRequest(ctx, req, filter_params)

		if err != nil {
			logger.Error("Failed to derive filters from request", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		r, pg_r, err := opts.Spelunker.GetDescendants(ctx, pg_opts, uri.Id, filters)

		if err != nil {
			logger.Error("Failed to get descendants", "error", err)
			http.Error(rsp, "womp womp", http.StatusInternalServerError)
			return
		}

		// This is not ideal but I am not sure what is better yet...
		pagination_url := sp_http.URIForId(opts.URIs.Descendants, uri.Id, filters, nil)

		// This is not ideal but I am not sure what is better yet...
		facets_url := sp_http.URIForId(opts.URIs.DescendantsFaceted, uri.Id, filters, nil)
		facets_context_url := pagination_url

		vars := descendantsHandlerVars{
			Id:               uri.Id,
			Places:           r.Results(),
			Pagination:       pg_r,
			URIs:             opts.URIs,
			PaginationURL:    pagination_url,
			FacetsURL:        facets_url,
			FacetsContextURL: facets_context_url,
		}

		rsp.Header().Set("Content-Type", "text/html")

		err = t.Execute(rsp, vars)

		if err != nil {
			logger.Error("Failed to return ", "error", err)
			http.Error(rsp, "womp womp", http.StatusInternalServerError)
		}

	}

	h := http.HandlerFunc(fn)
	return h, nil
}
