package uris

import (
	"context"
	"fmt"
	"io"

	go_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof/reader"
)

// RelPath returns the relative path for 'u', which is a Who's On First ID or URI.
func RelPath(u string) (string, error) {

	id, uri_args, err := uri.ParseURI(u)

	if err != nil {
		return "", fmt.Errorf("Failed to parse '%s', %w", u, err)
	}

	rel_path, err := uri.Id2RelPath(id, uri_args)

	if err != nil {
		return "", fmt.Errorf("Failed to derive relative path for '%s', %w", u, err)
	}

	return rel_path, nil
}

// ExpandRecordsWithCallback invokes 'cb' with the URI and content of each record in 'uris'. If 'r' is nil the URIs are
// local files, expanded as described for ExpandURIsWithCallback. Otherwise each URI is a Who's On First ID or URI
// whose relative path is read using 'r'.
func ExpandRecordsWithCallback(ctx context.Context, r go_reader.Reader, cb func(context.Context, string, []byte) error, uris ...string) error {

	if r == nil {

		local_cb := func(ctx context.Context, u string) error {

			body, err := reader.BytesFromURI(ctx, u)

			if err != nil {
				return fmt.Errorf("Failed to open %s for reading, %w", u, err)
			}

			return cb(ctx, u, body)
		}

		return ExpandURIsWithCallback(ctx, local_cb, uris...)
	}

	for _, u := range uris {

		rel_path, err := RelPath(u)

		if err != nil {
			return err
		}

		fh, err := r.Read(ctx, rel_path)

		if err != nil {
			return fmt.Errorf("Failed to read %s, %w", rel_path, err)
		}

		body, err := io.ReadAll(fh)
		fh.Close()

		if err != nil {
			return fmt.Errorf("Failed to read %s, %w", rel_path, err)
		}

		err = cb(ctx, rel_path, body)

		if err != nil {
			return err
		}
	}

	return nil
}
