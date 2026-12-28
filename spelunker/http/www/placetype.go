package www

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/aaronland/go-pagination"
	"github.com/whosonfirst/go-whosonfirst/v5/placetypes"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
	wof_funcs "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http/templates/funcs"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// hasPlacetypeHandlerVars are the variables passed to the "placetype" template.
type hasPlacetypeHandlerVars struct {
	// PageTitle is the title of the page.
	PageTitle string
	// URIs are the URIs for this Spelunker instance.
	URIs *wof_http.URIs
	// Placetype is the placetype whose records are being listed.
	Placetype *placetypes.WOFPlacetype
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
	// OpenGraph is the OpenGraph metadata for the page.
	OpenGraph *OpenGraph
}

// HasPlacetypeHandlerOptions defines configuration options for the `HasPlacetypeHandler` method.
type HasPlacetypeHandlerOptions struct {
	// Spelunker is an instance implementing the `spelunker.Spelunker` interface.
	Spelunker spelunker.Spelunker
	// Authenticator is an instance implementing the `aaronland/go-http/v5/auth.Authenticator` interface. It is not currently used.
	Authenticator auth.Authenticator
	// Templates is an `html/template.Template` instance containing the named template "placetype".
	Templates *template.Template
	// URIs are the `wof_http.URIs` details for this Spelunker instance.
	URIs *wof_http.URIs
}

// HasPlacetypeHandler returns an `http.Handler` instance to display a webpage listing Who's On First records with the placetype
// named by the "placetype" path value. It returns an error if the "placetype" template can not be found.
func HasPlacetypeHandler(opts *HasPlacetypeHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("placetype")

	if t == nil {
		return nil, fmt.Errorf("Failed to locate 'placetype' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		req_pt := req.PathValue("placetype")

		logger = logger.With("request placetype", req_pt)

		pt, err := placetypes.GetPlacetypeByName(req_pt)

		if err != nil {
			logger.Error("Invalid placetype", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		pg_opts, err := wof_http.PaginationOptionsFromRequest(req)

		if err != nil {
			logger.Error("Failed to create pagination options", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		filter_params := wof_http.DefaultFilterParams()

		filters, err := wof_http.FiltersFromRequest(ctx, req, filter_params)

		if err != nil {
			logger.Error("Failed to derive filters from request", "error", err)
			http.Error(rsp, "Bad request", http.StatusBadRequest)
			return
		}

		r, pg_r, err := opts.Spelunker.HasPlacetype(ctx, pg_opts, pt, filters)

		if err != nil {
			logger.Error("Failed to get records having placetype", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		pagination_url := wof_http.URIForPlacetype(opts.URIs.Placetype, pt.Name, filters, nil)

		// This is not ideal but I am not sure what is better yet...
		facets_url := wof_http.URIForPlacetype(opts.URIs.PlacetypeFaceted, pt.Name, filters, nil)
		facets_context_url := req.URL.EscapedPath()

		vars := hasPlacetypeHandlerVars{
			PageTitle:        pt.Name,
			URIs:             opts.URIs,
			Placetype:        pt,
			Places:           r.Results(),
			Pagination:       pg_r,
			PaginationURL:    pagination_url,
			FacetsURL:        facets_url,
			FacetsContextURL: facets_context_url,
		}

		is_pt := wof_funcs.IsAPlacetype(pt.Name)

		og_title := fmt.Sprintf(`Who's On First \"%s\" records`, pt.Name)
		og_desc := fmt.Sprintf("Who's On First records that are %s", is_pt)

		vars.OpenGraph = &OpenGraph{
			Type:        "Article",
			SiteName:    "Who's On First Spelunker",
			Title:       og_title,
			Description: og_desc,
			Image:       "",
		}

		rsp.Header().Set("Content-Type", "text/html")

		err = t.Execute(rsp, vars)

		if err != nil {
			logger.Error("Failed to render template", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
		}

	}

	h := http.HandlerFunc(fn)
	return h, nil
}
