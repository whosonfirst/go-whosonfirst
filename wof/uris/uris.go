package uris

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
)

// re_wofid matches a bare Who's On First ID, optionally followed by an "-alt-..." suffix.
var re_wofid = regexp.MustCompile(`^\d+(?:\-alt\-.*)?$`)

// ExpandURICallbackFunc is a callback function invoked for each path (URI) resolved by ExpandURIsWithCallback.
type ExpandURICallbackFunc func(context.Context, string) error

// ExpandURIsWithCallback is a wrapper function for processing one or more URIs and invoking 'cb' for each in the
// order that the URI was processed. Currently supported URI "expansions" are:
//   - If a URI is a bare number (Who's On First ID) it is resolved to its relative path. That path is then prepended
//     with a root "data" folder. Basically it's a short-hand for resolving a specific WOF ID to it's path inside a
//     WOF repo.
//   - If a URI starts with 'repo://' the remainder is the path to a Who's On First repository and 'cb' is invoked
//     with the absolute path of every record in its "data" folder.
//
// Other URIs are converted to absolute paths, except for the STDIN constant of the wof/reader package which is
// passed to 'cb' unchanged.
func ExpandURIsWithCallback(ctx context.Context, cb ExpandURICallbackFunc, uris ...string) error {

	if len(uris) == 0 {
		return nil
	}

	if len(uris) > 1 {

		for _, u := range uris {

			err := ExpandURIsWithCallback(ctx, cb, u)

			if err != nil {
				return err
			}
		}

		return nil
	}

	u := uris[0]

	if strings.HasPrefix(u, "repo://") {

		u = strings.Replace(u, "repo://", "", 1)

		root, err := filepath.Abs(u)

		if err != nil {
			return fmt.Errorf("Failed to derive absolute path for '%s', %w", u, err)
		}

		iter, err := iterate.NewIterator(ctx, "repo://")

		if err != nil {
			return err
		}

		for rec, err := range iter.Iterate(ctx, root) {

			if err != nil {
				return err
			}

			rec.Body.Close()

			// rec.Path is relative to the repository's data folder
			err = cb(ctx, filepath.Join(root, "data", rec.Path))

			if err != nil {
				return err
			}
		}

		return nil
	}

	if re_wofid.MatchString(u) {

		id, uri_args, err := uri.ParseURI(u)

		if err != nil {
			return fmt.Errorf("Failed to parse URI '%s' in to ID, %w", u, err)
		}

		rel_path, err := uri.Id2RelPath(id, uri_args)

		if err != nil {
			return fmt.Errorf("Failed to derive relative path for ID %d (from URI '%s'), %w", id, u, err)
		}

		u = filepath.Join("data", rel_path)
	}

	if u == reader.STDIN {
		return cb(ctx, u)
	}

	abs_u, err := filepath.Abs(u)

	if err != nil {
		return fmt.Errorf("Failed to derive absolute path for '%s', %w", u, err)
	}

	return cb(ctx, abs_u)
}
