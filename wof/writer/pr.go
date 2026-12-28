package writer

import (
	"bytes"
	"context"
	"crypto/sha1"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"uuid"

	"github.com/aaronland/gocloud/runtimevar"
	"github.com/google/go-github/v93/github"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/alt"
	"github.com/whosonfirst/go-whosonfirst/v5/feature/properties"
	wof_uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
	gh_writer "github.com/whosonfirst/go-writer-github/v3"
	wof_writer "github.com/whosonfirst/go-writer/v3"
	"golang.org/x/oauth2"
)

// PR_SCHEME is the URI scheme under which `NewPullRequestWriter` is registered with go-writer.
const PR_SCHEME string = "wof-pr"

// PR_DEFAULT_OWNER is the GitHub organization that pull requests are opened against unless the writer URI names another.
const PR_DEFAULT_OWNER string = "whosonfirst-data"

func init() {
	ctx := context.Background()
	err := wof_writer.RegisterWriter(ctx, PR_SCHEME, NewPullRequestWriter)

	if err != nil {
		panic(err)
	}
}

// originalSetter is implemented by writers which need to know the content of a record before it was changed.
type originalSetter interface {
	SetOriginal(context.Context, []byte) error
}

// SetOriginal tells 'wr' the content that a record had when it was read, before any changes. Writers created with
// the "wof-pr://" scheme use it to avoid overwriting changes made by other people. It does nothing for other writers.
func SetOriginal(ctx context.Context, wr wof_writer.Writer, body []byte) error {

	s, ok := wr.(originalSetter)

	if !ok {
		return nil
	}

	return s.SetOriginal(ctx, body)
}

// AddPullRequestFlags adds the flags used to configure a "wof-pr://" writer to 'fs'.
func AddPullRequestFlags(fs *flag.FlagSet, access_token_uri *string, pr_owner *string, gh_fork *bool) {
	fs.StringVar(access_token_uri, "gh-access-token-uri", "", "A gocloud.dev/runtimevar URI (or the path to a file) containing a GitHub API access token. Required if a writer URI is \"wof-pr://\".")
	fs.StringVar(pr_owner, "gh-pr-owner", "", "A GitHub organization whose fork \"wof-pr://\" pull requests are made from. If empty, branches are created in the target repository, or in your own fork if you don't have push access.")
	fs.BoolVar(gh_fork, "gh-fork", false, "Create any fork needed by \"wof-pr://\" without asking. Otherwise you are asked first.")
}

// ResolveWriterURI adds the values of the -gh-access-token-uri, -gh-pr-owner and -gh-fork flags to 'uri' if it is a
// "wof-pr://" writer URI. Other URIs are returned unchanged.
func ResolveWriterURI(uri string, access_token_uri string, pr_owner string, gh_fork bool) (string, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return "", fmt.Errorf("Failed to parse writer URI, %w", err)
	}

	if u.Scheme != PR_SCHEME {
		return uri, nil
	}

	q := u.Query()

	if access_token_uri != "" {
		q.Set("access_token_uri", access_token_uri)
	}

	if pr_owner != "" {
		q.Set("pr-owner", pr_owner)
	}

	if gh_fork {
		q.Set("fork", "true")
	}

	if q.Get("access_token_uri") == "" {
		return "", fmt.Errorf("-gh-access-token-uri may not be empty if the writer URI is '%s://'", PR_SCHEME)
	}

	u.RawQuery = q.Encode()
	return u.String(), nil
}

// PullRequestWriter implements the `whosonfirst/go-writer/v3.Writer` interface. Records are held in memory until
// `Close` is called, which opens one pull request for each repository (the records' wof:repo) that was written to,
// using a "githubapi-pr://" writer. What it adds to that writer is choosing the repository and path from each record
// and refusing to overwrite changes made by other people.
type PullRequestWriter struct {
	// Writer is the embedded interface; it is never assigned and all its methods are implemented by PullRequestWriter.
	wof_writer.Writer
	client      *github.Client
	user        *github.User
	token       string
	owner       string
	branch      string
	pr_owner    string
	create_fork bool
	// allowed_forks records the forks permitted by `AllowFork`.
	allowed_forks map[ForkRequiredError]bool
	title         string
	description   string
	mutex         sync.Mutex
	// originals maps "{repo}/{path}" to the git blob SHA of the record as it was read.
	originals map[string]string
	// pending maps a repository to the records (keyed by path) to be written to it.
	pending map[string]map[string][]byte
}

