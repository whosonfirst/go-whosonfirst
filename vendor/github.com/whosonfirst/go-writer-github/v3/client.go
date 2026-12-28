package writer

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/aaronland/gocloud/runtimevar"
	"github.com/google/go-github/v93/github"
	"golang.org/x/oauth2"
)

// newClient returns a GitHub API client authenticated using the ?access_token= parameter or, if that
// is empty (or "{access_token}"), the value of the gocloud.dev/runtimevar URI in ?access_token_uri=.
func newClient(ctx context.Context, q url.Values) (*github.Client, error) {

	token := q.Get("access_token")
	token_uri := q.Get("access_token_uri")

	if token_uri != "" && (token == "" || token == "{access_token}") {

		v, err := runtimevar.StringVar(ctx, token_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to derive access token from access_token_uri, %w", err)
		}

		token = strings.TrimSpace(v)
	}

	if token == "" {
		return nil, errors.New("Missing access token")
	}

	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)

	tc := oauth2.NewClient(ctx, ts)
	return github.NewClient(github.WithHTTPClient(tc))
}

// resolveBranch returns 'branch' or, if it is empty, the default branch of {owner}/{repo}.
func resolveBranch(ctx context.Context, client *github.Client, owner string, repo string, branch string) (string, error) {

	if branch != "" {
		return branch, nil
	}

	r, _, err := client.Repositories.Get(ctx, owner, repo)

	if err != nil {
		return "", fmt.Errorf("Failed to determine default branch for %s/%s, %w", owner, repo, err)
	}

	if r.GetDefaultBranch() == "" {
		return DEFAULT_BRANCH, nil
	}

	return r.GetDefaultBranch(), nil
}
