package reader

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/jtacoma/uritemplates"
	wof_reader "github.com/whosonfirst/go-reader/v2"
	"github.com/whosonfirst/go-whosonfirst/v5/findingaid/resolver"
	wof_uri "github.com/whosonfirst/go-whosonfirst/v5/uri"
)

// WHOSONFIRST_DATA_TEMPLATE is a URL template for the root `data` directory in Who's On First data repositories.
const WHOSONFIRST_DATA_TEMPLATE string = "https://raw.githubusercontent.com/whosonfirst-data/{repo}/master/data/"

// findingaid is a struct defining a resolver.Resolver and *uritemplates.UriTemplate pair
type findingaid struct {
	// resolver is the resolver.Resolver instance used to derive the Who's On First repository name for an ID.
	resolver resolver.Resolver
	// template is the compiled `uritemplates.UriTemplate` expanded with a {repo} value to derive reader URIs.
	template *uritemplates.UriTemplate
}

// FindingAidReader implements the `whosonfirst/go-reader` interface for use with Who's On First finding aids.
type FindingAidReader struct {
	// Reader is the embedded interface; it is left nil and its methods are implemented by FindingAidReader.
	wof_reader.Reader
	// findingaids are the resolver and template pairs, tried in order.
	findingaids []*findingaid
	// cache_readers is true if readers are kept for reuse.
	cache_readers bool
	// readers_mu guards readers.
	readers_mu sync.Mutex
	// readers maps a reader URI to the reader created for it.
	readers map[string]wof_reader.Reader
}

func init() {
	ctx := context.Background()
	wof_reader.RegisterReader(ctx, "findingaid", NewFindingAidReader)
}

// NewFindingAidReader will return a new `whosonfirst/go-reader.Reader` instance for reading Who's On First
// documents by first resolving a URL using a Who's On First finding aid. 'uri' takes one of these forms:
//
//	findingaid://{RESOLVER_SCHEME}/{PATH}?{QUERY}&template={TEMPLATE}
//	findingaid://{http|https}/{HOST}/{PATH}?{QUERY}&template={TEMPLATE}
//	findingaid://multi?resolver={RESOLVER_URI}&resolver={RESOLVER_URI}
//
// In the first form the first segment of {PATH} becomes the host of the resolver URI and the rest its path, except
// for the "parquet" scheme where {PATH} is a file path (findingaid://parquet/path/to/file.parquet). In the second
// {HOST} and {PATH} become its host and path. In both, {QUERY} is passed to the resolver. {TEMPLATE} is an
// optional URI template with a {repo} variable, used to derive reader URIs; it defaults to WHOSONFIRST_DATA_TEMPLATE.
// In the third form each {RESOLVER_URI} is a resolver URI, optionally with its own ?template= parameter.
//
// The reader created for each repository is kept and reused, which also shares any rate limit it has (the
// go-reader HTTP reader allows three requests a second). Add ?reader-cache=false to create one for every request.
func NewFindingAidReader(ctx context.Context, uri string) (wof_reader.Reader, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URL, %w", err)
	}

	q := u.Query()

	cache_readers := true

	if q.Has("reader-cache") {

		v, err := strconv.ParseBool(q.Get("reader-cache"))

		if err != nil {
			return nil, fmt.Errorf("Failed to parse ?reader-cache= parameter, %w", err)
		}

		cache_readers = v
	}

	findingaids := make([]*findingaid, 0)

	logger := slog.Default()
	logger = logger.With("scheme", u.Host)

	switch u.Host {
	case "multi":

		for _, rt_uri := range q["resolver"] {

			rt_u, err := url.Parse(rt_uri)

			if err != nil {
				return nil, fmt.Errorf("Failed to parse resolver URI, %w", err)
			}

			fa_u := url.URL{}
			fa_u.Scheme = "findingaid"
			fa_u.Host = rt_u.Scheme
			fa_u.Path = rt_u.Host + rt_u.Path
			fa_u.RawQuery = rt_u.RawQuery

			fa_uri := fa_u.String()

			r, t, err := deriveResolverAndTemplate(ctx, fa_uri)

			if err != nil {
				return nil, fmt.Errorf("Failed to derive resolver and template from ?resolver= URI, %w", err)
			}

			fa := &findingaid{
				resolver: r,
				template: t,
			}

			logger.Debug("Add findingaid reader", "uri", fa_uri)
			findingaids = append(findingaids, fa)
		}

	default:

		r, t, err := deriveResolverAndTemplate(ctx, uri)

		if err != nil {
			return nil, err
		}

		logger.Debug("Add findingaid reader", "uri", uri)

		findingaids = []*findingaid{
			&findingaid{
				resolver: r,
				template: t,
			},
		}
	}

	r := &FindingAidReader{
		findingaids:   findingaids,
		cache_readers: cache_readers,
		readers:       make(map[string]wof_reader.Reader),
	}

	return r, nil
}

// Exists returns a boolean indicating whether the document resolved by `uri` exists, using the reader derived for `uri`.
func (r *FindingAidReader) Exists(ctx context.Context, uri string) (bool, error) {

	new_r, rel_path, err := r.getReaderAndPath(ctx, uri)

	if err != nil {
		return false, fmt.Errorf("Failed to derive reader and path, %w", err)
	}

	return new_r.Exists(ctx, rel_path)
}

// Read returns an `io.ReadSeekCloser` instance for the document resolved by `uri`.
func (r *FindingAidReader) Read(ctx context.Context, uri string) (io.ReadSeekCloser, error) {

	new_r, rel_path, err := r.getReaderAndPath(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive reader and path, %w", err)
	}

	fh, err := new_r.Read(ctx, rel_path)

	if err != nil {
		return nil, fmt.Errorf("Failed to read %s (%s), %w", uri, rel_path, err)
	}

	return fh, nil
}