// NewPullRequestWriter returns a new `PullRequestWriter` configured by 'uri' in the form of:
//
//	wof-pr://{OWNER}?access_token_uri={URI}
//
// {OWNER} defaults to "whosonfirst-data". Other parameters are:
//
//   - `?access_token_uri=` A `gocloud.dev/runtimevar` URI or file path containing a GitHub API access token. Required.
//   - `?pr-owner=` An organization whose fork pull requests are made from. If empty, branches are created in the target
//     repository, or in the token user's fork if the token has no push access.
//   - `?fork=` If true, create any fork which is needed. Otherwise `Close` returns a `*ForkRequiredError`.
//   - `?branch=` The branch to open pull requests against. Defaults to each repository's default branch.
//   - `?pr-title=` The title of pull requests. Derived from the records if empty.
//   - `?pr-description=` The commit message and description of pull requests. Derived from the records if empty.
func NewPullRequestWriter(ctx context.Context, uri string) (wof_writer.Writer, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	token_uri := q.Get("access_token_uri")

	if token_uri == "" {
		return nil, fmt.Errorf("Missing access_token_uri parameter")
	}

	token, err := runtimevar.StringVar(ctx, token_uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive access token from URI, %w", err)
	}

	token = strings.TrimSpace(token)

	if token == "" {
		return nil, fmt.Errorf("Access token is empty")
	}

	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	client, err := github.NewClient(github.WithHTTPClient(oauth2.NewClient(ctx, ts)))

	if err != nil {
		return nil, fmt.Errorf("Failed to create GitHub client, %w", err)
	}

	user, _, err := client.Users.Get(ctx, "")

	if err != nil {
		return nil, fmt.Errorf("Unable to retrieve user for access token, %w", err)
	}

	owner := u.Host

	if owner == "" {
		owner = PR_DEFAULT_OWNER
	}

	create_fork := false

	if q.Has("fork") {

		create_fork, err = strconv.ParseBool(q.Get("fork"))

		if err != nil {
			return nil, fmt.Errorf("Invalid fork parameter, %w", err)
		}
	}

	wr := &PullRequestWriter{
		create_fork:   create_fork,
		allowed_forks: make(map[ForkRequiredError]bool),
		client:        client,
		user:          user,
		token:         token,
		owner:         owner,
		branch:        q.Get("branch"),
		pr_owner:      q.Get("pr-owner"),
		title:         q.Get("pr-title"),
		description:   q.Get("pr-description"),
		originals:     make(map[string]string),
		pending:       make(map[string]map[string][]byte),
	}

	return wr, nil
}

// recordLocation returns the repository and the path, relative to the repository root, of the record 'body'.
func recordLocation(body []byte) (string, string, error) {

	id, err := properties.Id(body)

	if err != nil {
		return "", "", fmt.Errorf("Failed to derive wof:id, %w", err)
	}

	repo, err := properties.Repo(body)

	if err != nil {
		return "", "", fmt.Errorf("Failed to derive wof:repo for %d, %w", id, err)
	}

	if repo == "" || repo == "." || repo == ".." || strings.ContainsAny(repo, "/\\?#%") {
		return "", "", fmt.Errorf("Record %d has an invalid wof:repo, '%s'", id, repo)
	}

	args := []*wof_uri.URIArgs{}

	if alt.IsAlt(body) {

		label, err := properties.AltLabel(body)

		if err != nil {
			return "", "", fmt.Errorf("Failed to derive alt label for %d, %w", id, err)
		}

		alt_args, err := wof_uri.NewAlternateURIArgsFromAltLabel(label)

		if err != nil {
			return "", "", fmt.Errorf("Failed to derive URI args from label '%s', %w", label, err)
		}

		args = append(args, alt_args)
	}

	rel_path, err := wof_uri.Id2RelPath(id, args...)

	if err != nil {
		return "", "", fmt.Errorf("Failed to derive path for %d, %w", id, err)
	}

	return repo, path.Join("data", rel_path), nil
}

// blobSHA returns the SHA that git assigns to a file containing 'body'.
func blobSHA(body []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(body))
	h.Write(body)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// SetOriginal records the content of a record as it was read. Only the first value for a record is kept.
