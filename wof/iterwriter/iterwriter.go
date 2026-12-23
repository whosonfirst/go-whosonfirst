package iterwriter

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aaronland/go-json-query"
	"github.com/tidwall/gjson"
	iterwriter_app "github.com/whosonfirst/go-whosonfirst/v5/app/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	"github.com/whosonfirst/go-whosonfirst/v5/github/organizations"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
	"github.com/whosonfirst/go-whosonfirst/v5/uri"
	"github.com/whosonfirst/go-whosonfirst/v5/wof"
	"github.com/whosonfirst/go-writer/v3"
)

// repo_placeholder is the string in a -writer-uri value which is replaced by the name of each source.
const repo_placeholder = "{repo}"

// IterWriterCommand is the wof.Command that copies Who's On First records from an iterator to a writer.
type IterWriterCommand struct{}

func init() {
	ctx := context.Background()
	wof.RegisterCommand(ctx, "iter-writer", NewIterWriterCommand)
}

// NewIterWriterCommand returns a new IterWriterCommand; 'cmd' is ignored.
func NewIterWriterCommand(ctx context.Context, cmd string) (wof.Command, error) {
	c := &IterWriterCommand{}
	return c, nil
}

// Run parses 'args' using DefaultFlagSet and writes the records from each source, which are the remaining
// arguments or (for git:// iterators) derived from the -git-* flags, to the -writer-uri writer.
func (c *IterWriterCommand) Run(ctx context.Context, args []string) error {

	fs := DefaultFlagSet()

	err := fs.Parse(args)

	if err != nil {
		return err
	}

	if writer_uri == "" {
		return fmt.Errorf("Missing -writer-uri flag")
	}

	sources := fs.Args()

	has_git_flags := len(git_repos) > 0 || len(git_prefixes) > 0 || len(git_exclude) > 0

	if len(sources) > 0 && has_git_flags {
		return fmt.Errorf("The -git-repo, -git-prefix and -git-exclude flags can not be combined with path arguments")
	}

	if len(sources) == 0 {

		sources, err = gitSources()

		if err != nil {
			return err
		}
	}

	var query_set *query.QuerySet

	if len(queries) > 0 {

		query_set = &query.QuerySet{
			Queries: queries,
			Mode:    query_mode,
		}
	}

	cb := filterCallback(query_set, include_alt_geoms, iterwriter.DefaultIterwriterCallback(forgiving))
	cb = pathCallback(cb)

	if !strings.Contains(writer_uri, repo_placeholder) {
		return copyRecords(ctx, writer_uri, sources, cb)
	}

	// Check every name up front so that one source can't overwrite the output of another

	names := make([]string, len(sources))

	for i, source := range sources {

		name, err := sourceName(source)

		if err != nil {
			return err
		}

		if slices.Contains(names, name) {
			return fmt.Errorf("More than one source is named '%s'", name)
		}

		names[i] = name
	}

	for i, source := range sources {

		source_writer_uri := strings.ReplaceAll(writer_uri, repo_placeholder, names[i])

		err := copyRecords(ctx, source_writer_uri, []string{source}, cb)

		if err != nil {
			return err
		}
	}

	return nil
}

// gitSources returns the Git URLs of the repositories defined by the -git-* flags. It returns an error if
// -iterator-uri is not a git:// URI.
func gitSources() ([]string, error) {

	u, err := url.Parse(iterator_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse iterator URI, %w", err)
	}

	if u.Scheme != "git" {
		return nil, fmt.Errorf("Missing path arguments to iterate")
	}

	repos := []string(git_repos)

	if len(repos) == 0 {

		list_opts := &organizations.ListOptions{
			Prefix:          git_prefixes,
			Exclude:         git_exclude,
			ExcludeArchived: true,
		}

		if len(list_opts.Prefix) == 0 {
			list_opts.Prefix = []string{"whosonfirst-data-admin"}
		}

		if len(list_opts.Exclude) == 0 {
			list_opts.Exclude = []string{"whosonfirst-data-admin-alt"}
		}

		repos, err = organizations.ListRepos(git_org, list_opts)

		if err != nil {
			return nil, fmt.Errorf("Failed to list repositories for %s, %w", git_org, err)
		}

		if len(repos) == 0 {
			return nil, fmt.Errorf("No matching repositories for %s", git_org)
		}

		slices.Sort(repos)
	}

	sources := make([]string, len(repos))

	for i, repo := range repos {
		sources[i] = fmt.Sprintf("https://github.com/%s/%s.git", git_org, repo)
	}

	return sources, nil
}

