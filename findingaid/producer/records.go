package producer

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"slices"

	"github.com/tidwall/gjson"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// record is what a finding aid stores about a Who's On First record.
type record struct {
	// id is the wof:id of the record.
	id int64
	// repo is the name of the repository containing the record.
	repo string
	// path is the iterator path that the record was read from.
	path string
}

// recordConsumer is implemented by producers which can be fed from a shared iteration.
type recordConsumer interface {
	// pathRepo is the property path holding the repository name; if empty wof:repo is used.
	pathRepo() string
	// consume stores one record.
	consume(ctx context.Context, rec record) error
	// finish is called once, after the last record. 'failed' is true if not every record was consumed.
	finish(ctx context.Context, failed bool) error
}

// document is a Who's On First record read by an iterator.
type document struct {
	// id is the wof:id of the record.
	id int64
	// body is the content of the record.
	body []byte
	// path is the iterator path that the record was read from.
	path string
}

// populateConsumers iterates 'iterator_sources' once, with the iterator for 'iterator_uri', passing each record to every
// consumer. A consumer which fails stops receiving records but the others carry on. All of their errors are returned.
func populateConsumers(ctx context.Context, iterator_uri string, iterator_sources []string, consumers ...recordConsumer) error {

	errs := make([]error, len(consumers))
	active := len(consumers)

	var iterator_err error

	// Share one copy of each repository name between records
	names := make(map[string]string)

	for doc, err := range iterateDocuments(ctx, iterator_uri, iterator_sources...) {

		if err != nil {
			iterator_err = err
			break
		}

		for i, c := range consumers {

			if errs[i] != nil {
				continue
			}

			repo, err := repoName(doc.body, c.pathRepo())

			if err != nil {
				errs[i] = fmt.Errorf("Failed to derive repo for %s, %w", doc.path, err)
				active--
				continue
			}

			if v, ok := names[repo]; ok {
				repo = v
			} else {
				names[repo] = repo
			}

			errs[i] = c.consume(ctx, record{id: doc.id, repo: repo, path: doc.path})

			if errs[i] != nil {
				active--
			}
		}

		if active == 0 {
			break
		}
	}

	for i, c := range consumers {

		finish_err := c.finish(ctx, errs[i] != nil || iterator_err != nil)
		errs[i] = errors.Join(errs[i], finish_err)

		if errs[i] != nil && len(consumers) > 1 {
			errs[i] = fmt.Errorf("Failed to populate %T, %w", c, errs[i])
		}
	}

	return errors.Join(append(errs, iterator_err)...)
}

// iterateDocuments iterates 'iterator_sources' with the iterator for 'iterator_uri' and yields each document,
// skipping alternate geometry files. Iteration stops after the first error.
func iterateDocuments(ctx context.Context, iterator_uri string, iterator_sources ...string) iter.Seq2[document, error] {

	return func(yield func(document, error) bool) {

		it, err := iterate.NewIterator(ctx, iterator_uri)

		if err != nil {
			yield(document{}, fmt.Errorf("Failed to create iterator '%s', %w", iterator_uri, err))
			return
		}

		for rec, err := range it.Iterate(ctx, iterator_sources...) {

			if err != nil {
				yield(document{}, fmt.Errorf("Iterator yielded an error, %w", err))
				return
			}

			// Not all alternate geometry files have a label in their body, so check the filename too.
			// Paths which aren't WOF filenames are not an error here.
			_, uri_args, err := uri.ParseURI(rec.Path)

			if err == nil && uri_args.IsAlternate {
				rec.Body.Close()
				continue
			}

			body, err := rec.ReadAllAndClose()

			if err != nil {
				yield(document{}, fmt.Errorf("Failed to read %s, %w", rec.Path, err))
				return
			}

			if alt.IsAlt(body) {
				continue
			}

			id, err := properties.Id(body)

			if err != nil {
				yield(document{}, fmt.Errorf("Failed to derive ID for %s, %w", rec.Path, err))
				return
			}

			if !yield(document{id: id, body: body, path: rec.Path}, nil) {
				return
			}
		}

		// Don't let a cancelled iteration look like a complete one
		if err := ctx.Err(); err != nil {
			yield(document{}, err)
		}
	}
}

func repoName(body []byte, path_repo string) (string, error) {

	if path_repo == "" {
		return properties.Repo(body)
	}

	rsp := gjson.GetBytes(body, path_repo)

	if !rsp.Exists() {
		return "", fmt.Errorf("Path (%s) does not exist", path_repo)
	}

	return rsp.String(), nil
}

// duplicates reports IDs which are found with more than one repository. It is not safe for concurrent use.
type duplicates struct {
	// seen maps each ID passed to add to the first repository it was found with.
	seen map[int64]string
	// conflicts maps each ID with more than one repository to all of them.
	conflicts map[int64][]string
}

// add records that 'id' was found in 'repo', logging a warning if it was previously found somewhere else.
func (d *duplicates) add(id int64, repo string) {

	if d.seen == nil {
		d.seen = make(map[int64]string)
	}

	first, ok := d.seen[id]

	if !ok {
		d.seen[id] = repo
		return
	}

	if first != repo {
		d.conflict(id, first, repo)
	}
}

// conflict logs a warning that 'id' is in both 'first' and 'repo', once for each new repository.
func (d *duplicates) conflict(id int64, first string, repo string) {

	if d.conflicts == nil {
		d.conflicts = make(map[int64][]string)
	}

	repos, ok := d.conflicts[id]

	if !ok {
		repos = []string{first}
	}

	if slices.Contains(repos, repo) {
		return
	}

	repos = append(repos, repo)
	d.conflicts[id] = repos

	slog.Warn("ID has more than one repo", "id", id, "repos", slices.Clone(repos))
}

// summarize logs the number of IDs with more than one repository, if there are any.
func (d *duplicates) summarize() {

	if len(d.conflicts) > 0 {
		slog.Warn("Found IDs with more than one repo", "count", len(d.conflicts))
	}
}
