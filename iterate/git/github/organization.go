package github

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	_ "github.com/whosonfirst/go-whosonfirst/v5/iterate/git"

	"github.com/whosonfirst/go-whosonfirst/v5/github/organizations"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	wof_uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
)

func init() {
	iterate.MustRegisterIterator(context.Background(), "githuborg", NewOrganizationIterator)
}

// OrganizationIterator implements the `iterate.Iterator` interface for iterating multiple repositories in a GitHub organization.
type OrganizationIterator struct {
	// Iterator is the embedded interface; it is left nil and its methods are implemented by OrganizationIterator.
	iterate.Iterator
	// target is an optional path on disk where Git repositories will be cloned.
	target string
	// query is the query parameters of the constructor URI, which are passed on to each Git iterator.
	query url.Values
	// dedupe is a boolean value indicating whether records with duplicate relative paths should be skipped.
	dedupe bool
	// lookup records the relative paths already yielded. It is only assigned if dedupe is true.
	lookup *sync.Map
	// seen is the count of documents that have been processed so far.
	seen int64
	// iterating is a boolean value indicating whether records are still being iterated.
	iterating *atomic.Bool
}

// NewOrganizationIterator returns a new `OrganizationIterator` configured by 'uri' which takes the form
// of:
//
//	githuborg://{PATH}?{PARAMETERS}
//
// Where {PATH} is an optional path where individual Git repositories should be downloaded for processing; {PARAMETERS} is
// optional and may be any of the valid parameters used in URIs to create a new `iterate/git.GitIterator`, plus
// `?dedupe=`, a boolean value indicating whether duplicate records across repositories should be skipped.
// If {PATH} is not defined then Git repositories are downloaded in to, and processed from, memory. If {PATH} is defined any Git repositories
// downloaded will be removed after processing (unless the `?preserve=1` query parameter is present).
func NewOrganizationIterator(ctx context.Context, uri string) (iterate.Iterator, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	it := &OrganizationIterator{
		target:    u.Path,
		query:     q,
		seen:      int64(0),
		iterating: new(atomic.Bool),
	}

	// Note this is "?dedupe=" and not "?_dedupe=" which is handled in
	// iterate.NewConcurrentIterator. This package has its
	// own "?dedupe=" flag because we create a new iterator instance for
	// each iterator source (which is a list of repos in an organization)
	// and we want to deduplicate records across iterators.

	if q.Has("dedupe") {

		v, err := strconv.ParseBool(q.Get("dedupe"))

		if err != nil {
			return nil, fmt.Errorf("Failed to parse '?dedupe=' parameter, %w", err)
		}

		if v {
			it.lookup = new(sync.Map)
			it.dedupe = v
		}

	}

	return it, nil
}