func (wr *PullRequestWriter) SetOriginal(ctx context.Context, body []byte) error {

	repo, rel_path, err := recordLocation(body)

	if err != nil {
		return err
	}

	key := path.Join(repo, rel_path)

	wr.mutex.Lock()
	defer wr.mutex.Unlock()

	_, exists := wr.originals[key]

	if !exists {
		wr.originals[key] = blobSHA(body)
	}

	return nil
}

// Write holds the record read from 'r' until `Close` is called. The repository and path are derived from the record
// itself so 'key' is ignored. Writing the same record again replaces it.
func (wr *PullRequestWriter) Write(ctx context.Context, key string, r io.ReadSeeker) (int64, error) {

	body, err := io.ReadAll(r)

	if err != nil {
		return 0, fmt.Errorf("Failed to read body, %w", err)
	}

	repo, rel_path, err := recordLocation(body)

	if err != nil {
		return 0, err
	}

	wr.mutex.Lock()
	defer wr.mutex.Unlock()

	if wr.pending[repo] == nil {
		wr.pending[repo] = make(map[string][]byte)
	}

	wr.pending[repo][rel_path] = body
	return int64(len(body)), nil
}

// WriterURI returns the value of 'key'.
func (wr *PullRequestWriter) WriterURI(ctx context.Context, key string) string {
	return key
}

// Flush is a no-op; pull requests are only opened by `Close`.
func (wr *PullRequestWriter) Flush(ctx context.Context) error {
	return nil
}

// SetLogger is a no-op to conform to the `Writer` interface and returns nil.
func (wr *PullRequestWriter) SetLogger(ctx context.Context, logger *log.Logger) error {
	return nil
}

// Close opens a pull request for each repository with records to write. All repositories are checked before the first
// pull request is opened. Nothing happens if nothing was written. If a fork is needed and not permitted a
// `*ForkRequiredError` is returned, before anything is changed, and `Close` may be called again after `AllowFork`.
func (wr *PullRequestWriter) Close(ctx context.Context) error {

	wr.mutex.Lock()
	defer wr.mutex.Unlock()

	repos := slices.Sorted(maps.Keys(wr.pending))
	branches := make(map[string]string)
	heads := make(map[string]string)

	for _, repo := range repos {

		branch, head, err := wr.check(ctx, repo)

		if err != nil {
			return err
		}

		branches[repo] = branch
		heads[repo] = head
	}

	for _, repo := range repos {

		err := wr.open(ctx, repo, branches[repo], heads[repo])

		if err != nil {
			return fmt.Errorf("Failed to open pull request for %s/%s, %w", wr.owner, repo, err)
		}

		delete(wr.pending, repo)
	}

	return nil
}

// headOwner returns the account in which to create the pull request's branch for 'repo'. That is the organization
// wr.pr_owner if set, otherwise wr.owner if the token has push access, otherwise the token's user. If that means a
// fork which doesn't exist yet, permission to create it is required.
func (wr *PullRequestWriter) headOwner(ctx context.Context, repo string, can_push bool) (string, error) {

	head := wr.pr_owner

	if head == "" || strings.EqualFold(head, wr.owner) {

		if can_push {
			return wr.owner, nil
		}

		head = wr.user.GetLogin()
	}

	source := fmt.Sprintf("%s/%s", wr.owner, repo)

	r, rsp, err := wr.client.Repositories.Get(ctx, head, repo)

	if err == nil {

		if !r.GetFork() || (!strings.EqualFold(r.GetParent().GetFullName(), source) && !strings.EqualFold(r.GetSource().GetFullName(), source)) {
			return "", fmt.Errorf("%s/%s exists but is not a fork of %s", head, repo, source)
		}

		return head, nil
	}

	if rsp == nil || rsp.StatusCode != http.StatusNotFound {
		return "", fmt.Errorf("Failed to retrieve %s/%s, %w", head, repo, err)
	}

	fork_required := ForkRequiredError{Source: source, Account: head}

	if !wr.create_fork && !wr.allowed_forks[fork_required] {
		return "", &fork_required
	}

	return head, nil
}

// AllowFork permits the fork described by 'e', which was returned by `Close`, to be created when `Close` is called again.
func (wr *PullRequestWriter) AllowFork(e *ForkRequiredError) {

	wr.mutex.Lock()
	defer wr.mutex.Unlock()

	wr.allowed_forks[*e] = true
}