// sourceName returns the name used to replace the {repo} placeholder for 'source': its final path element
// without any ".git" suffix.
func sourceName(source string) (string, error) {

	if !strings.Contains(source, "://") {

		abs_source, err := filepath.Abs(source)

		if err != nil {
			return "", fmt.Errorf("Failed to derive absolute path for %s, %w", source, err)
		}

		source = abs_source
	}

	return strings.TrimSuffix(filepath.Base(source), ".git"), nil
}

// copyRecords iterates 'sources' passing each record to 'cb' along with a writer created from 'target_uri'.
func copyRecords(ctx context.Context, target_uri string, sources []string, cb iterwriter.IterwriterCallback) error {

	wr, err := writer.NewWriter(ctx, target_uri)

	if err != nil {
		return fmt.Errorf("Failed to create writer for %s, %w", target_uri, err)
	}

	opts := &iterwriter_app.RunOptions{
		Writer:        wr,
		IteratorURI:   iterator_uri,
		IteratorPaths: sources,
		CallbackFunc:  cb,
		Verbose:       verbose,
	}

	slog.Debug("Start writing records", "sources", sources, "target", target_uri)

	err = iterwriter_app.RunWithOptions(ctx, opts)

	if err != nil {
		// RunWithOptions only closes the writer on success
		wr.Close(ctx)
		return fmt.Errorf("Failed to write records to %s, %w", target_uri, err)
	}

	slog.Debug("Finished writing records", "target", target_uri)
	return nil
}

// pathCallback returns a callback which, when a record's path is not a Who's On First filename, replaces it
// with the relative path for the record's wof:id (and src:alt_label) before passing it to 'next'. This is the
// case for iterators, like geojsonl://, which read many records from a single file.
func pathCallback(next iterwriter.IterwriterCallback) iterwriter.IterwriterCallback {

	return func(ctx context.Context, rec *iterate.Record, wr writer.Writer) error {

		_, _, err := uri.ParseURI(rec.Path)

		// "#{N}" suffixes are checked separately since "123.geojsonl#0" would parse as record 123
		if err == nil && !strings.Contains(filepath.Base(rec.Path), "#") {
			return next(ctx, rec, wr)
		}

		body, err := io.ReadAll(rec.Body)

		if err != nil {
			return fmt.Errorf("Failed to read body for %s, %w", rec.Path, err)
		}

		_, err = rec.Body.Seek(0, io.SeekStart)

		if err != nil {
			return fmt.Errorf("Failed to rewind body for %s, %w", rec.Path, err)
		}

		id_rsp := gjson.GetBytes(body, properties.PATH_WOF_ID)

		if !id_rsp.Exists() {
			return fmt.Errorf("Missing wof:id property for %s", rec.Path)
		}

		uri_args := uri.NewDefaultURIArgs()
		alt_label := gjson.GetBytes(body, properties.PATH_SRC_ALT_LABEL).String()

		if alt_label != "" {

			uri_args, err = uri.NewAlternateURIArgsFromAltLabel(alt_label)

			if err != nil {
				return fmt.Errorf("Failed to parse alt label for %s, %w", rec.Path, err)
			}
		}

		rel_path, err := uri.Id2RelPath(id_rsp.Int(), uri_args)

		if err != nil {
			return fmt.Errorf("Failed to derive relative (WOF) path for %s, %w", rec.Path, err)
		}

		wof_rec := *rec
		wof_rec.Path = rel_path

		return next(ctx, &wof_rec, wr)
	}
}

// filterCallback returns a callback which passes a record to 'next' only if it matches 'query_set' (when not
// nil) and, unless 'alt_geoms' is true, is not an alternate geometry.
func filterCallback(query_set *query.QuerySet, alt_geoms bool, next iterwriter.IterwriterCallback) iterwriter.IterwriterCallback {

	return func(ctx context.Context, rec *iterate.Record, wr writer.Writer) error {

		if !alt_geoms {

			_, uri_args, err := uri.ParseURI(rec.Path)

			if err != nil {
				return fmt.Errorf("Unable to parse %s, %w", rec.Path, err)
			}

			if uri_args.IsAlternate {
				return nil
			}
		}

		if query_set != nil {

			body, err := io.ReadAll(rec.Body)

			if err != nil {
				return fmt.Errorf("Failed to read body for %s, %w", rec.Path, err)
			}

			matches, err := query.Matches(ctx, query_set, body)

			if err != nil {
				return fmt.Errorf("Failed to derive query matches for %s, %w", rec.Path, err)
			}

			if !matches {
				return nil
			}

			_, err = rec.Body.Seek(0, io.SeekStart)

			if err != nil {
				return fmt.Errorf("Failed to rewind body for %s, %w", rec.Path, err)
			}
		}

		return next(ctx, rec, wr)
	}
}
