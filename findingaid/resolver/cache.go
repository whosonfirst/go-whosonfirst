package resolver

import (
	"container/list"
	"context"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// DefaultCacheSize is the default maximum number of lookups remembered by CacheResolver.
const DefaultCacheSize int = 10000

// DefaultCacheTTL is the default length of time that CacheResolver remembers a lookup.
const DefaultCacheTTL time.Duration = 5 * time.Minute

// CacheResolver implements the `Resolver` interface by remembering the successful lookups of another resolver.
type CacheResolver struct {
	// Resolver is the embedded interface; it is left nil and its methods are implemented by CacheResolver.
	Resolver
	// resolver is the resolver whose results are cached.
	resolver Resolver
	// size is the maximum number of entries.
	size int
	// ttl is how long an entry is used for. Zero means indefinitely.
	ttl time.Duration

	// mu guards entries and order.
	mu sync.Mutex
	// entries maps an ID to its element in order.
	entries map[int64]*list.Element
	// order holds cacheEntry values, most recently used first.
	order *list.List
}

type cacheEntry struct {
	id      int64
	repo    string
	expires time.Time
}

func init() {
	ctx := context.Background()
	RegisterResolver(ctx, "cache", NewCacheResolver)
}

// NewCacheResolver will return a new `Resolver` instance which caches the results of another one. 'uri' takes
// the form of cache://?resolver={RESOLVER_URI}&size={SIZE}&ttl={TTL}
//
// Where:
//   - {RESOLVER_URI} is the URI of the resolver to cache, which must be URL-escaped if it has a query.
//   - {SIZE} is the maximum number of lookups to remember, discarding the least recently used. Defaults to DefaultCacheSize.
//   - {TTL} is a Go duration string for how long to remember each one. Defaults to DefaultCacheTTL; "0" means indefinitely.
//
// Errors, including ErrNotFound, are not cached.
func NewCacheResolver(ctx context.Context, uri string) (Resolver, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URL, %w", err)
	}

	q := u.Query()

	r := &CacheResolver{
		size:    DefaultCacheSize,
		ttl:     DefaultCacheTTL,
		entries: make(map[int64]*list.Element),
		order:   list.New(),
	}

	if q.Has("size") {

		n, err := strconv.Atoi(q.Get("size"))

		if err != nil || n < 1 {
			return nil, fmt.Errorf("Invalid size parameter '%s'", q.Get("size"))
		}

		r.size = n
	}

	if q.Has("ttl") {

		d, err := time.ParseDuration(q.Get("ttl"))

		if err != nil || d < 0 {
			return nil, fmt.Errorf("Invalid ttl parameter '%s'", q.Get("ttl"))
		}

		r.ttl = d
	}

	if q.Get("resolver") == "" {
		return nil, fmt.Errorf("URI has no ?resolver= parameter")
	}

	r.resolver, err = NewResolver(ctx, q.Get("resolver"))

	if err != nil {
		return nil, fmt.Errorf("Failed to create resolver for '%s', %w", q.Get("resolver"), err)
	}

	return r, nil
}

// GetRepo returns the cached repository name for 'id' or else asks the underlying resolver for it.
func (r *CacheResolver) GetRepo(ctx context.Context, id int64) (string, error) {

	repo, ok := r.get(id)

	if ok {
		return repo, nil
	}

	repo, err := r.resolver.GetRepo(ctx, id)

	if err != nil {
		return "", err
	}

	r.set(id, repo)
	return repo, nil
}

// Close closes the underlying resolver.
func (r *CacheResolver) Close() error {
	return r.resolver.Close()
}

func (r *CacheResolver) get(id int64) (string, bool) {

	r.mu.Lock()
	defer r.mu.Unlock()

	el, ok := r.entries[id]

	if !ok {
		return "", false
	}

	e := el.Value.(cacheEntry)

	if !e.expires.IsZero() && time.Now().After(e.expires) {
		r.order.Remove(el)
		delete(r.entries, id)
		return "", false
	}

	r.order.MoveToFront(el)
	return e.repo, true
}

func (r *CacheResolver) set(id int64, repo string) {

	r.mu.Lock()
	defer r.mu.Unlock()

	e := cacheEntry{
		id:   id,
		repo: repo,
	}

	if r.ttl > 0 {
		e.expires = time.Now().Add(r.ttl)
	}

	if el, ok := r.entries[id]; ok {
		el.Value = e
		r.order.MoveToFront(el)
		return
	}

	r.entries[id] = r.order.PushFront(e)

	if r.order.Len() > r.size {
		oldest := r.order.Back()
		r.order.Remove(oldest)
		delete(r.entries, oldest.Value.(cacheEntry).id)
	}
}
