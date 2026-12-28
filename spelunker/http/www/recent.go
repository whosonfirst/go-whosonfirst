package www

import (
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"time"

	"github.com/aaronland/go-http/v5/auth"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/aaronland/go-pagination"
	"github.com/dustin/go-humanize"
	"github.com/sfomuseum/iso8601duration"
	"github.com/whosonfirst/go-whosonfirst/v5/spelunker"
	wof_http "github.com/whosonfirst/go-whosonfirst/v5/spelunker/http"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
)

// recentHandlerVars are the variables passed to the "recent" template.
type recentHandlerVars struct {
	// PageTitle is the title of the page. It is not currently assigned by `RecentHandler`.
	PageTitle string
	// URIs are the URIs for this Spelunker instance.
	URIs *wof_http.URIs
	// Places are the records on the current page of results.
	Places []spr.StandardPlacesResult
	// Pagination are the pagination details for 'Places'.
	Pagination pagination.Results
	// PaginationURL is the base URL for pagination links.
	PaginationURL string
	// Duration is the parsed ISO 8601 duration for which recently updated records are listed.
	Duration *duration.Duration
	// Since is a human-readable description of the length of 'Duration'.
	Since string
	// FacetsURL is the URL of the faceting API endpoint.
	FacetsURL string
	// FacetsContextURL is the base URL for links that apply a facet as a filter.
	FacetsContextURL string
	// OpenGraph is the OpenGraph metadata for the page.
	OpenGraph *OpenGraph
}

// RecentHandlerOptions defines configuration options for the `RecentHandler` method.
type RecentHandlerOptions struct {
	// Spelunker is an instance implementing the `spelunker.Spelunker` interface.
	Spelunker spelunker.Spelunker
	// Authenticator is an instance implementing the `aaronland/go-http/v5/auth.Authenticator` interface. It is not currently used.
	Authenticator auth.Authenticator
	// Templates is an `html/template.Template` instance containing the named template "recent".
	Templates *template.Template
	// URIs are the `wof_http.URIs` details for this Spelunker instance.
	URIs *wof_http.URIs
}

// RecentHandler returns an `http.Handler` instance to display a webpage listing records that have been updated within a given
// time period. The period is an ISO 8601 duration read from the "duration" path value; if that value does not look like a
// duration "P30D" is used. It returns an error if the "recent" template can not be found.
func RecentHandler(opts *RecentHandlerOptions) (http.Handler, error) {

	t := opts.Templates.Lookup("recent")

	if t == nil {
		return nil, fmt.Errorf("Failed to locate 'recent' template")
	}

	re_full, err := regexp.Compile(`P((?P<year>\d+)Y)?((?P<month>\d+)M)?((?P<day>\d+)D)?(T((?P<hour>\d+)H)?((?P<minute>\d+)M)?((?P<second>\d+)S)?)?`)

	if err != nil {
		return nil, fmt.Errorf("Failed to compile ISO8601 duration pattern, %w", err)
	}

	re_week, err := regexp.Compile(`P((?P<week>\d+)W)`)

	if err != nil {
		return nil, fmt.Errorf("Failed to compile ISO8601 duration week pattern, %w", err)
	}

	fn := func(rsp http.ResponseWriter, req *http.Request) {

		ctx := req.Context()
		logger := slog.LoggerWithRequest(req, nil)

		str_d := req.PathValue("duration")

		switch {
		case re_week.MatchString(str_d):
			// ok
		case re_full.MatchString(str_d):
			// ok
		default:
			str_d = "P30D"
		}

		logger = logger.With("duration", str_d)

		d, err := duration.FromString(str_d)

		if err != nil {
			logger.Error("Failed to parse duration", "error", err)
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

		r, pg_r, err := opts.Spelunker.GetRecent(ctx, pg_opts, d.ToDuration(), filters)

		if err != nil {
			logger.Error("Failed to get recent", "error", err)
			http.Error(rsp, "womp womp", http.StatusInternalServerError)
			return
		}

		// This is not ideal but I am not sure what is better yet...
		pagination_url := wof_http.URIForRecent(opts.URIs.Recent, str_d, filters, nil)

		// This is not ideal but I am not sure what is better yet...
		facets_url := wof_http.URIForRecent(opts.URIs.RecentFaceted, str_d, filters, nil)
		facets_context_url := pagination_url

		now := time.Now()
		now_ts := now.Unix()

		then_ts := now_ts - int64(d.ToDuration().Seconds())
		then := time.Unix(then_ts, 0)

		since := humanize.RelTime(now, then, "", "")

		vars := recentHandlerVars{
			Places:           r.Results(),
			Pagination:       pg_r,
			URIs:             opts.URIs,
			PaginationURL:    pagination_url,
			Duration:         d,
			Since:            since,
			FacetsURL:        facets_url,
			FacetsContextURL: facets_context_url,
		}

		vars.OpenGraph = &OpenGraph{
			Type:        "Article",
			SiteName:    "Who's On First Spelunker",
			Title:       "Who's On First recently updated records",
			Description: fmt.Sprintf("Who's On First records that have been updated since %s", since),
			Image:       "",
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
