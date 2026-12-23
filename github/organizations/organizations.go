package organizations

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"strings"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/whosonfirst/go-whosonfirst/v5/github/client"
)

// ListOptions defines the filters applied when listing the repositories in an organization.
type ListOptions struct {
	// Prefix limits results to repositories whose names start with one of these prefixes.
	Prefix []string
	// Exclude omits repositories whose names start with one of these prefixes.
	Exclude []string
	// Forked limits results to forked repositories.
	Forked bool
	// NotForked omits forked repositories.
	NotForked bool
	// ExcludeArchived omits archived repositories.
	ExcludeArchived bool
	// AccessToken is an optional GitHub access token.
	AccessToken string
	// PushedSince omits repositories not pushed to since this time.
	PushedSince *time.Time
	// Debug enables additional logging.
	Debug bool
	// EnsureCommits omits repositories with no commits (since PushedSince, if set) or whose most recent such commit has no files.
	EnsureCommits bool
}

// CreateOptions defines the properties of a repository to create with CreateRepo.
type CreateOptions struct {
	// AccessToken is the GitHub access token used to create the repository.
	AccessToken string
	// Name is the name of the repository.
	Name string
	// Description is the description of the repository.
	Description string
	// Private indicates whether the repository is private.
	Private bool
}

// NewDefaultListOptions returns ListOptions with no filters applied.
func NewDefaultListOptions() *ListOptions {

	opts := ListOptions{
		Prefix:          []string{},
		Exclude:         []string{},
		Forked:          false,
		NotForked:       false,
		ExcludeArchived: false,
		AccessToken:     "",
		PushedSince:     nil,
		Debug:           false,
	}

	return &opts
}

// CreateRepo creates a new repository in the GitHub organization 'org_name' as described by 'opts'.
func CreateRepo(org_name string, opts *CreateOptions) error {

	// https://docs.github.com/en/rest/reference/repos#create-an-organization-repository
	// https://github.com/google/go-github/blob/v17.0.0/example/newrepo/main.go
	// https://github.com/google/go-github/blob/v17.0.0/github/repos.go#L262

	ctx := context.Background()

	cl, err := client.NewClient(ctx, opts.AccessToken)

	if err != nil {
		return fmt.Errorf("failed to create new client: %w", err)
	}

	r := github.CreateRepositoryRequest{
		Name:        opts.Name,
		Private:     &opts.Private,
		Description: &opts.Description,
	}

	_, _, err = cl.Repositories.Create(ctx, org_name, r)

	if err != nil {
		return fmt.Errorf("Failed to create repository, %w", err)
	}

	return nil
}

// ListRepos returns the names of the repositories in the organization 'org' that match 'opts'.
func ListRepos(org string, opts *ListOptions) ([]string, error) {

	repos := make([]string, 0)

	cb := func(r *github.Repository) error {
		repos = append(repos, *r.Name)
		return nil
	}

	err := ListReposWithCallback(org, opts, cb)

	return repos, err
}

// ListReposWithCallback invokes 'cb' for each repository in the organization 'org' that matches 'opts'. It stops and
// returns the first error encountered, including any returned by 'cb'.
func ListReposWithCallback(org string, opts *ListOptions, cb func(repo *github.Repository) error) error {

	ctx := context.Background()

	cl, err := client.NewClient(ctx, opts.AccessToken)

	if err != nil {
		return err
	}

	gh_opts := &github.RepositoryListByOrgOptions{
		PerPage: 100,
	}

	for {

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// pass
		}

		possible, resp, err := cl.Repositories.ListByOrg(ctx, org, gh_opts)

		if err != nil {
			return err
		}

		for _, r := range possible {

			if len(opts.Prefix) > 0 {

				has_prefix := false

				for _, prefix := range opts.Prefix {
					if strings.HasPrefix(*r.Name, prefix) {
						has_prefix = true
						break
					}
				}

				if !has_prefix {
					continue
				}
			}

			if len(opts.Exclude) > 0 {

				is_excluded := false

				for _, prefix := range opts.Exclude {

					if strings.HasPrefix(*r.Name, prefix) {
						is_excluded = true
						break
					}
				}

				if is_excluded {
					continue
				}
			}

			if opts.Forked && !*r.Fork {
				continue
			}

			if opts.NotForked && *r.Fork {
				continue
			}

			if opts.ExcludeArchived && *r.Archived {
				continue
			}

			if opts.PushedSince != nil {

				if opts.Debug {
					log.Printf("SINCE %s pushed at %v (%v) : %t\n", *r.Name, r.PushedAt, *opts.PushedSince, r.PushedAt.Before(*opts.PushedSince))
				}

				if r.PushedAt.Before(*opts.PushedSince) {
					continue
				}
			}

			// https://pkg.go.dev/github.com/google/go-github/v71@v48.2.0/github#RepositoriesService.ListCommits
			// https://pkg.go.dev/github.com/google/go-github/v71@v48.2.0/github#CommitsListOptions
			// https://pkg.go.dev/github.com/google/go-github/v71@v48.2.0/github#RepositoryCommit
			// https://pkg.go.dev/github.com/google/go-github/v71@v48.2.0/github#Commit
			// https://pkg.go.dev/github.com/google/go-github/v71@v48.2.0/github#CommitFile

			if opts.EnsureCommits {

				commits_opts := &github.CommitsListOptions{}

				if opts.PushedSince != nil {
					commits_opts.Since = *opts.PushedSince
				}

				commits, _, err := cl.Repositories.ListCommits(ctx, org, *r.Name, commits_opts)

				if err != nil {
					return fmt.Errorf("Failed to list commits for %s, %w", *r.Name, err)
				}

				if len(commits) == 0 {
					continue
				}

				last_commit := commits[0]

				// START OF this does not check whether actual WOF files have been updated
				// It should also be reconciled with the repositories package

				list_opts := new(github.ListOptions)
				c, _, err := cl.Repositories.GetCommit(ctx, org, *r.Name, *last_commit.SHA, list_opts)

				if err != nil {
					return fmt.Errorf("Failed to get commit %s for %s, %w", *last_commit.SHA, *r.Name, err)
				}

				if len(c.Files) == 0 {
					slog.Info("No files in last commit", "org", org, "repo", *r.Name, "sha", *last_commit.SHA)
					continue
				}

				// END OF this does not check whether actual WOF files have been updated
			}

			err := cb(r)

			if err != nil {
				return fmt.Errorf("Failed to invoke callback for '%s', %w", *r.Name, err)
			}

		}

		if resp.NextPage == 0 {
			break
		}

		gh_opts.ListOptions.Page = resp.NextPage
	}

	return nil
}
