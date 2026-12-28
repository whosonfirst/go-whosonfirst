package geojson

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/spr"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// SPRPathResolver returns the path of the record for a standard places result.
type SPRPathResolver func(context.Context, spr.StandardPlacesResult) (string, error)

// JSONPathResolver returns the record paths found in a JSON document.
type JSONPathResolver func(context.Context, []byte) ([]string, error)

// JSONPathResolverCallback transforms a path found in a JSON document into another path.
type JSONPathResolverCallback func(context.Context, string) (string, error)

// WhosOnFirstPathWithString parses 'path' as a Who's On First URI and returns its relative path.
func WhosOnFirstPathWithString(path string) (string, error) {

	id, uri_args, err := uri.ParseURI(path)

	if err != nil {
		return "", err
	}

	return uri.Id2RelPath(id, uri_args)
}

// NewSPRPathResolverFunc returns an SPRPathResolver for the scheme of 'uri': "wofid" or "spatialid". It returns an error for
// any other scheme or if 'uri' can not be parsed.
func NewSPRPathResolverFunc(ctx context.Context, uri string) (SPRPathResolver, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	// in advance of using aaronland/go-roster
	// (20201222/thisisaaronland)

	switch u.Scheme {
	case "wofid":
		return WhosOnFirstIdSPRPathResolverFunc(), nil
	case "spatialid":
		return WhosOnFirstSpatialSPRPathResolverFunc(), nil
	default:
		return nil, errors.New("Invalid resolver func URI")
	}
}

// WhosOnFirstIdSPRPathResolverFunc returns an SPRPathResolver that resolves a result's ID to its Who's On First relative path.
func WhosOnFirstIdSPRPathResolverFunc() SPRPathResolver {

	fn := func(ctx context.Context, r spr.StandardPlacesResult) (string, error) {
		return WhosOnFirstPathWithString(r.Id())
	}

	return fn
}

// WhosOnFirstSpatialSPRPathResolverFunc returns an SPRPathResolver that resolves a result to its ID followed by a colon ("{id}:").
func WhosOnFirstSpatialSPRPathResolverFunc() SPRPathResolver {

	// really we should be using methods in go-whosonfirst-spatial
	// but I don't want to create that dependency cycle (yet)
	// (20201222/thisisaaronland)

	fn := func(ctx context.Context, r spr.StandardPlacesResult) (string, error) {
		path := fmt.Sprintf("%s:", r.Id())
		return path, nil
	}

	return fn
}

// JSONPathResolverFunc returns a JSONPathResolver that reads the array of paths at the gjson path 'gjson_path'.
func JSONPathResolverFunc(gjson_path string) JSONPathResolver {

	return JSONPathResolverFuncWithCallback(gjson_path, nil)
}

// JSONPathResolverFuncWithCallback is like JSONPathResolverFunc but passes each path through 'cb' (if not nil). The returned
// resolver returns an error if 'gjson_path' is missing from the document or 'cb' fails.
func JSONPathResolverFuncWithCallback(gjson_path string, cb JSONPathResolverCallback) JSONPathResolver {

	fn := func(ctx context.Context, body []byte) ([]string, error) {

		path_rsp := gjson.GetBytes(body, gjson_path)

		if !path_rsp.Exists() {
			return nil, errors.New("Missing path")
		}

		paths := make([]string, 0)

		for _, p := range path_rsp.Array() {

			path := p.String()

			if cb != nil {

				new_path, err := cb(ctx, path)

				if err != nil {
					return nil, err
				}

				path = new_path
			}

			paths = append(paths, path)
		}

		return paths, nil
	}

	return fn
}