// Iterate will return an `iter.Seq2[*Record, error]` for each record in the repositories of the organizations
// identified by 'uris', each of which takes the form of:
//
//	{GITHUB_ORGANIZATION}://?{PARAMETERS}
//
// Where {PARAMETERS} may be:
//
//   - `?prefix=` Zero or more prefixes used to filter the list of repositories for inclusion.
//   - `?exclude=` Zero or more values used to filter the list of repositories for exclusion.
//   - `?access_token=` An optional GitHub API access token to include with the underlying calls to the GitHub API.
//   - `?retry=` A boolean value indicating whether a repository that fails to be iterated should be tried again. Default is false.
//   - `?max_retries=` The maximum number of attempts for each repository, including the first. Default is 3.
//   - `?retry_after=` The number of seconds, multiplied by the number of attempts made, to wait before retrying. Zero disables retries. Default is 10.
func (it *OrganizationIterator) Iterate(ctx context.Context, uris ...string) iter.Seq2[*iterate.Record, error] {

	return func(yield func(rec *iterate.Record, err error) bool) {

		it.iterating.Swap(true)
		defer it.iterating.Swap(false)

		for _, uri := range uris {

			logger := slog.Default()

			logger_uri, err := iterate.ScrubURI(uri)

			if err != nil {
				logger.Error("Failed to scrub (logger) URI", "error", err)
				continue
			}

			logger = logger.With("uri", logger_uri)

			u, err := url.Parse(uri)

			if err != nil {
				if !yield(nil, fmt.Errorf("Failed to parse URI, %w", err)) {
					return
				}

				continue
			}

			organization := u.Scheme

			q := u.Query()

			prefix := q["prefix"]
			exclude := q["exclude"]

			access_token := q.Get("access_token")

			retry := false
			max_retries := 3
			retry_after := 10 // seconds

			if q.Has("retry") {

				v, err := strconv.ParseBool(q.Get("retry"))

				if err != nil {
					if !yield(nil, fmt.Errorf("Invalid ?retry= parameter, %w", err)) {
						return
					}

					continue
				}

				q.Del("retry")
				retry = v
			}

			if q.Has("max_retries") {

				v, err := strconv.Atoi(q.Get("max_retries"))

				if err != nil {
					if !yield(nil, fmt.Errorf("Invalid ?max_retries= parameter, %w", err)) {
						return
					}

					continue
				}

				q.Del("max_retries")
				max_retries = v
			}

			if q.Has("retry_after") {

				v, err := strconv.Atoi(q.Get("retry_after"))

				if err != nil {
					if !yield(nil, fmt.Errorf("Invalid ?retry_after= parameter, %w", err)) {
						return
					}

					continue
				}

				q.Del("retry_after")
				retry_after = v
			}

			list_opts := organizations.NewDefaultListOptions()
			list_opts.Prefix = prefix
			list_opts.Exclude = exclude
			list_opts.AccessToken = access_token

			repos, err := organizations.ListRepos(organization, list_opts)

			if err != nil {

				logger.Error("Failed to list repos", "error", err)
				if !yield(nil, fmt.Errorf("Failed to list repos, %w", err)) {
					return
				}

				continue
			}

			iterator_sources := make([]string, len(repos))

			for idx, repo := range repos {
				source_uri := fmt.Sprintf("https://github.com/%s/%s.git", organization, repo)
				logger.Debug("Register iterator source", "source", source_uri)
				iterator_sources[idx] = source_uri
			}

			//

			iter_q := url.Values{}

			for k, v_list := range it.query {

				for _, v := range v_list {
					iter_q.Set(k, v)
				}
			}

			// The Git iterator does not retry anything itself so that is done below
			max_attempts := 1

			if retry && retry_after > 0 {
				max_attempts = max_retries
			}

			iterator_uri := url.URL{}
			iterator_uri.Scheme = "git"
			iterator_uri.Path = it.target
			iterator_uri.RawQuery = iter_q.Encode()

			git_iter, err := iterate.NewIterator(ctx, iterator_uri.String())

			if err != nil {
				if !yield(nil, fmt.Errorf("Failed to create new iterator, %w", err)) {
					return
				}

				continue
			}

			for _, source_uri := range iterator_sources {

				// The number of records read from source_uri, which are skipped if it is iterated again
				count := 0

				for attempt := 1; ; attempt++ {

					var retry_err error
					idx := 0

					for rec, err := range git_iter.Iterate(ctx, source_uri) {

						if err != nil {

							if attempt < max_attempts {
								retry_err = err
								break
							}

							logger.Error("Iterator returned an error", "source", source_uri, "error", err)

							if !yield(nil, err) {
								return
							}
							continue
						}

						idx++

						if idx <= count {
							rec.Body.Close()
							continue
						}

						count = idx
						atomic.AddInt64(&it.seen, 1)

						if it.dedupe {

							id, uri_args, err := wof_uri.ParseURI(rec.Path)

							if err != nil {

								logger.Error("Failed to parse URI", "path", rec.Path, "error", err)
								if !yield(nil, fmt.Errorf("Failed to parse %s, %w", rec.Path, err)) {
									return
								}

								continue
							}

							rel_path, err := wof_uri.Id2RelPath(id, uri_args)

							if err != nil {

								logger.Error("Failed to derive relative path for URI", "path", rec.Path, "error", err)
								if !yield(nil, fmt.Errorf("Failed to derive relative path for %s, %w", rec.Path, err)) {
									return
								}

								continue
							}

							_, exists := it.lookup.LoadOrStore(rel_path, true)

							if exists {
								logger.Debug("Skip record because duplicate", "path", rel_path)
								rec.Body.Close()
								continue
							}
						}

						if !yield(rec, nil) {
							return
						}
					}

					if retry_err == nil {
						break
					}

					logger.Warn("Iterator failed, retrying", "source", source_uri, "attempt", attempt, "max attempts", max_attempts, "error", retry_err)

					select {
					case <-time.After(time.Duration(retry_after*attempt) * time.Second):
					case <-ctx.Done():
						yield(nil, ctx.Err())
						return
					}
				}
			}
		}
	}
}

// Seen returns the total number of records processed so far.
func (it *OrganizationIterator) Seen() int64 {
	return atomic.LoadInt64(&it.seen)
}

// IsIterating returns a boolean value indicating whether 'it' is still processing documents.
func (it *OrganizationIterator) IsIterating() bool {
	return it.iterating.Load()
}

// Close performs any implementation specific tasks before terminating the iterator.
func (it *OrganizationIterator) Close() error {
	return nil
}
