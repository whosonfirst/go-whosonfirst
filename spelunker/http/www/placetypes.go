package www

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
)

// placetypesHandlerVars are the variables passed to the "placetypes" template.
type placetypesHandlerVars struct {
	// PageTitle is the title of the page.
	PageTitle string
	// URIs are the URIs for this Spelunker instance.
	URIs *wof_http.URIs
	// Facets are the placetypes and their record counts.
	Facets []*spelunker.FacetCount
	// OpenGraph is the OpenGraph metadata for the page.
	OpenGraph *OpenGraph
}

// PlacetypesHandlerOptions defines configuration options for the `PlacetypesHandler` method.
type PlacetypesHandlerOptions struct {
	// Spelunker is an instance implementing the `spelunker.Spelunker` interface.
	Spelunker spelunker.Spelunker
	// Authenticator is an instance implementing the `aaronland/go-http/v5/auth.Authenticator` interface. It is not currently used.
	Authenticator auth.Authenticator
	// Templates is an `html/template.Template` instance containing the named template "placetypes".
	Templates *template.Template
	// URIs are the `wof_http.URIs` details for this Spelunker instance.
	URIs *wof_http.URIs
}

// PlacetypesHandler returns an `http.Handler` instance to display a webpage listing all the placetypes in the Spelunker index.
// It returns an error if the "placetypes" template can not be found.
func PlacetypesHandler(opts *PlacetypesHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("placetypes")

	if t == nil {
		return nil, fmt.Errorf("Failed to locate 'placetypes' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		faceting, err := opts.Spelunker.GetPlacetypes(ctx)

		if err != nil {
			logger.Error("Failed to get placetypes", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
			return
		}

		vars := placetypesHandlerVars{
			PageTitle: "Placetypes",
			URIs:      opts.URIs,
			Facets:    faceting.Results,
		}

		vars.OpenGraph = &OpenGraph{
			Type:        "Article",
			SiteName:    "Who's On First Spelunker",
			Title:       "Who's On First Placetypes",
			Description: "Who's On First records grouped by their place types",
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