// ReaderURI returns `uri` unchanged; it does not consult the finding aid.
func (r *FindingAidReader) ReaderURI(ctx context.Context, uri string) string {
	return uri
}

// getReaderAndPath returns the `whosonfirst/go-reader.Reader` instance, and the relative path,
// to use for reading documents resolved by `uri`.
func (r *FindingAidReader) getReaderAndPath(ctx context.Context, uri string) (wof_reader.Reader, string, error) {

	reader_uri, rel_path, err := r.getReaderURIAndPath(ctx, uri)

	if err != nil {
		return nil, "", fmt.Errorf("Failed to derive reader URI and path, %w", err)
	}

	new_r, err := r.getReader(ctx, reader_uri)

	if err != nil {
		return nil, "", fmt.Errorf("Failed to create reader, %w", err)
	}

	return new_r, rel_path, nil
}

// getReader returns the reader for 'reader_uri', creating it unless one has been kept.
func (r *FindingAidReader) getReader(ctx context.Context, reader_uri string) (wof_reader.Reader, error) {

	if !r.cache_readers {
		return wof_reader.NewReader(ctx, reader_uri)
	}

	r.readers_mu.Lock()
	defer r.readers_mu.Unlock()

	if cached_r, ok := r.readers[reader_uri]; ok {
		return cached_r, nil
	}

	// The reader outlives this request
	new_r, err := wof_reader.NewReader(context.WithoutCancel(ctx), reader_uri)

	if err != nil {
		return nil, err
	}

	r.readers[reader_uri] = new_r
	return new_r, nil
}

// getReaderURIAndPath returns the `whosonfirst/go-reader.Reader` URI, and the relative path,
// to use for reading documents resolved by `uri`. Finding aids are tried in order, skipping those whose
// resolver returns resolver.ErrNotFound; any other error is returned immediately.
func (r *FindingAidReader) getReaderURIAndPath(ctx context.Context, uri string) (string, string, error) {

	// TBD: cache this?

	logger := slog.Default()
	logger = logger.With("uri", uri)

	id, uri_args, err := wof_uri.ParseURI(uri)

	if err != nil {
		logger.Error("Failed to parse URI", "error", err)
		return "", "", fmt.Errorf("Failed to parse URI, %w", err)
	}

	rel_path, err := wof_uri.Id2RelPath(id, uri_args)

	if err != nil {
		logger.Error("Failed to derive relative path for ID", "id", id, "error", err)
		return "", "", fmt.Errorf("Failed to derive path, %w", err)
	}

	for idx, fa := range r.findingaids {

		logger.Debug("Get repo", "findingaid", idx, "id", id)
		repo, err := fa.resolver.GetRepo(ctx, id)

		if err != nil {

			if err == resolver.ErrNotFound {
				logger.Debug("Failed to derive repo with resolver, not found", "id", id)
				continue
			}

			logger.Error("Failed to derive repo with resolver", "id", id, "error", err)
			return "", "", fmt.Errorf("Failed to derive repo, %w", err)
		}

		values := map[string]any{
			"repo": repo,
		}

		reader_uri, err := fa.template.Expand(values)

		if err != nil {
			logger.Error("Failed to expand template for resolver", "repo", repo, "template", fa.template, "error", err)
			return "", "", fmt.Errorf("Failed to derive reader URI, %w", err)
		}

		logger.Debug("Return reader URI for resolver", "reader_uri", reader_uri, "rel_path", rel_path)
		return reader_uri, rel_path, nil
	}

	return "", "", fmt.Errorf("Failed to derive repo, no findingaid matches")
}

// deriveResolverAndTemplate creates the resolver and URI template described by the findingaid:// URI 'uri'
// (see NewFindingAidReader).
func deriveResolverAndTemplate(ctx context.Context, uri string) (resolver.Resolver, *uritemplates.UriTemplate, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, nil, err
	}

	q := u.Query()

	uri_template := WHOSONFIRST_DATA_TEMPLATE

	if q.Get("template") != "" {
		uri_template = q.Get("template")
	}

	uri_template, err = url.QueryUnescape(uri_template)

	if err != nil {
		return nil, nil, fmt.Errorf("Failed to unescape ?template= parameter, %w", err)
	}

	t, err := uritemplates.Parse(uri_template)

	if err != nil {
		return nil, nil, fmt.Errorf("Failed to parse URI template, %w", err)
	}

	q.Del("template")
	q.Del("reader-cache")
	u.RawQuery = q.Encode()

	r_uri := deriveResolverURI(u)

	r, err := resolver.NewResolver(ctx, r_uri)

	if err != nil {
		return nil, nil, fmt.Errorf("Failed to create resolver, %w", err)
	}

	return r, t, nil
}

// deriveResolverURI rewrites a findingaid://{SCHEME}/{PATH}?{QUERY} URI as the resolver URI it describes. For
// "parquet" {PATH} is a file path; for other schemes its first segment is the host of the resolver URI.
func deriveResolverURI(u *url.URL) string {

	ru := &url.URL{
		Scheme:   u.Host,
		RawQuery: u.RawQuery,
	}

	switch u.Host {
	case "parquet":
		ru.Path = u.Path
	default:

		host, path, found := strings.Cut(strings.TrimLeft(u.Path, "/"), "/")
		ru.Host = host

		if found {
			ru.Path = "/" + path
		}
	}

	return ru.String()
}
