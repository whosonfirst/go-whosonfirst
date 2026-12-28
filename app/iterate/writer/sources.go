package writer

import (
	"flag"
	"fmt"
	"net/url"
	"path/filepath"
	"slices"
	"strings"

	"github.com/aaronland/go-json-query"
	"github.com/sfomuseum/go-flags/multi"
	"github.com/whosonfirst/go-whosonfirst/v5/github/organizations"
	"github.com/whosonfirst/go-whosonfirst/v5/iterate"
	iterwriter "github.com/whosonfirst/go-whosonfirst/v5/iterate/writer"
)

// SourceOptions defines which sources to iterate and which of their records to write. It is shared by
// commands which accept the same iterator, Git and query flags.
type SourceOptions struct {
	// IteratorURI is the iterate.Iterator URI used to read records.
	IteratorURI string
	// GitOrg is the GitHub organization whose repositories are used with git:// iterators.
	GitOrg string
	// GitRepos are the repositories in GitOrg to use.
	GitRepos multi.MultiString
	// GitPrefixes are the repository name prefixes to include.
	GitPrefixes multi.MultiString
	// GitExclude are the repository name prefixes to exclude.
	GitExclude multi.MultiString
	// Queries filter which records are written.
	Queries query.QueryFlags
	// QueryMode defines how Queries are combined.
	QueryMode string
	// IncludeAltGeoms signals that alternate geometry records should be written.
	IncludeAltGeoms bool
	// Forgiving signals that records which can't be written should not stop processing.
	Forgiving bool
	// Verbose enables debug logging.
	Verbose bool
}

// AppendFlags adds the flags which populate 'opts' to 'fs'.
func (opts *SourceOptions) AppendFlags(fs *flag.FlagSet) {

	iter_schemes := strings.Join(iterate.IteratorSchemes(), ", ")

	fs.StringVar(&opts.IteratorURI, "iterator-uri", "repo://", "A valid whosonfirst/go-whosonfirst/v5/iterate.Iterator URI. Available options are: "+iter_schemes)

	fs.StringVar(&opts.GitOrg, "git-org", "whosonfirst-data", "If -iterator-uri is git:// and there are no path arguments, the GitHub organization whose repositories will be cloned.")
	fs.Var(&opts.GitRepos, "git-repo", "Zero or more repositories in -git-org to clone. If empty then repositories are selected using the -git-prefix and -git-exclude flags.")
	fs.Var(&opts.GitPrefixes, "git-prefix", "Zero or more repository name prefixes to include. Default is whosonfirst-data-admin.")
	fs.Var(&opts.GitExclude, "git-exclude", "Zero or more repository name prefixes to exclude. Default is whosonfirst-data-admin-alt.")

	valid_modes := strings.Join([]string{query.QUERYSET_MODE_ALL, query.QUERYSET_MODE_ANY}, ", ")
	desc_modes := fmt.Sprintf("Specify how query filtering should be evaluated. Valid modes are: %s", valid_modes)

	fs.Var(&opts.Queries, "query", "One or more {PATH}={REGEXP} parameters for filtering records.")
	fs.StringVar(&opts.QueryMode, "query-mode", query.QUERYSET_MODE_ALL, desc_modes)

	fs.BoolVar(&opts.IncludeAltGeoms, "include-alt-geoms", true, "Write alternate geometry records.")
	fs.BoolVar(&opts.Forgiving, "forgiving", false, "Do not stop processing when records can not be written.")
	fs.BoolVar(&opts.Verbose, "verbose", false, "Enable verbose (debug) logging.")
}

// Sources returns 'paths' if there are any. Otherwise it returns the Git URLs of the repositories defined by
// the Git options, which requires IteratorURI to be a git:// URI. It is an error to define both.
func (opts *SourceOptions) Sources(paths []string) ([]string, error) {

	has_git_flags := len(opts.GitRepos) > 0 || len(opts.GitPrefixes) > 0 || len(opts.GitExclude) > 0

	if len(paths) > 0 {

		if has_git_flags {
			return nil, fmt.Errorf("The -git-repo, -git-prefix and -git-exclude flags can not be combined with path arguments")
		}

		return paths, nil
	}

	u, err := url.Parse(opts.IteratorURI)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse iterator URI, %w", err)
	}

	if u.Scheme != "git" {
		return nil, fmt.Errorf("Missing path arguments to iterate")
	}

	repos := []string(opts.GitRepos)

	if len(repos) == 0 {

		list_opts := &organizations.ListOptions{
			Prefix:          opts.GitPrefixes,
			Exclude:         opts.GitExclude,
			ExcludeArchived: true,
		}

		if len(list_opts.Prefix) == 0 {
			list_opts.Prefix = []string{"whosonfirst-data-admin"}
		}

		if len(list_opts.Exclude) == 0 {
			list_opts.Exclude = []string{"whosonfirst-data-admin-alt"}
		}

		repos, err = organizations.ListRepos(opts.GitOrg, list_opts)

		if err != nil {
			return nil, fmt.Errorf("Failed to list repositories for %s, %w", opts.GitOrg, err)
		}

		if len(repos) == 0 {
			return nil, fmt.Errorf("No matching repositories for %s", opts.GitOrg)
		}

		slices.Sort(repos)
	}

	sources := make([]string, len(repos))

	for i, repo := range repos {
		sources[i] = fmt.Sprintf("https://github.com/%s/%s.git", opts.GitOrg, repo)
	}

	return sources, nil
}

// CallbackFunc returns a callback which applies the query and alternate geometry filters in 'opts' and
// writes each matching record under its Who's On First relative path.
func (opts *SourceOptions) CallbackFunc() iterwriter.IterwriterCallback {

	var query_set *query.QuerySet

	if len(opts.Queries) > 0 {

		query_set = &query.QuerySet{
			Queries: opts.Queries,
			Mode:    opts.QueryMode,
		}
	}

	cb := iterwriter.DefaultIterwriterCallback(opts.Forgiving)
	cb = iterwriter.FilterCallback(query_set, opts.IncludeAltGeoms, cb)

	return iterwriter.PathCallback(cb)
}

// SourceNames returns the name of each source: its final path element without any ".git" suffix. It returns
// an error if two sources have the same name, since their output would collide.
func SourceNames(sources []string) ([]string, error) {

	names := make([]string, len(sources))

	for i, source := range sources {

		if !strings.Contains(source, "://") {

			abs_source, err := filepath.Abs(source)

			if err != nil {
				return nil, fmt.Errorf("Failed to derive absolute path for %s, %w", source, err)
			}

			source = abs_source
		}

		name := strings.TrimSuffix(filepath.Base(source), ".git")

		if slices.Contains(names, name) {
			return nil, fmt.Errorf("More than one source is named '%s'", name)
		}

		names[i] = name
	}

	return names, nil
}
