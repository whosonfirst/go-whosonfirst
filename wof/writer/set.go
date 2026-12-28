package writer

import (
	"context"
	"fmt"

	wof_writer "github.com/whosonfirst/go-writer/v3"
)

// WriterSet creates writers for a command, returning the same writer for the same URI, and closes them together.
type WriterSet struct {
	access_token_uri string
	pr_owner         string
	gh_fork          bool
	uris             []string
	writers          map[string]wof_writer.Writer
}

// NewWriterSet returns a new `WriterSet`. The arguments are the values of the -gh-access-token-uri, -gh-pr-owner and
// -gh-fork flags which are applied to "wof-pr://" writer URIs.
func NewWriterSet(access_token_uri string, pr_owner string, gh_fork bool) *WriterSet {

	return &WriterSet{
		access_token_uri: access_token_uri,
		pr_owner:         pr_owner,
		gh_fork:          gh_fork,
		writers:          make(map[string]wof_writer.Writer),
	}
}

// Writer returns the writer for 'uri', creating it if necessary.
func (s *WriterSet) Writer(ctx context.Context, uri string) (wof_writer.Writer, error) {

	wr, exists := s.writers[uri]

	if exists {
		return wr, nil
	}

	resolved_uri, err := ResolveWriterURI(uri, s.access_token_uri, s.pr_owner, s.gh_fork)

	if err != nil {
		return nil, err
	}

	wr, err = wof_writer.NewWriter(ctx, resolved_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create writer, %w", err)
	}

	s.uris = append(s.uris, uri)
	s.writers[uri] = wr
	return wr, nil
}

// Close closes each writer, using `CloseWriter`, in the order they were created. It should only be called if all the
// records were successfully written because "wof-pr://" writers open pull requests when closed.
func (s *WriterSet) Close(ctx context.Context) error {

	for _, uri := range s.uris {

		err := CloseWriter(ctx, s.writers[uri])

		if err != nil {
			return fmt.Errorf("Failed to close writer, %w", err)
		}
	}

	return nil
}