// check determines the base branch for 'repo', and the account in which to create the pull request's branch, and checks
// that the pull request can be created.
func (wr *PullRequestWriter) check(ctx context.Context, repo string) (string, string, error) {

	full_name := fmt.Sprintf("%s/%s", wr.owner, repo)

	r, _, err := wr.client.Repositories.Get(ctx, wr.owner, repo)

	if err != nil {
		return "", "", fmt.Errorf("Failed to retrieve %s, %w", full_name, err)
	}

	branch := wr.branch

	if branch == "" {
		branch = r.GetDefaultBranch()
	}

	ref, _, err := wr.client.Git.GetRef(ctx, wr.owner, repo, "refs/heads/"+branch)

	if err != nil {
		return "", "", fmt.Errorf("Failed to retrieve branch '%s' of %s, %w", branch, full_name, err)
	}

	for rel_path := range wr.pending[repo] {

		original, exists := wr.originals[path.Join(repo, rel_path)]

		if !exists {
			continue
		}

		opts := &github.RepositoryContentGetOptions{
			Ref: ref.GetObject().GetSHA(),
		}

		file, _, rsp, err := wr.client.Repositories.GetContents(ctx, wr.owner, repo, rel_path, opts)

		if err != nil && (rsp == nil || rsp.StatusCode != http.StatusNotFound) {
			return "", "", fmt.Errorf("Failed to retrieve %s from %s, %w", rel_path, full_name, err)
		}

		if err != nil || file.GetSHA() != original {
			return "", "", fmt.Errorf("The copy of %s that was edited is not the same as the one on the '%s' branch of %s. Update your copy and try again", rel_path, branch, full_name)
		}
	}

	// Last, so that a fork is never requested for a pull request which can't be opened
	head, err := wr.headOwner(ctx, repo, r.GetPermissions().GetPush())

	if err != nil {
		return "", "", err
	}

	return branch, head, nil
}

// open uses a "githubapi-pr://" writer to commit the records for 'repo' to a new branch and open the pull request.
func (wr *PullRequestWriter) open(ctx context.Context, repo string, branch string, head string) error {

	files := wr.pending[repo]
	paths := slices.Sorted(maps.Keys(files))

	author := wr.user.GetName()

	if author == "" {
		author = wr.user.GetLogin()
	}

	email := wr.user.GetEmail()

	if email == "" {
		email = fmt.Sprintf("%d+%s@users.noreply.github.com", wr.user.GetID(), wr.user.GetLogin())
	}

	title := wr.title

	if title == "" {
		title = pullRequestTitle(files)
	}

	description := wr.description

	if description == "" {
		description = fmt.Sprintf("Updating:\n\n- %s", strings.Join(paths, "\n- "))
	}

	q := url.Values{}
	q.Set("access_token", wr.token)
	q.Set("branch", branch)
	q.Set("pr-branch", fmt.Sprintf("wof-cli-%s", uuid.New().String()))
	q.Set("pr-title", title)
	q.Set("pr-description", description)
	q.Set("pr-author", author)
	q.Set("pr-email", email)

	if head != wr.owner {
		q.Set("pr-owner", head)
		q.Set("ensure-repo", "true")
	}

	u := url.URL{
		Scheme:   gh_writer.GITHUBAPI_PR_SCHEME,
		Host:     wr.owner,
		Path:     repo,
		RawQuery: q.Encode(),
	}

	gh, err := wof_writer.NewWriter(ctx, u.String())

	if err != nil {
		return fmt.Errorf("Failed to create GitHub writer, %w", err)
	}

	for _, rel_path := range paths {

		_, err := gh.Write(ctx, rel_path, bytes.NewReader(files[rel_path]))

		if err != nil {
			return fmt.Errorf("Failed to write %s, %w", rel_path, err)
		}
	}

	// The "githubapi-pr://" writer creates the fork if necessary, commits, opens the pull request and logs its URL
	return gh.Close(ctx)
}

// pullRequestTitle derives a title for a pull request changing 'files'.
func pullRequestTitle(files map[string][]byte) string {

	if len(files) != 1 {
		return fmt.Sprintf("Update %d records", len(files))
	}

	for rel_path, body := range files {

		name, name_err := properties.Name(body)
		pt, pt_err := properties.Placetype(body)

		// Alternate geometry records needn't have a name or placetype
		if name_err != nil || pt_err != nil || alt.IsAlt(body) {
			return fmt.Sprintf("Update %s", path.Base(rel_path))
		}

		return fmt.Sprintf("Update %s %s", pt, name)
	}

	return ""
}
