package www

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/aaronland/go-pagination"
	"github.com/whosonfirst/go-whosonfirst/v5/sources"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// hasConcordanceHandlerVars are the variables passed to the "concordance" template.
type hasConcordanceHandlerVars struct {
	// PageTitle is the title of the page.
	PageTitle string
	// URIs are the URIs for this Spelunker instance.
	URIs *wof_http.URIs
	// Concordance is the concordance being queried.
	Concordance *spelunker.Concordance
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
	// Source is the source matching the concordance namespace, or nil.
	Source *sources.WOFSource
	// OpenGraph is the OpenGraph metadata for the page.
	OpenGraph *OpenGraph
}

// HasConcordanceHandlerOptions defines configuration options for the `HasConcordanceHandler` method.
type HasConcordanceHandlerOptions struct {
	// Spelunker is an instance implementing the `spelunker.Spelunker` interface.
	Spelunker spelunker.Spelunker
	// Authenticator is an instance implementing the `aaronland/go-http/v5/auth.Authenticator` interface. It is not currently used.
	Authenticator auth.Authenticator
	// Templates is an `html/template.Template` instance containing the named template "concordance".
	Templates *template.Template
	// URIs are the `wof_http.URIs` details for this Spelunker instance.
	URIs *wof_http.URIs
}

// HasConcordanceHandler returns an `http.Handler` instance to display a webpage for a specific concordance.
func HasConcordanceHandler(opts *HasConcordanceHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("concordance")

	if t == nil {
		return nil, fmt.Errorf("Failed to locate 'concordance' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		raw := req.PathValue("concordance")

		var ns string
		var pred string
		var value string

		if raw != "" {
			ns, pred, value = spelunker.ParseConcordanceTriple(raw)
		} else {
			ns = req.PathValue("namespace")
			pred = req.PathValue("predicate")
			value = req.PathValue("value")

			ns = strings.TrimRight(ns, ":")
			pred = strings.TrimLeft(pred, ":")
			pred = strings.TrimRight(pred, "=")

			if ns == "*" {
				ns = ""
			}

			if pred == "*" {
				pred = ""
			}

			if value == "*" {
				value = ""
			}
		}

		c := spelunker.NewConcordanceFromTriple(ns, pred, value)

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

		r, pg_r, err := opts.Spelunker.HasConcordance(ctx, pg_opts, ns, pred, value, filters)

		if err != nil {
			logger.Error("Failed to get records having concordance", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		page_title := fmt.Sprintf("Concordances for %s", c)

		var src *sources.WOFSource

		if ns != "" {

			v, err := sources.GetSourceByPrefix(ns)

			if err != nil {
				logger.Warn("Failed to derive source from namespace", "error", err)
			} else {
				src = v
			}
		}

		var pagination_url string
		var facets_url string
		var facets_context_url string

		switch {
		case ns != "" && pred != "" && value != "":
			pagination_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTriple, ns, pred, value, filters, nil)
			facets_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTripleFaceted, ns, pred, value, filters, nil)
		case ns != "" && pred != "":
			pagination_url = wof_http.URIForConcordanceNSPred(opts.URIs.ConcordanceNSPred, ns, pred, filters, nil)
			facets_url = wof_http.URIForConcordanceNSPred(opts.URIs.ConcordanceNSPredFaceted, ns, pred, filters, nil)
		case pred != "" && value != "":
			pagination_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTriple, "*", pred, value, filters, nil)
			facets_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTripleFaceted, "*", pred, value, filters, nil)
		case ns != "" && value != "":
			pagination_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTriple, ns, "*", value, filters, nil)
			facets_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTripleFaceted, ns, "*", value, filters, nil)
		case ns != "":
			pagination_url = wof_http.URIForConcordanceNS(opts.URIs.ConcordanceNS, ns, filters, nil)
			facets_url = wof_http.URIForConcordanceNS(opts.URIs.ConcordanceNSFaceted, ns, filters, nil)
		case pred != "":
			pagination_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTriple, "*", pred, "*", filters, nil)
			facets_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTripleFaceted, "*", pred, "*", filters, nil)
		case value != "":
			pagination_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTriple, "*", "*", value, filters, nil)
			facets_url = wof_http.URIForConcordanceTriple(opts.URIs.ConcordanceTripleFaceted, "*", "*", value, filters, nil)
		default:
			logger.Info("WUT")
		}

		facets_context_url = req.URL.EscapedPath()

		vars := hasConcordanceHandlerVars{
			PageTitle:        page_title,
			URIs:             opts.URIs,
			Concordance:      c,
			Places:           r.Results(),
			Pagination:       pg_r,
			Source:           src,
			PaginationURL:    pagination_url,
			FacetsURL:        facets_url,
			FacetsContextURL: facets_context_url,
		}

		var desc string

		if src != nil {
			desc = fmt.Sprintf(`Who's On First records that "hold hands" with records from %s`, src.Fullname)
		} else {
			desc = fmt.Sprintf(`Who's On First records that "hold hands" with records matching this concordance`)
		}

		vars.OpenGraph = &OpenGraph{
			Type:        "Article",
			SiteName:    "Who's On First Spelunker",
			Title:       fmt.Sprintf(`Who's On First concordances for \"%s\"`, c),
			Description: desc,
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
