package repositories

import (
	"context"
	"fmt"
	_ "log"
	"log/slog"
	"regexp"
	"sync"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/whosonfirst/go-whosonfirst/v5/github/util"
)

// ListCommitFileCallback is invoked for each file in a commit.
type ListCommitFileCallback func(context.Context, *github.CommitFile) error

// ListCommitFilesOptions defines the repository and commits to inspect.
type ListCommitFilesOptions struct {
	// AccessToken is an optional GitHub access token.
	AccessToken string
	// Org is the owner (organization or user) of the repository.
	Org string
	// Repo is the name of the repository.
	Repo string
	// Since limits commits to those after this time.
	Since *time.Time
	// MaxCommits limits the number of commits examined; zero or less means no limit.
	MaxCommits int
	// Matching, if set, limits files to those whose names match.
	Matching *regexp.Regexp
}

// ListCommitFiles returns the unique names of files changed in the commits described by 'opts'. Ordering is not guaranteed.
func ListCommitFiles(ctx context.Context, opts *ListCommitFilesOptions) ([]string, error) {

	lookup := new(sync.Map)

	cb := func(ctx context.Context, f *github.CommitFile) error {
		lookup.Store(*f.Filename, true)
		return nil
	}

	err := ListCommitFilesWithCallback(ctx, opts, cb)

	if err != nil {
		return nil, err
	}

	files := make([]string, 0)

	lookup.Range(func(k any, v any) bool {
		f := k.(string)
		files = append(files, f)
		return true
	})

	return files, nil
}

// ListCommitFilesWithCallback invokes 'cb' for each file changed in the commits described by 'opts'. It stops and
// returns an error if any GitHub request or callback fails. Only the first page of commits returned by GitHub is
// examined, and 'cb' may be invoked more than once for a file changed in several commits.
func ListCommitFilesWithCallback(ctx context.Context, opts *ListCommitFilesOptions, cb ListCommitFileCallback) error {

	client, _, err := util.NewClientAndContext(opts.AccessToken)

	if err != nil {
		return fmt.Errorf("Failed to create new client, %w", err)
	}

	commits_opts := &github.CommitsListOptions{}

	if opts.Since != nil {
		commits_opts.Since = *opts.Since
	}

	commits, _, err := client.Repositories.ListCommits(ctx, opts.Org, opts.Repo, commits_opts)

	if err != nil {
		return fmt.Errorf("Failed to list commits for %s, %w", opts.Repo, err)
	}

	for i, rc := range commits {

		slog.Debug("Commit", "sha", *rc.SHA)

		// https://pkg.go.dev/github.com/google/go-github/v71/github#RepositoriesService.GetCommit
		// https://pkg.go.dev/github.com/google/go-github/v71/github#Response
		// https://pkg.go.dev/github.com/google/go-github/v71/github#ListOptions

		page := 1

		list_opts := &github.ListOptions{
			Page: page,
		}

		for {

			slog.Debug("Fetch commits", "sha", *rc.SHA, "page", list_opts.Page)

			c, rsp, err := client.Repositories.GetCommit(ctx, opts.Org, opts.Repo, *rc.SHA, list_opts)

			if err != nil {
				return fmt.Errorf("Failed to get commit %s, %w", *rc.SHA, err)
			}

			for _, f := range c.Files {

				if opts.Matching != nil {

					if !opts.Matching.MatchString(*f.Filename) {
						continue
					}
				}

				err := cb(ctx, f)

				if err != nil {
					return fmt.Errorf("Failed to execute callback for %v", f.Filename)
				}
			}

			slog.Debug("Finished processing page", "current", page, "next", rsp.NextPage, "last", rsp.LastPage)

			if page < rsp.LastPage {
				list_opts.Page = rsp.NextPage
			} else {
				break
			}
		}

		if opts.MaxCommits > 0 && (i+1) >= opts.MaxCommits {
			break
		}
	}

	return nil
}
