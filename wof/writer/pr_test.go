package writer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const test_original string = `{"type":"Feature","properties":{"wof:id":1234,"wof:repo":"test-repo","wof:name":"Old","wof:placetype":"venue"},"geometry":{"type":"Point","coordinates":[0,0]}}`

type rewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t *rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = t.target.Scheme
	req.URL.Host = t.target.Host
	req.Host = t.target.Host
	return t.base.RoundTrip(req)
}

type fakeGitHub struct {
	can_push bool
	// upstream is the content of the record on the base branch.
	upstream string
	// writes lists the requests that changed something.
	writes []string
	pr     map[string]any
	forked bool
}

func (f *fakeGitHub) ServeHTTP(rsp http.ResponseWriter, req *http.Request) {

	send := func(v any) {
		rsp.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rsp).Encode(v)
	}

	ref := map[string]any{"ref": "refs/heads/x", "object": map[string]any{"sha": "base-sha"}}
	p := req.URL.Path

	if req.Method != http.MethodGet {
		f.writes = append(f.writes, req.Method+" "+p)
	}

	switch {
	case p == "/user":
		send(map[string]any{"login": "someone", "id": 1})
	case p == "/repos/whosonfirst-data/test-repo":
		send(map[string]any{"name": "test-repo", "default_branch": "master", "permissions": map[string]bool{"push": f.can_push}})
	case (p == "/repos/someone/test-repo" || p == "/repos/some-org/test-repo") && !f.forked:
		http.NotFound(rsp, req)
	case p == "/repos/someone/test-repo" || p == "/repos/some-org/test-repo":
		send(map[string]any{"name": "test-repo", "fork": true, "parent": map[string]any{"full_name": "whosonfirst-data/test-repo"}})
	case p == "/repos/whosonfirst-data/test-repo/forks":
		f.forked = true
		rsp.WriteHeader(http.StatusAccepted)
		send(map[string]any{"name": "test-repo"})
	case strings.Contains(p, "/git/ref/heads/wof-cli-"):
		http.NotFound(rsp, req)
	case strings.Contains(p, "/git/ref/heads/"):
		send(ref)
	case strings.Contains(p, "/contents/"):
		send(map[string]any{"type": "file", "sha": blobSHA([]byte(f.upstream))})
	case strings.HasSuffix(p, "/git/refs"), strings.Contains(p, "/git/refs/"):
		send(ref)
	case strings.HasSuffix(p, "/git/trees"):
		send(map[string]any{"sha": "tree-sha"})
	case strings.Contains(p, "/commits/"):
		send(map[string]any{"sha": "base-sha", "commit": map[string]any{}})
	case strings.HasSuffix(p, "/git/commits"):
		send(map[string]any{"sha": "commit-sha"})
	case strings.HasSuffix(p, "/pulls") && req.Method == http.MethodPost:
		json.NewDecoder(req.Body).Decode(&f.pr)
		send(map[string]any{})
	case strings.HasSuffix(p, "/pulls"):
		send([]any{map[string]any{"html_url": "https://example.com/pr/1"}})
	default:
		http.Error(rsp, fmt.Sprintf("unexpected request %s %s", req.Method, p), http.StatusTeapot)
	}
}

func TestPullRequestWriter(t *testing.T) {

	ctx := context.Background()
	updated := strings.Replace(test_original, "Old", "New", 1)

	tests := []struct {
		name     string
		can_push bool
		pr_owner string
		gh_fork  bool
		// exists is true if the fork already exists
		exists bool
		// answer is the reply to being asked about a fork
		answer   bool
		asked    bool
		upstream string
		write    bool
		err      string
		head     string
	}{
		{name: "push access", can_push: true, upstream: test_original, write: true, head: "wof-cli-"},
		{name: "organization with push access", can_push: true, pr_owner: "some-org", gh_fork: true, upstream: test_original, write: true, head: "some-org:wof-cli-"},
		{name: "fork flag", gh_fork: true, upstream: test_original, write: true, head: "someone:wof-cli-"},
		{name: "fork approved", answer: true, asked: true, upstream: test_original, write: true, head: "someone:wof-cli-"},
		{name: "fork declined", asked: true, upstream: test_original, write: true, err: "-gh-fork"},
		{name: "existing fork", exists: true, upstream: test_original, write: true, head: "someone:wof-cli-"},
		{name: "conflict", upstream: "changed", write: true, err: "not the same"},
		{name: "nothing written", can_push: true, upstream: test_original},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			fake := &fakeGitHub{can_push: test.can_push, upstream: test.upstream, forked: test.exists}
			server := httptest.NewServer(fake)
			defer server.Close()

			target, err := url.Parse(server.URL)

			if err != nil {
				t.Fatal(err)
			}

			default_transport := http.DefaultTransport
			http.DefaultTransport = &rewriteTransport{target: target, base: default_transport}
			defer func() { http.DefaultTransport = default_transport }()

			asked := false
			default_confirm := confirm
			confirm = func(string) (bool, error) {
				asked = true
				return test.answer, nil
			}
			defer func() { confirm = default_confirm }()

			uri, err := ResolveWriterURI("wof-pr://", "constant://?val=token", test.pr_owner, test.gh_fork)

			if err != nil {
				t.Fatal(err)
			}

			set := NewWriterSet("", "", false)
			wr, err := set.Writer(ctx, uri)

			if err != nil {
				t.Fatal(err)
			}

			if test.write {

				err = SetOriginal(ctx, wr, []byte(test_original))

				if err != nil {
					t.Fatal(err)
				}

				_, err = wr.Write(ctx, "ignored", bytes.NewReader([]byte(updated)))

				if err != nil {
					t.Fatal(err)
				}
			}

			err = set.Close(ctx)

			if test.err != "" {

				if err == nil || !strings.Contains(err.Error(), test.err) {
					t.Fatalf("Expected error containing '%s', got %v", test.err, err)
				}

			} else if err != nil {
				t.Fatal(err)
			}

			var fork_err *ForkRequiredError

			if declined := test.asked && !test.answer; errors.As(err, &fork_err) != declined {
				t.Fatalf("Expected ForkRequiredError to be %t, got %v", declined, err)
			}

			if asked != test.asked {
				t.Fatalf("Expected asked to be %t, got %t", test.asked, asked)
			}

			if test.head == "" {

				if len(fake.writes) != 0 {
					t.Fatalf("Expected no changes, got %v", fake.writes)
				}

				return
			}

			head, _ := fake.pr["head"].(string)

			if !strings.HasPrefix(head, test.head) || fake.pr["base"] != "master" {
				t.Fatalf("Unexpected pull request, %v", fake.pr)
			}

			if owner, _, is_fork := strings.Cut(test.head, ":"); is_fork && !slices.Contains(fake.writes, "POST /repos/"+owner+"/test-repo/git/refs") {
				t.Fatalf("Expected branch in fork, got %v", fake.writes)
			}
		})
	}
}

func TestResolveWriterURIRequiresToken(t *testing.T) {

	_, err := ResolveWriterURI("wof-pr://", "", "", false)

	if err == nil {
		t.Fatal("Expected an error without an access token URI")
	}

	uri, err := ResolveWriterURI("stdout://", "", "", false)

	if err != nil || uri != "stdout://" {
		t.Fatalf("Expected other URIs to be unchanged, got '%s' %v", uri, err)
	}
}
