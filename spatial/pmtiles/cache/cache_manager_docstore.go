package cache

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"strconv"
	"time"

	aa_docstore "github.com/aaronland/gocloud/docstore"
	"gocloud.dev/docstore"
)

func init() {

	ctx := context.Background()

	MustRegisterCacheManager(ctx, "awsdynamodb", NewDocstoreCacheManager)

	for _, scheme := range docstore.DefaultURLMux().CollectionSchemes() {

		MustRegisterCacheManager(ctx, scheme, NewDocstoreCacheManager)
	}
}

// DocstoreCacheManager is a CacheManager that stores features in a gocloud.dev/docstore collection and periodically prunes old records.
type DocstoreCacheManager struct {
	// feature_collection is the docstore collection holding FeatureCache records.
	feature_collection *docstore.Collection
	// ticker schedules the periodic pruning of records.
	ticker *time.Ticker
}

// DocstoreCacheManagerOptions defines options for creating a DocstoreCacheManager.
type DocstoreCacheManagerOptions struct {
	// FeatureCollection is the docstore collection used to store features.
	FeatureCollection *docstore.Collection
	// CacheTTL is both the pruning interval and the maximum age of a record, in seconds. Each prune removes
	// records at least that old.
	CacheTTL int
}

// NewDocstoreCacheManager returns a new DocstoreCacheManager for a docstore collection URI. The optional "ttl"
// query parameter (seconds, default 3600) sets CacheTTL.
func NewDocstoreCacheManager(ctx context.Context, uri string) (CacheManager, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	col, err := aa_docstore.OpenCollection(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to open docstore collection, %w", err)
	}

	ttl := 3600

	if q.Has("ttl") {

		v, err := strconv.Atoi(q.Get("ttl"))

		if err != nil {
			return nil, fmt.Errorf("Failed to parse ?ttl= parameter, %w", err)
		}

		ttl = v
	}

	opts := &DocstoreCacheManagerOptions{
		FeatureCollection: col,
		CacheTTL:          ttl,
	}

	return NewDocstoreCacheManagerWithOptions(ctx, opts), nil
}

// NewDocstoreCacheManagerWithOptions returns a new DocstoreCacheManager. Expired records are pruned immediately
// and then every CacheTTL seconds until the manager is closed (see DocstoreCacheManagerOptions.CacheTTL).
func NewDocstoreCacheManagerWithOptions(ctx context.Context, opts *DocstoreCacheManagerOptions) CacheManager {

	m := &DocstoreCacheManager{
		feature_collection: opts.FeatureCollection,
	}

	cache_ttl := time.Duration(opts.CacheTTL) * time.Second

	now := time.Now()
	then := now.Add(-cache_ttl)

	m.pruneCaches(ctx, then)

	ticker := time.NewTicker(cache_ttl)
	m.ticker = ticker

	go func() {

		for {
			select {
			case t := <-ticker.C:

				expired := t.Add(-cache_ttl)
				m.pruneCaches(ctx, expired)
			}
		}
	}()

	return m
}

// CacheFeature stores the feature in the docstore collection and returns the resulting FeatureCache.
func (m *DocstoreCacheManager) CacheFeature(ctx context.Context, body []byte) (*FeatureCache, error) {

	if m.feature_collection == nil {
		return nil, fmt.Errorf("No feature collection defined")
	}

	fc, err := NewFeatureCache(body)

	if err != nil {
		return nil, fmt.Errorf("Failed to create feature cache, %w", err)
	}

	slog.Debug("Store in feature cache", "id", fc.Id)

	err = m.feature_collection.Put(ctx, fc)

	if err != nil {
		return nil, fmt.Errorf("Failed to store feature cache for %s, %w", fc.Id, err)
	}

	return fc, nil
}

// GetFeatureCache retrieves the FeatureCache with the given ID from the docstore collection, returning an error if it is not found.
func (m *DocstoreCacheManager) GetFeatureCache(ctx context.Context, id string) (*FeatureCache, error) {

	if m.feature_collection == nil {
		return nil, fmt.Errorf("No feature collection defined")
	}

	fc := FeatureCache{
		Id: id,
	}

	err := m.feature_collection.Get(ctx, &fc)

	if err != nil {
		return nil, fmt.Errorf("Failed to retrieve feature from cache for %s, %w", id, err)
	}

	return &fc, nil
}

// pruneCaches starts pruning, in the background, the records created at or before t.
func (m *DocstoreCacheManager) pruneCaches(ctx context.Context, t time.Time) {
	go m.pruneFeatureCache(ctx, t)
}

// pruneFeatureCache deletes the records created at or before t. Iteration and deletion errors are logged and
// it always returns nil.
func (m *DocstoreCacheManager) pruneFeatureCache(ctx context.Context, t time.Time) error {

	if m.feature_collection == nil {
		return nil
	}

	slog.Debug("Prune tile cache", "older than", t)

	ts := t.Unix()

	q := m.feature_collection.Query()
	q = q.Where("Created", "<=", ts)

	iter := q.Get(ctx)

	defer iter.Stop()

	for {

		var fc FeatureCache

		err := iter.Next(ctx, &fc)

		if err == io.EOF {
			break
		} else if err != nil {
			slog.Error("Failed to get next iterator", "error", err)
		} else {

			slog.Debug("Remove from feature cache", "id", fc.Id, "created", fc.Created)

			err := m.feature_collection.Delete(ctx, &fc)

			if err != nil {
				slog.Error("Failed to delete from feature cache", "id", fc.Id, "error", err)
			}
		}
	}

	return nil
}

// Close stops the pruning ticker and closes the docstore collection. It always returns nil.
func (m *DocstoreCacheManager) Close() error {

	m.ticker.Stop()

	if m.feature_collection != nil {
		m.feature_collection.Close()
	}

	return nil
}
