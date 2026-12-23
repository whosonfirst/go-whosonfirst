package http

import (
	"context"
	"fmt"
	go_http "net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/aaronland/go-http/v5/sanitize"
	"github.com/whosonfirst/go-whosonfirst/v5/http/webfinger"
	wof_uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// re_path_id captures the ID in a "/id/{id}/..." URL path.
var re_path_id = regexp.MustCompile(`/id/(\d+)/.*$`)

// URI describes the Who's On First record requested by an HTTP request or path.
type URI struct {
	// Id is the Who's On First ID of the record.
	Id int64
	// URI is the filename of the record without its extension.
	URI string
	// URIArgs describes the alternate geometry, if any, being requested.
	URIArgs *wof_uri.URIArgs
	// IsAlternate indicates whether an alternate geometry is being requested.
	IsAlternate bool
}

// ParseURIFromRequest derives a `URI` from 'req' using, in order, the "id" query parameter, the "resource" (webfinger) parameter,
// the "id" path value and finally an "/id/{id}/..." URL path. It returns the URI, an error and an HTTP status code
// (400 for invalid input, otherwise the status from ParseURIFromPath).
func ParseURIFromRequest(req *go_http.Request) (*URI, error, int) {

	ctx := req.Context()

	path, err := sanitize.GetString(req, "id")

	if err != nil {
		return nil, fmt.Errorf("Failed to derive ?id= parameter, %w", err), go_http.StatusBadRequest
	}

	resource, err := sanitize.GetString(req, "resource")

	if err != nil {
		return nil, fmt.Errorf("Failed to derive ?resource= parameter, %w", err), go_http.StatusBadRequest
	}

	if path == "" && resource != "" {

		wof_uri, err := webfinger.DeriveWhosOnFirstURIFromResource(resource)

		if err != nil {

		}

		path = wof_uri
	}

	// Y U NO WORK...
	// https://pkg.go.dev/net/http@master#hdr-Patterns

	if path == "" {
		path = req.PathValue("id")
	}

	// Oh well, at least the ServeMux recognizes wildcards now...
	if path == "" {

		path = req.URL.Path

		if re_path_id.MatchString(path) {
			m := re_path_id.FindStringSubmatch(path)
			path = m[1]
		}
	}

	return ParseURIFromPath(ctx, path)
}

// ParseURIFromPath parses 'path' as a Who's On First URI and returns a `URI`, an error and an HTTP status code.
// The status is 404 if the path can't be parsed or has no valid ID, 500 if the filename can't be derived, and 0 on success.
func ParseURIFromPath(ctx context.Context, path string) (*URI, error, int) {

	wofid, uri_args, err := wof_uri.ParseURI(path)

	if err != nil {
		return nil, fmt.Errorf("Error locating record for %s, %w", path, err), go_http.StatusNotFound
	}

	if wofid == -1 {
		return nil, fmt.Errorf("Failed to locate record for %s", path), go_http.StatusNotFound
	}

	fname, err := wof_uri.Id2Fname(wofid, uri_args)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive filename from %d (%s), %w", wofid, path, err), go_http.StatusInternalServerError
	}

	ext := filepath.Ext(fname)
	fname = strings.Replace(fname, ext, "", 1)

	parsed_uri := &URI{
		Id:          wofid,
		URI:         fname,
		URIArgs:     uri_args,
		IsAlternate: uri_args.IsAlternate,
	}

	return parsed_uri, nil, 0
}
