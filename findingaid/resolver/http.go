package resolver

import (
	"context"
	"fmt"
	"io"
	_ "log"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// re_repo_name matches the characters allowed in a repository name.
var re_repo_name = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// DefaultHTTPTimeout is the default timeout for requests made by HTTPResolver.
const DefaultHTTPTimeout time.Duration = 30 * time.Second

// DefaultHTTPMaxBodyBytes is the default maximum size (1 MiB) of a response body read by HTTPResolver.
const DefaultHTTPMaxBodyBytes int64 = 1 << 20

// HTTPResolver implements the `Resolver` interface for data stored in a database exposed via an HTTP endpoint.
type HTTPResolver struct {
	// Resolver is the embedded interface; it is left nil and its methods are implemented by HTTPResolver.
	Resolver
	// endpoint is the URL of the HTTP endpoint; the ID being resolved is appended to its path.
	endpoint string
	// user_agent is the User-Agent header sent with requests, if not empty.
	user_agent string
	// timeout is the overall time limit for a request, including reading the response body. Zero means no limit.
	timeout time.Duration
	// max_body_bytes is the maximum number of response body bytes that will be read. Zero or less means no limit.
	max_body_bytes int64
}

func init() {
	ctx := context.Background()
	RegisterResolver(ctx, "http", NewHTTPResolver)
	RegisterResolver(ctx, "https", NewHTTPResolver)
}

// NewHTTPResolver will return a new `Resolver` instance for resolving repository names
// and IDs stored in a database exposed via an HTTP endpoint. The endpoint must respond with a repository name
// (surrounding whitespace is ignored); any other response is an error. 'uri' is the endpoint and may contain the
// following query parameters:
//
//   - `?user-agent=` The User-Agent header to send with requests (this parameter is also passed on to the endpoint).
//   - `?timeout=` A Go duration string (for example "10s") setting the time limit for each request. Defaults to DefaultHTTPTimeout; "0" disables the limit. Not sent to the endpoint.
//   - `?max-body-bytes=` The maximum number of response body bytes to read. Defaults to DefaultHTTPMaxBodyBytes; "0" disables the limit. Not sent to the endpoint.
func NewHTTPResolver(ctx context.Context, uri string) (Resolver, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URL, %w", err)
	}

	q := u.Query()

	r := &HTTPResolver{
		timeout:        DefaultHTTPTimeout,
		max_body_bytes: DefaultHTTPMaxBodyBytes,
	}

	if q.Has("timeout") {

		d, err := time.ParseDuration(q.Get("timeout"))

		if err != nil || d < 0 {
			return nil, fmt.Errorf("Invalid timeout parameter '%s'", q.Get("timeout"))
		}

		r.timeout = d
		q.Del("timeout")
	}

	if q.Has("max-body-bytes") {

		n, err := strconv.ParseInt(q.Get("max-body-bytes"), 10, 64)

		if err != nil || n < 0 {
			return nil, fmt.Errorf("Invalid max-body-bytes parameter '%s'", q.Get("max-body-bytes"))
		}

		r.max_body_bytes = n
		q.Del("max-body-bytes")
	}

	u.RawQuery = q.Encode()
	r.endpoint = u.String()
	ua := q.Get("user-agent")

	if ua != "" {
		r.user_agent = ua
	}

	return r, nil
}

// GetRepo returns the name of the repository associated with this ID in a Who's On First finding aid.
func (r *HTTPResolver) GetRepo(ctx context.Context, id int64) (string, error) {

	u, err := url.Parse(r.endpoint)

	if err != nil {
		return "", fmt.Errorf("Failed to parse endpoint URL, %w", err)
	}

	str_id := strconv.FormatInt(id, 10)
	u.Path = path.Join(u.Path, str_id)

	url := u.String()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)

	if err != nil {
		return "", fmt.Errorf("Failed to create new request, %w", err)
	}

	if r.user_agent != "" {
		req.Header.Set("User-Agent", r.user_agent)
	}

	cl := &http.Client{
		Timeout: r.timeout,
	}

	rsp, err := cl.Do(req)

	if err != nil {
		return "", fmt.Errorf("Failed to execute request, %w", err)
	}

	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {

		switch rsp.StatusCode {
		case http.StatusNotFound:
			return "", ErrNotFound
		default:
			return "", fmt.Errorf("Unexpected status code: %s", rsp.Status)
		}
	}

	var body_r io.Reader = rsp.Body

	if r.max_body_bytes > 0 {
		body_r = http.MaxBytesReader(nil, rsp.Body, r.max_body_bytes)
	}

	body, err := io.ReadAll(body_r)

	if err != nil {
		return "", fmt.Errorf("Failed to read body, %w", err)
	}

	repo := strings.TrimSpace(string(body))

	if !re_repo_name.MatchString(repo) {
		return "", fmt.Errorf("Response from %s is not a repository name (content type '%s')", url, rsp.Header.Get("Content-Type"))
	}

	return repo, nil
}

// Close does nothing and returns nil.
func (r *HTTPResolver) Close() error {
	return nil
}
