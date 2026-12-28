package www

import (
	"fmt"
	"html/template"
	"net/http"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/aaronland/go-http/v5/slog"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
)

// templateHandlerVars are the variables passed to the template rendered by `TemplateHandler`.
type templateHandlerVars struct {
	// Id is a Who's On First ID. It is not assigned by `TemplateHandler`.
	Id int64
	// PageTitle is the title of the page.
	PageTitle string
	// URIs are the URIs for this Spelunker instance.
	URIs *wof_http.URIs
	// Properties are record properties. It is not assigned by `TemplateHandler`.
	Properties string
	// OpenGraph is the OpenGraph metadata for the page.
	OpenGraph *OpenGraph
}

// TemplateHandlerOptions  defines configuration options for the `TemplateHandler` method.
type TemplateHandlerOptions struct {
	// Authenticator is an instance implementing the `aaronland/go-http/v5/auth.Authenticator` interface. It is not currently used.
	Authenticator auth.Authenticator
	// Templates is an `html/template.Template` instance containing the named template defined in the `TemplateName` property.
	Templates *template.Template
	// TemplateName is the name of the template to display.
	TemplateName string
	// PageTitle is the title of the page to display.
	PageTitle string
	// URIs are the `wof_http.URIs` details for this Spelunker instance.
	URIs *wof_http.URIs
}

// TemplateHandler returns an `http.Handler` instance to display webpage defined by a named template.
func TemplateHandler(opts *TemplateHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup(opts.TemplateName)

	if t == nil {
		return nil, fmt.Errorf("Failed to locate ihelp' template")
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		logger := slog.LoggerWithRequest(req, nil)

		vars := templateHandlerVars{
			PageTitle: opts.PageTitle,
			URIs:      opts.URIs,
		}

		vars.OpenGraph = &OpenGraph{
			Type:        "Article",
			SiteName:    "Who's On First Spelunker",
			Title:       fmt.Sprintf("Who's On First Spelunker – %s", opts.PageTitle),
			Description: "",
			Image:       "",
		}

		rsp.Header().Set("Content-Type", "text/html")

		err := t.Execute(rsp, vars)

		if err != nil {
			logger.Error("Failed to render template ", "error", err)
			http.Error(rsp, "Internal server error", http.StatusInternalServerError)
		}

	}

	h := http.HandlerFunc(fn)
	return h, nil
}
